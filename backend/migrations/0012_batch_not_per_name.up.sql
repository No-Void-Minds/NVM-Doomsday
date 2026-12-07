-- Batch tidak lagi menempel di nama. Batch hanya jadwal buka-tutup dan link undangan: semua nama aktif boleh
-- mendaftar selama ada batch yang sedang terbuka. Aturannya dicek di Go dengan jam service.
--
-- DROP COLUMN ikut menghapus FK dan index invited_accounts_batch_id_idx.
ALTER TABLE invited_accounts DROP COLUMN batch_id;

-- Batch yang sedang terbuka saat registrasi dibuat, hanya untuk statistik dan ekspor. Registrasi lama NULL.
ALTER TABLE registrations ADD COLUMN batch_id uuid REFERENCES invite_batches (id);
CREATE INDEX registrations_batch_id_idx ON registrations (batch_id);
