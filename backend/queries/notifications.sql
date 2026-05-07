-- name: CreateNotificationJob :one
INSERT INTO notification_jobs (
    id, customer_id, job_type, payload, scheduled_at, event_id, target_type
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: GetPendingNotificationJobs :many
SELECT * FROM notification_jobs
WHERE status = 'pending' AND scheduled_at <= $1
ORDER BY scheduled_at ASC
LIMIT $2;

-- name: UpdateNotificationJobStatus :exec
UPDATE notification_jobs
SET status = $2, error_message = $3, updated_at = now()
WHERE id = $1;

-- name: CancelPendingJobsByEventID :exec
UPDATE notification_jobs
SET status = 'cancelled', updated_at = now()
WHERE event_id = $1 AND status = 'pending';

-- name: GetCustomersWithActiveFCMToken :many
SELECT id, fcm_token, first_name, last_name
FROM customers
WHERE fcm_token IS NOT NULL AND fcm_token != '';

-- name: GetCustomersByIDs :many
SELECT id, fcm_token, first_name, last_name
FROM customers
WHERE id = ANY($1::uuid[]);

-- name: MarkJobCompletedIfPending :execrows
UPDATE notification_jobs
SET status = 'completed', updated_at = now()
WHERE id = $1 AND status = 'pending';

-- name: MarkJobFailedIfPending :execrows
UPDATE notification_jobs
SET status = 'failed', error_message = $2, updated_at = now()
WHERE id = $1 AND status = 'pending';
