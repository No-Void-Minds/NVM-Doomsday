ALTER TABLE attendees DROP CONSTRAINT IF EXISTS attendees_primary_address_size;
ALTER TABLE attendees DROP COLUMN IF EXISTS size;
ALTER TABLE attendees DROP COLUMN IF EXISTS address;
DROP TYPE IF EXISTS clothing_size;
