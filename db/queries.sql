-- Q1: revenue by month (UTC)
SELECT to_char(o.created_at AT TIME ZONE 'UTC', 'YYYY-MM') AS year_month,
       SUM(oi.qty * oi.unit_price_cents) AS revenue_cents
FROM orders o
         JOIN order_items oi ON oi.order_id = o.id
GROUP BY 1
ORDER BY 1;

-- Q2: top customers by spend
SELECT c.id AS customer_id,
       c.name,
       SUM(oi.qty * oi.unit_price_cents)   AS spend_cents
FROM customers c
         JOIN orders o       ON o.customer_id = c.id
         JOIN order_items oi ON oi.order_id = o.id
GROUP BY c.id, c.name
ORDER BY spend_cents DESC, c.id;

-- Q3: books never ordered
SELECT b.id, b.title
FROM books b
WHERE NOT EXISTS (SELECT 1 FROM order_items oi WHERE oi.book_id = b.id)
ORDER BY b.id;

-- Q4: copies sold per book, including zeros
SELECT b.id,
       b.title,
       COALESCE(SUM(oi.qty), 0) AS copies
FROM books b
         LEFT JOIN order_items oi ON oi.book_id = b.id
GROUP BY b.id, b.title
ORDER BY copies DESC, b.id;

-- Q5: revenue per author
SELECT a.name                              AS author,
       SUM(oi.qty * oi.unit_price_cents)   AS revenue_cents
FROM authors a
         JOIN books b        ON b.author_id = a.id
         JOIN order_items oi ON oi.book_id = b.id
GROUP BY a.id, a.name
ORDER BY revenue_cents DESC, a.name;