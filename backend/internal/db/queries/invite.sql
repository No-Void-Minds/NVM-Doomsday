-- name: FindInvitedAccount :one
-- Nama nonaktif dianggap tidak diundang. used = true kalau nama ini sudah dipakai registrasi yang belum batal.
SELECT
    i.id,
    i.tier,
    EXISTS (
        SELECT 1 FROM registrations r
        WHERE r.invited_account_id = i.id AND r.status <> 'cancelled'
    ) AS used
FROM invited_accounts i
WHERE i.account_key = @account_key AND i.is_active;

-- name: ListInvitedAccounts :many
-- Index unik parsial menjamin paling banyak satu registrasi aktif per nama, jadi LEFT JOIN ini tidak
-- menggandakan baris. Kode kosong berarti nama belum dipakai.
SELECT
    i.id,
    i.account_name,
    i.tier,
    i.is_active,
    i.created_at,
    COALESCE(r.code, '')::text AS registration_code
FROM invited_accounts i
LEFT JOIN registrations r ON r.invited_account_id = i.id AND r.status <> 'cancelled'
ORDER BY i.tier, i.is_active DESC, i.account_key;

-- name: GetInvitedAccountByKey :one
SELECT * FROM invited_accounts WHERE account_key = @account_key;

-- name: InsertInvitedAccount :one
-- Kalau nama yang sama masuk bersamaan dari jalur lain, baris kedua dilewati dan tidak ada baris yang kembali.
INSERT INTO invited_accounts (account_name, account_key, tier)
VALUES (@account_name, @account_key, @tier)
ON CONFLICT (account_key) DO NOTHING
RETURNING *;

-- name: SetInvitedAccountActive :one
UPDATE invited_accounts SET is_active = @is_active, updated_at = now()
WHERE id = @id
RETURNING *;

-- name: MoveInvitedAccount :one
-- Ditolak (tidak ada baris kembali) kalau nama sedang dipakai registrasi aktif: tipe registrasi itu sudah
-- terkunci saat mendaftar, dan memindah namanya akan membuat daftar dan registrasi tidak cocok lagi.
UPDATE invited_accounts i SET tier = @tier, updated_at = now()
WHERE i.id = @id
  AND NOT EXISTS (
      SELECT 1 FROM registrations r WHERE r.invited_account_id = i.id AND r.status <> 'cancelled'
  )
RETURNING *;

-- name: GetInvitedAccount :one
SELECT * FROM invited_accounts WHERE id = @id;
