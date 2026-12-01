ALTER TABLE event_config DROP CONSTRAINT IF EXISTS event_config_exchange_before_show;
ALTER TABLE event_config DROP COLUMN IF EXISTS exchange_at;
