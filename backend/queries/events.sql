-- name: CreateEvent :one
INSERT INTO events (
    id, title, description, hero_image_url, starts_at, ends_at,
    location, ticket_url, is_published, notification_schedules
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, sqlc.arg('notification_schedules')::jsonb
)
RETURNING *;

-- name: GetEventByID :one
SELECT * FROM events WHERE id = $1;

-- name: GetPublishedEventByID :one
SELECT * FROM events
WHERE id = $1 AND is_published = true;

-- name: GetAllEvents :many
SELECT * FROM events
ORDER BY starts_at DESC;

-- name: GetPublishedEvents :many
SELECT * FROM events
WHERE is_published = true AND starts_at > now() - interval '24 hours'
ORDER BY starts_at ASC;

-- name: UpdateEvent :one
UPDATE events
SET title = COALESCE(sqlc.narg('title'), title),
    description = COALESCE(sqlc.narg('description'), description),
    hero_image_url = COALESCE(sqlc.narg('hero_image_url'), hero_image_url),
    starts_at = COALESCE(sqlc.narg('starts_at'), starts_at),
    ends_at = COALESCE(sqlc.narg('ends_at'), ends_at),
    location = COALESCE(sqlc.narg('location'), location),
    ticket_url = COALESCE(sqlc.narg('ticket_url'), ticket_url),
    is_published = COALESCE(sqlc.narg('is_published'), is_published),
    notification_schedules = COALESCE(sqlc.narg('notification_schedules'), notification_schedules),
    updated_at = now()
WHERE id = @id
RETURNING *;

-- name: PublishEvent :one
UPDATE events SET is_published = true, updated_at = now()
WHERE id = $1 AND is_published = false
RETURNING *;

-- name: UnpublishEvent :one
UPDATE events SET is_published = false, updated_at = now()
WHERE id = $1 AND is_published = true
RETURNING *;

-- name: DeleteEvent :exec
DELETE FROM events WHERE id = $1;
