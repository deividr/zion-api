package controller

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/deividr/zion-api/internal/infra/logger"
	"github.com/deividr/zion-api/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OrderController struct {
	useCase *usecase.OrderUseCase
	logger  *logger.Logger
}

func NewOrderController(useCase *usecase.OrderUseCase) *OrderController {
	return &OrderController{
		useCase: useCase,
		logger:  logger.New(),
	}
}

func (c *OrderController) GetAll(ctx *gin.Context) {
	pagination, err := parsePagination(ctx.Query("limit"), ctx.Query("page"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	search := ctx.Query("search")

	pickupDateStart, err := time.Parse(time.RFC3339, ctx.Query("pickupDateStart"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pickupDateStart params"})
		return
	}

	pickupDateEnd, err := time.Parse(time.RFC3339, ctx.Query("pickupDateEnd"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid pickupDateEnd params"})
		return
	}

	filters := domain.FindAllOrderFilters{Search: &search, PickupDateStart: pickupDateStart, PickupDateEnd: pickupDateEnd}
	if productId := ctx.Query("productId"); productId != "" {
		if err := uuid.Validate(productId); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid productId param"})
			return
		}
		filters.ProductId = &productId
	}

	if isPickedUpParam := ctx.Query("isPickedUp"); isPickedUpParam != "" {
		isPickedUp, err := strconv.ParseBool(isPickedUpParam)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid isPickedUp param"})
			return
		}
		filters.IsPickedUp = &isPickedUp
	}

	orders, pagination, err := c.useCase.GetAll(ctx.Request.Context(), pagination, filters)
	if err != nil {
		c.logger.Error("Error fetching orders", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Fetching orders fatal failed"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, gin.H{"orders": orders, "pagination": pagination})
}

func (c *OrderController) Update(ctx *gin.Context) {
	var input usecase.UpdateOrderInput
	if err := ctx.BindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid order data"})
		return
	}
	input.Id = ctx.Param("id")

	if err := c.useCase.Update(ctx.Request.Context(), input); err != nil {
		c.logger.Error("Failed to update order", err)
		ctx.JSON(errorStatus(err), gin.H{"message": "Failed to update order"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, gin.H{"message": "Order updated successfully"})
}

func (c *OrderController) Delete(ctx *gin.Context) {
	if err := c.useCase.Delete(ctx.Request.Context(), ctx.Param("id")); err != nil {
		c.logger.Error("Failed to delete order", err)
		ctx.JSON(errorStatus(err), gin.H{"message": "Failed to delete order"})
		return
	}
	ctx.IndentedJSON(http.StatusOK, gin.H{"message": "Order deleted successfully"})
}

func (c *OrderController) Create(ctx *gin.Context) {
	var input usecase.CreateOrderInput
	if err := ctx.BindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid order data"})
		return
	}

	createdOrder, err := c.useCase.Create(ctx.Request.Context(), input)
	if err != nil {
		c.logger.Error("Failed to create order", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create order"})
		return
	}

	ctx.IndentedJSON(http.StatusCreated, createdOrder)
}

func (c *OrderController) ClaimNextPrint(ctx *gin.Context) {
	order, err := c.useCase.ClaimNextPrint(ctx.Request.Context())
	if err != nil {
		c.logger.Error("Failed to claim next print", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to claim next print"})
		return
	}

	if order == nil {
		ctx.Status(http.StatusNoContent)
		return
	}

	ctx.IndentedJSON(http.StatusOK, order)
}

type printResultInput struct {
	Success *bool `json:"success" binding:"required"`
}

func (c *OrderController) SetPrintResult(ctx *gin.Context) {
	var input printResultInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid print result"})
		return
	}

	if err := c.useCase.SetPrintResult(ctx.Request.Context(), ctx.Param("id"), *input.Success); err != nil {
		c.logger.Error("Failed to save print result", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to save print result"})
		return
	}

	ctx.Status(http.StatusNoContent)
}

func (c *OrderController) RequestPrint(ctx *gin.Context) {
	err := c.useCase.RequestPrint(ctx.Request.Context(), ctx.Param("id"))
	if errors.Is(err, domain.ErrNotFound) {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "Order not found"})
		return
	}
	if err != nil {
		c.logger.Error("Failed to request print", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to request print"})
		return
	}

	ctx.Status(http.StatusNoContent)
}

type pickupInput struct {
	IsPickedUp *bool `json:"isPickedUp" binding:"required"`
}

func (c *OrderController) SetPickedUp(ctx *gin.Context) {
	var input pickupInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Invalid pickup data"})
		return
	}

	if err := c.useCase.SetPickedUp(ctx.Request.Context(), ctx.Param("id"), *input.IsPickedUp); err != nil {
		c.logger.Error("Failed to save order pickup", err)
		ctx.JSON(errorStatus(err), gin.H{"message": "Failed to save order pickup"})
		return
	}

	ctx.Status(http.StatusNoContent)
}
