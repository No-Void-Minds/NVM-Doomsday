# NVM Doomsday

Halaman undangan nonton bareng Avengers: Doomsday untuk undangan No Void Minds. Pengunjung mengisi nama akun, lalu sistem mencocokkannya dengan daftar undangan yang dikelola admin. Nama di daftar Regular dapat formulir Regular, nama di daftar VIP dapat formulir VIP (boleh membawa tamu sesuai `max_guests_vip`, 1 sampai 3). Nama di luar kedua daftar tidak bisa mendaftar. Setelah terdaftar, pengunjung menerima kode dan kartu akses yang bisa disimpan sebagai gambar.

Situs: https://letter.novoidminds.com

## Fitur

- Pendaftaran dua langkah: cek nama akun, lalu formulir VIP atau Regular. Di database dan API tipe Regular tetap bernilai `solo`.
- Pendaftar utama (Regular maupun VIP) memilih size badan untuk sample yang dibagikan saat tukar tiket. Tamu tidak. Alamat tidak lagi diminta.
- Hanya nama aktif di daftar undangan (Regular atau VIP) yang bisa mendaftar, dan hanya selama ada batch yang terbuka. Satu nama hanya ada di satu daftar, dan hanya bisa dipakai satu registrasi aktif. Pemiliknya bisa membuka kartunya lagi dengan email waktu mendaftar.
- Tanpa batas kursi dan tanpa daftar tunggu: setiap registrasi baru langsung terkonfirmasi.
- Kartu akses yang bisa dibagikan atau diunduh sebagai PNG.
- Halaman admin: ringkasan peserta per batch dan jumlah size badan, ekspor Excel, batch undangan dengan jadwal buka dan tutup, dan dua daftar undangan (Regular dan VIP) dengan tambah, cari, nonaktifkan, dan pindah daftar.
- CLI admin untuk konfigurasi acara, cancel, rename, dan daftar undangan.

## Teknologi

| Bagian | Stack |
|---|---|
| Backend | Go 1.27, Gin, pgx v5, sqlc, golang-migrate, excelize |
| Frontend | Vue 3, TypeScript, Vite, Tailwind CSS v4 |
| Database | PostgreSQL 18 |
| Deploy | Docker Compose (backend distroless, frontend Nginx), Cloudflare Tunnel |
| Test | go test (unit, integration, race), staticcheck, Vitest, Playwright, axe-core |

## Data acara dan pendaftar

Field acara (`event_config`, diubah lewat `doomsday-admin event set <field> <nilai>`, nilai `-` mengosongkan field opsional, jam dalam WIB `"YYYY-MM-DD HH:MM"`):

| Field | Isi |
|---|---|
| `title`, `film_title` | Judul acara dan film, wajib |
| `cinema_name`, `address`, `city`, `studio`, `map_url` | Lokasi. Kosong tampil "SOON". `studio` dan `city` tidak tampil di kartu acara |
| `gather_at`, `show_at` | Jam kumpul dan jam mulai acara. Jam kumpul tidak boleh setelah jam mulai, dan tidak tampil di halaman |
| `show_until` | Akhir acara. Kartu acara menampilkan Waktu "18.00 - 23.00 WIB", kartu akses dan rundown ikut. Harus setelah `show_at` dan tidak boleh ada tanpa `show_at`. Untuk mengosongkan `show_at`, kosongkan `show_until` dulu |
| `exchange_at`, `exchange_until` | Mulai dan akhir jadwal tukar tiket. Dipakai juga di FAQ "Jam berapa harus datang?" dan rundown. Mulai tidak boleh setelah jam tayang, akhir harus setelah mulai dan tidak boleh ada tanpa mulai. Untuk mengosongkan, kosongkan `exchange_until` dulu |
| `max_guests_vip`, `is_open` | Batas tamu VIP (1 sampai 3), pendaftaran dibuka |

Tidak ada field kapasitas: batas kursi dihapus di migrasi 0009.

Data per peserta: nama lengkap, email, nama akun. Pendaftar utama juga menyimpan size badan (S, M, L, XL, XXL). Alamat dihapus di migrasi 0010. Field `address` dari klien lama diabaikan, tidak disimpan. Kartu akses tidak menampilkan size karena sering dibagikan. Rename lewat CLI: `doomsday-admin rename <kode> 0 --size M`.

## Daftar undangan

Admin mengelola dua daftar nama akun lewat halaman admin atau CLI: Regular dan VIP. Satu nama hanya boleh ada di satu daftar. Nama di luar kedua daftar, atau yang dinonaktifkan, ditolak saat cek nama akun dengan pesan "Nama akun ini belum ada di daftar undangan. Hubungi admin NVM." Tipe registrasi ditentukan server dari daftar nama itu saat mendaftar.

```bash
doomsday-admin invite list [--tier regular|vip]
doomsday-admin invite add --tier regular budi @sari       # --tier wajib
doomsday-admin invite off budi                            # registrasi yang sudah memakainya tetap berlaku
doomsday-admin invite on budi
doomsday-admin invite move budi --tier vip                # ditolak kalau nama sedang dipakai registrasi aktif
doomsday-admin vip list|add|off|on ...                    # alias lama, sama dengan --tier vip
```

### Batch undangan

Batch (`invite_batches`: nama, `opens_at`, `closes_at`, timestamptz, kode link) hanya jadwal buka-tutup dan link undangan, tidak menempel di nama (migrasi 0012). Semua nama aktif di daftar Regular dan VIP bisa mendaftar selama ada batch yang terbuka, batch mana pun (`opens_at <= sekarang <= akhir menit closes_at`), dan acara `is_open`. Jam diisi dalam WIB per menit, dan jam tutup berlaku sampai akhir menitnya (23.59 berarti sampai 23.59.59). Batch tanpa jadwal dianggap belum buka.

| Keadaan | Kode | Pesan di kolom nama akun |
|---|---|---|
| Tidak ada yang terbuka, ada yang akan buka | `invite_not_open` (403) | Konfirmasi dibuka lagi Jumat, 18 Desember 2026 pukul 19.00 WIB. (batch terdekat) |
| Tidak ada lagi yang akan buka | `invite_expired` (403) | Batas konfirmasi sudah lewat (Jumat, 18 Desember 2026 pukul 19.00 WIB). Hubungi admin NVM. (tutup paling akhir) |
| Belum ada batch berjadwal | `invite_not_open` (403) | Konfirmasi belum dibuka. Hubungi admin NVM untuk jadwalnya. |

Nama yang sudah terdaftar tetap dibalas `account_taken`, jadi "Lihat kartu saya" jalan kapan pun. Jadwal dicek lagi saat registrasi dikirim, di dalam lock yang sama dengan cek nama. `account-check` membalas `closes_at` dari batch terbuka yang tutup paling akhir, dan langkah 2 formulir menampilkan "Konfirmasi sebelum ...". Registrasi menyimpan `registrations.batch_id`: batch yang terbuka saat mendaftar (kalau beberapa, yang tutup paling awal), hanya untuk statistik. Registrasi dari sebelum 0012 NULL. Halaman admin, `batch list`, dan ringkasan menghitung registrasi per batch dari kolom ini, dan ekspor Excel dan CSV punya kolom Batch (kosong untuk data lama). Admin: `GET/POST/PATCH /api/admin/batches`.

```bash
doomsday-admin batch list
doomsday-admin batch add "Batch 2"                        # tanpa jadwal: belum buka
doomsday-admin batch set "Batch 2" opens_at "2026-12-10 09:00"
doomsday-admin batch set "Batch 2" closes_at "2026-12-12 23:59"
doomsday-admin batch set "Batch 2" name "Gelombang 2"     # nilai "-" mengosongkan jadwal
```

### Link undangan per batch

Setiap batch punya kode link 8 karakter (alfabet kode registrasi, tanpa O, I, L, 0, 1) yang dibuat otomatis. Kirim link batch yang sedang buka ke undanganmu: `https://letter.novoidminds.com/?b=KODE`, boleh digabung dengan nama penerima: `/?b=KODE&to=Budi`. Link ada di halaman admin bagian Batch undangan (tombol "Salin link") dan di `doomsday-admin batch list`.

Amplop memanggil `GET /api/invite-status?b=KODE` (no-store, rate limit per IP) dan membalas `{ state, opens_at, closes_at }`:

| state | Kapan | Amplop |
|---|---|---|
| `open` | Batch dari kode sedang terbuka | Bisa diketuk seperti biasa |
| `not_open` | Batch belum buka, atau tanpa jadwal | Tersegel, cap SEALED, tanggal buka |
| `expired` | Batch sudah lewat | Tersegel, cap EXPIRED, tanggal tutup, tombol lihat kartu |
| `closed` | `is_open` false, mengalahkan semua state lain | Tersegel, cap CLOSED, tombol lihat kartu |

Tanpa kode, atau kode tidak dikenal: `closed` kalau `is_open` false, `open` kalau ada batch yang sedang terbuka, `not_open` kalau ada batch yang akan buka (yang paling dekat), selain itu `expired` (batch yang paling akhir tutup, atau tanpa tanggal kalau belum ada batch berjadwal). Kalau status gagal dimuat, amplop dianggap terbuka, karena formulir tetap diperiksa server. Kartu yang tersimpan di perangkat selalu tampil, apa pun state-nya. Status dicek ulang saat amplop diketuk. Tombol "Sudah konfirmasi? Lihat kartu saya" membuka pencarian kartu dengan nama akun dan email tanpa cek nama akun.

### Rundown di halaman undangan

Bagian Rundown di bawah kartu acara berupa garis waktu dua baris dari `/api/event`: tukar tiket (`exchange_at`, `exchange_until`) dan acara (`show_at`, `show_until`). Baris tanpa data tidak tampil, dan kalau keduanya kosong bagian Rundown tidak tampil.

Pengunjung tidak melihat nama batch, jumlah batch, atau jadwal batch lain. Satu-satunya info waktu konfirmasi adalah masa berlaku undangan yang sedang dibuka, dari `closes_at` di `invite-status` (batch dari `?b=`, atau batch terbuka tanpa kode): di surat ("This invitation is valid until ..." dan terjemahannya) dan di atas tombol Konfirmasi Kehadiran ("Undangan ini berlaku sampai ..."). Saat state bukan `open` atau `closes_at` kosong, baris itu tidak tampil.

Migrasi 0009 sengaja gagal kalau masih ada registrasi tanpa nama undangan (data uji dari sebelum daftar Regular ada), dan seluruh migrasi dibatalkan. Bersihkan data itu, lalu jalankan `migrate force 8` dan `migrate up` lagi.

## Struktur repo

```
backend/
  cmd/server/           server HTTP
  cmd/doomsday-admin/   CLI admin
  internal/             registrasi, invite (daftar undangan), adminauth, export, httpapi, db (hasil sqlc)
  migrations/           migrasi SQL golang-migrate
frontend/
  src/                  aplikasi Vue
  e2e/                  test Playwright
  nginx.conf            konfigurasi Nginx untuk container frontend
deploy/
  docker-compose.yml
  .env.example
  backup.sh             backup harian pg_dump dengan retensi 14 hari
scripts/
  check.sh              pemeriksaan wajib sebelum commit
  dev-db-tunnel.sh      SSH tunnel ke Postgres di server
  test-integration.sh
  test-e2e.sh
testdata/               kasus uji bersama untuk Go dan TypeScript
docs/                   catatan sprint, SRS, dan panduan admin
```

## Menjalankan di lokal

Kebutuhan: Go sesuai `backend/go.mod`, Node.js dan npm, sqlc, golang-migrate v4 (tag postgres), dan akses SSH ke server database.

1. Buka tunnel ke database, biarkan terminalnya tetap terbuka:

   ```bash
   ./scripts/dev-db-tunnel.sh
   ```

2. Siapkan konfigurasi backend. Penjelasan tiap variabel ada di file contohnya.

   ```bash
   cp backend/.env.example backend/.env
   ```

3. Jalankan migrasi dan server:

   ```bash
   cd backend
   set -a; source .env; set +a
   migrate -path migrations -database "$MIGRATE_DATABASE_URL" up
   go run ./cmd/server
   ```

4. Jalankan frontend di terminal lain:

   ```bash
   cd frontend
   npm ci
   npm run dev
   ```

Hash sandi admin dibuat dengan `go run ./cmd/doomsday-admin hash-password`, lalu ditempel ke `ADMIN_PASSWORD_HASH` dengan kutip tunggal.

## Pemeriksaan dan test

Wajib lulus sebelum commit:

```bash
./scripts/check.sh
```

Script ini menjalankan gofmt, sqlc diff, go vet, staticcheck, dan unit test Go, lalu type check, ESLint, Prettier, dan Vitest untuk frontend, ditutup pengecekan em dash di teks.

Integration test dan E2E butuh database uji. Isi `TEST_DATABASE_URL` dan `TEST_MIGRATE_DATABASE_URL` di `backend/.env`. Nama database wajib berakhiran `_test`, karena isinya dikosongkan di antara test dan harness menolak jalan kalau tidak.

```bash
./scripts/test-integration.sh
./scripts/test-e2e.sh
```

## Deploy

Aplikasi berjalan dengan Docker Compose di server internal NVM dan dibuka ke publik lewat Cloudflare Tunnel.

```bash
cp deploy/.env.example deploy/.env   # isi lalu chmod 600
docker compose -f deploy/docker-compose.yml --env-file deploy/.env up -d --build
```

Langkah lengkap (migrasi produksi, backup, restore, dan pengelolaan daftar undangan) ada di panduan admin di folder `docs/`.

## Font DIN

Situs memakai font DIN dari desainer. Filenya berlisensi berbayar dan sengaja tidak ada di repo (lihat `.gitignore`). Sebelum build di server, salin manual `DIN-Light.woff2`, `DIN-Regular.woff2`, `DIN-Medium.woff2`, dan `DIN-Bold.woff2` ke `frontend/public/fonts/din/`. Tanpa file itu situs tetap jalan dan memakai D-DIN.

## Keamanan

- `backend/.env` dan `deploy/.env` tidak pernah masuk git. Repo ini public.
- Role database aplikasi hanya punya SELECT, INSERT, dan UPDATE. Migrasi memakai role terpisah.
- Halaman admin hanya bisa dipakai lewat HTTPS karena cookie sesinya Secure.
