-- name: CreateEvent :one
INSERT INTO events (
    id, title, description, date, image_url, required_tier_id
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: GetAllEvents :many
SELECT * FROM events
ORDER BY date ASC;

-- name: GetEventByID :one
SELECT * FROM events
WHERE id = $1;

-- name: UpdateEvent :one
UPDATE events
SET title = COALESCE($2, title),
    description = COALESCE($3, description),
    date = COALESCE($4, date),
    image_url = COALESCE($5, image_url),
    required_tier_id = COALESCE($6, required_tier_id),
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteEvent :exec
DELETE FROM events WHERE id = $1;
