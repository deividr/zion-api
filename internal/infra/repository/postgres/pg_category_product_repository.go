package postgres

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PgCategoryProductRepository struct {
	db *pgxpool.Pool
	qb squirrel.StatementBuilderType
}

func NewPgCategoryProductRepository(db *pgxpool.Pool) *PgCategoryProductRepository {
	return &PgCategoryProductRepository{
		db: db,
		qb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func (r *PgCategoryProductRepository) FindAll(ctx context.Context) ([]domain.CategoryProduct, error) {
	query, args, err := r.qb.Select("id", "name", "description").From("category_products").ToSql()
	if err != nil {
		return nil, fmt.Errorf("erro ao construir query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar categorias: %w", err)
	}
	defer rows.Close()

	var categories []domain.CategoryProduct

	for rows.Next() {
		var category domain.CategoryProduct
		if err := rows.Scan(&category.Id, &category.Name, &category.Description); err != nil {
			return nil, fmt.Errorf("erro ao ler categoria: %w", err)
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao percorrer categorias: %w", err)
	}

	return categories, nil
}

func (r *PgCategoryProductRepository) FindById(ctx context.Context, id string) (*domain.CategoryProduct, error) {
	var category domain.CategoryProduct
	err := r.db.QueryRow(ctx, `SELECT id, name, description FROM category_products WHERE id = $1`, id).Scan(
		&category.Id,
		&category.Name,
		&category.Description,
	)
	if err != nil {
		return nil, notFoundOr(err, "categoria não encontrada")
	}
	return &category, nil
}

func (r *PgCategoryProductRepository) Update(ctx context.Context, category domain.CategoryProduct) error {
	updateBuilder, args, err := r.qb.Update("category_products").Set("name", category.Name).Set("description", category.Description).Where(squirrel.Eq{"id": category.Id}).ToSql()
	if err != nil {
		return fmt.Errorf("erro ao construir query para atualizar a categoria: %w", err)
	}
	tag, err := r.db.Exec(ctx, updateBuilder, args...)
	if err != nil {
		return notFoundOr(err, "erro ao atualizar categoria")
	}
	return requireAffected(tag, "categoria não encontrada")
}

func (r *PgCategoryProductRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM category_products WHERE id = $1", id)
	if err != nil {
		return notFoundOr(err, "erro ao deletar categoria")
	}
	return requireAffected(tag, "categoria não encontrada")
}

func (r *PgCategoryProductRepository) Create(ctx context.Context, category domain.CategoryProduct) (*domain.CategoryProduct, error) {
	insertBuilder, args, err := r.qb.Insert("category_products").Columns("name", "description").Values(&category.Name, &category.Description).Suffix("RETURNING id").ToSql()
	if err != nil {
		return nil, fmt.Errorf("erro ao construir query para criar a categoria: %w", err)
	}
	var id string
	if err := r.db.QueryRow(ctx, insertBuilder, args...).Scan(&id); err != nil {
		return nil, fmt.Errorf("erro ao criar categoria: %w", err)
	}
	return &domain.CategoryProduct{
		Id:          id,
		Name:        category.Name,
		Description: category.Description,
	}, nil
}
