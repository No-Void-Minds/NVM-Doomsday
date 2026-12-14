-- Admin bisa membuka kode registrasi untuk pendaftar. Terisi: kode tampil di cek kartu publik
-- (POST /api/registrations/check). NULL: tersamar, pendaftar memintanya lewat WhatsApp.
ALTER TABLE registrations ADD COLUMN code_released_at timestamptz;
