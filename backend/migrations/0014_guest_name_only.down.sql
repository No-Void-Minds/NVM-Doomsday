-- Tamu tanpa email dan nama akun diberi nilai pengganti dari id, supaya NOT NULL bisa dipasang lagi tanpa
-- menghapus baris. Email pengganti unik per baris, jadi tidak bentrok dengan index unik email aktif.
UPDATE attendees SET email = 'tamu-' || id || '@tamu.invalid' WHERE email IS NULL;
UPDATE attendees SET account_name = '-' WHERE account_name IS NULL;
ALTER TABLE attendees
    DROP CONSTRAINT IF EXISTS attendees_primary_email_account,
    ALTER COLUMN email SET NOT NULL,
    ALTER COLUMN account_name SET NOT NULL;
