-- Akhir jadwal tukar kartu, supaya penukaran bisa ditulis sebagai rentang waktu. NULL berarti hanya jam mulai.
-- Akhir tanpa mulai tidak bermakna, dan akhir harus setelah mulai.
ALTER TABLE event_config
    ADD COLUMN exchange_until timestamptz,
    ADD CONSTRAINT event_config_exchange_until_needs_start CHECK (exchange_until IS NULL OR exchange_at IS NOT NULL),
    ADD CONSTRAINT event_config_exchange_until_after_start CHECK (exchange_until IS NULL OR exchange_until > exchange_at);
