ALTER TABLE orders
    ADD COLUMN print_status text NOT NULL DEFAULT 'printed'
        CHECK (print_status IN ('pending', 'printing', 'printed', 'failed')),
    ADD COLUMN print_requested_at timestamp,
    ADD COLUMN print_claimed_at timestamp,
    ADD COLUMN printed_at timestamp;

-- Existing orders were filled as 'printed' above so the print station doesn't reprint the history.
ALTER TABLE orders ALTER COLUMN print_status SET DEFAULT 'pending';

CREATE INDEX idx_orders_print_queue ON orders (print_requested_at)
    WHERE print_status IN ('pending', 'printing') AND is_deleted = false;
