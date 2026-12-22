package domain

import "context"

type NewAddress struct {
	Cep              string  `json:"cep"`
	Street           *string `json:"street"`
	Number           *string `json:"number"`
	Neighborhood     *string `json:"neighborhood"`
	City             *string `json:"city"`
	State            *string `json:"state"`
	AditionalDetails *string `json:"aditionalDetails"`
	Distance         *int    `json:"distance"`
	IsDefault        *bool   `json:"isDefault"`
}

type Address struct {
	Id               string  `json:"id"`
	OldId            *string `json:"oldId"`
	Cep              string  `json:"cep"`
	Street           *string `json:"street"`
	Number           *string `json:"number"`
	Neighborhood     *string `json:"neighborhood"`
	City             *string `json:"city"`
	State            *string `json:"state"`
	AditionalDetails *string `json:"aditionalDetails"`
	Distance         *int    `json:"distance"`
	IsDefault        *bool   `json:"isDefault"`
}

func (a Address) IsSameLocation(cep string, number *string) bool {
	if a.Cep != cep {
		return false
	}
	if a.Number == nil || number == nil {
		return a.Number == nil && number == nil
	}
	return *a.Number == *number
}

type AddressRepository interface {
	FindById(ctx context.Context, id string) (*Address, error)
	FindByCustomerId(ctx context.Context, customerId string) ([]Address, error)
	Update(ctx context.Context, address Address) error
	UpdateDefaultAddress(ctx context.Context, customerId string, addressId string) error
	Delete(ctx context.Context, customerId string, addressId string) error
	Create(ctx context.Context, customerId string, newAddress NewAddress) (*Address, error)
	Replace(ctx context.Context, customerId string, oldAddressId string, newAddress NewAddress) (*Address, error)
}
