-- Pendaftaran hanya untuk nama akun di daftar undangan, Regular atau VIP. Batas kursi dan daftar tunggu dihapus.
--
-- Rename tabel tidak mengubah izinnya: ACL menempel di tabel, bukan di namanya, jadi grant doomsday_app
-- (SELECT, INSERT, UPDATE) tetap berlaku. Tipe enum baru bisa dipakai semua role lewat USAGE bawaan ke PUBLIC.
-- Constraint NOT NULL tidak di-rename karena hanya bernama di Postgres 18 ke atas.

CREATE TYPE invite_tier AS ENUM ('regular', 'vip');

ALTER TABLE vip_accounts RENAME TO invited_accounts;
ALTER TABLE invited_accounts RENAME CONSTRAINT vip_accounts_pkey TO invited_accounts_pkey;
ALTER TABLE invited_accounts RENAME CONSTRAINT vip_accounts_account_name_check TO invited_accounts_account_name_check;
ALTER TABLE invited_accounts RENAME CONSTRAINT vip_accounts_account_key_check TO invited_accounts_account_key_check;
ALTER INDEX vip_accounts_account_key_key RENAME TO invited_accounts_account_key_key;

-- Semua nama lama berasal dari daftar VIP. Default dihapus setelahnya supaya nama baru wajib menyebut tier-nya.
ALTER TABLE invited_accounts ADD COLUMN tier invite_tier NOT NULL DEFAULT 'vip';
ALTER TABLE invited_accounts ALTER COLUMN tier DROP DEFAULT;

ALTER TABLE registrations RENAME COLUMN vip_account_id TO invited_account_id;
ALTER TABLE registrations RENAME CONSTRAINT registrations_vip_account_id_fkey TO registrations_invited_account_id_fkey;
ALTER INDEX registrations_vip_account_active_key RENAME TO registrations_invited_account_active_key;
ALTER TABLE registrations DROP CONSTRAINT registrations_vip_account_only_vip;

-- Sengaja divalidasi penuh, bukan NOT VALID. Kalau masih ada registrasi lama tanpa nama undangan (data uji dari
-- sebelum daftar Regular ada), migrasi ini gagal dan seluruh file dibatalkan, skema tetap di versi 8. Admin
-- membersihkan data uji itu dulu. golang-migrate menandai versi 9 dirty saat gagal, jadi setelah dibersihkan
-- jalankan: migrate force 8, lalu migrate up lagi.
ALTER TABLE registrations
    ADD CONSTRAINT registrations_invited_account_required CHECK (invited_account_id IS NOT NULL);

-- Tanpa batas kursi: semua registrasi baru langsung confirmed. Enum status 'waitlisted' tetap ada di database
-- untuk baris lama, tapi tidak pernah diisi lagi.
ALTER TABLE event_config DROP COLUMN capacity;
