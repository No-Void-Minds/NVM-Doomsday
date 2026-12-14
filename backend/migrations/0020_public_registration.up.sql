-- Pendaftaran dibuka untuk umum: siapa pun boleh daftar Regular. Nama di daftar VIP (invited_accounts) tetap
-- menjadi VIP dan boleh membawa tamu. invited_account_id hanya terisi kalau username cocok dengan satu nama di
-- daftar; username di luar daftar atau ambigu tersimpan NULL.
ALTER TABLE registrations DROP CONSTRAINT registrations_invited_account_required;

-- phone: format 628..., 9 sampai 13 digit setelah 62 (dinormalisasi aplikasi dari 08..., 628..., +628...).
-- tiktok_username: isian setelah CleanAccount. tiktok_key: NormalizeAccount, untuk mencegah daftar ganda.
-- Semua nullable: registrasi lama tidak punya No HP. Wajibnya dijaga validasi aplikasi untuk registrasi baru.
ALTER TABLE registrations
    ADD COLUMN phone varchar(15) CHECK (phone ~ '^62[0-9]{9,13}$'),
    ADD COLUMN tiktok_username varchar(50) CHECK (tiktok_username <> ''),
    ADD COLUMN tiktok_key varchar(50) CHECK (tiktok_key <> '');

-- Registrasi lama: nama akun pendaftar utama dan kunci nama undangannya. Kunci unik per registrasi aktif karena
-- registrations_invited_account_active_key, jadi index unik di bawah langsung valid.
UPDATE registrations r SET
    tiktok_username = a.account_name,
    tiktok_key = ia.account_key
FROM attendees a, invited_accounts ia
WHERE a.registration_id = r.id AND a.position = 0 AND ia.id = r.invited_account_id;

-- Cegah daftar ganda dengan username TikTok yang sama selama registrasinya belum batal. Email sudah dijaga
-- attendees_email_active_key (0002): email disimpan huruf kecil dan is_active mengikuti status registrasi.
CREATE UNIQUE INDEX registrations_tiktok_key_active_key ON registrations (tiktok_key) WHERE status <> 'cancelled';
