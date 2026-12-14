-- name: CountSummary :one
-- Ringkasan admin (FR-37). Baris 'waitlisted' lama (sebelum 0009) tidak dihitung di mana pun.
SELECT
    count(a.id) FILTER (WHERE r.status = 'confirmed') AS confirmed_attendees,
    count(DISTINCT r.id) FILTER (WHERE r.status = 'confirmed' AND r.type = 'solo') AS regular_registrations,
    count(DISTINCT r.id) FILTER (WHERE r.status = 'confirmed' AND r.type = 'vip') AS vip_registrations,
    count(DISTINCT r.id) FILTER (WHERE r.status = 'cancelled') AS cancelled_registrations
FROM registrations r
LEFT JOIN attendees a ON a.registration_id = r.id;

-- name: CountSizes :many
-- Jumlah size badan peserta terkonfirmasi (pendaftar utama dan tamu), untuk menyiapkan merchandise. Tamu dari
-- registrasi sebelum migrasi 0019 tidak punya size dan tidak dihitung.
SELECT a.size::text AS size, count(*) AS total
FROM attendees a
JOIN registrations r ON r.id = a.registration_id
WHERE a.size IS NOT NULL AND r.status = 'confirmed'
GROUP BY a.size;

-- name: ListExportRows :many
-- Urut waktu daftar. Di dalam satu registrasi, pendaftar utama (posisi 0) selalu di atas tamunya.
SELECT
    r.id AS registration_id,
    r.code,
    r.code_released_at,
    r.status,
    r.type,
    r.created_at,
    a.role,
    a.position,
    a.full_name,
    -- Tamu tanpa email dan nama akun (sejak migrasi 0014): sel export kosong.
    COALESCE(a.email, '')::text AS email,
    COALESCE(a.account_name, '')::text AS account_name,
    a.size,
    p.full_name AS primary_name,
    -- Kosong untuk registrasi dari sebelum migrasi 0012.
    COALESCE(b.name, '')::text AS batch_name,
    -- Kosong untuk registrasi dari sebelum migrasi 0020.
    COALESCE(r.phone, '')::text AS phone,
    COALESCE(r.tiktok_username, '')::text AS tiktok_username
FROM registrations r
JOIN attendees a ON a.registration_id = r.id
JOIN attendees p ON p.registration_id = r.id AND p.position = 0
LEFT JOIN invite_batches b ON b.id = r.batch_id
ORDER BY
    r.created_at,
    r.id,
    a.position;
