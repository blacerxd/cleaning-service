-- name: GetExecutors :many
SELECT id, account_id, name, last_name, phone, is_active, started_at FROM executors ORDER BY id;

-- name: GetExecutorById :one
SELECT id, account_id, name, last_name, phone, is_active, started_at FROM executors WHERE id = sqlc.arg(id);
