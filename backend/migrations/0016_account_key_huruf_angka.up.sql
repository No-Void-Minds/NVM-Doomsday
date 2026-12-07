-- Kunci pencocokan daftar undangan diganti (NormalizeAccount di Go): huruf kotak dan bulat hitam ke A sampai Z,
-- Unicode NFKC, huruf kecil, lalu hanya huruf, angka, titik, dan garis bawah. "AREZ  store°" dan "𝓐𝓡𝓔𝓩 store"
-- jadi "arezstore". Titik dan garis bawah dipertahankan karena bagian dari @username TikTok: "fredi.praseptio" dan
-- "fredi_praseptio" tetap dua kunci, "frandeh_" tidak sama dengan "Frandeh". Index unik invited_accounts_account_key_key tetap di account_key, jadi unik per kunci baru.
-- account_name tidak diubah: tetap seperti yang diketik tim, untuk ditampilkan.
--
-- Kunci lama dihitung ulang dari account_name dengan rumus yang sama di SQL. Nama lama berasal dari @username
-- TikTok (huruf, angka, titik, garis bawah), dan untuk huruf ASCII hasilnya persis sama dengan Go.
-- Kalau dua nama lama menghasilkan kunci yang sama, migrasi berhenti dan menyebut nama-namanya, supaya tim
-- memilih sendiri mana yang dipakai. Tidak ada nama yang digabung diam-diam.
DO $$
DECLARE
    dup text;
BEGIN
    SELECT string_agg(names, '; ') INTO dup
    FROM (
        SELECT string_agg(account_name, ', ' ORDER BY account_name) AS names
        FROM invited_accounts
        GROUP BY regexp_replace(lower(normalize(translate(account_name, '🅐🅑🅒🅓🅔🅕🅖🅗🅘🅙🅚🅛🅜🅝🅞🅟🅠🅡🅢🅣🅤🅥🅦🅧🅨🅩🅰🅱🅲🅳🅴🅵🅶🅷🅸🅹🅺🅻🅼🅽🅾🅿🆀🆁🆂🆃🆄🆅🆆🆇🆈🆉', 'ABCDEFGHIJKLMNOPQRSTUVWXYZABCDEFGHIJKLMNOPQRSTUVWXYZ'), NFKC)), '[^[:alnum:]._]', '', 'g')
        HAVING count(*) > 1
    ) x;
    IF dup IS NOT NULL THEN
        RAISE EXCEPTION 'Nama undangan bentrok dengan kunci baru: %. Ubah atau hapus salah satunya dulu.', dup;
    END IF;
    IF EXISTS (SELECT 1 FROM invited_accounts WHERE regexp_replace(lower(normalize(translate(account_name, '🅐🅑🅒🅓🅔🅕🅖🅗🅘🅙🅚🅛🅜🅝🅞🅟🅠🅡🅢🅣🅤🅥🅦🅧🅨🅩🅰🅱🅲🅳🅴🅵🅶🅷🅸🅹🅺🅻🅼🅽🅾🅿🆀🆁🆂🆃🆄🆅🆆🆇🆈🆉', 'ABCDEFGHIJKLMNOPQRSTUVWXYZABCDEFGHIJKLMNOPQRSTUVWXYZ'), NFKC)), '[^[:alnum:]._]', '', 'g') = '') THEN
        RAISE EXCEPTION 'Ada nama undangan tanpa huruf atau angka, kunci barunya kosong.';
    END IF;
END $$;

ALTER TABLE invited_accounts DROP CONSTRAINT invited_accounts_account_key_check;

UPDATE invited_accounts SET account_key = regexp_replace(lower(normalize(translate(account_name, '🅐🅑🅒🅓🅔🅕🅖🅗🅘🅙🅚🅛🅜🅝🅞🅟🅠🅡🅢🅣🅤🅥🅦🅧🅨🅩🅰🅱🅲🅳🅴🅵🅶🅷🅸🅹🅺🅻🅼🅽🅾🅿🆀🆁🆂🆃🆄🆅🆆🆇🆈🆉', 'ABCDEFGHIJKLMNOPQRSTUVWXYZABCDEFGHIJKLMNOPQRSTUVWXYZ'), NFKC)), '[^[:alnum:]._]', '', 'g');

-- Jaring untuk jalur selain aplikasi (input manual): kunci huruf kecil, tanpa spasi, @, atau simbol ASCII lain
-- selain titik dan garis bawah. Huruf non-ASCII tidak dicek di sini, karena kelas karakter Postgres bergantung pada
-- locale.
ALTER TABLE invited_accounts ADD CONSTRAINT invited_accounts_account_key_check CHECK (
    account_key <> ''
    AND account_key = lower(account_key)
    AND account_key !~ '[ -,\-/:-@\[-^`{-~]'
);
