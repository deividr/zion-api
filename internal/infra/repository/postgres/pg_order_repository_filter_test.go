package postgres

import (
	"context"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/deividr/zion-api/internal/domain"
)

func TestFindAllFiltersOrdersByProductIncludingSauces(t *testing.T) {
	f := setupReportTest(t)
	ctx := context.Background()

	f.order(t, "2026-12-22T15:00:00Z", false, false,
		reportLine{"Rondelli", "KG", 500, 6400}, reportLine{"Rondelli", "KG", 1000, 6400})
	f.order(t, "2026-12-22T16:00:00Z", false, false, reportLine{"Frango", "UN", 1, 1500})
	f.order(t, "2026-12-22T17:00:00Z", false, false, reportLine{"Rondelli", "KG", 500, 6400})
	f.order(t, "2026-12-22T18:00:00Z", false, true, reportLine{"Frango", "UN", 1, 1500})
	f.order(t, "2026-11-22T18:00:00Z", false, false, reportLine{"Frango", "UN", 1, 1500})
	if _, err := f.pool.Exec(ctx, `
		INSERT INTO order_sub_products (order_product_id, product_id)
		SELECT op.id, $1 FROM order_products op JOIN orders o ON o.id = op.order_id WHERE o.order_number = 3`,
		f.products["Frango"]); err != nil {
		t.Fatal(err)
	}

	repo := NewPgOrderRepository(f.pool)
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	cases := map[string]struct {
		product string
		search  string
		limit   int
		numbers []string
		total   int
	}{
		"no product":            {"", "", 10, []string{"1", "2", "3"}, 3},
		"repeated product":      {"Rondelli", "", 10, []string{"1", "3"}, 2},
		"product used as sauce": {"Frango", "", 10, []string{"2", "3"}, 2},
		"with matching search":  {"Frango", "Cliente", 10, []string{"2", "3"}, 2},
		"with other search":     {"Frango", "Outra pessoa", 10, nil, 0},
		"total ignores paging":  {"Frango", "", 1, []string{"3"}, 2},
		"product never ordered": {"Salpicão", "", 10, nil, 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			filters := domain.FindAllOrderFilters{PickupDateStart: start, PickupDateEnd: end, Search: &tc.search}
			if tc.product != "" {
				id := f.products[tc.product]
				filters.ProductId = &id
			}
			orders, pagination, err := repo.FindAll(ctx, domain.Pagination{Limit: tc.limit, Page: 1}, filters)
			if err != nil {
				t.Fatal(err)
			}
			var numbers []string
			for _, order := range orders {
				numbers = append(numbers, order.Number)
			}
			sort.Strings(numbers)
			if !reflect.DeepEqual(numbers, tc.numbers) || pagination.Total != tc.total {
				t.Fatalf("got %v total %d, want %v total %d", numbers, pagination.Total, tc.numbers, tc.total)
			}
		})
	}
}
