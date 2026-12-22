package domain

import "context"

type CategoryProduct struct {
	Id          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type CategoryProductRepository interface {
	FindAll(ctx context.Context) ([]CategoryProduct, error)
	FindById(ctx context.Context, id string) (*CategoryProduct, error)
	Update(ctx context.Context, category CategoryProduct) error
	Delete(ctx context.Context, id string) error
	Create(ctx context.Context, category CategoryProduct) (*CategoryProduct, error)
}
