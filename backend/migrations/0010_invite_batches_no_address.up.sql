-- Batch undangan dengan jadwal buka dan tutup, dan alamat pengiriman dihapus dari pendaftaran.
--
-- Jadwal disimpan per menit. closes_at berarti tutup di akhir menit itu: batch terbuka selama
-- opens_at <= sekarang < closes_at + 1 menit. Aturan itu dicek di Go (registration.BatchState), karena jam
-- service bisa disuntik saat test. Batch dengan opens_at atau closes_at NULL dianggap belum buka.

CREATE TABLE invite_batches (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name       varchar(50) NOT NULL CHECK (btrim(name) <> '' AND name = btrim(name)),
    opens_at   timestamptz,
    closes_at  timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT invite_batches_opens_before_closes CHECK (opens_at IS NULL OR closes_at IS NULL OR opens_at < closes_at)
);

-- Unik tanpa membedakan huruf besar, karena admin mencari batch lewat namanya di CLI.
CREATE UNIQUE INDEX invite_batches_name_key ON invite_batches (lower(name));

-- Backend dan CLI login sebagai doomsday_app. Ditulis eksplisit, tidak mengandalkan default privileges.
GRANT SELECT, INSERT, UPDATE ON invite_batches TO doomsday_app;

-- Semua nama yang sudah ada masuk "Batch 1" tanpa jadwal, jadi belum bisa dipakai mendaftar sampai admin
-- mengisi opens_at dan closes_at batch itu.
ALTER TABLE invited_accounts ADD COLUMN batch_id uuid REFERENCES invite_batches (id);
INSERT INTO invite_batches (name) VALUES ('Batch 1');
UPDATE invited_accounts SET batch_id = (SELECT id FROM invite_batches WHERE name = 'Batch 1');
ALTER TABLE invited_accounts ALTER COLUMN batch_id SET NOT NULL;
CREATE INDEX invited_accounts_batch_id_idx ON invited_accounts (batch_id);

-- Alamat dihapus bersama CHECK lamanya. Kolom address ikut membawa CHECK attendees_address_check.
ALTER TABLE attendees DROP CONSTRAINT attendees_primary_address_size;
ALTER TABLE attendees DROP COLUMN address;

-- Sengaja divalidasi penuh, bukan NOT VALID. Kalau masih ada pendaftar utama tanpa size (data dari sebelum
-- Sprint 13), migrasi ini gagal dan seluruh file dibatalkan, skema tetap di versi 9. Pemulihannya: lengkapi
-- size lewat doomsday-admin rename <kode> 0 --size M, atau hapus data uji itu sebagai doomsday_migrator.
-- golang-migrate menandai versi 10 dirty saat gagal, jadi lalu jalankan: migrate force 9, dan migrate up lagi.
ALTER TABLE attendees
    ADD CONSTRAINT attendees_primary_size
    CHECK (CASE WHEN role = 'primary' THEN size IS NOT NULL ELSE size IS NULL END);
