-- name: CreateOrder :one
INSERT INTO orders (user_id, address, price, scheduled_at)
VALUES (sqlc.arg(user_id), sqlc.arg(address), sqlc.arg(price), sqlc.arg(scheduled_at))
RETURNING *;

-- name: GetOrderByID :one
SELECT *
FROM orders
WHERE id = sqlc.arg(id)
LIMIT 1;

-- name: GetOrdersByUserID :many
SELECT *
FROM orders
WHERE user_id = sqlc.arg(user_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: GetOrdersByExecutorID :many
SELECT *
FROM orders
WHERE executor_id = sqlc.arg(executor_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: GetAllOrders :many
SELECT *
FROM orders
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: GetOrdersByStatus :many
SELECT *
FROM orders
WHERE status = sqlc.arg(status)
ORDER BY created_at DESC
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: AssignExecutorToOrder :one
UPDATE orders
SET
    executor_id = sqlc.arg(executor_id),
    status = 'assigned',
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: UpdateOrderStatus :one
UPDATE orders
SET
    status = sqlc.arg(status),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: UpdateOrderDetails :one
UPDATE orders
SET
    address = sqlc.arg(address),
    scheduled_at = sqlc.arg(scheduled_at),
    updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: DeleteOrder :exec
DELETE FROM orders
WHERE id = sqlc.arg(id);
