-- name: GetRegistrationByIdempotencyKey :one
SELECT * FROM registrations WHERE idempotency_key = @idempotency_key;

-- name: GetRegistrationByCode :one
SELECT * FROM registrations WHERE code = @code;

-- name: FindActiveEmails :many
-- Dipakai sebelum insert untuk menunjuk baris mana yang emailnya sudah terdaftar (FR-15).
-- Index unik attendees_email_active_key tetap jadi penjaga terakhir.
SELECT email::text AS email FROM attendees WHERE is_active AND email = ANY(@emails::text[]);

-- name: InsertRegistration :one
-- Tanpa batas kursi: registrasi baru selalu confirmed. Waktu memakai clock_timestamp(), bukan now(), supaya
-- urutan created_at sama dengan urutan pendaftaran diproses di bawah kunci acara (dipakai urutan ekspor).
INSERT INTO registrations (code, type, status, idempotency_key, invited_account_id, batch_id, consent_at, created_at, status_changed_at)
VALUES (@code, @type, 'confirmed', @idempotency_key, @invited_account_id, @batch_id, clock_timestamp(), clock_timestamp(), clock_timestamp())
RETURNING *;

-- name: InsertAttendee :exec
-- size wajib untuk pendaftar utama (CHECK attendees_primary_size), NULL untuk tamu lama. Email dan nama akun
-- tamu NULL sejak migrasi 0014.
INSERT INTO attendees (registration_id, role, position, full_name, email, account_name, size)
VALUES (@registration_id, @role, @position, @full_name, @email, @account_name, sqlc.narg(size));

-- name: ListAttendees :many
SELECT * FROM attendees WHERE registration_id = @registration_id ORDER BY position;

-- name: UpdateRegistrationStatus :one
-- status_changed_at dan attendees.is_active diperbarui oleh trigger di migrasi 0002.
UPDATE registrations SET status = @status WHERE code = @code RETURNING *;

-- name: UpdateAttendee :one
UPDATE attendees
SET full_name = @full_name, email = @email, account_name = @account_name,
    size = sqlc.narg(size)
WHERE registration_id = (SELECT id FROM registrations WHERE code = @code)
  AND position = @position
RETURNING *;
-- name: LookupRegistration :one
-- Lihat kartu dari perangkat lain. Satu query yang sama untuk cocok dan tidak cocok, termasuk nama peserta
-- supaya waktu respons tidak membocorkan email mana yang terdaftar.
-- Email aktif unik (attendees_email_active_key), jadi paling banyak satu baris. Nama akun dicocokkan di Go
-- dengan NormalizeAccount, sama seperti saat mendaftar.
SELECT
    r.code,
    r.type,
    r.status,
    -- Pendaftar utama selalu punya nama akun (CHECK attendees_primary_email_account).
    COALESCE(p.account_name, '')::text AS account_name,
    (SELECT array_agg(x.full_name ORDER BY x.position) FROM attendees x WHERE x.registration_id = r.id)::text[] AS names
FROM attendees p
JOIN registrations r ON r.id = p.registration_id
WHERE p.email = @email::text AND p.position = 0 AND p.is_active AND r.status <> 'cancelled';
