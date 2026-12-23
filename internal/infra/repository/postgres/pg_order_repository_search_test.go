package postgres

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/deividr/zion-api/internal/domain"
)

func TestFindAllSearchesByOrderNumberBeforePhoneMatches(t *testing.T) {
	f := setupReportTest(t)
	ctx := context.Background()
	line := reportLine{"Frango", "UN", 1, 1500}

	f.number = 501
	f.order(t, "2026-12-23T12:00:00Z", false, false, line)
	f.order(t, "2026-12-24T12:00:00Z", false, false, line)
	f.order(t, "2026-12-25T12:00:00Z", false, false, line)
	f.order(t, "2026-11-25T12:00:00Z", false, false, line)
	if _, err := f.pool.Exec(ctx, `
		WITH other AS (INSERT INTO customers (name, phone) VALUES ('Outra', '11950412345') RETURNING id)
		UPDATE orders SET customer_id = other.id FROM other WHERE order_number = 502`); err != nil {
		t.Fatal(err)
	}

	repo := NewPgOrderRepository(f.pool)
	for search, want := range map[string][]string{
		"504":         {"504", "502"},
		"0504":        {"504"},
		"#504":        {"504"},
		" 503 ":       {"503"},
		"505":         nil,
		"50":          {"502"},
		"-504":        nil,
		"Outra":       {"502"},
		"11950412345": {"502"},
		"":            {"502", "503", "504"},
	} {
		t.Run(search, func(t *testing.T) {
			orders, pagination, err := repo.FindAll(ctx, domain.Pagination{Limit: 10, Page: 1}, domain.FindAllOrderFilters{
				PickupDateStart: time.Date(2026, 12, 23, 3, 0, 0, 0, time.UTC),
				PickupDateEnd:   time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
				Search:          &search,
			})
			if err != nil {
				t.Fatal(err)
			}
			var numbers []string
			for _, order := range orders {
				numbers = append(numbers, order.Number)
			}
			if !reflect.DeepEqual(numbers, want) || pagination.Total != len(want) {
				t.Fatalf("got %v total %d, want %v", numbers, pagination.Total, want)
			}
		})
	}
}
