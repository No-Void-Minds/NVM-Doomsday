-- Kunci longgar untuk lapis kedua pencocokan: account_key tanpa titik dan garis bawah, jadi "Iben M.D." dan
-- "iben_md" sama-sama "ibenmd". Tidak unik, karena "fredi.praseptio" dan "fredi_praseptio" akun berbeda yang
-- kunci longgarnya sama. Kolom generated, jadi baris lama langsung terisi (backfill) dan baris baru tidak bisa
-- berbeda dari rumusnya. Rumus sama dengan LooseKey di Go dan looseAccount di frontend.
ALTER TABLE invited_accounts
    ADD COLUMN loose_key varchar(50) NOT NULL GENERATED ALWAYS AS (translate(account_key, '._', '')) STORED;

CREATE INDEX invited_accounts_loose_key_idx ON invited_accounts (loose_key);
