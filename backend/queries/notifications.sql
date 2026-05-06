-- name: CreateNotificationJob :one
INSERT INTO notification_jobs (
    id, customer_id, job_type, payload, scheduled_at
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: GetPendingNotificationJobs :many
SELECT nj.*, c.fcm_token, c.locale 
FROM notification_jobs nj
JOIN customers c ON nj.customer_id = c.id
WHERE nj.status = 'pending' AND nj.scheduled_at <= $1
ORDER BY nj.scheduled_at ASC
LIMIT $2;

-- name: UpdateNotificationJobStatus :exec
UPDATE notification_jobs
SET status = $2, error_message = $3, updated_at = now()
WHERE id = $1;

