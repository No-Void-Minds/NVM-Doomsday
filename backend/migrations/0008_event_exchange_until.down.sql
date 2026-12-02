ALTER TABLE event_config DROP CONSTRAINT IF EXISTS event_config_exchange_until_after_start;
ALTER TABLE event_config DROP CONSTRAINT IF EXISTS event_config_exchange_until_needs_start;
ALTER TABLE event_config DROP COLUMN IF EXISTS exchange_until;
