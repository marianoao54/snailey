-- +goose Up
CREATE TABLE notification_jobs (
    id UUID PRIMARY KEY,
    customer_id UUID REFERENCES customers(id) ON DELETE CASCADE,
    job_type TEXT NOT NULL,
    payload JSONB,
    scheduled_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending', -- pending, sent, failed
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notification_jobs_status_scheduled_at ON notification_jobs(status, scheduled_at) WHERE status = 'pending';

-- +goose Down
DROP TABLE notification_jobs;
