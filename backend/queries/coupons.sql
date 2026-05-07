-- name: CreateCoupon :one
INSERT INTO coupons (
    id, customer_id, reward_type, qr_token, status, expires_at
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetCouponByToken :one
SELECT * FROM coupons WHERE qr_token = $1 LIMIT 1;

-- name: GetCouponByID :one
SELECT * FROM coupons WHERE id = $1 LIMIT 1;

-- name: ListCustomerCoupons :many
SELECT * FROM coupons 
WHERE customer_id = $1 AND status != 'expired' AND expires_at > now()
ORDER BY created_at DESC;

-- name: RedeemCoupon :one
UPDATE coupons
SET status = 'redeemed', updated_at = now()
WHERE id = $1 AND status = 'active' AND expires_at > now()
RETURNING *;

-- name: GetCustomersWithBirthdayToday :many
SELECT id, fcm_token, first_name FROM customers
WHERE EXTRACT(MONTH FROM birthday) = EXTRACT(MONTH FROM now())
  AND EXTRACT(DAY FROM birthday) = EXTRACT(DAY FROM now());

-- name: ListCouponsByCustomer :many
SELECT * FROM coupons
WHERE customer_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListAllCoupons :many
SELECT c.*, cu.first_name AS customer_first_name, cu.last_name AS customer_last_name, cu.phone AS customer_phone
FROM coupons c
JOIN customers cu ON cu.id = c.customer_id
WHERE (sqlc.narg('status')::text IS NULL OR c.status = sqlc.narg('status')::text)
  AND (sqlc.narg('customer_id')::uuid IS NULL OR c.customer_id = sqlc.narg('customer_id')::uuid)
ORDER BY c.created_at DESC
LIMIT 100;

