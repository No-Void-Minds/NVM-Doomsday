-- Alamat kembali sebagai kolom opsional, tanpa CHECK yang mewajibkannya, karena baris yang dibuat sejak 0010
-- tidak punya alamat. Aturan size per peran tetap, ditambah tamu tidak boleh punya alamat seperti sebelumnya.
ALTER TABLE attendees DROP CONSTRAINT attendees_primary_size;
ALTER TABLE attendees
    ADD COLUMN address text CHECK (address IS NULL OR (btrim(address) <> '' AND char_length(address) <= 300));
ALTER TABLE attendees
    ADD CONSTRAINT attendees_primary_address_size
    CHECK (CASE WHEN role = 'primary' THEN size IS NOT NULL ELSE address IS NULL AND size IS NULL END);

DROP INDEX invited_accounts_batch_id_idx;
ALTER TABLE invited_accounts DROP COLUMN batch_id;
DROP TABLE invite_batches;
