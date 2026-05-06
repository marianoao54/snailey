-- +goose Up

-- Rename existing columns to match spec §4
ALTER TABLE events RENAME COLUMN date TO starts_at;
ALTER TABLE events RENAME COLUMN image_url TO hero_image_url;

-- Add new columns per spec §4
ALTER TABLE events ADD COLUMN is_published BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE events ADD COLUMN ends_at TIMESTAMPTZ;
ALTER TABLE events ADD COLUMN location TEXT NOT NULL DEFAULT 'Snailey Walker';
ALTER TABLE events ADD COLUMN ticket_url TEXT;
ALTER TABLE events ADD COLUMN send_24h_notification BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE events ADD COLUMN send_3h_notification BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE events ADD COLUMN custom_notification_message TEXT;

-- Drop required_tier_id (not in spec, Q2 resolved: not needed for MVP)
ALTER TABLE events DROP COLUMN required_tier_id;

-- Index for published event queries
CREATE INDEX idx_events_published_starts ON events(is_published, starts_at) WHERE is_published = true;

-- +goose Down
DROP INDEX IF EXISTS idx_events_published_starts;

ALTER TABLE events DROP COLUMN IF EXISTS custom_notification_message;
ALTER TABLE events DROP COLUMN IF EXISTS send_3h_notification;
ALTER TABLE events DROP COLUMN IF EXISTS send_24h_notification;
ALTER TABLE events DROP COLUMN IF EXISTS ticket_url;
ALTER TABLE events DROP COLUMN IF EXISTS location;
ALTER TABLE events DROP COLUMN IF EXISTS ends_at;
ALTER TABLE events DROP COLUMN IF EXISTS is_published;

ALTER TABLE events ADD COLUMN required_tier_id UUID REFERENCES tiers(id);
ALTER TABLE events RENAME COLUMN hero_image_url TO image_url;
ALTER TABLE events RENAME COLUMN starts_at TO date;
