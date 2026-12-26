package domain

import (
	"context"
	"time"
)

type PrintStatus string

const (
	PrintStatusPending  PrintStatus = "pending"
	PrintStatusPrinting PrintStatus = "printing"
	PrintStatusPrinted  PrintStatus = "printed"
	PrintStatusFailed   PrintStatus = "failed"
)

type Order struct {
	Id           string         `json:"id"`
	Number       string         `json:"number"`
	PickupDate   time.Time      `json:"pickupDate"`
	Customer     Customer       `json:"customer"`
	Address      *Address       `json:"address"`
	Employee     string         `json:"employee"`
	OrderLocal   *string        `json:"orderLocal"`
	Observations *string        `json:"observations"`
	IsPickedUp   *bool          `json:"isPickedUp"`
	PrintStatus  PrintStatus    `json:"printStatus"`
	Products     []OrderProduct `json:"products"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    *time.Time     `json:"updatedAt"`
}

func (o *Order) SetAddress(address *Address) {
	o.Address = address
}

type OrderProduct struct {
	Id          string            `json:"id"`
	OrderId     string            `json:"orderId"`
	ProductId   string            `json:"productId"`
	Quantity    int               `json:"quantity"`
	UnityType   string            `json:"unityType"`
	Price       int               `json:"price"`
	Name        string            `json:"name"`
	SubProducts []OrderSubProduct `json:"subProducts"`
}

type OrderSubProduct struct {
	Id             string `json:"id"`
	OrderProductId string `json:"orderProductId"`
	ProductId      string `json:"productId"`
	Name           string `json:"name"`
}

type FindAllOrderFilters struct {
	PickupDateStart time.Time
	PickupDateEnd   time.Time
	Search          *string
	ProductId       *string
	IsPickedUp      *bool
}

type OrderRepository interface {
	FindAll(ctx context.Context, pagination Pagination, filters FindAllOrderFilters) ([]Order, Pagination, error)
	FindById(ctx context.Context, id string) (*Order, error)
	Update(ctx context.Context, order Order) error
	Delete(ctx context.Context, id string) error
	Create(ctx context.Context, order Order) (*Order, error)
	ClaimNextPrint(ctx context.Context, staleAfter time.Duration) (*Order, error)
	SetPrintResult(ctx context.Context, id string, success bool) error
	RequestPrint(ctx context.Context, id string) error
	SetPickedUp(ctx context.Context, id string, isPickedUp bool) error
}
