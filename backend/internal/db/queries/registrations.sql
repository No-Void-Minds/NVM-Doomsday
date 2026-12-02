-- name: GetRegistrationByIdempotencyKey :one
SELECT * FROM registrations WHERE idempotency_key = @idempotency_key;

-- name: GetRegistrationByCode :one
SELECT * FROM registrations WHERE code = @code;

-- name: FindActiveEmails :many
-- Dipakai sebelum insert untuk menunjuk baris mana yang emailnya sudah terdaftar (FR-15).
-- Index unik attendees_email_active_key tetap jadi penjaga terakhir.
SELECT email FROM attendees WHERE is_active AND email = ANY(@emails::text[]);

-- name: InsertRegistration :one
-- Waktu memakai clock_timestamp(), bukan now(). now() adalah waktu transaksi dimulai, padahal
-- urutan sebenarnya ditentukan saat kunci acara didapat. Dengan clock_timestamp(), urutan created_at
-- sama dengan urutan pendaftaran diproses, jadi nomor daftar tunggu tidak bergeser setelah ditampilkan.
INSERT INTO registrations (code, type, status, idempotency_key, vip_account_id, consent_at, created_at, status_changed_at)
VALUES (@code, @type, @status, @idempotency_key, @vip_account_id, clock_timestamp(), clock_timestamp(), clock_timestamp())
RETURNING *;

-- name: InsertAttendee :exec
-- address dan size hanya untuk pendaftar utama, NULL untuk tamu (CHECK attendees_primary_address_size).
INSERT INTO attendees (registration_id, role, position, full_name, email, account_name, address, size)
VALUES (@registration_id, @role, @position, @full_name, @email, @account_name, sqlc.narg(address), sqlc.narg(size));

-- name: ListAttendees :many
SELECT * FROM attendees WHERE registration_id = @registration_id ORDER BY position;

-- name: WaitlistPosition :one
SELECT count(*) FROM registrations w
WHERE w.status = 'waitlisted'
  AND (w.created_at, w.id) <= (SELECT r.created_at, r.id FROM registrations r WHERE r.id = @id);

-- name: UpdateRegistrationStatus :one
-- status_changed_at dan attendees.is_active diperbarui oleh trigger di migrasi 0002.
UPDATE registrations SET status = @status WHERE code = @code RETURNING *;

-- name: UpdateAttendee :one
UPDATE attendees
SET full_name = @full_name, email = @email, account_name = @account_name,
    address = sqlc.narg(address), size = sqlc.narg(size)
WHERE registration_id = (SELECT id FROM registrations WHERE code = @code)
  AND position = @position
RETURNING *;
-- name: FirstWaitlisted :one
-- Ditampilkan CLI setelah pembatalan, supaya admin tahu rombongan mana yang dihubungi berikutnya.
SELECT r.code, count(a.id) AS attendees
FROM registrations r
JOIN attendees a ON a.registration_id = r.id
WHERE r.status = 'waitlisted'
GROUP BY r.id, r.code, r.created_at
ORDER BY r.created_at, r.id
LIMIT 1;

-- name: LookupRegistration :one
-- Lihat kartu dari perangkat lain. Satu query yang sama untuk cocok dan tidak cocok, termasuk nama peserta
-- dan nomor daftar tunggu, supaya waktu respons tidak membocorkan email mana yang terdaftar.
-- Email aktif unik (attendees_email_active_key), jadi paling banyak satu baris. Nama akun dicocokkan di Go
-- dengan NormalizeAccount, sama seperti saat mendaftar.
SELECT
    r.code,
    r.type,
    r.status,
    p.account_name,
    (SELECT array_agg(x.full_name ORDER BY x.position) FROM attendees x WHERE x.registration_id = r.id)::text[] AS names,
    (SELECT count(*) FROM registrations w
     WHERE w.status = 'waitlisted' AND (w.created_at, w.id) <= (r.created_at, r.id)) AS waitlist_position
FROM attendees p
JOIN registrations r ON r.id = p.registration_id
WHERE p.email = @email AND p.position = 0 AND p.is_active AND r.status <> 'cancelled';
