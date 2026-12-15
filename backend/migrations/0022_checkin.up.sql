-- Check-in di hari acara, disimpan per registrasi: tamu VIP otomatis ikut status pendaftar utamanya.
-- NULL berarti belum check-in. Waktu pertama tidak pernah ditimpa (lihat query CheckIn).
ALTER TABLE registrations ADD COLUMN checked_in_at timestamptz;
