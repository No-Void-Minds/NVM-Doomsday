-- Kembali ke batch per nama (0010): semua nama masuk batch yang paling awal dibuat, atau "Batch 1" baru
-- (tanpa jadwal) kalau belum ada batch sama sekali. Tanpa nama, tidak ada batch yang dibuat.
ALTER TABLE registrations DROP COLUMN batch_id;

INSERT INTO invite_batches (name)
SELECT 'Batch 1'
WHERE NOT EXISTS (SELECT 1 FROM invite_batches) AND EXISTS (SELECT 1 FROM invited_accounts);

ALTER TABLE invited_accounts ADD COLUMN batch_id uuid REFERENCES invite_batches (id);
UPDATE invited_accounts
SET batch_id = (SELECT id FROM invite_batches ORDER BY created_at, id LIMIT 1);
ALTER TABLE invited_accounts ALTER COLUMN batch_id SET NOT NULL;
CREATE INDEX invited_accounts_batch_id_idx ON invited_accounts (batch_id);
