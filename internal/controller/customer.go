package controller

import (
	"errors"
	"net/http"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/deividr/zion-api/internal/infra/logger"
	"github.com/deividr/zion-api/internal/usecase"
	"github.com/gin-gonic/gin"
)

type CustomerController struct {
	customerUseCase *usecase.CustomerUseCase
	addressUseCase  *usecase.AddressUseCase
	logger          *logger.Logger
}

func NewCustomerController(customerUseCase *usecase.CustomerUseCase, addressUseCase *usecase.AddressUseCase) *CustomerController {
	return &CustomerController{
		customerUseCase: customerUseCase,
		addressUseCase:  addressUseCase,
		logger:          logger.New(),
	}
}

func (c *CustomerController) GetAll(ctx *gin.Context) {
	pagination, err := parsePagination(ctx.Query("limit"), ctx.Query("page"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customers, pagination, err := c.customerUseCase.GetAll(
		ctx.Request.Context(),
		pagination,
		domain.FindAllCustomerFilters{Name: ctx.Query("name"), Phone: ctx.Query("phone"), Email: ctx.Query("email")},
	)
	if err != nil {
		c.logger.Error("Error fetching customers", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Fetching customers fatal failed"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, gin.H{"customers": customers, "pagination": pagination})
}

func (c *CustomerController) GetById(ctx *gin.Context) {
	customer, err := c.customerUseCase.GetById(ctx.Request.Context(), ctx.Param("id"))
	if errors.Is(err, domain.ErrNotFound) {
		ctx.IndentedJSON(http.StatusNotFound, gin.H{"message": "Customer not found"})
		return
	}
	if err != nil {
		c.logger.Error("Error fetching customer", err)
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch customer"})
		return
	}

	addresses, err := c.addressUseCase.GetByCustomerId(ctx.Request.Context(), customer.Id)
	if err != nil {
		c.logger.Error("Error fetching customer addresses", err)
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Error to get address by customer id"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, gin.H{"customer": customer, "addresses": addresses})
}

func (c *CustomerController) Update(ctx *gin.Context) {
	var customer domain.Customer
	if err := ctx.BindJSON(&customer); err != nil {
		c.logger.Error("Invalid customer data for update", err)
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid customer data"})
		return
	}
	customer.Id = ctx.Param("id")

	if err := c.customerUseCase.Update(ctx.Request.Context(), customer); err != nil {
		c.logger.Error("Failed to update customer", err)
		ctx.IndentedJSON(errorStatus(err), gin.H{"message": "Failed to update customer"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, gin.H{"message": "Customer updated successfully"})
}

func (c *CustomerController) Delete(ctx *gin.Context) {
	if err := c.customerUseCase.Delete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		c.logger.Error("Failed to delete customer", err)
		ctx.IndentedJSON(errorStatus(err), gin.H{"message": "Failed to delete customer"})
		return
	}
	ctx.IndentedJSON(http.StatusOK, gin.H{"message": "Customer deleted successfully"})
}

func (c *CustomerController) Create(ctx *gin.Context) {
	var newCustomer domain.NewCustomer
	if err := ctx.BindJSON(&newCustomer); err != nil {
		c.logger.Error("Invalid customer data for creation", err)
		ctx.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid customer data"})
		return
	}

	createdCustomer, err := c.customerUseCase.Create(ctx.Request.Context(), newCustomer)
	if err != nil {
		c.logger.Error("Failed to create customer", err)
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to create customer"})
		return
	}

	ctx.IndentedJSON(http.StatusCreated, createdCustomer)
}
