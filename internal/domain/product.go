package domain

import "context"

type NewProduct struct {
	Name            string  `json:"name"`
	Value           uint32  `json:"value"`
	UnityType       string  `json:"unityType"`
	CategoryId      string  `json:"categoryId"`
	ImageUrl        *string `json:"imageUrl"`
	IsVariablePrice bool    `json:"isVariablePrice"`
}

type Product struct {
	Id              string  `json:"id"`
	Name            string  `json:"name"`
	Value           uint32  `json:"value"`
	UnityType       string  `json:"unityType"`
	CategoryId      string  `json:"categoryId"`
	ImageUrl        *string `json:"imageUrl"`
	IsVariablePrice bool    `json:"isVariablePrice"`
}

type FindAllProductFilters struct {
	Name       string
	UnityType  string
	CategoryId string
}

type ProductRepository interface {
	FindAll(ctx context.Context, filters FindAllProductFilters) ([]Product, error)
	FindById(ctx context.Context, id string) (*Product, error)
	Update(ctx context.Context, product Product) error
	Delete(ctx context.Context, id string) error
	Create(ctx context.Context, product NewProduct) (*Product, error)
}
