-- name: CreateTable :one
INSERT INTO tables (
    id, name, qr_token
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetTableByToken :one
SELECT * FROM tables WHERE qr_token = $1 LIMIT 1;

-- name: GetTableByID :one
SELECT * FROM tables WHERE id = $1 LIMIT 1;

-- name: ListTables :many
SELECT * FROM tables ORDER BY name ASC;

-- name: UpdateTable :one
UPDATE tables
SET name = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteTable :exec
DELETE FROM tables WHERE id = $1;
