-- Kembali ke aturan 0010: tamu tanpa size. Size tamu yang sudah tersimpan ikut dihapus supaya CHECK lama bisa
-- dipasang lagi.
UPDATE attendees SET size = NULL WHERE role <> 'primary';
ALTER TABLE attendees DROP CONSTRAINT attendees_primary_size;
ALTER TABLE attendees
    ADD CONSTRAINT attendees_primary_size CHECK (CASE WHEN role = 'primary' THEN size IS NOT NULL ELSE size IS NULL END);
