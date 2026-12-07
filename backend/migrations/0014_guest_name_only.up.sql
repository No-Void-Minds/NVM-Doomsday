-- Tamu VIP cukup mengisi nama lengkap. Email dan nama akun boleh NULL, tapi pendaftar utama tetap wajib punya
-- keduanya, karena email dipakai untuk lookup dan nama akun untuk mencocokkan daftar undangan.
-- Index unik attendees_email_active_key tidak perlu diubah: NULL tidak pernah bentrok di index unik.
ALTER TABLE attendees
    ALTER COLUMN email DROP NOT NULL,
    ALTER COLUMN account_name DROP NOT NULL,
    ADD CONSTRAINT attendees_primary_email_account
        CHECK (role <> 'primary' OR (email IS NOT NULL AND account_name IS NOT NULL));
