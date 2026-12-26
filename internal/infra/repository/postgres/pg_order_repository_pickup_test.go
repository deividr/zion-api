package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/deividr/zion-api/internal/domain"
)

func TestPickedUpOrdersSurviveEditsAndCanBeFilteredAndUndone(t *testing.T) {
	repo, pool, customerID := setupPrintQueueTest(t)
	ctx := context.Background()

	picked := createTestOrder(t, repo, customerID)
	pending := createTestOrder(t, repo, customerID)

	if err := repo.SetPickedUp(ctx, picked, true); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, domain.Order{Id: picked, PickupDate: time.Now()}); err != nil {
		t.Fatal(err)
	}

	list := func(isPickedUp *bool) []string {
		t.Helper()
		search := ""
		orders, pagination, err := repo.FindAll(ctx, domain.Pagination{Limit: 10, Page: 1}, domain.FindAllOrderFilters{
			PickupDateStart: time.Now().UTC().Add(-24 * time.Hour),
			PickupDateEnd:   time.Now().UTC().Add(24 * time.Hour),
			Search:          &search,
			IsPickedUp:      isPickedUp,
		})
		if err != nil {
			t.Fatal(err)
		}
		if pagination.Total != len(orders) {
			t.Errorf("total = %d, want %d", pagination.Total, len(orders))
		}
		ids := []string{}
		for _, order := range orders {
			ids = append(ids, order.Id)
		}
		return ids
	}

	var stored *bool
	if err := pool.QueryRow(ctx, "SELECT is_picked_up FROM orders WHERE id = $1", pending).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != nil {
		t.Fatalf("is_picked_up = %v, the pending case must cover a NULL value", *stored)
	}

	if ids := list(ptr(true)); len(ids) != 1 || ids[0] != picked {
		t.Errorf("picked up = %v, want only %s", ids, picked)
	}
	if ids := list(ptr(false)); len(ids) != 1 || ids[0] != pending {
		t.Errorf("pending = %v, want only %s", ids, pending)
	}
	if ids := list(nil); len(ids) != 2 {
		t.Errorf("all = %v, want both", ids)
	}

	if err := repo.SetPickedUp(ctx, picked, false); err != nil {
		t.Fatal(err)
	}
	if ids := list(ptr(false)); len(ids) != 2 {
		t.Errorf("pending after undo = %v, want both", ids)
	}
}

func TestSetPickedUpOfAnUnknownOrderIsNotFound(t *testing.T) {
	repo, _, _ := setupPrintQueueTest(t)

	for _, id := range []string{"abc", "00000000-0000-4000-8000-000000000000"} {
		if err := repo.SetPickedUp(context.Background(), id, true); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("SetPickedUp(%s) err = %v, want ErrNotFound", id, err)
		}
	}
}
