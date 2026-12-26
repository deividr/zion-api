package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/deividr/zion-api/internal/domain"
)

type CreateOrderInput struct {
	PickupDate   time.Time             `json:"pickupDate"`
	CustomerId   string                `json:"customerId"`
	AddressId    *string               `json:"addressId"`
	Employee     string                `json:"employee"`
	OrderLocal   *string               `json:"orderLocal"`
	Observations *string               `json:"observations"`
	IsPickedUp   *bool                 `json:"isPickedUp"`
	Products     []domain.OrderProduct `json:"products"`
}

type UpdateOrderInput struct {
	Id           string                `json:"id"`
	PickupDate   time.Time             `json:"pickupDate"`
	AddressId    *string               `json:"addressId"`
	Employee     string                `json:"employee"`
	OrderLocal   *string               `json:"orderLocal"`
	Observations *string               `json:"observations"`
	Products     []domain.OrderProduct `json:"products"`
}

// A print station that holds a claim longer than this is assumed gone, and the order is handed out again.
const printClaimTimeout = 2 * time.Minute

type OrderUseCase struct {
	repo         domain.OrderRepository
	addressRepo  domain.AddressRepository
	customerRepo domain.CustomerRepository
}

func NewOrderUseCase(repo domain.OrderRepository, addressRepo domain.AddressRepository, customerRepo domain.CustomerRepository) *OrderUseCase {
	return &OrderUseCase{repo: repo, addressRepo: addressRepo, customerRepo: customerRepo}
}

func (uc *OrderUseCase) GetAll(ctx context.Context, pagination domain.Pagination, filters domain.FindAllOrderFilters) ([]domain.Order, domain.Pagination, error) {
	orders, pagination, err := uc.repo.FindAll(ctx, pagination, filters)
	if err != nil {
		return []domain.Order{}, domain.Pagination{}, fmt.Errorf("error fetching orders: %w", err)
	}

	return orders, pagination, nil
}

func (uc *OrderUseCase) Update(ctx context.Context, input UpdateOrderInput) error {
	order := domain.Order{
		Id:           input.Id,
		PickupDate:   input.PickupDate,
		Employee:     input.Employee,
		OrderLocal:   input.OrderLocal,
		Observations: input.Observations,
		Products:     input.Products,
	}

	if input.AddressId != nil {
		address, err := uc.addressRepo.FindById(ctx, *input.AddressId)
		if err != nil {
			return fmt.Errorf("address not found: %w", err)
		}
		order.SetAddress(address)
	}

	if err := uc.repo.Update(ctx, order); err != nil {
		return fmt.Errorf("error updating order: %w", err)
	}
	return nil
}

func (uc *OrderUseCase) Delete(ctx context.Context, id string) error {
	if err := uc.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("error deleting order: %w", err)
	}
	return nil
}

func (uc *OrderUseCase) Create(ctx context.Context, input CreateOrderInput) (*domain.Order, error) {
	customer, err := uc.customerRepo.FindById(ctx, input.CustomerId)
	if err != nil {
		return nil, fmt.Errorf("customer not found: %w", err)
	}

	order := domain.Order{
		PickupDate:   input.PickupDate,
		Customer:     *customer,
		Employee:     input.Employee,
		OrderLocal:   input.OrderLocal,
		Observations: input.Observations,
		IsPickedUp:   input.IsPickedUp,
		Products:     input.Products,
	}

	if input.AddressId != nil {
		address, err := uc.addressRepo.FindById(ctx, *input.AddressId)
		if err != nil {
			return nil, fmt.Errorf("address not found: %w", err)
		}
		order.SetAddress(address)
	}

	createdOrder, err := uc.repo.Create(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("error creating order: %w", err)
	}

	return createdOrder, nil
}

func (uc *OrderUseCase) ClaimNextPrint(ctx context.Context) (*domain.Order, error) {
	order, err := uc.repo.ClaimNextPrint(ctx, printClaimTimeout)
	if err != nil {
		return nil, fmt.Errorf("error claiming next print: %w", err)
	}
	return order, nil
}

func (uc *OrderUseCase) SetPrintResult(ctx context.Context, id string, success bool) error {
	if err := uc.repo.SetPrintResult(ctx, id, success); err != nil {
		return fmt.Errorf("error saving print result: %w", err)
	}
	return nil
}

func (uc *OrderUseCase) RequestPrint(ctx context.Context, id string) error {
	if err := uc.repo.RequestPrint(ctx, id); err != nil {
		return fmt.Errorf("error requesting print: %w", err)
	}
	return nil
}

func (uc *OrderUseCase) SetPickedUp(ctx context.Context, id string, isPickedUp bool) error {
	if err := uc.repo.SetPickedUp(ctx, id, isPickedUp); err != nil {
		return fmt.Errorf("error saving order pickup: %w", err)
	}
	return nil
}
