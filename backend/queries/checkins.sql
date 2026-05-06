-- name: CreateCheckin :one
INSERT INTO checkins (
    id, customer_id, table_id
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: IncrementCustomerVisitCount :exec
UPDATE customers
SET visit_count = visit_count + 1, last_visit_at = now(), updated_at = now()
WHERE id = $1;

-- name: CheckCheckinExistsToday :one
SELECT count(*) FROM checkins
WHERE customer_id = $1 AND table_id = $2
  AND created_at >= date_trunc('day', now());

-- name: GetCheckinsByCustomer :many
SELECT c.id, c.customer_id, c.table_id, c.created_at, t.name as table_name
FROM checkins c
JOIN tables t ON c.table_id = t.id
WHERE c.customer_id = $1
ORDER BY c.created_at DESC
LIMIT $2 OFFSET $3;
