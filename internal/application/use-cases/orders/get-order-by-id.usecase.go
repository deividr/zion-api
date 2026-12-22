package orders

import (
	"context"
	"fmt"

	"github.com/deividr/zion-api/internal/domain"
)

type GetOrderByIdUseCase struct {
	orderRepository domain.OrderRepository
}

func (uc *GetOrderByIdUseCase) Execute(ctx context.Context, id string) (*domain.Order, error) {
	order, err := uc.orderRepository.FindById(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error fetching order by id: %w", err)
	}

	return order, nil
}

func NewGetOrderByIdUseCase(orderRepository domain.OrderRepository) *GetOrderByIdUseCase {
	return &GetOrderByIdUseCase{
		orderRepository: orderRepository,
	}
}
