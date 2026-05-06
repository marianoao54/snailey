-- name: CreateRefreshToken :one
INSERT INTO refresh_tokens (id, token_hash, customer_id, admin_id, issued_at, expires_at, user_agent, ip_address)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetActiveRefreshTokenByHash :one
SELECT * FROM refresh_tokens
WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
LIMIT 1;

-- name: GetRefreshTokenByHashIncludingRevoked :one
SELECT * FROM refresh_tokens WHERE token_hash = $1 LIMIT 1;

-- name: RotateRefreshToken :execrows
UPDATE refresh_tokens
SET revoked_at = now(), rotated_to_id = $2
WHERE id = $1 AND revoked_at IS NULL;

-- name: RevokeAllRefreshTokensForCustomer :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE customer_id = $1 AND revoked_at IS NULL;

-- name: RevokeAllRefreshTokensForAdmin :exec
UPDATE refresh_tokens
SET revoked_at = now()
WHERE admin_id = $1 AND revoked_at IS NULL;

-- name: DeleteExpiredRefreshTokens :exec
DELETE FROM refresh_tokens
WHERE expires_at < now() - interval '30 days';
