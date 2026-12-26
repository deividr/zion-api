package postgres

import (
	"context"
	"fmt"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pickup_date is a timestamp without time zone holding UTC; report days follow the store's local calendar.
const (
	periodOrdersFilter = `
		o.is_deleted = false
		AND o.pickup_date >= ($1::date::timestamp AT TIME ZONE 'America/Sao_Paulo') AT TIME ZONE 'UTC'
		AND o.pickup_date < (($2::date + 1)::timestamp AT TIME ZONE 'America/Sao_Paulo') AT TIME ZONE 'UTC'`
	pickupLocalDate = `((o.pickup_date AT TIME ZONE 'UTC') AT TIME ZONE 'America/Sao_Paulo')::date`
	// Delivery fees are sold as products named "ENTREGA ..." and are not product sales.
	notDeliveryFee = `op.product_id NOT IN (SELECT id FROM products WHERE upper(name) LIKE '%ENTREGA%')`
	lineSales      = `CASE WHEN op.unity_type = 'UN' THEN op.price * op.quantity ELSE op.price * op.quantity / 1000.0 END`
)

type PgReportRepository struct {
	db *pgxpool.Pool
}

func NewPgReportRepository(db *pgxpool.Pool) *PgReportRepository {
	return &PgReportRepository{db: db}
}

func periodArgs(period domain.ReportPeriod) []any {
	return []any{period.Start.Format(domain.ReportDateLayout), period.End.Format(domain.ReportDateLayout)}
}

func (r *PgReportRepository) SalesSummary(ctx context.Context, period domain.ReportPeriod) (domain.SalesSummary, error) {
	query := `
		SELECT
			count(*),
			count(*) FILTER (WHERE o.address_id IS NOT NULL),
			count(*) FILTER (WHERE o.address_id IS NULL),
			COALESCE((
				SELECT round(sum(` + lineSales + `))
				FROM order_products op
				JOIN orders o ON o.id = op.order_id
				WHERE ` + periodOrdersFilter + `
				AND ` + notDeliveryFee + `
			), 0)::bigint
		FROM orders o
		WHERE ` + periodOrdersFilter

	var summary domain.SalesSummary
	err := r.db.QueryRow(ctx, query, periodArgs(period)...).Scan(
		&summary.Orders,
		&summary.Deliveries,
		&summary.Pickups,
		&summary.ProductSales,
	)
	if err != nil {
		return domain.SalesSummary{}, fmt.Errorf("error fetching sales summary: %w", err)
	}

	return summary, nil
}

func (r *PgReportRepository) DailySales(ctx context.Context, period domain.ReportPeriod) ([]domain.DailySales, error) {
	query := `
		WITH order_totals AS (
			SELECT
				` + pickupLocalDate + ` AS day,
				COALESCE(sum(` + lineSales + `), 0) AS sales
			FROM orders o
			LEFT JOIN order_products op ON op.order_id = o.id AND ` + notDeliveryFee + `
			WHERE ` + periodOrdersFilter + `
			GROUP BY o.id, day
		)
		SELECT
			to_char(d.day, 'YYYY-MM-DD'),
			count(t.day),
			COALESCE(round(sum(t.sales)), 0)::bigint
		FROM generate_series($1::date, $2::date, interval '1 day') AS d(day)
		LEFT JOIN order_totals t ON t.day = d.day::date
		GROUP BY d.day
		ORDER BY d.day`

	rows, err := r.db.Query(ctx, query, periodArgs(period)...)
	if err != nil {
		return nil, fmt.Errorf("error fetching daily sales: %w", err)
	}
	defer rows.Close()

	days := []domain.DailySales{}
	for rows.Next() {
		var day domain.DailySales
		if err := rows.Scan(&day.Date, &day.Orders, &day.ProductSales); err != nil {
			return nil, fmt.Errorf("error scanning daily sales: %w", err)
		}
		days = append(days, day)
	}

	return days, rows.Err()
}

func (r *PgReportRepository) ProductSales(ctx context.Context, period domain.ReportPeriod) ([]domain.ProductSales, error) {
	query := `
		SELECT
			p.id,
			p.name,
			COALESCE(c.name, 'Sem categoria'),
			op.unity_type,
			sum(op.quantity)::bigint,
			count(DISTINCT o.id),
			round(sum(` + lineSales + `))::bigint AS sales
		FROM order_products op
		JOIN orders o ON o.id = op.order_id
		JOIN products p ON p.id = op.product_id
		LEFT JOIN category_products c ON c.id = p.category_id
		WHERE ` + periodOrdersFilter + `
		AND ` + notDeliveryFee + `
		GROUP BY p.id, p.name, c.name, op.unity_type
		ORDER BY sales DESC, p.name`

	rows, err := r.db.Query(ctx, query, periodArgs(period)...)
	if err != nil {
		return nil, fmt.Errorf("error fetching product sales: %w", err)
	}
	defer rows.Close()

	products := []domain.ProductSales{}
	for rows.Next() {
		var product domain.ProductSales
		if err := rows.Scan(
			&product.ProductId,
			&product.Name,
			&product.CategoryName,
			&product.UnityType,
			&product.Quantity,
			&product.Orders,
			&product.Sales,
		); err != nil {
			return nil, fmt.Errorf("error scanning product sales: %w", err)
		}
		products = append(products, product)
	}

	return products, rows.Err()
}

func (r *PgReportRepository) CategorySales(ctx context.Context, period domain.ReportPeriod) ([]domain.CategorySales, error) {
	query := `
		SELECT
			COALESCE(c.name, 'Sem categoria') AS category,
			round(sum(` + lineSales + `))::bigint AS sales
		FROM order_products op
		JOIN orders o ON o.id = op.order_id
		JOIN products p ON p.id = op.product_id
		LEFT JOIN category_products c ON c.id = p.category_id
		WHERE ` + periodOrdersFilter + `
		AND ` + notDeliveryFee + `
		GROUP BY category
		ORDER BY sales DESC, category`

	rows, err := r.db.Query(ctx, query, periodArgs(period)...)
	if err != nil {
		return nil, fmt.Errorf("error fetching category sales: %w", err)
	}
	defer rows.Close()

	categories := []domain.CategorySales{}
	for rows.Next() {
		var category domain.CategorySales
		if err := rows.Scan(&category.Name, &category.Sales); err != nil {
			return nil, fmt.Errorf("error scanning category sales: %w", err)
		}
		categories = append(categories, category)
	}

	return categories, rows.Err()
}

func (r *PgReportRepository) TopCustomers(ctx context.Context, period domain.ReportPeriod, limit int) ([]domain.CustomerSales, error) {
	query := `
		SELECT
			c.id,
			c.name,
			count(DISTINCT o.id) AS orders,
			COALESCE(round(sum(` + lineSales + `)), 0)::bigint AS sales
		FROM orders o
		JOIN customers c ON c.id = o.customer_id
		LEFT JOIN order_products op ON op.order_id = o.id AND ` + notDeliveryFee + `
		WHERE ` + periodOrdersFilter + `
		GROUP BY c.id, c.name
		ORDER BY orders DESC, sales DESC, c.name
		LIMIT $3`

	rows, err := r.db.Query(ctx, query, append(periodArgs(period), limit)...)
	if err != nil {
		return nil, fmt.Errorf("error fetching top customers: %w", err)
	}
	defer rows.Close()

	customers := []domain.CustomerSales{}
	for rows.Next() {
		var customer domain.CustomerSales
		if err := rows.Scan(&customer.CustomerId, &customer.Name, &customer.Orders, &customer.Sales); err != nil {
			return nil, fmt.Errorf("error scanning top customers: %w", err)
		}
		customers = append(customers, customer)
	}

	return customers, rows.Err()
}
