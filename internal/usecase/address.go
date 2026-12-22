package usecase

import (
	"context"
	"fmt"

	"github.com/deividr/zion-api/internal/domain"
)

type AddressUseCase struct {
	repo domain.AddressRepository
}

func NewAddressUseCase(repo domain.AddressRepository) *AddressUseCase {
	return &AddressUseCase{repo: repo}
}

func (uc *AddressUseCase) GetByCustomerId(ctx context.Context, customerId string) ([]domain.Address, error) {
	addresses, err := uc.repo.FindByCustomerId(ctx, customerId)
	if err != nil {
		return nil, fmt.Errorf("error fetching addresses by customer id: %w", err)
	}
	return addresses, nil
}

func (uc *AddressUseCase) Update(ctx context.Context, customerId string, addressId string, updateData domain.NewAddress) (*domain.Address, error) {
	currentAddress, err := uc.customerAddress(ctx, customerId, addressId)
	if err != nil {
		return nil, err
	}

	if !currentAddress.IsSameLocation(updateData.Cep, updateData.Number) {
		newAddress, err := uc.repo.Replace(ctx, customerId, addressId, updateData)
		if err != nil {
			return nil, fmt.Errorf("error on replace address: %w", err)
		}
		return newAddress, nil
	}

	addressToUpdate := domain.Address{
		Id:               addressId,
		Cep:              updateData.Cep,
		Street:           updateData.Street,
		Number:           updateData.Number,
		Neighborhood:     updateData.Neighborhood,
		City:             updateData.City,
		State:            updateData.State,
		AditionalDetails: updateData.AditionalDetails,
		Distance:         updateData.Distance,
		IsDefault:        updateData.IsDefault,
	}

	if err := uc.repo.Update(ctx, addressToUpdate); err != nil {
		return nil, fmt.Errorf("error on update address informations: %w", err)
	}

	if updateData.IsDefault != nil && *updateData.IsDefault {
		if err := uc.repo.UpdateDefaultAddress(ctx, customerId, addressId); err != nil {
			return nil, fmt.Errorf("error on update default address: %w", err)
		}
	}

	updatedAddress, err := uc.repo.FindById(ctx, addressId)
	if err != nil {
		return nil, fmt.Errorf("error fetching updated address: %w", err)
	}

	updatedAddress.IsDefault = updateData.IsDefault

	return updatedAddress, nil
}

func (uc *AddressUseCase) Delete(ctx context.Context, customerId string, addressId string) error {
	if _, err := uc.customerAddress(ctx, customerId, addressId); err != nil {
		return err
	}

	if err := uc.repo.Delete(ctx, customerId, addressId); err != nil {
		return fmt.Errorf("error on delete address: %w", err)
	}

	return nil
}

func (uc *AddressUseCase) Create(ctx context.Context, customerId string, newAddress domain.NewAddress) (*domain.Address, error) {
	createdAddress, err := uc.repo.Create(ctx, customerId, newAddress)
	if err != nil {
		return nil, fmt.Errorf("error on create address: %w", err)
	}

	return createdAddress, nil
}

func (uc *AddressUseCase) customerAddress(ctx context.Context, customerId string, addressId string) (*domain.Address, error) {
	addresses, err := uc.repo.FindByCustomerId(ctx, customerId)
	if err != nil {
		return nil, fmt.Errorf("error on verify customer addresses: %w", err)
	}

	for _, address := range addresses {
		if address.Id == addressId {
			return &address, nil
		}
	}

	return nil, fmt.Errorf("address does not belong to this customer: %w", domain.ErrNotFound)
}
