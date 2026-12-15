-- name: SearchCheckin :many
-- Cari untuk check-in: potongan kode (tanpa awalan NVM-DD- pun cocok) atau potongan nama pendaftar maupun tamu.
-- Pola LIKE sudah di-escape di Go. Registrasi batal ikut tampil (ditandai di layar), diurutkan paling bawah.
SELECT r.id, r.code, r.type, r.status, r.checked_in_at
FROM registrations r
WHERE r.code LIKE @code_pattern::text
   OR EXISTS (
       SELECT 1 FROM attendees a
       WHERE a.registration_id = r.id AND lower(a.full_name) LIKE @name_pattern::text
   )
ORDER BY r.status = 'cancelled', r.created_at
LIMIT 20;

-- name: ListAttendeesOf :many
-- Peserta beberapa registrasi sekaligus, pendaftar utama di atas tamunya.
SELECT registration_id, position, full_name, size
FROM attendees
WHERE registration_id = ANY(@ids::uuid[])
ORDER BY registration_id, position;

-- name: CheckIn :one
-- Idempoten: kalau sudah check-in (misalnya dua admin menekan bersamaan), waktu pertama dipertahankan dan
-- already bernilai true. FOR UPDATE membuat permintaan kedua menunggu lalu membaca waktu yang sudah tersimpan.
-- Registrasi batal tidak menghasilkan baris.
WITH prev AS (
    SELECT x.id, x.checked_in_at FROM registrations x WHERE x.id = @id AND x.status <> 'cancelled' FOR UPDATE
)
UPDATE registrations r
SET checked_in_at = COALESCE(prev.checked_in_at, now())
FROM prev
WHERE r.id = prev.id
RETURNING r.checked_in_at, (prev.checked_in_at IS NOT NULL)::boolean AS already;

-- name: UndoCheckIn :execrows
UPDATE registrations SET checked_in_at = NULL WHERE id = @id;

-- name: GetRegistrationStatus :one
SELECT status FROM registrations WHERE id = @id;

-- name: CountCheckin :one
-- Per orang (pendaftar dan tamu), hanya registrasi yang tidak batal.
SELECT
    count(a.id) AS total_attendees,
    count(a.id) FILTER (WHERE r.checked_in_at IS NOT NULL) AS checked_in_attendees
FROM registrations r
JOIN attendees a ON a.registration_id = r.id
WHERE r.status <> 'cancelled';
