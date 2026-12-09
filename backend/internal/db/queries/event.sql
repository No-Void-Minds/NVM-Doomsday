-- name: GetEvent :one
SELECT * FROM event_config WHERE id = 1;

-- name: LockEvent :one
-- Dipanggil di awal transaksi pendaftaran. Mengunci baris acara sehingga pendaftaran diproses satu per satu,
-- dan cek nama undangan yang sudah dipakai tidak bisa balapan (NFR-06).
SELECT max_guests_vip, is_open FROM event_config WHERE id = 1 FOR UPDATE;

-- name: UpdateEvent :one
UPDATE event_config SET
    title = @title,
    film_title = @film_title,
    cinema_name = @cinema_name,
    address = @address,
    city = @city,
    studio = @studio,
    gather_at = @gather_at,
    show_at = @show_at,
    exchange_at = @exchange_at,
    exchange_until = @exchange_until,
    show_until = @show_until,
    map_url = @map_url,
    max_guests_vip = @max_guests_vip,
    is_open = @is_open,
    updated_at = now()
WHERE id = 1
RETURNING *;

-- name: UpdateEventNote :one
UPDATE event_config SET event_note = @event_note, updated_at = now()
WHERE id = 1
RETURNING *;

-- name: UpdateEventDetails :one
UPDATE event_config SET
    cinema_name = @cinema_name,
    address = @address,
    map_url = @map_url,
    show_at = @show_at,
    show_until = @show_until,
    exchange_at = @exchange_at,
    exchange_until = @exchange_until,
    event_note = @event_note,
    updated_at = now()
WHERE id = 1
RETURNING *;
