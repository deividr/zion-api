package postgres

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgCustomerRepository struct {
	db *pgxpool.Pool
	qb squirrel.StatementBuilderType
}

func NewPgCustomerRepository(db *pgxpool.Pool) *PgCustomerRepository {
	return &PgCustomerRepository{
		db: db,
		qb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *PgCustomerRepository) FindAll(ctx context.Context, pagination domain.Pagination, filters domain.FindAllCustomerFilters) ([]domain.Customer, domain.Pagination, error) {
	offset := pagination.Limit * (pagination.Page - 1)

	baseQuery := r.qb.
		Where(squirrel.Eq{"is_deleted": false})

	var filterConditions []squirrel.Sqlizer

	if filters.Name != "" {
		filterConditions = append(filterConditions, squirrel.ILike{"name": "%" + filters.Name + "%"})
	}

	if filters.Phone != "" {
		filterConditions = append(filterConditions, squirrel.Or{
			squirrel.ILike{"phone": "%" + filters.Phone + "%"},
			squirrel.ILike{"phone2": "%" + filters.Phone + "%"},
		})
	}

	if filters.Email != "" {
		filterConditions = append(filterConditions, squirrel.ILike{"email": "%" + filters.Email + "%"})
	}

	if len(filterConditions) > 0 {
		if len(filterConditions) == 1 {
			baseQuery = baseQuery.Where(filterConditions[0])
		} else {
			orConditions := squirrel.Or{}
			for _, cond := range filterConditions {
				orConditions = append(orConditions, cond)
			}
			baseQuery = baseQuery.Where(orConditions)
		}
	}

	totalCountQuery, totalCountArgs, err := baseQuery.Select("count(*)").From("customers").ToSql()
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("erro ao construir query de total: %w", err)
	}

	var totalCount int

	err = r.db.QueryRow(ctx, totalCountQuery, totalCountArgs...).Scan(&totalCount)
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("erro ao buscar total de clientes: %w", err)
	}

	query, args, err := baseQuery.
		Select("id", "name", "phone", "phone2", "email").
		From("customers").
		Limit(uint64(pagination.Limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("erro ao construir query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("erro ao buscar clientes: %w", err)
	}
	defer rows.Close()

	var customers []domain.Customer

	for rows.Next() {
		var customer domain.Customer
		err := rows.Scan(
			&customer.Id,
			&customer.Name,
			&customer.Phone,
			&customer.Phone2,
			&customer.Email,
		)
		if err != nil {
			return nil, domain.Pagination{}, fmt.Errorf("erro ao ler cliente: %w", err)
		}
		customers = append(customers, customer)
	}

	if err := rows.Err(); err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("erro ao percorrer clientes: %w", err)
	}

	pagination.Total = totalCount

	return customers, pagination, nil
}

func (r *PgCustomerRepository) FindById(ctx context.Context, id string) (*domain.Customer, error) {
	var customer domain.Customer
	err := r.db.QueryRow(ctx, `
		SELECT id, name, phone, phone2, email
		FROM customers
		WHERE id = $1 AND is_deleted = false
	`, id).Scan(
		&customer.Id,
		&customer.Name,
		&customer.Phone,
		&customer.Phone2,
		&customer.Email,
	)
	if err != nil {
		return nil, notFoundOr(err, "cliente não encontrado")
	}

	return &customer, nil
}

func (r *PgCustomerRepository) Update(ctx context.Context, customer domain.Customer) error {
	updateBuilder, args, err := r.qb.
		Update("customers").Set("name", customer.Name).
		Set("phone", customer.Phone).
		Set("phone2", nilIfEmpty(customer.Phone2)).
		Set("email", customer.Email).
		Where(squirrel.Eq{"id": customer.Id}).
		Where(squirrel.Eq{"is_deleted": false}).
		ToSql()
	if err != nil {
		return fmt.Errorf("erro ao construir query para atualizar o cliente: %w", err)
	}

	tag, err := r.db.Exec(ctx, updateBuilder, args...)
	if err != nil {
		return notFoundOr(err, "erro ao atualizar cliente")
	}

	return requireAffected(tag, "cliente não encontrado")
}

func (r *PgCustomerRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, "UPDATE customers SET is_deleted = true WHERE id = $1 AND is_deleted = false", id)
	if err != nil {
		return notFoundOr(err, "erro ao deletar cliente")
	}
	return requireAffected(tag, "cliente não encontrado")
}

func (r *PgCustomerRepository) Create(ctx context.Context, newCustomer domain.NewCustomer) (*domain.Customer, error) {
	newCustomer.Phone2 = nilIfEmpty(newCustomer.Phone2)

	insertBuilder, args, err := r.qb.Insert("customers").
		Columns("name", "phone", "phone2", "email").
		Values(&newCustomer.Name, &newCustomer.Phone, &newCustomer.Phone2, &newCustomer.Email).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("erro ao construir query para criar o cliente: %w", err)
	}

	var id string
	if err := r.db.QueryRow(ctx, insertBuilder, args...).Scan(&id); err != nil {
		return nil, fmt.Errorf("erro ao criar cliente: %w", err)
	}

	return &domain.Customer{
		Id:     id,
		Name:   newCustomer.Name,
		Phone:  newCustomer.Phone,
		Phone2: newCustomer.Phone2,
		Email:  newCustomer.Email,
	}, nil
}

func nilIfEmpty(value *string) *string {
	if value != nil && *value == "" {
		return nil
	}
	return value
}
