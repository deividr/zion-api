package domain

import (
	"context"
	"errors"
	"time"
)

const ReportDateLayout = "2006-01-02"

var ErrInvalidReportPeriod = errors.New("invalid report period")

type ReportPeriod struct {
	Start time.Time
	End   time.Time
}

type SalesSummary struct {
	Orders       int   `json:"orders"`
	Deliveries   int   `json:"deliveries"`
	Pickups      int   `json:"pickups"`
	ProductSales int64 `json:"productSales"`
}

type DailySales struct {
	Date         string `json:"date"`
	Orders       int    `json:"orders"`
	ProductSales int64  `json:"productSales"`
}

type ProductSales struct {
	ProductId    string `json:"productId"`
	Name         string `json:"name"`
	CategoryName string `json:"categoryName"`
	UnityType    string `json:"unityType"`
	Quantity     int64  `json:"quantity"`
	Orders       int    `json:"orders"`
	Sales        int64  `json:"sales"`
}

type CategorySales struct {
	Name  string `json:"name"`
	Sales int64  `json:"sales"`
}

type CustomerSales struct {
	CustomerId string `json:"customerId"`
	Name       string `json:"name"`
	Orders     int    `json:"orders"`
	Sales      int64  `json:"sales"`
}

type SalesReport struct {
	Start           string          `json:"start"`
	End             string          `json:"end"`
	Summary         SalesSummary    `json:"summary"`
	PreviousSummary SalesSummary    `json:"previousSummary"`
	Days            []DailySales    `json:"days"`
	Products        []ProductSales  `json:"products"`
	Categories      []CategorySales `json:"categories"`
	Customers       []CustomerSales `json:"customers"`
}

type ReportRepository interface {
	SalesSummary(ctx context.Context, period ReportPeriod) (SalesSummary, error)
	DailySales(ctx context.Context, period ReportPeriod) ([]DailySales, error)
	ProductSales(ctx context.Context, period ReportPeriod) ([]ProductSales, error)
	CategorySales(ctx context.Context, period ReportPeriod) ([]CategorySales, error)
	TopCustomers(ctx context.Context, period ReportPeriod, limit int) ([]CustomerSales, error)
}
