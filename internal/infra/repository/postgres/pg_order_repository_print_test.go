package postgres

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Runs against a migrated, disposable database only: it truncates orders and customers.
func setupPrintQueueTest(t *testing.T) (*PgOrderRepository, *pgxpool.Pool, string) {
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

	if _, err := pool.Exec(context.Background(), "TRUNCATE orders, customers CASCADE"); err != nil {
		t.Fatal(err)
	}

	var customerID string
	if err := pool.QueryRow(context.Background(),
		"INSERT INTO customers (name, phone) VALUES ('Cliente', '11999999999') RETURNING id").Scan(&customerID); err != nil {
		t.Fatal(err)
	}

	return NewPgOrderRepository(pool), pool, customerID
}

func newTestOrder(repo *PgOrderRepository, customerID string) (string, error) {
	order, err := repo.Create(context.Background(), domain.Order{
		PickupDate: time.Now(),
		Customer:   domain.Customer{Id: customerID},
		Employee:   "test",
	})
	if err != nil {
		return "", err
	}
	return order.Id, nil
}

func createTestOrder(t *testing.T, repo *PgOrderRepository, customerID string) string {
	t.Helper()
	id, err := newTestOrder(repo, customerID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func printStatus(t *testing.T, pool *pgxpool.Pool, id string) string {
	t.Helper()
	var status string
	if err := pool.QueryRow(context.Background(), "SELECT print_status FROM orders WHERE id = $1", id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

func TestClaimNextPrintHandsEachOrderOutOnce(t *testing.T) {
	repo, _, customerID := setupPrintQueueTest(t)

	const orders = 5
	for range orders {
		createTestOrder(t, repo, customerID)
	}

	var mu sync.Mutex
	claimed := map[string]int{}
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				order, err := repo.ClaimNextPrint(context.Background(), 2*time.Minute)
				if err != nil {
					t.Error(err)
					return
				}
				if order == nil {
					return
				}
				mu.Lock()
				claimed[order.Id]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(claimed) != orders {
		t.Fatalf("expected %d orders claimed, got %d", orders, len(claimed))
	}
	for id, count := range claimed {
		if count != 1 {
			t.Errorf("order %s claimed %d times", id, count)
		}
	}
}

func TestPrintLifecycle(t *testing.T) {
	repo, pool, customerID := setupPrintQueueTest(t)
	id := createTestOrder(t, repo, customerID)

	order, err := repo.ClaimNextPrint(context.Background(), 2*time.Minute)
	if err != nil || order == nil || order.Id != id {
		t.Fatalf("expected to claim %s, got %v (err %v)", id, order, err)
	}
	if order.PrintStatus != domain.PrintStatusPrinting {
		t.Errorf("claimed order status = %q, want printing", order.PrintStatus)
	}

	if err := repo.SetPrintResult(context.Background(), id, true); err != nil {
		t.Fatal(err)
	}
	if got := printStatus(t, pool, id); got != "printed" {
		t.Errorf("status after success = %q, want printed", got)
	}

	if next, _ := repo.ClaimNextPrint(context.Background(), 2*time.Minute); next != nil {
		t.Errorf("printed order was claimed again")
	}

	if err := repo.RequestPrint(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if got := printStatus(t, pool, id); got != "pending" {
		t.Errorf("status after reprint = %q, want pending", got)
	}
}

func TestFailedPrintIsNotRetried(t *testing.T) {
	repo, pool, customerID := setupPrintQueueTest(t)
	id := createTestOrder(t, repo, customerID)

	if _, err := repo.ClaimNextPrint(context.Background(), 2*time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetPrintResult(context.Background(), id, false); err != nil {
		t.Fatal(err)
	}
	if got := printStatus(t, pool, id); got != "failed" {
		t.Errorf("status after failure = %q, want failed", got)
	}
	if next, _ := repo.ClaimNextPrint(context.Background(), 2*time.Minute); next != nil {
		t.Errorf("failed order was claimed again")
	}
}

func TestEditDuringPrintKeepsNewRequest(t *testing.T) {
	repo, pool, customerID := setupPrintQueueTest(t)
	id := createTestOrder(t, repo, customerID)

	if _, err := repo.ClaimNextPrint(context.Background(), 2*time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(context.Background(), domain.Order{Id: id, PickupDate: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetPrintResult(context.Background(), id, true); err != nil {
		t.Fatal(err)
	}
	if got := printStatus(t, pool, id); got != "pending" {
		t.Errorf("status = %q, want pending so the edited order prints again", got)
	}
}

func TestAbandonedClaimIsHandedOutAgain(t *testing.T) {
	repo, pool, customerID := setupPrintQueueTest(t)
	id := createTestOrder(t, repo, customerID)

	if _, err := repo.ClaimNextPrint(context.Background(), 2*time.Minute); err != nil {
		t.Fatal(err)
	}
	if next, _ := repo.ClaimNextPrint(context.Background(), 2*time.Minute); next != nil {
		t.Fatalf("fresh claim was handed out again")
	}

	if _, err := pool.Exec(context.Background(),
		"UPDATE orders SET print_claimed_at = now() - interval '3 minutes' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	next, err := repo.ClaimNextPrint(context.Background(), 2*time.Minute)
	if err != nil || next == nil || next.Id != id {
		t.Fatalf("expected abandoned claim %s to be handed out again, got %v (err %v)", id, next, err)
	}
}
