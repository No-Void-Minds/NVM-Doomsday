-- Kembali ke kunci migrasi 0015: tanpa @ dan spasi di depan, spasi berurutan jadi satu, huruf kecil.
-- Kunci lama lebih rinci dari kunci baru, jadi nama yang unik di kunci baru tetap unik di kunci lama.
ALTER TABLE invited_accounts DROP CONSTRAINT invited_accounts_account_key_check;

UPDATE invited_accounts
SET account_key = lower(regexp_replace(btrim(regexp_replace(account_name, '^[@[:space:]]+', '')), '\s+', ' ', 'g'));

ALTER TABLE invited_accounts ADD CONSTRAINT invited_accounts_account_key_check CHECK (
    account_key <> ''
    AND account_key = btrim(account_key)
    AND account_key = lower(account_key)
    AND account_key NOT LIKE '@%'
    AND account_key = regexp_replace(account_key, '\s+', ' ', 'g')
);
