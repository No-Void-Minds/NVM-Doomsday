-- Kembali ke CHECK dari migrasi 0004. Kunci yang spasinya sudah digabung tetap memenuhi CHECK lama.
ALTER TABLE invited_accounts DROP CONSTRAINT invited_accounts_account_key_check;
ALTER TABLE invited_accounts ADD CONSTRAINT invited_accounts_account_key_check CHECK (
    account_key <> ''
    AND account_key = btrim(account_key)
    AND account_key = lower(account_key)
    AND account_key NOT LIKE '@%'
);
