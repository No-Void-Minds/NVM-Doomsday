-- name: ListRundownItems :many
SELECT * FROM rundown_items ORDER BY sort_order;

-- name: DeleteRundownItems :exec
DELETE FROM rundown_items;

-- name: InsertRundownItem :exec
INSERT INTO rundown_items (sort_order, time_label, title, highlight)
VALUES (@sort_order, @time_label, @title, @highlight);
