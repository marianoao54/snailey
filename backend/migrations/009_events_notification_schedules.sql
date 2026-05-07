-- +goose Up

-- Replace boolean flags + single message with flexible JSONB schedules
ALTER TABLE events
  ADD COLUMN notification_schedules JSONB NOT NULL DEFAULT
    '[{"hours_before": 24, "custom_message": null}, {"hours_before": 3, "custom_message": null}]'::jsonb;

-- Migrate existing data from booleans:
-- Default already covers case: both true with no custom message

-- Only 24h enabled
UPDATE events SET notification_schedules = '[{"hours_before": 24, "custom_message": null}]'::jsonb
  WHERE send_24h_notification = true AND send_3h_notification = false;

-- Only 3h enabled
UPDATE events SET notification_schedules = '[{"hours_before": 3, "custom_message": null}]'::jsonb
  WHERE send_24h_notification = false AND send_3h_notification = true;

-- Both disabled
UPDATE events SET notification_schedules = '[]'::jsonb
  WHERE send_24h_notification = false AND send_3h_notification = false;

-- If custom_notification_message was set, apply it to all existing schedules
UPDATE events
SET notification_schedules = (
  SELECT jsonb_agg(
    jsonb_set(elem, '{custom_message}', to_jsonb(events.custom_notification_message))
  )
  FROM jsonb_array_elements(notification_schedules) elem
)
WHERE custom_notification_message IS NOT NULL AND custom_notification_message != '';

-- Drop old columns
ALTER TABLE events
  DROP COLUMN send_24h_notification,
  DROP COLUMN send_3h_notification,
  DROP COLUMN custom_notification_message;

-- CHECK constraint: schedules must be a JSON array
ALTER TABLE events
  ADD CONSTRAINT check_notification_schedules_is_array
  CHECK (jsonb_typeof(notification_schedules) = 'array');

-- +goose Down
ALTER TABLE events DROP CONSTRAINT IF EXISTS check_notification_schedules_is_array;

ALTER TABLE events
  ADD COLUMN send_24h_notification BOOLEAN NOT NULL DEFAULT true,
  ADD COLUMN send_3h_notification BOOLEAN NOT NULL DEFAULT true,
  ADD COLUMN custom_notification_message TEXT;

ALTER TABLE events DROP COLUMN notification_schedules;
