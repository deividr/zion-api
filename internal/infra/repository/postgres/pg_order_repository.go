package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/deividr/zion-api/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const firstWeeklyOrderNumber = 500

type PgOrderRepository struct {
	db *pgxpool.Pool
	qb squirrel.StatementBuilderType
}

func NewPgOrderRepository(db *pgxpool.Pool) *PgOrderRepository {
	return &PgOrderRepository{
		db: db,
		qb: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

func parseOrderNumber(search string) (int64, bool) {
	number, err := strconv.ParseInt(strings.TrimPrefix(strings.TrimSpace(search), "#"), 10, 32)
	return number, err == nil
}

func (r *PgOrderRepository) FindAll(ctx context.Context, pagination domain.Pagination, filters domain.FindAllOrderFilters) ([]domain.Order, domain.Pagination, error) {
	offset := pagination.Limit * (pagination.Page - 1)

	baseBuilder := r.qb.
		Select().
		From("orders o").
		Where(squirrel.Eq{"o.is_deleted": false}).
		Where(squirrel.Expr("o.pickup_date BETWEEN ? AND ?", filters.PickupDateStart, filters.PickupDateEnd))

	var searchedNumber *int64
	if filters.Search != nil {
		matches := squirrel.Or{
			squirrel.ILike{"c.name": fmt.Sprintf("%%%s%%", *filters.Search)},
			squirrel.ILike{"c.phone": fmt.Sprintf("%%%s%%", *filters.Search)},
		}
		if number, ok := parseOrderNumber(*filters.Search); ok {
			searchedNumber = &number
			matches = append(matches, squirrel.Eq{"o.order_number": number})
		}
		baseBuilder = baseBuilder.Join("customers c ON c.id = o.customer_id").Where(matches)
	}

	if filters.ProductId != nil {
		baseBuilder = baseBuilder.Where(squirrel.Expr(`EXISTS (
			SELECT 1
			FROM order_products op
			LEFT JOIN order_sub_products osp ON osp.order_product_id = op.id
			WHERE op.order_id = o.id AND ? IN (op.product_id, osp.product_id)
		)`, *filters.ProductId))
	}

	if filters.IsPickedUp != nil {
		baseBuilder = baseBuilder.Where("COALESCE(o.is_picked_up, false) = ?", *filters.IsPickedUp)
	}

	countBuilder := baseBuilder.Column("count(DISTINCT o.id)")

	totalCountQuery, totalCountArgs, err := countBuilder.ToSql()
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("error building total query: %w", err)
	}

	var totalCount int
	err = r.db.QueryRow(ctx, totalCountQuery, totalCountArgs...).Scan(&totalCount)
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("error fetching total number of orders: %w", err)
	}

	customerQuery := `(
		SELECT
			JSON_BUILD_OBJECT(
				'id', c.id,
				'name', c.name,
				'phone', c.phone,
				'phone2', c.phone2,
				'email', c.email,
				'createdAt', to_char(c.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
			)
		FROM customers c
		WHERE c.id = o.customer_id
	) AS customer`

	queryBuilder := baseBuilder
	if searchedNumber != nil {
		queryBuilder = queryBuilder.OrderByClause("o.order_number = ? DESC", *searchedNumber)
	}

	queryBuilder = queryBuilder.
		Columns(
			"o.id",
			"o.order_number",
			"o.pickup_date",
			"o.created_at",
			"o.updated_at",
			"o.employee_id",
			"o.order_local",
			"o.observations",
			"o.is_picked_up",
			"o.print_status",
		).
		Column(customerQuery).
		OrderBy(pickupLocalDate+" ASC", "o.created_at DESC", "o.id").
		Limit(uint64(pagination.Limit)).
		Offset(uint64(offset))

	query, args, err := queryBuilder.ToSql()
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("error building fetch orders query: %w", err)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("error fetching orders: %w", err)
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		var order domain.Order
		var customerJson []byte

		if err := rows.Scan(
			&order.Id,
			&order.Number,
			&order.PickupDate,
			&order.CreatedAt,
			&order.UpdatedAt,
			&order.Employee,
			&order.OrderLocal,
			&order.Observations,
			&order.IsPickedUp,
			&order.PrintStatus,
			&customerJson,
		); err != nil {
			return nil, domain.Pagination{}, fmt.Errorf("error scanning order data: %w", err)
		}

		if err := json.Unmarshal(customerJson, &order.Customer); err != nil {
			return nil, domain.Pagination{}, fmt.Errorf("error unmarshaling order customer: %w", err)
		}

		orders = append(orders, order)
	}

	if err = rows.Err(); err != nil {
		return nil, domain.Pagination{}, fmt.Errorf("error iterating order rows: %w", err)
	}

	pagination.Total = totalCount
	return orders, pagination, nil
}

func (r *PgOrderRepository) FindById(ctx context.Context, id string) (*domain.Order, error) {
	var order domain.Order
	var customerJSON, productsJSON string
	var addressJSON *string

	err := r.db.QueryRow(ctx, `
		SELECT o.id,
			   o.order_number,
			   o.pickup_date,
			   o.created_at,
			   o.updated_at,
			   o.employee_id,
			   o.order_local,
			   o.observations,
			   o.is_picked_up,
			   o.print_status,
			   CASE
				   WHEN a.id IS NULL THEN NULL
				   ELSE JSON_BUILD_OBJECT(
					   'id', a.id,
					   'cep', a.cep,
					   'street', a.street,
					   'number', a.number,
					   'neighborhood', a.neighborhood,
					   'city', a.city,
					   'state', a.state,
					   'aditionalDetails', a.aditional_details,
					   'distance', a.distance
				   )
			   END AS address,
			   JSON_BUILD_OBJECT(
				   'id', c.id,
				   'name', c.name,
				   'phone', c.phone,
				   'phone2', c.phone2,
				   'email', c.email
			   ) AS customer,
			   COALESCE((
				   SELECT JSON_AGG(
					   JSON_BUILD_OBJECT(
						   'id', op.id,
						   'orderId', op.order_id,
						   'productId', op.product_id,
						   'quantity', op.quantity,
						   'unityType', op.unity_type,
						   'price', op.price,
						   'name', p.name,
						   'subProducts', COALESCE((
							   SELECT JSON_AGG(
								   JSON_BUILD_OBJECT(
									   'id', osp.id,
									   'orderProductId', osp.order_product_id,
									   'productId', osp.product_id,
									   'name', p.name
								   )
							   )
							   FROM order_sub_products osp
							   JOIN products p ON p.id = osp.product_id
							   WHERE osp.order_product_id = op.id
						   ), '[]'::json)
					   )
				   )
				   FROM order_products op
				   JOIN products p ON p.id = op.product_id
				   WHERE op.order_id = o.id
			   ), '[]'::json) AS products
		FROM orders o
		JOIN customers c ON c.id = o.customer_id
		LEFT JOIN addresses a ON a.id = o.address_id
		WHERE o.id = $1 AND o.is_deleted = false
	`, id).Scan(
		&order.Id,
		&order.Number,
		&order.PickupDate,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.Employee,
		&order.OrderLocal,
		&order.Observations,
		&order.IsPickedUp,
		&order.PrintStatus,
		&addressJSON,
		&customerJSON,
		&productsJSON,
	)
	if err != nil {
		return nil, notFoundOr(err, "order not found")
	}

	if addressJSON != nil {
		if err := json.Unmarshal([]byte(*addressJSON), &order.Address); err != nil {
			return nil, fmt.Errorf("error parsing address JSON: %w", err)
		}
	}

	if err := json.Unmarshal([]byte(customerJSON), &order.Customer); err != nil {
		return nil, fmt.Errorf("error parsing customer JSON: %w", err)
	}

	if err := json.Unmarshal([]byte(productsJSON), &order.Products); err != nil {
		return nil, fmt.Errorf("error parsing products JSON: %w", err)
	}

	return &order, nil
}

func (r *PgOrderRepository) insertOrderProducts(ctx context.Context, tx pgx.Tx, orderID string, products []domain.OrderProduct) error {
	if len(products) == 0 {
		return nil
	}

	productsInsertBuilder := r.qb.Insert("order_products").
		Columns("order_id", "product_id", "quantity", "unity_type", "price")

	for _, p := range products {
		productsInsertBuilder = productsInsertBuilder.Values(orderID, p.ProductId, p.Quantity, p.UnityType, p.Price)
	}

	sql, args, err := productsInsertBuilder.Suffix("RETURNING id").ToSql()
	if err != nil {
		return fmt.Errorf("error building insert products query: %w", err)
	}

	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("error inserting products: %w", err)
	}
	defer rows.Close()

	var insertedProductIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("error scanning inserted product id: %w", err)
		}
		insertedProductIDs = append(insertedProductIDs, id)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("error after iterating inserted product ids: %w", err)
	}

	if len(insertedProductIDs) != len(products) {
		return fmt.Errorf("mismatch count of inserted products, expected %d but got %d", len(products), len(insertedProductIDs))
	}

	subProductRows := [][]any{}
	for i, p := range products {
		if len(p.SubProducts) > 0 {
			orderProductID := insertedProductIDs[i]
			for _, sp := range p.SubProducts {
				subProductRows = append(subProductRows, []any{orderProductID, sp.ProductId})
			}
		}
	}

	if len(subProductRows) > 0 {
		_, err = tx.CopyFrom(
			ctx,
			pgx.Identifier{"order_sub_products"},
			[]string{"order_product_id", "product_id"},
			pgx.CopyFromRows(subProductRows),
		)
		if err != nil {
			return fmt.Errorf("error bulk inserting sub-products: %w", err)
		}
	}

	return nil
}

func (r *PgOrderRepository) Update(ctx context.Context, order domain.Order) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("error starting transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var addressID *string
	if order.Address != nil {
		addressID = &order.Address.Id
	}

	updateBuilder, args, err := r.qb.
		Update("orders").
		Set("pickup_date", order.PickupDate).
		Set("order_local", order.OrderLocal).
		Set("observations", order.Observations).
		Set("address_id", addressID).
		Set("print_status", domain.PrintStatusPending).
		Set("print_requested_at", squirrel.Expr("now()")).
		Where(squirrel.Eq{"id": order.Id}).
		Where(squirrel.Eq{"is_deleted": false}).ToSql()
	if err != nil {
		return fmt.Errorf("error building query to update order: %w", err)
	}

	tag, err := tx.Exec(ctx, updateBuilder, args...)
	if err != nil {
		return notFoundOr(err, "error updating order")
	}
	if err := requireAffected(tag, "order not found"); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, "DELETE FROM order_products WHERE order_id = $1", order.Id); err != nil {
		return fmt.Errorf("error deleting old order products: %w", err)
	}

	if err := r.insertOrderProducts(ctx, tx, order.Id, order.Products); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PgOrderRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, "UPDATE orders SET is_deleted = true WHERE id = $1 AND is_deleted = false", id)
	if err != nil {
		return notFoundOr(err, "error deleting order")
	}
	return requireAffected(tag, "order not found")
}

func (r *PgOrderRepository) Create(ctx context.Context, order domain.Order) (*domain.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error starting transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var addressID *string
	if order.Address != nil {
		addressID = &order.Address.Id
	}

	orderNumber, err := nextWeeklyOrderNumber(ctx, tx)
	if err != nil {
		return nil, err
	}

	insertBuilder, args, errQB := r.qb.Insert("orders").
		Columns("order_number", "pickup_date", "customer_id", "employee_id", "order_local", "observations", "is_picked_up", "address_id", "print_status", "print_requested_at").
		Values(orderNumber, order.PickupDate, order.Customer.Id, order.Employee, order.OrderLocal, order.Observations, order.IsPickedUp, addressID, domain.PrintStatusPending, squirrel.Expr("now()")).
		Suffix("RETURNING id").
		ToSql()

	if errQB != nil {
		return nil, fmt.Errorf("error building query to create order: %w", errQB)
	}

	var orderID string
	if err := tx.QueryRow(ctx, insertBuilder, args...).Scan(&orderID); err != nil {
		return nil, fmt.Errorf("error creating order: %w", err)
	}

	if err := r.insertOrderProducts(ctx, tx, orderID, order.Products); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing transaction: %w", err)
	}

	order.Id = orderID
	order.Number = strconv.Itoa(orderNumber)
	order.PrintStatus = domain.PrintStatusPending
	return &order, nil
}

// nextWeeklyOrderNumber restarts at 500 every Monday in São Paulo; the upsert locks the week's
// counter row, so concurrent orders never get the same number.
func nextWeeklyOrderNumber(ctx context.Context, tx pgx.Tx) (int, error) {
	var number int
	err := tx.QueryRow(ctx, `
		INSERT INTO order_number_counters (week_start, last_number)
		VALUES (date_trunc('week', now() AT TIME ZONE 'America/Sao_Paulo')::date, $1)
		ON CONFLICT (week_start) DO UPDATE SET last_number = order_number_counters.last_number + 1
		RETURNING last_number
	`, firstWeeklyOrderNumber).Scan(&number)
	if err != nil {
		return 0, fmt.Errorf("error generating order number: %w", err)
	}
	return number, nil
}

// ClaimNextPrint hands the oldest pending order to one print station only; a claim older
// than staleAfter is treated as abandoned (station closed mid-print) and handed out again.
func (r *PgOrderRepository) ClaimNextPrint(ctx context.Context, staleAfter time.Duration) (*domain.Order, error) {
	var orderID string
	err := r.db.QueryRow(ctx, `
		UPDATE orders
		SET print_status = 'printing', print_claimed_at = now()
		WHERE id = (
			SELECT id FROM orders
			WHERE is_deleted = false
			  AND (print_status = 'pending'
			       OR (print_status = 'printing' AND print_claimed_at < now() - make_interval(secs => $1)))
			ORDER BY print_requested_at
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id
	`, staleAfter.Seconds()).Scan(&orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error claiming next print: %w", err)
	}

	return r.FindById(ctx, orderID)
}

// SetPrintResult only settles a claimed order: if the order was edited mid-print it is
// pending again and must keep its new print request.
func (r *PgOrderRepository) SetPrintResult(ctx context.Context, id string, success bool) error {
	_, err := r.db.Exec(ctx, `
		UPDATE orders
		SET print_status = CASE WHEN $2 THEN 'printed' ELSE 'failed' END,
		    printed_at = CASE WHEN $2 THEN now() ELSE printed_at END
		WHERE id = $1 AND print_status = 'printing'
	`, id, success)
	if err != nil {
		return fmt.Errorf("error saving print result: %w", err)
	}
	return nil
}

func (r *PgOrderRepository) RequestPrint(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE orders
		SET print_status = 'pending', print_requested_at = now()
		WHERE id = $1 AND is_deleted = false
	`, id)
	if err != nil {
		return notFoundOr(err, "error requesting print")
	}
	return requireAffected(tag, "order not found")
}

func (r *PgOrderRepository) SetPickedUp(ctx context.Context, id string, isPickedUp bool) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE orders
		SET is_picked_up = $2, updated_at = now()
		WHERE id = $1 AND is_deleted = false
	`, id, isPickedUp)
	if err != nil {
		return notFoundOr(err, "error saving order pickup")
	}
	return requireAffected(tag, "order not found")
}
