package domain

import (
	"context"
	"time"
)

type NewCustomer struct {
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Phone2    *string   `json:"phone2"`
	Email     *string   `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

type Customer struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Phone2    *string   `json:"phone2"`
	Email     *string   `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

type FindAllCustomerFilters struct {
	Name  string
	Phone string
	Email string
}

type CustomerRepository interface {
	FindAll(ctx context.Context, pagination Pagination, filters FindAllCustomerFilters) ([]Customer, Pagination, error)
	FindById(ctx context.Context, id string) (*Customer, error)
	Update(ctx context.Context, customer Customer) error
	Delete(ctx context.Context, id string) error
	Create(ctx context.Context, customer NewCustomer) (*Customer, error)
}
