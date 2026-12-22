package usecase

import (
	"context"
	"fmt"

	"github.com/deividr/zion-api/internal/domain"
)

type CategoryProductUseCase struct {
	repo domain.CategoryProductRepository
}

func NewCategoryProductUseCase(repo domain.CategoryProductRepository) *CategoryProductUseCase {
	return &CategoryProductUseCase{repo: repo}
}

func (uc *CategoryProductUseCase) GetAll(ctx context.Context) ([]domain.CategoryProduct, error) {
	categories, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar categorias: %w", err)
	}
	return categories, nil
}

func (uc *CategoryProductUseCase) GetById(ctx context.Context, id string) (*domain.CategoryProduct, error) {
	category, err := uc.repo.FindById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar categoria: %w", err)
	}
	return category, nil
}

func (uc *CategoryProductUseCase) Update(ctx context.Context, category domain.CategoryProduct) error {
	if err := uc.repo.Update(ctx, category); err != nil {
		return fmt.Errorf("erro ao atualizar categoria: %w", err)
	}
	return nil
}

func (uc *CategoryProductUseCase) Delete(ctx context.Context, id string) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("erro ao deletar categoria: %w", err)
	}
	return nil
}

func (uc *CategoryProductUseCase) Create(ctx context.Context, category domain.CategoryProduct) (*domain.CategoryProduct, error) {
	createdCategory, err := uc.repo.Create(ctx, category)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar categoria: %w", err)
	}
	return createdCategory, nil
}
