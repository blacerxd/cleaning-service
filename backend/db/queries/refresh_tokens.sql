-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens(account_id, token_hash, expires_at)
VALUES (sqlc.arg(account_id), sqlc.arg(token_hash), sqlc.arg(expires_at))
RETURNING *;

-- name: GetRefreshTokenByHash :one
SELECT id, account_id, token_hash, expires_at, revoked_at, created_at
FROM refresh_tokens
WHERE token_hash = sqlc.arg(token_hash);

-- name: RevokeRefreshToken :exec
UPDATE refresh_tokens
SET revoked_at = NOW()
WHERE id = sqlc.arg(id);
