package usecase

import (
	"context"
	"fmt"

	"github.com/deividr/zion-api/internal/domain"
)

type ProductUseCase struct {
	repo domain.ProductRepository
}

func NewProductUseCase(repo domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{repo: repo}
}

func (uc *ProductUseCase) GetAll(ctx context.Context, filters domain.FindAllProductFilters) ([]domain.Product, error) {
	products, err := uc.repo.FindAll(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar produtos: %w", err)
	}

	return products, nil
}

func (uc *ProductUseCase) GetById(ctx context.Context, id string) (*domain.Product, error) {
	product, err := uc.repo.FindById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar produto: %w", err)
	}
	return product, nil
}

func (uc *ProductUseCase) Update(ctx context.Context, product domain.Product) error {
	if err := uc.repo.Update(ctx, product); err != nil {
		return fmt.Errorf("erro ao atualizar produto: %w", err)
	}
	return nil
}

func (uc *ProductUseCase) Delete(ctx context.Context, id string) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("erro ao deletar produto: %w", err)
	}
	return nil
}

func (uc *ProductUseCase) Create(ctx context.Context, newProduct domain.NewProduct) (*domain.Product, error) {
	createdProduct, err := uc.repo.Create(ctx, newProduct)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar produto: %w", err)
	}

	return createdProduct, nil
}
