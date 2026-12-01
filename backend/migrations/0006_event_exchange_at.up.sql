-- Jadwal tukar kartu akses jadi tiket bioskop. NULL sampai jadwal pasti, ditampilkan "SOON" di halaman.
-- Penukaran harus sebelum film mulai, sama seperti jam kumpul.
ALTER TABLE event_config
    ADD COLUMN exchange_at timestamptz,
    ADD CONSTRAINT event_config_exchange_before_show CHECK (exchange_at IS NULL OR show_at IS NULL OR exchange_at <= show_at);
