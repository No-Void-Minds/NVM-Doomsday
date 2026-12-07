-- name: ListInviteBatches :many
-- Jumlah nama aktif dan registrasi aktif per batch untuk halaman admin. Status buka atau tutup dihitung di Go
-- dari jam service, supaya bisa diuji tanpa bergantung waktu nyata.
SELECT
    b.id,
    b.name,
    b.link_code,
    b.opens_at,
    b.closes_at,
    b.created_at,
    (SELECT count(*) FROM invited_accounts i WHERE i.batch_id = b.id AND i.is_active) AS active_names,
    (SELECT count(*) FROM registrations r JOIN invited_accounts i ON i.id = r.invited_account_id
     WHERE i.batch_id = b.id AND r.status <> 'cancelled') AS active_registrations,
    (SELECT count(*) FROM attendees a JOIN registrations r ON r.id = a.registration_id
     JOIN invited_accounts i ON i.id = r.invited_account_id
     WHERE i.batch_id = b.id AND r.status = 'confirmed') AS confirmed_attendees
FROM invite_batches b
ORDER BY b.created_at, b.name;

-- name: GetInviteBatch :one
SELECT * FROM invite_batches WHERE id = @id;

-- name: GetInviteBatchByLinkCode :one
SELECT * FROM invite_batches WHERE link_code = @link_code;

-- name: ListBatchSchedules :many
-- Untuk status undangan tanpa kode batch: semua jadwal, dipilih di Go dengan jam service.
SELECT opens_at, closes_at FROM invite_batches;

-- name: GetInviteBatchByName :one
SELECT * FROM invite_batches WHERE lower(name) = lower(@name);

-- name: InsertInviteBatch :one
INSERT INTO invite_batches (name, opens_at, closes_at)
VALUES (@name, sqlc.narg(opens_at), sqlc.narg(closes_at))
RETURNING *;

-- name: UpdateInviteBatch :one
UPDATE invite_batches
SET name = @name, opens_at = sqlc.narg(opens_at), closes_at = sqlc.narg(closes_at), updated_at = now()
WHERE id = @id
RETURNING *;
