package postgres

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/deividr/zion-api/internal/domain"
)

func TestFindAllListsTheNearestStoreDayFirstAndItsNewestOrdersOnTop(t *testing.T) {
	f := setupReportTest(t)
	ctx := context.Background()
	line := reportLine{"Frango", "UN", 1, 1500}

	f.order(t, "2026-12-24T15:00:00Z", false, false, line)
	f.order(t, "2026-12-23T12:26:00Z", false, false, line)
	f.order(t, "2026-12-23T03:00:00Z", false, false, line)
	f.order(t, "2026-12-24T02:00:00Z", false, false, line)
	if _, err := f.pool.Exec(ctx, "UPDATE orders SET created_at = '2026-12-20'::timestamp + order_number * interval '1 minute'"); err != nil {
		t.Fatal(err)
	}

	repo := NewPgOrderRepository(f.pool)
	var numbers []string
	for page := 1; page <= 4; page++ {
		orders, _, err := repo.FindAll(ctx, domain.Pagination{Limit: 1, Page: page}, domain.FindAllOrderFilters{
			PickupDateStart: time.Date(2026, 12, 23, 3, 0, 0, 0, time.UTC),
			PickupDateEnd:   time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, order := range orders {
			numbers = append(numbers, order.Number)
		}
	}

	if want := []string{"4", "3", "2", "1"}; !reflect.DeepEqual(numbers, want) {
		t.Fatalf("got %v, want %v", numbers, want)
	}
}
