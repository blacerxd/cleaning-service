-- name: GetAccountByEmail :one
SELECT id, email, pass_hash, role, is_active FROM accounts WHERE email = sqlc.arg(email);

-- name: RegisterUser :one
INSERT INTO accounts (email, pass_hash, role) VALUES (sqlc.arg(email), sqlc.arg(pass_hash), sqlc.arg(role))
RETURNING *;

-- name: GetUserByAccountID :one
SELECT *
FROM users
WHERE account_id = $1
LIMIT 1;

-- name: GetExecutorByAccountID :one
SELECT *
FROM executors
WHERE account_id = $1
LIMIT 1;
