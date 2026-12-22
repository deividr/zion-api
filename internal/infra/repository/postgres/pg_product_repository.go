package postgres

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgProductRepository struct {
	db *pgxpool.Pool
	qb squirrel.StatementBuilderType
}

func NewPgProductRepository(db *pgxpool.Pool) *PgProductRepository {
	return &PgProductRepository{
		db: db,
		qb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *PgProductRepository) FindAll(ctx context.Context, filters domain.FindAllProductFilters) ([]domain.Product, error) {
	query, args, err := r.qb.
		Select("id", "name", "value", "unity_type", "category_id", "image_url", "is_variable_price").
		From("products").
		Where(squirrel.Eq{"is_deleted": false}).
		Where(squirrel.ILike{"name": "%" + filters.Name + "%"}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("erro ao construir query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar produtos: %w", err)
	}
	defer rows.Close()

	var products []domain.Product

	for rows.Next() {
		var product domain.Product
		err := rows.Scan(
			&product.Id,
			&product.Name,
			&product.Value,
			&product.UnityType,
			&product.CategoryId,
			&product.ImageUrl,
			&product.IsVariablePrice,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao ler produto: %w", err)
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao percorrer produtos: %w", err)
	}

	return products, nil
}

func (r *PgProductRepository) FindById(ctx context.Context, id string) (*domain.Product, error) {
	var product domain.Product
	err := r.db.QueryRow(ctx, `
		SELECT id, name, value, unity_type, category_id, image_url, is_variable_price
		FROM products
		WHERE id = $1 AND is_deleted = false
	`, id).Scan(
		&product.Id,
		&product.Name,
		&product.Value,
		&product.UnityType,
		&product.CategoryId,
		&product.ImageUrl,
		&product.IsVariablePrice,
	)
	if err != nil {
		return nil, notFoundOr(err, "produto não encontrado")
	}

	return &product, nil
}

func (r *PgProductRepository) Update(ctx context.Context, product domain.Product) error {
	updateBuilder, args, err := r.qb.
		Update("products").Set("name", product.Name).
		Set("value", product.Value).
		Set("unity_type", product.UnityType).
		Set("category_id", product.CategoryId).
		Set("image_url", product.ImageUrl).
		Set("is_variable_price", product.IsVariablePrice).
		Where(squirrel.Eq{"id": product.Id}).
		Where(squirrel.Eq{"is_deleted": false}).ToSql()
	if err != nil {
		return fmt.Errorf("erro ao construir query para atualizar o produto: %w", err)
	}

	tag, err := r.db.Exec(ctx, updateBuilder, args...)
	if err != nil {
		return fmt.Errorf("erro ao atualizar produto: %w", err)
	}

	return requireAffected(tag, "produto não encontrado")
}

func (r *PgProductRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, "UPDATE products SET is_deleted = true WHERE id = $1 AND is_deleted = false", id)
	if err != nil {
		return notFoundOr(err, "erro ao deletar produto")
	}
	return requireAffected(tag, "produto não encontrado")
}

func (r *PgProductRepository) Create(ctx context.Context, newProduct domain.NewProduct) (*domain.Product, error) {
	insertBuilder, args, err := r.qb.Insert("products").
		Columns("name", "value", "unity_type", "category_id", "image_url", "is_variable_price").
		Values(&newProduct.Name, &newProduct.Value, &newProduct.UnityType, &newProduct.CategoryId, &newProduct.ImageUrl, &newProduct.IsVariablePrice).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("erro ao construir query para criar o produto: %w", err)
	}

	var id string
	if err := r.db.QueryRow(ctx, insertBuilder, args...).Scan(&id); err != nil {
		return nil, fmt.Errorf("erro ao criar produto: %w", err)
	}

	return &domain.Product{
		Id:              id,
		Name:            newProduct.Name,
		Value:           newProduct.Value,
		UnityType:       newProduct.UnityType,
		CategoryId:      newProduct.CategoryId,
		ImageUrl:        newProduct.ImageUrl,
		IsVariablePrice: newProduct.IsVariablePrice,
	}, nil
}
