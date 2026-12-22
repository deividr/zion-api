ALTER TABLE addresses ADD COLUMN customer_id uuid REFERENCES customers (id);

UPDATE addresses a
SET customer_id = ac.customer_id
FROM (SELECT DISTINCT ON (address_id) address_id, customer_id FROM address_customers ORDER BY address_id) ac
WHERE ac.address_id = a.id;

DROP TABLE address_customers;
