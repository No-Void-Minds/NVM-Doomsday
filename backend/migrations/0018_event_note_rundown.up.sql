-- Catatan acara yang bisa diubah admin, tampil di kartu acara dengan label "Bonus". NULL berarti barisnya tidak
-- tampil. String kosong dan spasi di tepi ditolak, supaya "kosong" hanya punya satu bentuk.
ALTER TABLE event_config
    ADD COLUMN event_note varchar(160) CHECK (event_note IS NULL OR (event_note <> '' AND event_note = btrim(event_note)));

UPDATE event_config SET event_note = 'Free food & beverage for the first 100 people' WHERE id = 1;

-- Rundown halaman undangan, diedit admin. sort_order unik 1 sampai 12, jadi database sendiri menjamin paling banyak
-- 12 baris. Index unik parsial menjamin paling banyak satu baris highlight. Admin menyimpan seluruh rundown
-- sekaligus dalam satu transaksi (hapus lalu isi ulang), jadi urutan baru tidak bentrok dengan urutan lama.
CREATE TABLE rundown_items (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sort_order smallint NOT NULL UNIQUE CHECK (sort_order BETWEEN 1 AND 12),
    time_label varchar(40) NOT NULL CHECK (time_label <> '' AND time_label = btrim(time_label)),
    title      varchar(120) NOT NULL CHECK (title <> '' AND title = btrim(title)),
    highlight  boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX rundown_items_one_highlight ON rundown_items (highlight) WHERE highlight;

-- Backend dan CLI login sebagai doomsday_app. DELETE perlu untuk simpan ulang seluruh rundown.
GRANT SELECT, INSERT, UPDATE, DELETE ON rundown_items TO doomsday_app;

INSERT INTO rundown_items (sort_order, time_label, title, highlight) VALUES
    (1, '15.00 - 18.00 WIB', 'Ticket exchange and get the special package Doomsday Collection', false),
    (2, '16.00 WIB', 'Enjoy the Fashion Showcase', false),
    (3, '18.00 WIB', 'Witness Avengers: Doomsday', true);
