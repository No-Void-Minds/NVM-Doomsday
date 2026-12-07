# Laporan: amplop ikut kedaluwarsa per batch (Sprint 16)

Tanggal: 4 Desember 2026. Belum di-commit. Detail aturan ada di README (bagian "Link undangan per batch"), ringkasan sprint dan langkah deploy ada di `docs/sprint.md` (Sprint 16).

## Hasil script

| Script | Hasil |
|---|---|
| `./scripts/check.sh` | "Semua cek lulus." Vitest letter 113 lulus, 2 skipped. Landing 18 lulus. gofmt, sqlc diff, go vet, staticcheck, eslint, prettier, cek em dash bersih |
| `./scripts/test-integration.sh` | 10 paket ok, termasuk test invite-status dan migrasi 0011 yang baru |
| `./scripts/test-e2e.sh` | 205 lulus, 0 gagal (6,5 menit) |

Port 8081 dan 5174 kosong, tidak ada proses yang dihentikan.

## Migrasi baru: 0011_batch_link_code

- Kolom `invite_batches.link_code` varchar(16) NOT NULL UNIQUE, dengan CHECK 8 karakter dari alfabet kode registrasi (`ABCDEFGHJKMNPQRSTUVWXYZ23456789`).
- Kode dibuat fungsi database `invite_batch_link_code()` yang dipasang sebagai default kolom. Batch lama mendapat kode acak masing-masing saat migrasi. Batch baru dari API, CLI, atau SQL langsung juga otomatis dapat kode.
- Down menghapus kolom dan fungsinya. Up, down, lalu up lagi sudah diuji di database uji.

## Screenshot (HP 375x812, di `design-ref/hasil/tutup/`)

- `hp-375-6-amplop-expired.png`: link batch yang sudah lewat, cap EXPIRED.
- `hp-375-7-amplop-sealed.png`: link batch yang belum buka, cap SEALED.
- `hp-375-8-amplop-closed.png`: `is_open` false, cap CLOSED.
- `hp-375-9-admin-link-batch.png`: link batch di admin, setelah "Salin link". Di lingkungan test origin-nya `127.0.0.1:5174`. Di produksi origin-nya alamat situs.

## File yang berubah di sprint ini

- Backend, baru:
  - `migrations/0011_batch_link_code.{up,down}.sql`
  - `internal/registration/status.go` dan `status_test.go`
  - `internal/httpapi/invite_status.go` dan `invite_status_integration_test.go`
- Backend, diubah:
  - `internal/db/queries/batch.sql` beserta hasil sqlc (`link_code`, `GetInviteBatchByLinkCode`, `ListBatchSchedules`)
  - `internal/invite/batch.go`
  - `internal/httpapi/admin_batch.go` dan `router.go`
  - `cmd/doomsday-admin/batch.go` dan `main_integration_test.go`
  - `internal/testdb/migration_integration_test.go`
- Frontend, baru:
  - `src/composables/useInviteStatus.ts`
  - `src/lib/inviteStatus.ts` dan testnya
  - `src/components/invite/InviteStateNote.vue`
  - `e2e/amplop-batch.spec.ts`
- Frontend, diubah:
  - `src/components/invite/InviteOpening.vue`, `src/pages/InvitePage.vue`, `src/components/invite/RegistrationForm.vue`
  - `src/components/admin/BatchList.vue`
  - `src/api/client.ts`, `src/api/types.ts`, `src/lib/datetime.ts`
  - `e2e/db.ts`, `e2e/helpers.ts`, `e2e/states.ts`, `e2e/undangan.spec.ts`, `e2e/batch.spec.ts`
- Dokumen: `README.md`, `docs/sprint.md`, dan laporan ini.

## Keputusan yang saya ambil sendiri

1. **Origin link.** Belum ada origin di konfigurasi.
   - Halaman admin memakai `window.location.origin`. Halaman admin dan situs publik ada di domain yang sama.
   - CLI memakai konstanta `https://letter.novoidminds.com`, karena CLI tidak punya request.
2. **Kode dibuat di database**, tidak di Go. Dengan begitu migrasi, API, CLI, dan data uji E2E memakai satu jalur.
   - Kode yang kembar (peluangnya sekitar 1 banding 10^12) tidak lagi dilaporkan sebagai "Nama batch sudah dipakai". Admin cukup menyimpan lagi.
3. **Rate limit invite-status** sama dengan account-check (1 per 3 detik per IP, boleh 20 beruntun), dengan penghitung sendiri. `/api/event` tidak punya rate limit, jadi saya ambil batas account-check.
4. **Kode link tidak peka huruf besar kecil.** Kode yang bentuknya salah langsung diperlakukan seperti tanpa kode, tanpa query ke database.
5. **Tanpa kode, beberapa batch terbuka:** yang dipilih adalah batch yang tutup paling akhir. Batch dengan jadwal setengah (hanya buka atau hanya tutup) tidak dihitung "akan buka".
6. **State closed** membalas `opens_at` dan `closes_at` null.
7. **Kalimat tanpa tanggal:**
   - expired: "This invitation has expired."
   - not_open: "This invitation is not open yet."
8. **Selama status dimuat:** tombol amplop tetap ada, tapi "Tap to open" belum tampil dan goyang belum dijadwalkan. Goyang mulai 1,5 detik setelah status open datang.
9. **Mengetuk amplop selalu mengecek ulang status lebih dulu.** Akibatnya, empat test lama yang memakai `page.clock` mendapat satu baris tunggu (`statusLoaded` atau `openingStarted`) sebelum waktu dimajukan. Angka waktu dan pemeriksaannya tidak berubah. Test goyang lama tetap lulus.
10. **Kalau status gagal dimuat, atau isinya bukan salah satu dari keempat state,** undangan dianggap open.
11. **Lihat kartu tanpa cek nama akun.** `RegistrationForm` punya mode `lookupOnly`: judul "Lihat Kartu Saya", lalu kolom Nama Akun dan E-mail di satu langkah, langsung ke `/api/registrations/lookup`. Endpoint itu memang tidak memeriksa batch.
12. **Halaman undangan:** teks "Pendaftaran sudah ditutup." diganti teks state closed ("Confirmations are closed." dan "Pendaftaran sedang ditutup."), supaya amplop dan halaman sama. Data acara yang diperbarui saat tab kembali terlihat tetap bisa mengubah halaman jadi closed.
13. **Tombol lihat kartu di halaman** hanya untuk expired dan closed, sama seperti amplop. Pengunjung not_open belum mungkin punya kartu.
14. **Data uji E2E:** `db.reset()` kini juga membuat "Batch uji" yang selalu terbuka. Tanpa itu, semua test lama akan melihat amplop EXPIRED, karena tanpa kode dan tanpa batch hasilnya expired.
15. **Cap** diberi latar `letter-paper`, supaya kontrasnya pasti 8,43:1, karena warna amplop di belakangnya bervariasi. Cap disembunyikan dari pembaca layar, karena kalimat di bawah amplop sudah menyampaikan hal yang sama.
16. **Fokus:** saat amplop diketuk ternyata sudah tidak open, fokus pindah ke teks keadaan (tombol amplop hilang).
17. **Migrasi test** memakai `migrate goto N`, tidak lagi `down N`, supaya tidak perlu diubah setiap ada migrasi baru.

## Kontras (dihitung)

| Pasangan | Rasio |
|---|---|
| Cap: classified `#761010` di atas letter-paper `#dedede` | 8,43:1 |
| Kalimat Inggris: fg `#e8ebef` di atas invite-forest `#194137` | 9,48:1 |
| Baris Indonesia: invite-hint `#a4a4a4` di atas invite-forest `#194137` (ujung gradasi paling terang) | 4,55:1 |

## Yang perlu kamu tahu

- **Langkah deploy 0010 dan 0011 sekaligus** ada di `docs/sprint.md` Sprint 16.
- **Setelah migrasi, isi jadwal batch dulu.** "Batch 1" belum punya jadwal, jadi:
  - link tanpa kode menampilkan amplop EXPIRED;
  - link "Batch 1" menampilkan SEALED.
- **Link lama tanpa `?b=` tetap jalan** dengan aturan umum. Jadi selama ada satu batch yang terbuka, link umum juga terbuka untuk semua orang. Pendaftaran tetap dibatasi per nama di server.
