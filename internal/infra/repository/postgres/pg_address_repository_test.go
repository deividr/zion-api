package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupAddressTest(t *testing.T) (*PgAddressRepository, *pgxpool.Pool, string) {
	t.Helper()
	url := os.Getenv("ZION_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("ZION_TEST_DATABASE_URL not set")
	}

	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(context.Background(), "TRUNCATE orders, customers, addresses CASCADE"); err != nil {
		t.Fatal(err)
	}

	var customerID string
	if err := pool.QueryRow(context.Background(),
		"INSERT INTO customers (name, phone) VALUES ('Cliente', '11999999999') RETURNING id").Scan(&customerID); err != nil {
		t.Fatal(err)
	}

	return NewPgAddressRepository(pool), pool, customerID
}

func addressLinks(t *testing.T, pool *pgxpool.Pool, customerID string) map[string]bool {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		"SELECT address_id, is_default FROM address_customers WHERE customer_id = $1", customerID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	links := map[string]bool{}
	for rows.Next() {
		var id string
		var isDefault bool
		if err := rows.Scan(&id, &isDefault); err != nil {
			t.Fatal(err)
		}
		links[id] = isDefault
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return links
}

func ptr[T any](value T) *T {
	return &value
}

func newAddress(cep, number string, isDefault *bool) domain.NewAddress {
	return domain.NewAddress{
		Cep:              cep,
		Street:           ptr("Rua"),
		Number:           ptr(number),
		Neighborhood:     ptr("Centro"),
		City:             ptr("São Paulo"),
		State:            ptr("SP"),
		AditionalDetails: ptr(""),
		Distance:         ptr(1000),
		IsDefault:        isDefault,
	}
}

func TestCreateAddressReusesTheSameLocationAndRejectsADuplicateLink(t *testing.T) {
	repo, pool, customerID := setupAddressTest(t)
	ctx := context.Background()

	first, err := repo.Create(ctx, customerID, newAddress("01001000", "1", nil))
	if err != nil {
		t.Fatal(err)
	}

	var otherCustomerID string
	if err := pool.QueryRow(ctx,
		"INSERT INTO customers (name, phone) VALUES ('Outro', '11888888888') RETURNING id").Scan(&otherCustomerID); err != nil {
		t.Fatal(err)
	}
	shared, err := repo.Create(ctx, otherCustomerID, newAddress("01001000", "1", nil))
	if err != nil {
		t.Fatal(err)
	}
	if shared.Id != first.Id {
		t.Errorf("same location was inserted again: %s != %s", shared.Id, first.Id)
	}

	_, err = repo.Create(ctx, customerID, newAddress("01001000", "1", nil))
	var duplicate *domain.DuplicateAddressError
	if !errors.As(err, &duplicate) {
		t.Fatalf("err = %v, want DuplicateAddressError", err)
	}
}

func TestReplaceAddressRollsBackWhenTheNewAddressIsAlreadyLinked(t *testing.T) {
	repo, pool, customerID := setupAddressTest(t)
	ctx := context.Background()

	old, err := repo.Create(ctx, customerID, newAddress("01001000", "1", nil))
	if err != nil {
		t.Fatal(err)
	}
	existing, err := repo.Create(ctx, customerID, newAddress("02002000", "2", nil))
	if err != nil {
		t.Fatal(err)
	}

	_, err = repo.Replace(ctx, customerID, old.Id, newAddress("02002000", "2", nil))
	var duplicate *domain.DuplicateAddressError
	if !errors.As(err, &duplicate) {
		t.Fatalf("err = %v, want DuplicateAddressError", err)
	}

	links := addressLinks(t, pool, customerID)
	if _, ok := links[old.Id]; !ok || len(links) != 2 {
		t.Errorf("links = %v, want both %s and %s kept", links, old.Id, existing.Id)
	}
}

func TestReplaceAndDefaultAddressKeepASingleDefault(t *testing.T) {
	repo, pool, customerID := setupAddressTest(t)
	ctx := context.Background()

	first, err := repo.Create(ctx, customerID, newAddress("01001000", "1", ptr(true)))
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.Create(ctx, customerID, newAddress("02002000", "2", nil))
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.UpdateDefaultAddress(ctx, customerID, second.Id); err != nil {
		t.Fatal(err)
	}
	if links := addressLinks(t, pool, customerID); links[first.Id] || !links[second.Id] {
		t.Errorf("links = %v, want only %s as default", links, second.Id)
	}

	replaced, err := repo.Replace(ctx, customerID, second.Id, newAddress("03003000", "3", ptr(true)))
	if err != nil {
		t.Fatal(err)
	}
	links := addressLinks(t, pool, customerID)
	if _, ok := links[second.Id]; ok || !links[replaced.Id] || links[first.Id] {
		t.Errorf("links = %v, want %s replaced by default %s", links, second.Id, replaced.Id)
	}

	if err := repo.UpdateDefaultAddress(ctx, customerID, second.Id); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound for an unlinked address", err)
	}
	if links := addressLinks(t, pool, customerID); !links[replaced.Id] {
		t.Errorf("failed default change cleared the current default: %v", links)
	}
}

func TestFindAddressByMalformedIdIsNotFound(t *testing.T) {
	repo, _, _ := setupAddressTest(t)

	if _, err := repo.FindById(context.Background(), "abc"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("FindById err = %v, want ErrNotFound", err)
	}
	if _, err := repo.FindByCustomerId(context.Background(), "abc"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("FindByCustomerId err = %v, want ErrNotFound", err)
	}
}

func TestCreateAddressKeepsTheComplementOfEachCustomerInTheSameBuilding(t *testing.T) {
	repo, pool, customerID := setupAddressTest(t)
	ctx := context.Background()

	var neighborID string
	if err := pool.QueryRow(ctx,
		"INSERT INTO customers (name, phone) VALUES ('Vizinho', '11888888888') RETURNING id").Scan(&neighborID); err != nil {
		t.Fatal(err)
	}

	mine := newAddress("01001000", "1", nil)
	mine.AditionalDetails = ptr("Apto 11")
	if _, err := repo.Create(ctx, customerID, mine); err != nil {
		t.Fatal(err)
	}

	theirs := newAddress("01001000", "1", nil)
	theirs.AditionalDetails = ptr("Apto 22")
	created, err := repo.Create(ctx, neighborID, theirs)
	if err != nil {
		t.Fatal(err)
	}
	if *created.AditionalDetails != "Apto 22" {
		t.Errorf("complement = %q, want Apto 22", *created.AditionalDetails)
	}

	_, err = repo.Create(ctx, customerID, theirs)
	var duplicate *domain.DuplicateAddressError
	if !errors.As(err, &duplicate) {
		t.Errorf("err = %v, want DuplicateAddressError for the same CEP and number", err)
	}
}
