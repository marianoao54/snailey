-- name: GetAllTiers :many
SELECT * FROM tiers
ORDER BY sort_order ASC;

-- name: GetTierByID :one
SELECT * FROM tiers
WHERE id = $1;

-- name: GetTierBySlug :one
SELECT * FROM tiers
WHERE slug = $1;

-- name: CreateTier :one
INSERT INTO tiers (
    id, name, slug, points_required, sort_order, image_url, description, benefits_json
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;

-- name: UpdateTier :one
UPDATE tiers
SET name = COALESCE($2, name),
    slug = COALESCE($3, slug),
    points_required = COALESCE($4, points_required),
    sort_order = COALESCE($5, sort_order),
    image_url = COALESCE($6, image_url),
    description = COALESCE($7, description),
    benefits_json = COALESCE($8, benefits_json),
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteTier :exec
DELETE FROM tiers WHERE id = $1;

-- name: GetTierForPoints :one
SELECT * FROM tiers
WHERE points_required <= $1
ORDER BY points_required DESC
LIMIT 1;

-- name: UpdateCustomerTier :exec
UPDATE customers
SET tier_id = $2, current_points = $3, lifetime_points = $4, updated_at = now()
WHERE id = $1;
