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
-- invited_account_id hanya terisi untuk VIP sejak pendaftaran dibuka untuk umum (migrasi 0020).
INSERT INTO registrations (code, type, status, idempotency_key, invited_account_id, batch_id, phone, tiktok_username, tiktok_key, consent_at, created_at, status_changed_at)
VALUES (@code, @type, 'confirmed', @idempotency_key, @invited_account_id, @batch_id, @phone, @tiktok_username, @tiktok_key, clock_timestamp(), clock_timestamp(), clock_timestamp())
RETURNING *;

-- name: TiktokKeyTaken :one
-- Dicek sebelum insert di bawah kunci event. Index unik registrations_tiktok_key_active_key tetap penjaga terakhir.
SELECT EXISTS (SELECT 1 FROM registrations WHERE tiktok_key = @tiktok_key AND status <> 'cancelled');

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
-- name: UpdateRegistrationTiktok :exec
-- Dipanggil CLI rename saat nama akun pendaftar utama diganti, supaya kunci anti pendaftaran ganda ikut berubah.
UPDATE registrations SET tiktok_username = @tiktok_username, tiktok_key = @tiktok_key WHERE code = @code;

-- name: SetCodeReleased :execrows
-- Buka kode untuk cek kartu publik. Waktu pertama dibuka dipertahankan kalau diklik ulang.
UPDATE registrations SET code_released_at = COALESCE(code_released_at, now()) WHERE id = @id;

-- name: ClearCodeReleased :execrows
UPDATE registrations SET code_released_at = NULL WHERE id = @id;

-- name: FindRegistrationForCheck :one
-- Cek kartu publik: email pendaftar utama dan kunci username TikTok harus cocok pada registrasi yang belum batal.
-- Email aktif unik (attendees_email_active_key), jadi paling banyak satu baris.
SELECT r.id, r.code, r.type, r.status, r.code_released_at
FROM registrations r
JOIN attendees p ON p.registration_id = r.id AND p.position = 0
WHERE p.email = @email::text AND r.tiktok_key = @tiktok_key::text AND r.status <> 'cancelled';
