package postgres

import (
	"context"
	"sort"
	"strconv"
	"sync"
	"testing"
)

func TestOrderNumbersStartAt500AndNeverRepeatWithinTheWeek(t *testing.T) {
	repo, pool, customerID := setupPrintQueueTest(t)
	if _, err := pool.Exec(context.Background(), "TRUNCATE order_number_counters"); err != nil {
		t.Fatal(err)
	}

	const orders = 30
	var mu sync.Mutex
	var numbers []int
	var wg sync.WaitGroup
	for range orders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := newTestOrder(repo, customerID)
			if err != nil {
				t.Error(err)
				return
			}
			order, err := repo.FindById(context.Background(), id)
			if err != nil {
				t.Error(err)
				return
			}
			n, _ := strconv.Atoi(order.Number)
			mu.Lock()
			numbers = append(numbers, n)
			mu.Unlock()
		}()
	}
	wg.Wait()

	sort.Ints(numbers)
	for i, n := range numbers {
		if want := 500 + i; n != want {
			t.Fatalf("numbers = %v, want 500..%d with no gaps or repeats", numbers, 500+orders-1)
		}
	}
}

func TestOrderNumberRestartsInANewWeek(t *testing.T) {
	repo, pool, customerID := setupPrintQueueTest(t)
	if _, err := pool.Exec(context.Background(), `
		TRUNCATE order_number_counters;
		INSERT INTO order_number_counters (week_start, last_number)
		VALUES (date_trunc('week', now() AT TIME ZONE 'America/Sao_Paulo')::date - 7, 912)
	`); err != nil {
		t.Fatal(err)
	}

	order, err := repo.FindById(context.Background(), createTestOrder(t, repo, customerID))
	if err != nil {
		t.Fatal(err)
	}
	if order.Number != "500" {
		t.Errorf("first order of the week got number %s, want 500", order.Number)
	}
}
