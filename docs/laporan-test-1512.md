# Laporan test 15 Desember 2026

Status: FINAL. Mulai 13.33, selesai 14.03 (WIB). Semua bagian lulus di putaran akhir.

Semua test memakai database `nvm_doomsday_test` (TEST_DATABASE_URL) lewat tunnel 127.0.0.1:15432. DATABASE_URL di `backend/.env` tidak dipakai (script test hanya membaca TEST_DATABASE_URL dan TEST_MIGRATE_DATABASE_URL, dan menolak database yang tidak berakhiran `_test`). Port 8081, 5174, 8082, 5175 kosong saat mulai, jadi tidak ada dev server yang dihentikan. Tidak ada API berbayar yang dipanggil. Tidak ada commit atau push.

## Hasil per bagian

| Bagian | Putaran 1 | Putaran akhir | Catatan |
| --- | --- | --- | --- |
| 1. `./scripts/check.sh` | lulus | lulus (diulang setelah perbaikan ProductCard) | Vitest letter 157 passed, 2 skipped. Vitest landing 25 passed. Go unit semua paket ok. gofmt, sqlc diff, vet, staticcheck, vue-tsc, eslint, prettier, cek em dash lulus. |
| 2. Integration Go (`./scripts/test-integration.sh`) | 220 passed, 0 failed, 0 skipped | (tidak perlu diulang) | Angka termasuk subtest dan unit test yang ikut jalan dengan tag integration. |
| 3. E2E letter penuh | 236 passed, 8 failed, 0 skipped | 244 passed, 0 failed, 0 skipped | 8 yang gagal berasal dari 3 test ketinggalan, lihat di bawah. Ketiganya lulus saat dijalankan ulang (8 passed). |
| 4. E2E landing penuh | 27 passed, 2 failed, 3 skipped | 30 passed, 0 failed, 3 skipped | 3 skipped: `screenshots.spec.ts`, sengaja hanya jalan dengan `SCREENSHOTS=1`. Bertambah 1 test baru (depan/belakang). |

Dua vitest letter yang dilewati adalah kasus `go_only` di `testdata/normalisasi-nama-akun.json`, memang sengaja.

## Test yang diperbaiki (test ketinggalan dari alur sekarang)

1. `frontend/e2e/admin.spec.ts`, "ekspor berisi kolom Size tanpa Alamat": baris tamu di CSV diharapkan tanpa size (`,vina,tamu,,,,`). Alur sekarang tamu VIP isi nama dan size, jadi baris tamu berisi `M`. Diubah ke `,vina,tamu,,M,,` (email dan nama akun tetap kosong).
2. `frontend/e2e/states.ts`, state `size-chart` (dipakai `tampilan.spec.ts` di 6 lebar, jadi 6 kegagalan): tabel size diharapkan 6 baris (judul + S sampai XXL). Sejak commit 2d13a2b tabel hanya M, L, XL, jadi 4 baris.
3. `frontend/e2e/keyboard.spec.ts`, "admin hanya dengan keyboard di 320px": mencari kotak "Nama akun VIP" dengan Tab dari Rekap, padahal daftar VIP sekarang ada di tab Undangan. Test sekarang membuka tab Undangan dengan keyboard (Shift+Tab ke link "Undangan" di "Menu admin", Enter), lalu lanjut seperti sebelumnya. Judul test ikut diubah.
4. `landing/frontend/e2e/landing.spec.ts`, "kartu dengan link membuka /go/{slug} di tab baru": klik ke kartu di marquee yang terus bergerak tidak pernah dianggap stabil oleh Playwright (timeout). Sudah dicek dengan versi kartu sebelum revisi kemarin, gagal dengan cara yang sama, jadi bukan akibat revisi kartu. Test sekarang mengarahkan kursor ke pita marquee dulu (marquee berhenti saat di-hover, sama seperti pengunjung asli), lalu klik.
5. `landing/frontend/e2e/landing.spec.ts`, "marquee berhenti saat ada fokus keyboard di dalamnya": Shift+Tab dari View all sekarang jatuh ke tombol gambar Iron Mask (kartu bersisi belakang punya tombol tukar sisi), bukan link Supreme. Ekspektasi diubah ke tombol itu.

Test baru: `landing/frontend/e2e/landing.spec.ts`, "6 produk punya sisi belakang": di grid ada 6 tombol gambar dan 6 penanda, tanpa "Coming soon", hover menampilkan sisi belakang, klik gambar kembali ke depan dan tidak membuka link.

Tidak ada spec yang dihapus.

## Bug aplikasi yang diperbaiki

1. `landing/frontend/src/components/ProductCard.vue`: penanda Depan/Belakang (titik dengan teks sr-only) ada di dalam tombol gambar, jadi nama aksesibel tombol menjadi "Iron Mask tampak belakang Depan Belakang". Penanda dipindah ke luar tombol, di wadah yang sama, dengan `pointer-events-none` supaya ketukan tetap mengenai tombol. Posisi visual tidak berubah.

   ```diff
   -    <component :is="hasBack ? 'button' : 'div'" ... :class="hasBack && 'z-10 cursor-pointer ...'">
   -      <img ... /> <img ... />
   -      <span v-if="hasBack" aria-live="off" data-side-dots class="absolute ...">...</span>
   -    </component>
   +    <div :class="hasBack && 'relative z-10'">
   +      <component :is="hasBack ? 'button' : 'div'" ... :class="hasBack && 'cursor-pointer ...'">
   +        <img ... /> <img ... />
   +      </component>
   +      <span v-if="hasBack" aria-live="off" data-side-dots class="pointer-events-none absolute ...">...</span>
   +    </div>
   ```

   Unit test ditambah: penanda tidak berada di dalam tombol. Diuji ulang dengan `landing.spec.ts` penuh dan check.sh.

## Dicatat, tidak diubah

- `frontend/e2e/keyboard.spec.ts` (test formulir) masih mengetik email dan nama akun untuk tamu lewat Tab, padahal tamu sekarang cukup nama dan size. Test-nya lulus, jadi tidak diubah, tapi bagian itu kemungkinan tidak lagi menguji yang dimaksud (sudah dicatat juga di laporan 7 Desember).
- Salinan marquee landing yang tersembunyi (aria-hidden, inert) ikut berganti sisi otomatis di layar sentuh. Tidak terlihat bedanya dan tidak terbaca pembaca layar.
- `landing-produk-lengkap.zip` di root repo masih berisi nama file gambar retail lama. Tidak disentuh.

## Perintah git untuk dijalankan

```sh
git add frontend/e2e/admin.spec.ts frontend/e2e/keyboard.spec.ts frontend/e2e/states.ts \
  landing/frontend/e2e/landing.spec.ts \
  landing/frontend/src/components/ProductCard.vue \
  landing/frontend/src/components/__tests__/components.spec.ts \
  docs/laporan-test-1512.md
git commit -m "test: sesuaikan e2e dengan alur 15 Desember, penanda sisi kartu retail di luar tombol"
git push
```
