-- Alamat pengiriman merchandise dan size badan, hanya untuk pendaftar utama (Regular maupun VIP).
CREATE TYPE clothing_size AS ENUM ('S', 'M', 'L', 'XL', 'XXL');

ALTER TABLE attendees
    ADD COLUMN address text CHECK (address IS NULL OR (btrim(address) <> '' AND char_length(address) <= 300)),
    ADD COLUMN size clothing_size;

-- Pendaftar utama wajib punya keduanya, tamu tidak boleh punya satu pun. Ditulis per peran, karena bentuk
-- (role = 'primary') = (address IS NOT NULL AND size IS NOT NULL) masih mengizinkan tamu dengan size saja.
-- NOT VALID karena pendaftar sebelum Sprint 13 tidak punya alamat dan size, jadi baris lama tidak dicek saat migrasi. Tapi setiap UPDATE baris lama tetap dicek,
-- termasuk UPDATE is_active dari trigger saat cancel atau promote. Registrasi lama tanpa alamat harus dilengkapi
-- dulu lewat rename --address --size sebelum statusnya bisa diubah.
ALTER TABLE attendees
    ADD CONSTRAINT attendees_primary_address_size
    CHECK (CASE WHEN role = 'primary' THEN address IS NOT NULL AND size IS NOT NULL
                ELSE address IS NULL AND size IS NULL END) NOT VALID;
