-- +goose Up

-- Add event reference and broadcast support to notification_jobs
ALTER TABLE notification_jobs
  ADD COLUMN event_id UUID NULL REFERENCES events(id) ON DELETE CASCADE,
  ADD COLUMN target_type TEXT NOT NULL DEFAULT 'specific_customer';

-- target_type values:
-- 'specific_customer' (default, backward compat with existing birthday/coupon jobs)
-- 'all_customers' (broadcast — customer_id = NULL, event_id != NULL)

CREATE INDEX idx_notification_jobs_event_id
  ON notification_jobs(event_id) WHERE event_id IS NOT NULL;

CREATE INDEX idx_notification_jobs_processing
  ON notification_jobs(scheduled_at, status) WHERE status = 'pending';

-- CHECK constraint: target consistency
ALTER TABLE notification_jobs
  ADD CONSTRAINT check_target_consistency CHECK (
    (target_type = 'specific_customer' AND customer_id IS NOT NULL) OR
    (target_type = 'all_customers' AND customer_id IS NULL AND event_id IS NOT NULL)
  );

-- +goose Down
ALTER TABLE notification_jobs DROP CONSTRAINT IF EXISTS check_target_consistency;
DROP INDEX IF EXISTS idx_notification_jobs_processing;
DROP INDEX IF EXISTS idx_notification_jobs_event_id;
ALTER TABLE notification_jobs DROP COLUMN IF EXISTS target_type;
ALTER TABLE notification_jobs DROP COLUMN IF EXISTS event_id;
