-- Tamu VIP baru ikut memilih size. CHECK lama (0010) memaksa size tamu NULL, jadi dilonggarkan: pendaftar utama
-- tetap wajib size, tamu boleh punya size atau tidak. Size tamu sengaja tidak NOT NULL di database, karena tamu
-- dari registrasi sebelum aturan ini tidak punya size dan harus tetap valid. Wajibnya dijaga validasi aplikasi
-- untuk registrasi baru. Nama constraint tetap sama supaya pesan dan test yang merujuknya tidak berubah.
ALTER TABLE attendees DROP CONSTRAINT attendees_primary_size;
ALTER TABLE attendees
    ADD CONSTRAINT attendees_primary_size CHECK (role <> 'primary' OR size IS NOT NULL);
