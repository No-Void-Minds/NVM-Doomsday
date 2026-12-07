ALTER TABLE event_config DROP CONSTRAINT IF EXISTS event_config_show_until_after_start;
ALTER TABLE event_config DROP COLUMN IF EXISTS show_until;
