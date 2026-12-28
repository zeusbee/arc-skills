WITH customers(id) AS (
    VALUES ('quiet'), ('regular')
),
orders(id, customer_id) AS (
    VALUES (101, 'regular'), (102, 'regular')
)
SELECT customers.id,
       COUNT(*) AS orders_before,
       COUNT(orders.id) AS orders_after
FROM customers
LEFT JOIN orders ON orders.customer_id = customers.id
GROUP BY customers.id
ORDER BY customers.id;
