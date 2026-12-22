-- Order numbers restart at 500 every Monday (America/Sao_Paulo) and never repeat within the week.
CREATE TABLE order_number_counters (
    week_start date PRIMARY KEY,
    last_number int NOT NULL
);

-- Seeded from existing orders so the current week continues after its highest number.
-- created_at is a timestamp without time zone written by now() on a UTC database.
INSERT INTO order_number_counters (week_start, last_number)
SELECT date_trunc('week', (created_at AT TIME ZONE 'UTC') AT TIME ZONE 'America/Sao_Paulo')::date,
       GREATEST(max(order_number), 499)
FROM orders
GROUP BY 1;
