package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/deividr/zion-api/internal/domain"
)

const (
	maxReportPeriodDays = 366
	topCustomersLimit   = 10
)

type ReportUseCase struct {
	repo domain.ReportRepository
}

func NewReportUseCase(repo domain.ReportRepository) *ReportUseCase {
	return &ReportUseCase{repo: repo}
}

func (uc *ReportUseCase) GetSalesReport(ctx context.Context, start, end string) (*domain.SalesReport, error) {
	period, err := parseReportPeriod(start, end)
	if err != nil {
		return nil, err
	}

	summary, err := uc.repo.SalesSummary(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar resumo de vendas: %w", err)
	}

	previousSummary, err := uc.repo.SalesSummary(ctx, previousReportPeriod(period))
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar resumo do período anterior: %w", err)
	}

	days, err := uc.repo.DailySales(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar vendas por dia: %w", err)
	}

	products, err := uc.repo.ProductSales(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar vendas por produto: %w", err)
	}

	categories, err := uc.repo.CategorySales(ctx, period)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar vendas por categoria: %w", err)
	}

	customers, err := uc.repo.TopCustomers(ctx, period, topCustomersLimit)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar clientes mais ativos: %w", err)
	}

	return &domain.SalesReport{
		Start:           period.Start.Format(domain.ReportDateLayout),
		End:             period.End.Format(domain.ReportDateLayout),
		Summary:         summary,
		PreviousSummary: previousSummary,
		Days:            days,
		Products:        products,
		Categories:      categories,
		Customers:       customers,
	}, nil
}

func parseReportPeriod(start, end string) (domain.ReportPeriod, error) {
	startDate, err := time.Parse(domain.ReportDateLayout, start)
	if err != nil {
		return domain.ReportPeriod{}, fmt.Errorf("%w: start must be YYYY-MM-DD", domain.ErrInvalidReportPeriod)
	}

	endDate, err := time.Parse(domain.ReportDateLayout, end)
	if err != nil {
		return domain.ReportPeriod{}, fmt.Errorf("%w: end must be YYYY-MM-DD", domain.ErrInvalidReportPeriod)
	}

	if endDate.Before(startDate) {
		return domain.ReportPeriod{}, fmt.Errorf("%w: end is before start", domain.ErrInvalidReportPeriod)
	}

	if periodDays(domain.ReportPeriod{Start: startDate, End: endDate}) > maxReportPeriodDays {
		return domain.ReportPeriod{}, fmt.Errorf("%w: period longer than %d days", domain.ErrInvalidReportPeriod, maxReportPeriodDays)
	}

	return domain.ReportPeriod{Start: startDate, End: endDate}, nil
}

func previousReportPeriod(period domain.ReportPeriod) domain.ReportPeriod {
	days := periodDays(period)
	return domain.ReportPeriod{
		Start: period.Start.AddDate(0, 0, -days),
		End:   period.Start.AddDate(0, 0, -1),
	}
}

func periodDays(period domain.ReportPeriod) int {
	return int(period.End.Sub(period.Start).Hours()/24) + 1
}
