-- name: GetAccountByEmail :one
SELECT id, email, pass_hash, role, is_active FROM accounts WHERE email = sqlc.arg(email);
