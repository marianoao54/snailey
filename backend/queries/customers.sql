-- name: GetCustomerByID :one
SELECT * FROM customers
WHERE id = $1;

-- name: GetCustomerByPhone :one
SELECT * FROM customers
WHERE phone = $1;

-- name: CreateCustomer :one
INSERT INTO customers (
    id, phone, email, first_name, last_name, birthday, locale
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: UpdateCustomerProfile :one
UPDATE customers
SET first_name = COALESCE(sqlc.narg('first_name'), first_name),
    last_name = COALESCE(sqlc.narg('last_name'), last_name),
    email = COALESCE(sqlc.narg('email'), email),
    birthday = COALESCE(sqlc.narg('birthday'), birthday),
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateCustomer :one
UPDATE customers
SET first_name = COALESCE($2, first_name),
    last_name = COALESCE($3, last_name),
    email = COALESCE($4, email),
    birthday = COALESCE($5, birthday),
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpdateCustomerFCMToken :exec
UPDATE customers
SET fcm_token = $2, updated_at = now()
WHERE id = $1;

-- name: ListCustomers :many
SELECT * FROM customers
WHERE
  ($1::text = '' OR first_name ILIKE '%' || $1 || '%' OR last_name ILIKE '%' || $1 || '%' OR phone ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')
ORDER BY created_at DESC
LIMIT $2;

-- name: ListCustomersByTier :many
SELECT * FROM customers
WHERE
  ($1::text = '' OR first_name ILIKE '%' || $1 || '%' OR last_name ILIKE '%' || $1 || '%' OR phone ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')
  AND tier_id = $2
ORDER BY created_at DESC
LIMIT $3;

-- name: ListCustomersNoTier :many
SELECT * FROM customers
WHERE
  ($1::text = '' OR first_name ILIKE '%' || $1 || '%' OR last_name ILIKE '%' || $1 || '%' OR phone ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')
  AND tier_id IS NULL
ORDER BY created_at DESC
LIMIT $2;

-- name: CountCustomers :one
SELECT count(*) FROM customers;

-- name: AdjustCustomerPoints :one
UPDATE customers
SET current_points = current_points + $2,
    updated_at = now()
WHERE id = $1
RETURNING *;
