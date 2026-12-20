package domain

import "time"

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
	PrintStatus  string         `json:"printStatus"`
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
}

type OrderRepository interface {
	FindAll(Pagination, FindAllOrderFilters) ([]Order, Pagination, error)
	FindById(id string) (*Order, error)
	Update(Order) error
	Delete(id string) error
	Create(order Order) (*Order, error)
	ClaimNextPrint(staleAfter time.Duration) (*Order, error)
	SetPrintResult(id string, success bool) error
	RequestPrint(id string) error
}
