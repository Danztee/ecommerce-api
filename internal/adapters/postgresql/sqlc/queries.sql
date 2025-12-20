-- name: ListProducts :many
SELECT * FROM products;

-- name: FindProductByID :one
SELECT * FROM products
WHERE id = $1 LIMIT 1;

-- name: CreateProduct :one
INSERT INTO products (name, price_in_cents, quantity)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateProduct :one
UPDATE products
SET name = $2, price_in_cents = $3, quantity = $4
WHERE id = $1
RETURNING *;

-- name: DeleteProduct :exec
DELETE FROM products
WHERE id = $1;

-- name: CreateOrder :one
INSERT INTO orders (customer_id)
VALUES ($1)
RETURNING *;

-- name: FindOrderByID :one
SELECT * FROM orders
WHERE id = $1 LIMIT 1;

-- name: CreateOrderItem :one
INSERT INTO order_items (order_id, product_id, quantity, price_in_cents)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: FindOrderItemsByOrderID :many
SELECT * FROM order_items
WHERE order_id = $1;