package orders

import (
	"errors"
	"net/http"

	"github.com/deividr/zion-api/internal/application/use-cases/orders"
	"github.com/deividr/zion-api/internal/domain"
	"github.com/deividr/zion-api/internal/infra/logger"
	"github.com/gin-gonic/gin"
)

type GetOrderByIdController struct {
	useCase *orders.GetOrderByIdUseCase
	logger  *logger.Logger
}

func (c *GetOrderByIdController) Handle(ctx *gin.Context) {
	order, err := c.useCase.Execute(ctx.Request.Context(), ctx.Param("id"))
	if errors.Is(err, domain.ErrNotFound) {
		ctx.IndentedJSON(http.StatusNotFound, gin.H{"message": "Order not found"})
		return
	}
	if err != nil {
		c.logger.Error("Error fetching order", err)
		ctx.IndentedJSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch order"})
		return
	}

	ctx.IndentedJSON(http.StatusOK, order)
}

func NewGetOrderByIdController(useCase *orders.GetOrderByIdUseCase) *GetOrderByIdController {
	return &GetOrderByIdController{useCase: useCase, logger: logger.New()}
}
