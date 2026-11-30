-- Alamat lengkap bioskop untuk lembar spesifikasi. NULL sampai booking studio pasti, ditampilkan "Menyusul".
ALTER TABLE event_config
    ADD COLUMN address text CHECK (address IS NULL OR btrim(address) <> '');
