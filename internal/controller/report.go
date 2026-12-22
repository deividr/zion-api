package controller

import (
	"errors"
	"net/http"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/deividr/zion-api/internal/infra/logger"
	"github.com/deividr/zion-api/internal/usecase"
	"github.com/gin-gonic/gin"
)

type ReportController struct {
	useCase *usecase.ReportUseCase
	logger  *logger.Logger
}

func NewReportController(useCase *usecase.ReportUseCase) *ReportController {
	return &ReportController{
		useCase: useCase,
		logger:  logger.New(),
	}
}

func (c *ReportController) GetSales(ctx *gin.Context) {
	report, err := c.useCase.GetSalesReport(ctx.Request.Context(), ctx.Query("start"), ctx.Query("end"))
	if errors.Is(err, domain.ErrInvalidReportPeriod) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.logger.Error("Error fetching sales report", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Fetching sales report failed"})
		return
	}

	ctx.JSON(http.StatusOK, report)
}
