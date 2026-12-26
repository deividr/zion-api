package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const addressColumns = `
	a.id,
	a.old_id,
	a.cep,
	a.street,
	a.number,
	a.neighborhood,
	a.city,
	a.state,
	a.aditional_details,
	a.distance`

const uniqueViolation = "23505"

type PgAddressRepository struct {
	db *pgxpool.Pool
	qb squirrel.StatementBuilderType
}

func NewPgAddressRepository(db *pgxpool.Pool) *PgAddressRepository {
	return &PgAddressRepository{
		db: db,
		qb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func addressFields(address *domain.Address) []any {
	return []any{
		&address.Id,
		&address.OldId,
		&address.Cep,
		&address.Street,
		&address.Number,
		&address.Neighborhood,
		&address.City,
		&address.State,
		&address.AditionalDetails,
		&address.Distance,
	}
}

func (r *PgAddressRepository) FindById(ctx context.Context, id string) (*domain.Address, error) {
	var address domain.Address
	err := r.db.QueryRow(ctx, `SELECT `+addressColumns+` FROM addresses a WHERE a.id = $1`, id).
		Scan(addressFields(&address)...)
	if err != nil {
		return nil, notFoundOr(err, "address not found")
	}

	return &address, nil
}

func (r *PgAddressRepository) FindByCustomerId(ctx context.Context, customerId string) ([]domain.Address, error) {
	query := `
		SELECT ` + addressColumns + `, ac.is_default
		FROM addresses a
		INNER JOIN address_customers ac ON a.id = ac.address_id
		WHERE ac.customer_id = $1
		ORDER BY ac.is_default DESC
	`

	rows, err := r.db.Query(ctx, query, customerId)
	if err != nil {
		return nil, notFoundOr(err, "error searching addresses by customer id")
	}
	defer rows.Close()

	var addresses []domain.Address

	for rows.Next() {
		var address domain.Address
		if err := rows.Scan(append(addressFields(&address), &address.IsDefault)...); err != nil {
			return nil, fmt.Errorf("error reading address information: %w", err)
		}
		addresses = append(addresses, address)
	}

	if err := rows.Err(); err != nil {
		return nil, notFoundOr(err, "error iterating addresses")
	}

	return addresses, nil
}

func (r *PgAddressRepository) Update(ctx context.Context, address domain.Address) error {
	currentAddress, err := r.FindById(ctx, address.Id)
	if err != nil {
		return fmt.Errorf("error fetching current address: %w", err)
	}

	// CEP and number identify an address that may be shared with other customers.
	if !currentAddress.IsSameLocation(address.Cep, address.Number) {
		return fmt.Errorf("cannot update CEP or number directly - these fields identify the address and it may be shared with other customers")
	}

	updateBuilder, args, err := r.qb.
		Update("addresses").
		Set("street", address.Street).
		Set("neighborhood", address.Neighborhood).
		Set("city", address.City).
		Set("state", address.State).
		Set("aditional_details", address.AditionalDetails).
		Set("distance", address.Distance).
		Where(squirrel.Eq{"id": address.Id}).ToSql()
	if err != nil {
		return fmt.Errorf("error building query to update address: %w", err)
	}

	tag, err := r.db.Exec(ctx, updateBuilder, args...)
	if err != nil {
		return fmt.Errorf("error updating address: %w", err)
	}

	return requireAffected(tag, "address not found")
}

func (r *PgAddressRepository) UpdateDefaultAddress(ctx context.Context, customerId string, addressId string) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := clearDefaultAddress(ctx, tx, customerId); err != nil {
			return err
		}

		tag, err := tx.Exec(ctx,
			"UPDATE address_customers SET is_default = true WHERE customer_id = $1 AND address_id = $2",
			customerId,
			addressId,
		)
		if err != nil {
			return fmt.Errorf("error setting new default address: %w", err)
		}

		return requireAffected(tag, "address relationship not found")
	})
}

func (r *PgAddressRepository) Delete(ctx context.Context, customerId string, addressId string) error {
	return deleteAddressRelationship(ctx, r.db, customerId, addressId)
}

func (r *PgAddressRepository) Create(ctx context.Context, customerId string, newAddress domain.NewAddress) (*domain.Address, error) {
	var addressId string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var err error
		addressId, err = r.linkAddress(ctx, tx, customerId, newAddress)
		return err
	})
	if err != nil {
		return nil, err
	}

	return r.findLinkedAddress(ctx, addressId, newAddress.IsDefault)
}

func (r *PgAddressRepository) Replace(ctx context.Context, customerId string, oldAddressId string, newAddress domain.NewAddress) (*domain.Address, error) {
	var addressId string
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if err := deleteAddressRelationship(ctx, tx, customerId, oldAddressId); err != nil {
			return err
		}

		var err error
		addressId, err = r.linkAddress(ctx, tx, customerId, newAddress)
		return err
	})
	if err != nil {
		return nil, err
	}

	return r.findLinkedAddress(ctx, addressId, newAddress.IsDefault)
}

func (r *PgAddressRepository) findLinkedAddress(ctx context.Context, addressId string, isDefault *bool) (*domain.Address, error) {
	address, err := r.FindById(ctx, addressId)
	if err != nil {
		return nil, fmt.Errorf("error fetching created address: %w", err)
	}

	address.IsDefault = isDefault

	return address, nil
}

func (r *PgAddressRepository) linkAddress(ctx context.Context, tx pgx.Tx, customerId string, newAddress domain.NewAddress) (string, error) {
	if err := requireNewLocation(ctx, tx, customerId, newAddress); err != nil {
		return "", err
	}

	addressId, err := r.findOrCreateAddress(ctx, tx, newAddress)
	if err != nil {
		return "", err
	}

	isDefault := newAddress.IsDefault != nil && *newAddress.IsDefault
	if isDefault {
		if err := clearDefaultAddress(ctx, tx, customerId); err != nil {
			return "", err
		}
	}

	_, err = tx.Exec(ctx,
		"INSERT INTO address_customers (address_id, customer_id, is_default) VALUES ($1, $2, $3)",
		addressId,
		customerId,
		isDefault,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return "", duplicateAddress(customerId, newAddress)
		}
		return "", fmt.Errorf("error creating relationship between address and customer: %w", err)
	}

	return addressId, nil
}

func (r *PgAddressRepository) findOrCreateAddress(ctx context.Context, tx pgx.Tx, newAddress domain.NewAddress) (string, error) {
	var addressId string
	err := tx.QueryRow(ctx, `
		SELECT id
		FROM addresses
		WHERE cep = $1 AND number IS NOT DISTINCT FROM $2 AND aditional_details IS NOT DISTINCT FROM $3
		LIMIT 1
	`, newAddress.Cep, newAddress.Number, newAddress.AditionalDetails).Scan(&addressId)
	if err == nil {
		return addressId, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("error searching existing address: %w", err)
	}

	insertBuilder, args, err := r.qb.Insert("addresses").
		Columns("cep", "street", "number", "neighborhood", "city", "state", "aditional_details", "distance").
		Values(
			newAddress.Cep,
			newAddress.Street,
			newAddress.Number,
			newAddress.Neighborhood,
			newAddress.City,
			newAddress.State,
			newAddress.AditionalDetails,
			newAddress.Distance).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return "", fmt.Errorf("error building query to create address: %w", err)
	}

	if err := tx.QueryRow(ctx, insertBuilder, args...).Scan(&addressId); err != nil {
		return "", fmt.Errorf("error creating address: %w", err)
	}

	return addressId, nil
}

func requireNewLocation(ctx context.Context, tx pgx.Tx, customerId string, newAddress domain.NewAddress) error {
	var isRegistered bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM address_customers ac
			JOIN addresses a ON a.id = ac.address_id
			WHERE ac.customer_id = $1 AND a.cep = $2 AND a.number IS NOT DISTINCT FROM $3
		)
	`, customerId, newAddress.Cep, newAddress.Number).Scan(&isRegistered)
	if err != nil {
		return fmt.Errorf("error checking customer addresses: %w", err)
	}
	if isRegistered {
		return duplicateAddress(customerId, newAddress)
	}
	return nil
}

func duplicateAddress(customerId string, newAddress domain.NewAddress) error {
	number := ""
	if newAddress.Number != nil {
		number = *newAddress.Number
	}
	return domain.NewDuplicateAddressError(customerId, newAddress.Cep, number)
}

type execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

func clearDefaultAddress(ctx context.Context, db execer, customerId string) error {
	if _, err := db.Exec(ctx, "UPDATE address_customers SET is_default = false WHERE customer_id = $1", customerId); err != nil {
		return fmt.Errorf("error removing previous default address: %w", err)
	}
	return nil
}

func deleteAddressRelationship(ctx context.Context, db execer, customerId string, addressId string) error {
	tag, err := db.Exec(ctx,
		"DELETE FROM address_customers WHERE address_id = $1 AND customer_id = $2",
		addressId, customerId)
	if err != nil {
		return notFoundOr(err, "error deleting address relationship")
	}

	return requireAffected(tag, "address relationship not found")
}
