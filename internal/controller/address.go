package controller

import (
	"errors"
	"net/http"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/deividr/zion-api/internal/infra/logger"
	"github.com/deividr/zion-api/internal/usecase"
	"github.com/gin-gonic/gin"
)

var duplicateAddressResponse = gin.H{
	"message": "This address is already registered for this customer",
	"error":   "duplicate_address",
}

type AddressController struct {
	addressUseCase *usecase.AddressUseCase
	logger         *logger.Logger
}

func NewAddressController(addressUseCase *usecase.AddressUseCase) *AddressController {
	return &AddressController{
		addressUseCase: addressUseCase,
		logger:         logger.New(),
	}
}

func (c *AddressController) GetByCustomerId(ctx *gin.Context) {
	addresses, err := c.addressUseCase.GetByCustomerId(ctx.Request.Context(), ctx.Param("id"))
	if err != nil {
		c.logger.Error("Failed to fetch addresses", err)
		ctx.IndentedJSON(errorStatus(err), gin.H{"message": "Failed to fetch addresses"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, gin.H{"addresses": addresses})
}

func (c *AddressController) Update(ctx *gin.Context) {
	customerId := ctx.Param("id")
	addressId := ctx.Param("addressId")

	var updateData domain.NewAddress
	if err := ctx.BindJSON(&updateData); err != nil {
		c.logger.Error("Invalid address data for update", err)
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid address data"})
		return
	}

	updatedAddress, err := c.addressUseCase.Update(ctx.Request.Context(), customerId, addressId, updateData)
	if err != nil {
		var duplicateAddrErr *domain.DuplicateAddressError
		if errors.As(err, &duplicateAddrErr) {
			ctx.IndentedJSON(http.StatusConflict, duplicateAddressResponse)
			return
		}

		c.logger.Error("Failed to update address", err)
		ctx.IndentedJSON(errorStatus(err), gin.H{"message": "Failed to update address"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, updatedAddress)
}

func (c *AddressController) Delete(ctx *gin.Context) {
	customerId := ctx.Param("id")
	addressId := ctx.Param("addressId")

	if err := c.addressUseCase.Delete(ctx.Request.Context(), customerId, addressId); err != nil {
		c.logger.Error("Failed to delete address", err)
		ctx.IndentedJSON(errorStatus(err), gin.H{"message": "Failed to delete address"})
		return
	}
	ctx.IndentedJSON(http.StatusOK, gin.H{"message": "Address deleted successfully"})
}

func (c *AddressController) Create(ctx *gin.Context) {
	customerId := ctx.Param("id")

	var newAddress domain.NewAddress
	if err := ctx.BindJSON(&newAddress); err != nil {
		c.logger.Error("Invalid address data for creation", err)
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid address data"})
		return
	}

	createdAddress, err := c.addressUseCase.Create(ctx.Request.Context(), customerId, newAddress)
	if err != nil {
		var duplicateAddrErr *domain.DuplicateAddressError
		if errors.As(err, &duplicateAddrErr) {
			ctx.IndentedJSON(http.StatusConflict, duplicateAddressResponse)
			return
		}

		c.logger.Error("Failed to create address", err)
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to create address"})
		return
	}

	ctx.IndentedJSON(http.StatusCreated, createdAddress)
}
