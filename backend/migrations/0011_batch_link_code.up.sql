-- Kode link per batch: https://letter.novoidminds.com/?b={kode}. Amplop memakai kode ini untuk tahu apakah
-- undangan batch itu sedang terbuka.
--
-- Kode dibuat di database (default kolom), jadi batch lama, batch baru dari API atau CLI, dan data uji yang
-- ditulis langsung lewat SQL semuanya otomatis punya kode. Alfabetnya sama dengan kode registrasi
-- (registration.codeAlphabet): tanpa O, I, L, 0, 1 karena mudah tertukar saat dibaca.
CREATE FUNCTION invite_batch_link_code() RETURNS varchar
    LANGUAGE sql VOLATILE
    RETURN (
        SELECT string_agg(substr('ABCDEFGHJKMNPQRSTUVWXYZ23456789', 1 + floor(random() * 31)::int, 1), '')
        FROM generate_series(1, 8)
    );

-- Default dipasang sebelum NOT NULL: ADD COLUMN dengan default volatile mengisi setiap baris lama dengan
-- kode masing-masing.
ALTER TABLE invite_batches
    ADD COLUMN link_code varchar(16) NOT NULL DEFAULT invite_batch_link_code()
        CONSTRAINT invite_batches_link_code_format CHECK (link_code ~ '^[A-HJKMNP-Z2-9]{8}$');

ALTER TABLE invite_batches ADD CONSTRAINT invite_batches_link_code_key UNIQUE (link_code);
