-- Kembali ke pendaftaran khusus undangan. Registrasi umum yang sudah masuk tidak dihapus: CHECK lama dipasang
-- NOT VALID, jadi hanya berlaku untuk baris baru dan baris yang diubah. No HP dan username TikTok ikut hilang.
DROP INDEX registrations_tiktok_key_active_key;
ALTER TABLE registrations
    DROP COLUMN phone,
    DROP COLUMN tiktok_username,
    DROP COLUMN tiktok_key;
ALTER TABLE registrations
    ADD CONSTRAINT registrations_invited_account_required CHECK (invited_account_id IS NOT NULL) NOT VALID;
