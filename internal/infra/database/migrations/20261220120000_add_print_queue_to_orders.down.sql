DROP INDEX IF EXISTS idx_orders_print_queue;

ALTER TABLE orders
    DROP COLUMN print_status,
    DROP COLUMN print_requested_at,
    DROP COLUMN print_claimed_at,
    DROP COLUMN printed_at;
