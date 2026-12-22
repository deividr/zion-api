package main

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/deividr/zion-api/cmd/scripts/load/loaddb"
	"github.com/deividr/zion-api/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/schollz/progressbar/v3"
)

func main() {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		fmt.Println("Erro ao carregar fuso horário:", err)
		return
	}

	dbNewPool, dbOldPool, err := loaddb.Connect("?parseTime=true")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer dbNewPool.Close()
	defer dbOldPool.Close()

	var totalCount int
	err = dbOldPool.QueryRow("SELECT COUNT(*) FROM pedido").Scan(&totalCount)
	if err != nil {
		fmt.Println("Erro ao contar registros:", err)
		return
	}

	fmt.Printf("Total de pedidos a serem processados: %d", totalCount)

	results, err := dbOldPool.Query(`
		SELECT p.cd_pedido,
		       p.nr_pedido,
		       p.dt_retirada,
		       p.dt_pedido,
		       p.cd_cliente,
		       p.nr_geladeira,
		       p.ds_observacao,
		       p.st_retirado,
		       ip.cd_produto AS "item_cd_produto",
		       ip.cd_molho AS "item_cd_molho",
           CAST(
		       CASE
					WHEN p2.st_unidade = 'UN' THEN
						CASE
							WHEN MOD(ip.vl_quantidade, 1) != 0 THEN CEIL(ip.vl_quantidade)
							ELSE ip.vl_quantidade
						END
					WHEN ip.vl_quantidade < 10 THEN
						ROUND(ip.vl_quantidade * 1000)
					ELSE
						ip.vl_quantidade
				END AS SIGNED
			) AS "item_vl_quantidade"
	  FROM pedido p
	  INNER JOIN item_pedido ip ON ip.cd_pedido = p.cd_pedido
	  INNER JOIN produto p2 ON p2.cd_produto = ip.cd_produto
	;`)
	if err != nil {
		fmt.Println("Erro na query", err)
		return
	}

	var orders []domain.Order
	var order_products []domain.OrderProduct
	var order_sub_products []domain.OrderSubProduct

	ordersMap := make(map[string]string)

	for results.Next() {
		var order domain.Order
		var order_product domain.OrderProduct
		var pickupDate, createdAt sql.NullTime
		var orderSubProductId *string

		err := results.Scan(
			&order.Id,
			&order.Number,
			&pickupDate,
			&createdAt,
			&order.Customer.Id,
			&order.OrderLocal,
			&order.Observations,
			&order.IsPickedUp,
			&order_product.ProductId,
			&orderSubProductId,
			&order_product.Quantity,
		)
		if err != nil {
			fmt.Println("Erro no scan do resultado geral", err)
			continue
		}

		newOrderId, exists := ordersMap[order.Id]
		if !exists {
			newOrderId = uuid.NewString()
			ordersMap[order.Id] = newOrderId
			order.Id = newOrderId

			if pickupDate.Valid {
				order.PickupDate = startOfDayInSaoPaulo(pickupDate.Time, loc)
			}

			if createdAt.Valid {
				order.CreatedAt = startOfDayInSaoPaulo(createdAt.Time, loc)
			}

			orders = append(orders, order)
		}

		order_product.Id = uuid.NewString()
		order_product.OrderId = newOrderId

		if orderSubProductId != nil && *orderSubProductId != "" {
			var order_sub_product domain.OrderSubProduct
			order_sub_product.Id = uuid.NewString()
			order_sub_product.OrderProductId = order_product.Id
			order_sub_product.ProductId = *orderSubProductId
			order_sub_products = append(order_sub_products, order_sub_product)
		}

		order_products = append(order_products, order_product)
	}

	if err := results.Close(); err != nil {
		fmt.Println("Erro após iterar os resultados:", err)
		return
	}

	if err := dbOldPool.Close(); err != nil {
		fmt.Println("Erro ao fechar conexão com MySQL:", err)
		return
	}

	deliveryProductsQuery := `SELECT old_id FROM products WHERE UPPER(name) LIKE '%ENTREGA%'`
	deliveryRows, err := dbNewPool.Query(context.Background(), deliveryProductsQuery)
	if err != nil {
		fmt.Println("Erro ao buscar produtos com ENTREGA:", err)
		return
	}

	deliveryProductIds := make(map[int]bool)
	for deliveryRows.Next() {
		var oldId int
		if err := deliveryRows.Scan(&oldId); err != nil {
			fmt.Println("Erro ao escanear old_id de produto com ENTREGA:", err)
			continue
		}
		deliveryProductIds[oldId] = true
	}
	deliveryRows.Close()

	ordersNeedingAddress := make(map[string]bool)

	for _, product := range order_products {
		oldProductId, err := strconv.Atoi(product.ProductId)
		if err != nil {
			continue
		}
		if deliveryProductIds[oldProductId] {
			ordersNeedingAddress[product.OrderId] = true
		}
	}

	orderProductsMap := make(map[string][]domain.OrderProduct)
	for _, p := range order_products {
		orderProductsMap[p.OrderId] = append(orderProductsMap[p.OrderId], p)
	}

	orderSubProductsMap := make(map[string][]domain.OrderSubProduct)
	for _, sp := range order_sub_products {
		orderSubProductsMap[sp.OrderProductId] = append(orderSubProductsMap[sp.OrderProductId], sp)
	}

	bar := progressbar.NewOptions(len(orders),
		progressbar.OptionSetDescription("Processando pedidos"),
		progressbar.OptionSetWidth(50),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionSetPredictTime(true),
		progressbar.OptionFullWidth(),
		progressbar.OptionSetRenderBlankState(true),
	)

	var successCount int64
	var errorCount int64
	wg := sync.WaitGroup{}

	processOrder := func(tx pgx.Tx, order domain.Order, needsAddress bool) error {
		err := tx.QueryRow(context.Background(),
			`SELECT id FROM customers WHERE old_id = $1`,
			order.Customer.Id,
		).Scan(&order.Customer.Id)
		if err != nil {
			return fmt.Errorf("erro ao obter Customer para pedido %s: %w", order.Number, err)
		}

		var addressId *string

		if needsAddress {
			var addr string
			err := tx.QueryRow(context.Background(),
				`SELECT a.id
				 FROM addresses a
				 INNER JOIN address_customers ac ON ac.address_id = a.id
				 WHERE ac.customer_id = $1 AND ac.is_default = true
				 LIMIT 1`,
				order.Customer.Id,
			).Scan(&addr)
			if err != nil {
				fmt.Printf("Aviso: Endereço principal não encontrado para customer %s no pedido %s: %v\n", order.Customer.Id, order.Number, err)
			} else {
				addressId = &addr
			}
		}

		_, err = tx.Exec(context.Background(),
			`INSERT INTO orders (id, order_number, pickup_date, created_at, customer_id, employee_id, order_local, observations, is_picked_up, address_id, print_status)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'printed')`,
			order.Id,
			order.Number,
			order.PickupDate,
			order.CreatedAt,
			order.Customer.Id,
			order.Employee,
			order.OrderLocal,
			order.Observations,
			order.IsPickedUp,
			addressId,
		)
		if err != nil {
			return fmt.Errorf("erro ao inserir Order %s: %w", order.Number, err)
		}

		return nil
	}

	processOrderProduct := func(tx pgx.Tx, order_product domain.OrderProduct) error {
		oldProductId, err := strconv.Atoi(order_product.ProductId)
		if err != nil {
			return fmt.Errorf("erro ao converter ProductId %s para int: %w", order_product.ProductId, err)
		}

		err = tx.QueryRow(context.Background(),
			`SELECT id, unity_type, value FROM products WHERE old_id = $1`,
			oldProductId,
		).Scan(&order_product.ProductId, &order_product.UnityType, &order_product.Price)
		if err != nil {
			return fmt.Errorf("erro ao selecionar produto %s para order_product: %w", order_product.ProductId, err)
		}

		_, err = tx.Exec(context.Background(),
			`INSERT INTO order_products (id, order_id, product_id, quantity, unity_type, price) VALUES ($1, $2, $3, $4, $5, $6)`,
			order_product.Id, order_product.OrderId, order_product.ProductId, order_product.Quantity, order_product.UnityType, order_product.Price,
		)
		if err != nil {
			return fmt.Errorf("erro ao inserir order_product %s: %w", order_product.Id, err)
		}
		return nil
	}

	processSubProduct := func(tx pgx.Tx, order_sub_product domain.OrderSubProduct) error {
		oldProductId, err := strconv.Atoi(order_sub_product.ProductId)
		if err != nil {
			return fmt.Errorf("erro ao converter ProductId %s para int: %w", order_sub_product.ProductId, err)
		}

		err = tx.QueryRow(context.Background(),
			`SELECT id FROM products WHERE old_id = $1`,
			oldProductId,
		).Scan(&order_sub_product.ProductId)
		if err != nil {
			return fmt.Errorf("erro ao selecionar produto %s para order_sub_product: %w", order_sub_product.ProductId, err)
		}

		_, err = tx.Exec(context.Background(),
			`INSERT INTO order_sub_products (id, order_product_id, product_id) VALUES ($1, $2, $3)`,
			order_sub_product.Id, order_sub_product.OrderProductId, order_sub_product.ProductId)
		if err != nil {
			return fmt.Errorf("erro ao inserir order_sub_product %s: %w", order_sub_product.Id, err)
		}
		return nil
	}

	processOrderWithItems := func(o domain.Order) error {
		tx, err := dbNewPool.Begin(context.Background())
		if err != nil {
			return err
		}
		defer tx.Rollback(context.Background())

		if err := processOrder(tx, o, ordersNeedingAddress[o.Id]); err != nil {
			return err
		}
		for _, p := range orderProductsMap[o.Id] {
			if err := processOrderProduct(tx, p); err != nil {
				return err
			}
			for _, sp := range orderSubProductsMap[p.Id] {
				if err := processSubProduct(tx, sp); err != nil {
					return err
				}
			}
		}
		return tx.Commit(context.Background())
	}

	for _, order := range orders {
		wg.Add(1)
		go func(o domain.Order) {
			defer wg.Done()
			defer func() { _ = bar.Add(1) }()

			if err := processOrderWithItems(o); err != nil {
				fmt.Printf("Pedido %s não carregado: %v\n", o.Number, err)
				atomic.AddInt64(&errorCount, 1)
				return
			}
			atomic.AddInt64(&successCount, 1)
		}(order)
	}

	wg.Wait()

	if err := bar.Finish(); err != nil {
		fmt.Println("Erro ao finalizar a barra de progresso:", err)
	}

	if err := seedWeeklyOrderNumberCounters(dbNewPool); err != nil {
		fmt.Println("Erro ao preencher order_number_counters:", err)
	}

	fmt.Printf(" === ESTATÍSTICAS FINAIS === ")
	fmt.Printf("Total de pedidos únicos processados: %d\n", len(orders))
	fmt.Printf("Sucessos: %d\n", atomic.LoadInt64(&successCount))
	fmt.Printf("Erros: %d\n", atomic.LoadInt64(&errorCount))
	if len(orders) > 0 {
		successRate := float64(atomic.LoadInt64(&successCount)) / float64(len(orders)) * 100
		fmt.Printf("Taxa de sucesso: %.2f%%\n", successRate)
	}
}

func seedWeeklyOrderNumberCounters(pool *pgxpool.Pool) error {
	_, err := pool.Exec(context.Background(), `
		INSERT INTO order_number_counters (week_start, last_number)
		SELECT date_trunc('week', (created_at AT TIME ZONE 'UTC') AT TIME ZONE 'America/Sao_Paulo')::date,
		       GREATEST(max(order_number), 499)
		FROM orders
		GROUP BY 1
		ON CONFLICT (week_start) DO UPDATE SET last_number = GREATEST(order_number_counters.last_number, EXCLUDED.last_number)`)
	return err
}

func startOfDayInSaoPaulo(legacyDate time.Time, loc *time.Location) time.Time {
	return time.Date(legacyDate.Year(), legacyDate.Month(), legacyDate.Day(), 0, 0, 0, 0, loc).UTC()
}
