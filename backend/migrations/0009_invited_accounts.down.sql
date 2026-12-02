-- Kapasitas kembali dengan nilai bawaan 200, sama dengan seed di 0003.
ALTER TABLE event_config ADD COLUMN capacity integer NOT NULL DEFAULT 200 CHECK (capacity > 0);
ALTER TABLE event_config ALTER COLUMN capacity DROP DEFAULT;

ALTER TABLE registrations DROP CONSTRAINT registrations_invited_account_required;
-- Registrasi Regular yang menunjuk nama undangan dilepas dulu, karena CHECK lama hanya mengizinkan VIP.
UPDATE registrations SET invited_account_id = NULL WHERE type <> 'vip';
ALTER TABLE registrations
    ADD CONSTRAINT registrations_vip_account_only_vip CHECK (invited_account_id IS NULL OR type = 'vip');
ALTER INDEX registrations_invited_account_active_key RENAME TO registrations_vip_account_active_key;
ALTER TABLE registrations RENAME CONSTRAINT registrations_invited_account_id_fkey TO registrations_vip_account_id_fkey;
ALTER TABLE registrations RENAME COLUMN invited_account_id TO vip_account_id;

-- Nama Regular tidak punya tempat di skema lama. Nama yang masih dirujuk registrasi tidak ada lagi (dilepas di
-- atas), jadi aman dihapus. Migrasi berjalan sebagai pemilik tabel, bukan doomsday_app.
DELETE FROM invited_accounts WHERE tier = 'regular';
ALTER TABLE invited_accounts DROP COLUMN tier;
ALTER INDEX invited_accounts_account_key_key RENAME TO vip_accounts_account_key_key;
ALTER TABLE invited_accounts RENAME CONSTRAINT invited_accounts_account_key_check TO vip_accounts_account_key_check;
ALTER TABLE invited_accounts RENAME CONSTRAINT invited_accounts_account_name_check TO vip_accounts_account_name_check;
ALTER TABLE invited_accounts RENAME CONSTRAINT invited_accounts_pkey TO vip_accounts_pkey;
ALTER TABLE invited_accounts RENAME TO vip_accounts;

DROP TYPE invite_tier;
