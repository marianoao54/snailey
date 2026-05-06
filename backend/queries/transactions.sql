-- name: CreateTransaction :one
INSERT INTO transactions (
    id, customer_id, amount_cents, points_earned, source, reference_external_id, notes, created_by_admin_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;

-- name: GetTransactionsByCustomer :many
SELECT * FROM transactions
WHERE customer_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: GetAllTransactions :many
SELECT * FROM transactions
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountTransactions :one
SELECT count(*) FROM transactions;

-- name: DeleteTransaction :exec
DELETE FROM transactions WHERE id = $1;
