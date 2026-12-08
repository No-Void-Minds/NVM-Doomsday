# Laporan test 7 Desember 2026

Status: FINAL. Mulai 18.25, selesai 19.01 (WIB). Semua bagian lulus di putaran akhir.

Semua test memakai database `nvm_doomsday_test` lewat tunnel 127.0.0.1:15432. Database `nvm_doomsday` tidak disentuh. Port 8081, 5174, 8082, 5175 kosong saat mulai, jadi tidak ada dev server yang dihentikan. Tidak ada API berbayar yang dipanggil. Tidak ada commit atau push.

## Hasil per bagian

| Bagian | Putaran 1 | Putaran akhir | Catatan |
| --- | --- | --- | --- |
| 1. `./scripts/check.sh` | lulus | lulus | Go unit 96 passed (termasuk subtest). Vitest letter 144 passed, 2 skipped. Vitest landing 19 passed. gofmt, sqlc diff, go vet, staticcheck, vue-tsc, eslint, prettier, cek em dash lulus. |
| 2. E2E letter penuh, termasuk axe | 222 passed, 14 failed, 0 skipped | 236 passed, 0 failed, 0 skipped | 14 yang gagal semuanya test ketinggalan, lihat di bawah. |
| 3. E2E landing penuh, termasuk axe | 29 passed, 0 failed, 3 skipped | (tidak perlu diulang) | 3 skipped: `screenshots.spec.ts`, sengaja hanya jalan dengan `SCREENSHOTS=1`. |
| 4. Integration test Go (`-tags integration`) | 4 failed di 3 paket, sisanya ok | 194 passed, 0 failed, 0 skipped | Tunnel tersedia. Angka 194 termasuk unit test dan subtest, karena tag integration ikut menjalankan keduanya. |

Dua vitest yang dilewati adalah kasus `go_only` di `testdata/normalisasi-nama-akun.json` (İstanbul dan sigma akhir). Memang sengaja, huruf kecilnya hanya dihitung backend.

## Test yang diperbaiki (test ketinggalan, bukan bug aplikasi)

1. `frontend/e2e/db.ts`, fungsi `accountKey`: masih memakai kunci lama (hanya buang `@` di depan, lalu huruf kecil). Nama berspasi seperti "Budi Santoso" ditolak CHECK `invited_accounts_account_key_check` dari migrasi 0016. Ini menggagalkan 12 test `tampilan.spec.ts` (kartu-akses dan kartu-nama-panjang di 6 lebar layar). Sekarang memakai rumus 0016: NFKC, huruf kecil, lalu hanya huruf, angka, titik, dan garis bawah.
2. `frontend/e2e/formulir.spec.ts`, test "nama di luar daftar undangan ditolak di langkah 1": pesan baru berisi "Masih belum bisa?", dan `?` tidak di-escape saat dijadikan RegExp, jadi tidak pernah cocok. Escape sekarang mencakup `.` dan `?`.
3. `frontend/e2e/admin.spec.ts`, test "ekspor berisi kolom Size tanpa Alamat": mencari baris tamu lewat `tamu@email.com`, padahal sejak migrasi 0014 tamu cukup nama dan emailnya NULL. Sekarang mencari baris `,vina,tamu,`, memastikan email, size, dan nama akun tamu kosong, dan email tamu tidak ikut terekspor.
4. `backend/internal/testdb/migration_integration_test.go`: `latestVersion` masih 13, padahal migrasi terbaru 16. Dua test pemulihan migrasi (0009, 0010) gagal di cek "versi terbaru yang bersih". Diubah ke 16.
5. `backend/internal/httpapi/admin_integration_test.go`, `TestAdmin_EksporCSV`: baris tamu masih mengharapkan nama akun "x". Sejak migrasi 0014 nama akun tamu NULL, jadi kolomnya kosong. Diubah ke "".
6. `backend/cmd/doomsday-admin/main_integration_test.go`, `TestCLI_VIPAlias`: "@" sekarang ditolak dengan pesan kunci kosong ("Nama akun harus berisi huruf atau angka, bukan hanya simbol atau emoji."), bukan "Nama akun wajib diisi.". Ini perilaku yang disengaja dari perubahan ValidateAccount sebelumnya, jadi teks yang diharapkan diperbarui.

## Bug aplikasi yang diperbaiki

1. `frontend/src/components/invite/RegistrationForm.vue`: template ref tombol "Tambah Tamu" bernama `addGuest`, sama dengan nama fungsi `addGuest`. Vue memberi peringatan 116 kali di e2e: `Template ref "addGuest" used on a non-ref value. It will not work in the production build.` Ref itu dipakai untuk mengembalikan fokus ke tombol Tambah Tamu setelah tamu dihapus, jadi di build produksi fokus bisa hilang. Perbaikan hanya ganti nama kunci ref, tanpa perubahan perilaku:

   ```diff
   -const addGuestButton = useTemplateRef<InstanceType<typeof PillButton>>('addGuest')
   +const addGuestButton = useTemplateRef<InstanceType<typeof PillButton>>('addGuestEl')
   ...
   -            ref="addGuest"
   +            ref="addGuestEl"
   ```

   Diuji ulang lewat e2e letter penuh: `keyboard.spec.ts` (fokus kembali ke Tambah Tamu setelah tamu dihapus) lulus, dan peringatan Vue tidak muncul lagi (0 kali). Catatan: e2e berjalan di Vite dev, bukan build produksi. Jadi perbaikan ini menghilangkan penyebab yang diperingatkan Vue, tapi perilaku build produksi tidak diuji langsung.

## Dicatat, tidak diubah

- Nama yang hanya berisi titik, garis bawah, dan simbol (misalnya `°_.`) sekarang punya kunci tidak kosong (`_.`) dan diterima. Ini akibat aturan kunci baru. Kalau mau ditolak, aturannya perlu syarat minimal satu huruf atau angka.
- `frontend/e2e/keyboard.spec.ts` masih mengetik email dan nama akun untuk tamu (`tono@email.com`, `tono_nvm`) lewat Tab, padahal tamu sekarang cukup nama. Test-nya lulus, jadi tidak diubah, tapi bagian itu kemungkinan tidak lagi menguji apa yang dimaksud.
- Migrasi 0016 sudah berjalan bersih di `nvm_doomsday_test` (versi 16, tidak dirty) lewat global setup e2e dan integration test. Untuk produksi yang masih "16 dirty": jalankan `migrate force 15`, lalu `migrate up`.
- Folder `landing/frontend/public/username/` masih untracked dan tidak disentuh.

## Perintah git untuk dijalankan

```sh
git add backend/cmd/doomsday-admin/main_integration_test.go \
  backend/internal/httpapi/admin_integration_test.go \
  backend/internal/testdb/migration_integration_test.go \
  frontend/e2e/admin.spec.ts frontend/e2e/db.ts frontend/e2e/formulir.spec.ts \
  frontend/src/components/invite/RegistrationForm.vue \
  docs/laporan-test-0712.md
git commit -m "test: sesuaikan e2e dan integration dengan kunci 0016 dan tamu cukup nama, perbaiki ref Tambah Tamu"
git push
```
