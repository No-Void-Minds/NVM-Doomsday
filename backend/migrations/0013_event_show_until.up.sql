-- Akhir acara, supaya waktu acara bisa ditulis sebagai rentang di kartu acara, rundown, dan kartu akses.
-- NULL berarti hanya jam mulai. Akhir tanpa mulai tidak bermakna, dan akhir harus setelah mulai.
ALTER TABLE event_config
    ADD COLUMN show_until timestamptz,
    ADD CONSTRAINT event_config_show_until_after_start
        CHECK (show_until IS NULL OR (show_at IS NOT NULL AND show_until > show_at));
