package postgres

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type reportFixture struct {
	pool       *pgxpool.Pool
	customerID string
	addressID  string
	products   map[string]string
	number     int
}

func setupReportTest(t *testing.T) *reportFixture {
	t.Helper()
	url := os.Getenv("ZION_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("ZION_TEST_DATABASE_URL not set")
	}

	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	ctx := context.Background()
	if _, err := pool.Exec(ctx, "TRUNCATE orders, customers, addresses, products CASCADE"); err != nil {
		t.Fatal(err)
	}

	f := &reportFixture{pool: pool, products: map[string]string{}}
	if err := pool.QueryRow(ctx,
		"INSERT INTO customers (name, phone) VALUES ('Cliente', '11999999999') RETURNING id").Scan(&f.customerID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO addresses (cep, street, number, neighborhood, city, state, aditional_details, distance)
		VALUES ('01001000', 'Rua', '1', 'Centro', 'São Paulo', 'SP', '', 1000) RETURNING id`).Scan(&f.addressID); err != nil {
		t.Fatal(err)
	}

	for name, category := range map[string]string{"Rondelli": "Massas", "Frango": "Carnes", "Salpicão": "Saladas", "ENTREGA DE 5KM": "Diversos"} {
		var id string
		if err := pool.QueryRow(ctx, `
			INSERT INTO products (name, value, unity_type, category_id)
			VALUES ($1, 1, 'KG', (SELECT id FROM category_products WHERE name = $2)) RETURNING id`,
			name, category).Scan(&id); err != nil {
			t.Fatal(err)
		}
		f.products[name] = id
	}

	return f
}

type reportLine struct {
	product   string
	unityType string
	quantity  int
	price     int
}

func (f *reportFixture) order(t *testing.T, pickupUTC string, delivery, deleted bool, lines ...reportLine) {
	t.Helper()
	ctx := context.Background()
	pickup, err := time.Parse(time.RFC3339, pickupUTC)
	if err != nil {
		t.Fatal(err)
	}

	var addressID *string
	if delivery {
		addressID = &f.addressID
	}

	f.number++
	var orderID string
	if err := f.pool.QueryRow(ctx, `
		INSERT INTO orders (order_number, pickup_date, customer_id, employee_id, address_id, is_deleted)
		VALUES ($1, $2, $3, 'test', $4, $5) RETURNING id`,
		f.number, pickup.UTC().Format("2006-01-02 15:04:05"), f.customerID, addressID, deleted).Scan(&orderID); err != nil {
		t.Fatal(err)
	}

	for _, line := range lines {
		if _, err := f.pool.Exec(ctx, `
			INSERT INTO order_products (order_id, product_id, quantity, unity_type, price)
			VALUES ($1, $2, $3, $4, $5)`,
			orderID, f.products[line.product], line.quantity, line.unityType, line.price); err != nil {
			t.Fatal(err)
		}
	}
}

func reportDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse(domain.ReportDateLayout, value)
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func TestSalesReportUsesTheStoreCalendarWeighsKilosAndLeavesOutDeliveryFees(t *testing.T) {
	f := setupReportTest(t)

	f.order(t, "2026-12-22T01:00:00Z", false, false,
		reportLine{"Rondelli", "KG", 1500, 6400},
		reportLine{"Frango", "UN", 2, 1500})
	f.order(t, "2026-12-24T15:00:00Z", true, false,
		reportLine{"Salpicão", "KG", 250, 6100},
		reportLine{"ENTREGA DE 5KM", "UN", 1, 1200})
	f.order(t, "2026-12-23T15:00:00Z", false, true, reportLine{"Frango", "UN", 10, 1500})
	f.order(t, "2026-12-28T02:00:00Z", false, false, reportLine{"Frango", "UN", 1, 6500})
	f.order(t, "2026-12-28T03:30:00Z", false, false, reportLine{"Frango", "UN", 1, 9900})
	f.order(t, "2026-12-15T15:00:00Z", false, false, reportLine{"Frango", "UN", 1, 1000})

	repo := NewPgReportRepository(f.pool)
	ctx := context.Background()
	week := domain.ReportPeriod{Start: reportDate(t, "2026-12-21"), End: reportDate(t, "2026-12-27")}

	summary, err := repo.SalesSummary(ctx, week)
	if err != nil {
		t.Fatal(err)
	}
	if want := (domain.SalesSummary{Orders: 3, Deliveries: 1, Pickups: 2, ProductSales: 20625}); summary != want {
		t.Errorf("summary = %+v, want %+v", summary, want)
	}

	previous, err := repo.SalesSummary(ctx, domain.ReportPeriod{Start: reportDate(t, "2026-12-14"), End: reportDate(t, "2026-12-20")})
	if err != nil {
		t.Fatal(err)
	}
	if want := (domain.SalesSummary{Orders: 1, Pickups: 1, ProductSales: 1000}); previous != want {
		t.Errorf("previous summary = %+v, want %+v", previous, want)
	}

	days, err := repo.DailySales(ctx, week)
	if err != nil {
		t.Fatal(err)
	}
	wantDays := []domain.DailySales{
		{Date: "2026-12-21", Orders: 1, ProductSales: 12600},
		{Date: "2026-12-22"},
		{Date: "2026-12-23"},
		{Date: "2026-12-24", Orders: 1, ProductSales: 1525},
		{Date: "2026-12-25"},
		{Date: "2026-12-26"},
		{Date: "2026-12-27", Orders: 1, ProductSales: 6500},
	}
	if !reflect.DeepEqual(days, wantDays) {
		t.Errorf("days = %+v, want %+v", days, wantDays)
	}

	products, err := repo.ProductSales(ctx, week)
	if err != nil {
		t.Fatal(err)
	}
	wantProducts := []domain.ProductSales{
		{ProductId: f.products["Rondelli"], Name: "Rondelli", CategoryName: "Massas", UnityType: "KG", Quantity: 1500, Orders: 1, Sales: 9600},
		{ProductId: f.products["Frango"], Name: "Frango", CategoryName: "Carnes", UnityType: "UN", Quantity: 3, Orders: 2, Sales: 9500},
		{ProductId: f.products["Salpicão"], Name: "Salpicão", CategoryName: "Saladas", UnityType: "KG", Quantity: 250, Orders: 1, Sales: 1525},
	}
	if !reflect.DeepEqual(products, wantProducts) {
		t.Errorf("products = %+v, want %+v", products, wantProducts)
	}

	categories, err := repo.CategorySales(ctx, week)
	if err != nil {
		t.Fatal(err)
	}
	wantCategories := []domain.CategorySales{{Name: "Massas", Sales: 9600}, {Name: "Carnes", Sales: 9500}, {Name: "Saladas", Sales: 1525}}
	if !reflect.DeepEqual(categories, wantCategories) {
		t.Errorf("categories = %+v, want %+v", categories, wantCategories)
	}
}

func TestSalesReportOfAnEmptyPeriodHasZeroedDays(t *testing.T) {
	f := setupReportTest(t)
	repo := NewPgReportRepository(f.pool)
	period := domain.ReportPeriod{Start: reportDate(t, "2026-12-21"), End: reportDate(t, "2026-12-22")}

	summary, err := repo.SalesSummary(context.Background(), period)
	if err != nil {
		t.Fatal(err)
	}
	if summary != (domain.SalesSummary{}) {
		t.Errorf("summary = %+v, want zero", summary)
	}

	days, err := repo.DailySales(context.Background(), period)
	if err != nil {
		t.Fatal(err)
	}
	if want := []domain.DailySales{{Date: "2026-12-21"}, {Date: "2026-12-22"}}; !reflect.DeepEqual(days, want) {
		t.Errorf("days = %+v, want %+v", days, want)
	}

	products, err := repo.ProductSales(context.Background(), period)
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 0 {
		t.Errorf("products = %+v, want none", products)
	}
}

func TestSalesReportCountsAnOrderWithOnlyADeliveryFee(t *testing.T) {
	f := setupReportTest(t)
	f.order(t, "2026-12-21T15:00:00Z", true, false, reportLine{"ENTREGA DE 5KM", "UN", 1, 1200})

	repo := NewPgReportRepository(f.pool)
	ctx := context.Background()
	day := domain.ReportPeriod{Start: reportDate(t, "2026-12-21"), End: reportDate(t, "2026-12-21")}

	summary, err := repo.SalesSummary(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if want := (domain.SalesSummary{Orders: 1, Deliveries: 1}); summary != want {
		t.Errorf("summary = %+v, want %+v", summary, want)
	}

	days, err := repo.DailySales(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if want := []domain.DailySales{{Date: "2026-12-21", Orders: 1}}; !reflect.DeepEqual(days, want) {
		t.Errorf("days = %+v, want %+v", days, want)
	}

	products, err := repo.ProductSales(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	categories, err := repo.CategorySales(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 0 || len(categories) != 0 {
		t.Errorf("products = %+v, categories = %+v, want none", products, categories)
	}
}

func TestTopCustomersRanksByOrdersAndIgnoresDeletedOnesAndDeliveryFees(t *testing.T) {
	f := setupReportTest(t)
	ctx := context.Background()
	frequent := f.customerID

	f.order(t, "2026-12-21T15:00:00Z", false, false, reportLine{"Frango", "UN", 1, 1000}, reportLine{"Rondelli", "KG", 500, 6000})
	f.order(t, "2026-12-22T15:00:00Z", true, false, reportLine{"ENTREGA DE 5KM", "UN", 1, 1200})

	var bigSpender string
	if err := f.pool.QueryRow(ctx,
		"INSERT INTO customers (name, phone) VALUES ('Outro', '11888888888') RETURNING id").Scan(&bigSpender); err != nil {
		t.Fatal(err)
	}
	f.customerID = bigSpender
	f.order(t, "2026-12-21T15:00:00Z", false, false, reportLine{"Frango", "UN", 10, 1000})
	f.order(t, "2026-12-21T16:00:00Z", false, true, reportLine{"Frango", "UN", 10, 1000})
	f.order(t, "2026-11-21T16:00:00Z", false, false, reportLine{"Frango", "UN", 10, 1000})

	repo := NewPgReportRepository(f.pool)
	week := domain.ReportPeriod{Start: reportDate(t, "2026-12-21"), End: reportDate(t, "2026-12-27")}

	customers, err := repo.TopCustomers(ctx, week, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.CustomerSales{
		{CustomerId: frequent, Name: "Cliente", Orders: 2, Sales: 4000},
		{CustomerId: bigSpender, Name: "Outro", Orders: 1, Sales: 10000},
	}
	if !reflect.DeepEqual(customers, want) {
		t.Errorf("customers = %+v, want %+v", customers, want)
	}

	if first, err := repo.TopCustomers(ctx, week, 1); err != nil || len(first) != 1 {
		t.Errorf("limited to 1 = %+v, %v", first, err)
	}
}
