package usecase

import (
	"context"
	"fmt"

	"github.com/deividr/zion-api/internal/domain"
)

type CustomerUseCase struct {
	repo domain.CustomerRepository
}

func NewCustomerUseCase(repo domain.CustomerRepository) *CustomerUseCase {
	return &CustomerUseCase{repo: repo}
}

func (uc *CustomerUseCase) GetAll(ctx context.Context, pagination domain.Pagination, filters domain.FindAllCustomerFilters) ([]domain.Customer, domain.Pagination, error) {
	customers, pagination, err := uc.repo.FindAll(ctx, pagination, filters)
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("erro ao buscar clientes: %w", err)
	}

	return customers, pagination, nil
}

func (uc *CustomerUseCase) GetById(ctx context.Context, id string) (*domain.Customer, error) {
	customer, err := uc.repo.FindById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar cliente: %w", err)
	}
	return customer, nil
}

func (uc *CustomerUseCase) Update(ctx context.Context, customer domain.Customer) error {
	if err := uc.repo.Update(ctx, customer); err != nil {
		return fmt.Errorf("erro ao atualizar cliente: %w", err)
	}
	return nil
}

func (uc *CustomerUseCase) Delete(ctx context.Context, id string) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("erro ao deletar cliente: %w", err)
	}
	return nil
}

func (uc *CustomerUseCase) Create(ctx context.Context, newCustomer domain.NewCustomer) (*domain.Customer, error) {
	createdCustomer, err := uc.repo.Create(ctx, newCustomer)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar cliente: %w", err)
	}

	return createdCustomer, nil
}
