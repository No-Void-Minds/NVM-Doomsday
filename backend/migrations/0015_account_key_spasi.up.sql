-- Daftar undangan kini memakai nama tampilan TikTok ("NVM Pixar"), bukan @username. Kunci pencocokan
-- (NormalizeAccount di Go) sekarang juga menggabungkan spasi berurutan jadi satu. Index unik tetap di
-- account_key, kolom yang sudah dinormalisasi, jadi "NVM  Pixar" dan "nvm pixar" dianggap nama yang sama.
-- account_name tidak diubah: tetap seperti yang diketik tim, untuk ditampilkan.

-- Kunci lama sudah dipangkas, huruf kecil, dan tanpa @ di depan. Yang berubah hanya spasi di tengah.
-- Kalau dua nama lama jadi sama setelah spasinya digabung, migrasi berhenti dengan pesan yang jelas.
DO $$
DECLARE
    dup text;
BEGIN
    SELECT string_agg(account_name, ', ') INTO dup
    FROM (
        SELECT account_name,
               count(*) OVER (PARTITION BY regexp_replace(account_key, '\s+', ' ', 'g')) AS n
        FROM invited_accounts
    ) x
    WHERE n > 1;
    IF dup IS NOT NULL THEN
        RAISE EXCEPTION 'Nama undangan bentrok setelah spasi digabung: %. Ubah salah satunya dulu.', dup;
    END IF;
END $$;

UPDATE invited_accounts
SET account_key = regexp_replace(account_key, '\s+', ' ', 'g')
WHERE account_key <> regexp_replace(account_key, '\s+', ' ', 'g');

ALTER TABLE invited_accounts DROP CONSTRAINT invited_accounts_account_key_check;
ALTER TABLE invited_accounts ADD CONSTRAINT invited_accounts_account_key_check CHECK (
    account_key <> ''
    AND account_key = btrim(account_key)
    AND account_key = lower(account_key)
    AND account_key NOT LIKE '@%'
    AND account_key = regexp_replace(account_key, '\s+', ' ', 'g')
);
