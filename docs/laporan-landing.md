# Laporan: revisi letter dan landing page

Tanggal: 1 Desember 2026. Tidak ada commit, push, reset, atau checkout.

## 1. Revisi letter (kartu acara dan jadwal tukar kartu)

- Kartu acara: baris Jam Kumpul dan Kapasitas Kursi dihapus. Urutan: Bioskop, Alamat, Studio, Tanggal,
  Jam Tayang, Jadwal Tukar Kartu. Data backend tidak diubah.
- Migrasi `0008_event_exchange_until`: kolom `exchange_until timestamptz NULL`, CHECK hanya terisi kalau
  `exchange_at` terisi, CHECK `exchange_until > exchange_at`. Down menghapus keduanya dan kolomnya.
- Diteruskan ke query, sqlc, API `/api/event`, `EventInfo`, dan CLI (`event show`, `event set exchange_until`,
  `-` untuk mengosongkan). CLI menolak mengosongkan `exchange_at` selama `exchange_until` masih terisi.
- `formatExchangeWIB` di `frontend/src/lib/datetime.ts`, 4 kasus diuji Vitest: hari sama, beda hari,
  hanya mulai, kosong (SOON).
- File: `EventSpecSheet.vue`, `datetime.ts` dan spec-nya, `api/types.ts`, `DevComponentsPage.vue`,
  `e2e/undangan.spec.ts`, `e2e/db.ts`, migrasi 0008 up/down, `queries/event.sql`, `sqlc/event.sql.go`,
  `sqlc/models.go`, `httpapi/event.go`, `cmd/doomsday-admin/event.go` dan `main.go`,
  `main_integration_test.go`, `sprint13_integration_test.go`, `testdb.go`, `README.md`.

## 2. Struktur folder landing

```text
landing/
  README.md                 cara isi katalog, jalan lokal, test, deploy
  backend/
    cmd/server/main.go      HTTP_ADDR (bawaan 127.0.0.1:8082), CATALOG_PATH, TRUSTED_PROXIES, APP_ENV
    internal/catalog/       baca dan validasi catalog.json (nomor baris di pesan error), allowlist Shopee
    internal/httpapi/       /api/health, /api/catalog, /go/:slug, header keamanan, rate limit per IP
    data/catalog.json       6 limited + 7 retail, semua shopee_url kosong, rundown kosong
    Dockerfile              distroless nonroot, CGO_ENABLED=0
    .env.example, .dockerignore
  frontend/
    src/App.vue             urutan halaman, state memuat / gagal / siap
    src/components/         HeroVideo, ProductCard, RundownPanel, RetailReleases (+ __tests__)
    src/lib/                catalog.ts (fetch), motion.ts (prefers-reduced-motion)
    src/styles/             tokens.css, fonts.css (salinan letter), main.css
    public/                 media/, products/ (tidak diubah), brand/nvm-logo.png, favicon, fonts/
    e2e/                    landing.spec.ts, screenshots.spec.ts (opt-in), fixtures/catalog.json
    nginx.conf, Dockerfile, vite/vitest/playwright config
  deploy/
    docker-compose.yml      project nvm-doomsday-landing, 127.0.0.1:${LANDING_PORT:-8091}:80, 172.30.94.0/24
    .env.example
scripts/test-landing-e2e.sh (baru), scripts/check.sh (ditambah bagian landing), .gitignore root (ditambah)
```

## 3. Angka hasil script

| Script | Hasil |
| --- | --- |
| `./scripts/check.sh` | lulus semua. Letter: Vitest 113 lulus, 2 dilewati. Landing: Go 11 fungsi test (17 termasuk subtest) lulus, Vitest 5 lulus. gofmt, vet, staticcheck, type check, eslint, prettier, em dash bersih |
| `./scripts/test-landing-e2e.sh` | 13 lulus, 3 dilewati (screenshot, hanya jalan dengan `SCREENSHOTS=1`) |
| `./scripts/test-integration.sh` (letter) | semua paket ok (tunnel terbuka) |
| `./scripts/test-e2e.sh` (letter) | 119 lulus |
| Build Docker dan cek `nginx -t` | dilewati: Docker tidak terpasang di laptop ini |

Tidak ada port (8081, 5174, 8082, 5175) yang terpakai saat test, jadi tidak ada proses yang dihentikan.

## 4. Warna dan kontras

| Token | Nilai | Dipakai untuk |
| --- | --- | --- |
| void | #0f1315 | latar halaman |
| fg | #f4f4f2 | teks utama |
| muted | #c4cac9 | teks pembuka, varian, Coming soon, judul rundown |
| limited-top, limited | #485849 ke #415143 | gradasi kartu limited (piksel referensi opt1 dan opt2) |
| retail-top, retail | #3b3e3f ke #343738 | gradasi kartu retail (piksel referensi opt2) |
| panel | #383b3d | panel rundown dan pita marquee (referensi #373a3c) |
| edge | #8d978f | garis tepi kartu, panel, tombol |
| skeleton | #24292b | kerangka saat memuat |

| Pasangan | Rasio |
| --- | --- |
| fg di void / limited (bagian terang) / retail (bagian terang) / panel | 16.96 / 6.89 / 9.80 / 10.25 |
| muted di void / limited (bagian terang) / retail (bagian terang) / panel | 11.24 / 4.57 / 6.49 / 6.1 |
| edge di void (batas kartu dan tombol terhadap halaman) | 6.19 |
| edge di retail (bagian terang) / panel | 3.57 / 3.74 |

axe tidak menemukan pelanggaran di 320, 375, 768, 1024, dan 1440 px, baik tampilan marquee maupun grid.

## 5. Bagian desain yang tidak persis

- Paragraf kedua di desain memakai em dash ("AVENGERS: DOOMSDAY, an officially licensed..."). Diganti koma
  sesuai aturan tanpa em dash.
- Nama aksesibel kartu berlink adalah teks kartu ditambah "di Shopee", misalnya "LIMITED Cut Off T-Shirt di
  Shopee" dan "Doom Charcoal - OVZ di Shopee", bukan hanya "{nama} di Shopee". Dengan aria-label "{nama} di
  Shopee", axe melaporkan `label-content-name-mismatch` (teks yang terlihat harus bagian dari nama).
- Panah keluar di pojok kartu berlink dan tulisan "Coming soon" tidak ada di desain; ditambahkan sesuai brief.
- Panel rundown kosong di desain tinggi. Di sini pendek dengan "SOON", sesuai brief.
- Kartu di dalam marquee tanpa bingkai sendiri (mengikuti opt1); di grid memakai bingkai (mengikuti opt2).
- Desktop: hero maksimal 960 px dengan sisi memudar, kolom teks dan rundown 560 px, grid produk 840 px
  (3 kolom mulai 900 px), marquee selebar layar. Desain hanya ada versi HP, jadi ini tafsiran saya.

## 6. Keputusan yang saya ambil

- Aset dan referensi yang tersimpan bertingkat (`landing/landing/...` dan `landing/design-ref/landing`)
  dipindah ke `landing/frontend/public/{media,products}` dan `design-ref/landing/`. Isinya tidak diubah.
- Test komponen butuh DOM, jadi ditambah `@vue/test-utils` 2.4.6 dan `happy-dom` 21.0.4 (dev saja,
  versi dipin). npm memberi peringatan deprecated untuk `glob@10` dari dependency test-utils; hanya dev.
- `package-lock.json` diawali dari lockfile letter supaya versi Vue, Vite, Tailwind, Vitest, Playwright sama.
- Rate limit `/go`: burst 30, lalu 1 klik per 2 detik per IP. `/api/catalog` tidak dibatasi (di-cache 60 detik).
- `/go` dijawab `Cache-Control: no-store` supaya link yang diganti langsung berlaku.
- Katalog ikut di image backend sebagai bawaan, dan di compose ditimpa volume read-only dari
  `landing/backend/data/catalog.json`, supaya ganti link cukup edit file dan restart.
- Referrer-Policy `strict-origin-when-cross-origin` (letter memakai `same-origin`) supaya Shopee tetap melihat
  asal kunjungan. CSP sama dengan letter ditambah `media-src 'self'`, tanpa `data:`/`blob:` karena tidak perlu.
- Video hero tanpa tombol jeda (aria-hidden, tabindex -1 sesuai brief). Ini pengecualian dari WCAG 2.2.2 yang
  disengaja dan dicatat di komponennya; pengguna dengan gerak dikurangi hanya melihat poster.
- "Try again" memuat ulang katalog saja, bukan seluruh halaman, supaya video tidak mulai dari awal.
- Kerangka memuat hanya untuk grid limited. Rundown dan retail muncul setelah katalog datang.
- `page.clock` tidak dipakai: tidak ada perilaku landing yang bergantung waktu. Berhentinya marquee dicek
  lewat `animation-play-state`, dan axe menunggu fade grid selesai lewat `toHaveCSS('opacity', '1')`,
  tanpa `waitForTimeout`.
- Screenshot cek visual dibuat sebagai spec opt-in (`SCREENSHOTS=1`), hasilnya di `design-ref/hasil/landing/`.

## 7. Mengisi link Shopee dan rundown, menjalankan lokal

Edit `landing/backend/data/catalog.json`:

- Link: isi `"shopee_url": "https://shopee.co.id/..."` (atau `s.shopee.co.id`, `id.shp.ee`). Kosong berarti
  "Coming soon". Domain lain membuat server menolak start, dengan nomor baris di pesannya.
- Rundown: `"rundown": [{ "time": "18.30", "title": "Open gate" }]`. Kosong tampil "SOON".
- Di server: `docker compose restart landing-backend` dari `landing/deploy/`.

Lokal:

```bash
cd landing/backend && go run ./cmd/server          # 127.0.0.1:8082
cd landing/frontend && npm ci && npm run dev        # http://127.0.0.1:5175
```

Detail lengkap di `landing/README.md`.

## Tambahan 2 Desember 2026

Animasi desainer (`public/media/anim/`):

- Composable `src/lib/reveal.ts` (`useReveal`) dipakai lewat komponen kecil `AnimImage.vue` untuk kelima animasi.
  Sebelum terlihat: PNG dengan opacity 0 dan width/height tetap. Saat pertama terlihat: WebP dan opacity 1,
  sekali saja. Gerak dikurangi: PNG langsung. Tanpa IntersectionObserver: WebP langsung.
- Judul section sekarang h2 berisi gambar: "Our Limited Release", "Our Retail Release", "Rundown", lebar 200 px
  di HP dan 250 px mulai lg.
- Logo Avengers (eager, fetchpriority high) menumpuk di bagian bawah hero, rata kiri dengan teks, 62% lebar
  kolom. Tidak ada referensi baru untuk logo ini, jadi posisinya tafsiran saya dari brief.
- Footer memakai `logo-nvm`. `public/brand/nvm-logo.png` dihapus karena tidak dipakai lagi, dan `brand` dibuang
  dari location cache di nginx.conf.
- Spec screenshot menggulir ke tiap animasi dan menunggu 5 detik sebelum memotret. Jeda tetap hanya ada di spec
  opt-in ini, tidak di test.

Foto produk transparan:

- 13 file .jpg di `public/products/` dihapus. Katalog dan fixture memakai .webp (625x625).
- Validasi katalog menerima .jpg, .png, .webp (huruf kecil). Test baru `TestParse_EkstensiGambar` juga memastikan
  .WEBP, .webp.exe, .gif, path dengan `..`, dan path tanpa garis miring awal ditolak.
- Kartu memakai gradasi atas ke bawah dari piksel referensi. Pita marquee memakai warna panel.
- `<img>` produk: width/height 625, decoding async, loading eager untuk dua kartu limited pertama, lazy sisanya.

Hasil: `check.sh` lulus (letter Vitest 113 + 2 dilewati, landing Go semua lulus, landing Vitest 10).
`test-landing-e2e.sh` 17 lulus, 3 dilewati (screenshot opt-in).

## Tambahan 2 Desember 2026 (sore)

Logo resmi:

- Logo neon `media/anim/logo-avengers-doomsday.{webp,png}` dihapus. Logo resmi disalin apa adanya (byte sama) dari
  letter ke `media/avengers-doomsday-logo.png`, dipasang sebagai `<img>` diam 935x526 dengan fetchpriority high,
  tanpa filter atau efek. Opsi `eager` di `useReveal` dan `AnimImage` ikut dihapus karena tidak dipakai lagi.

Carousel photoshoot (menggantikan banner, `media/banner.jpg` dihapus, og:image ke `photoshoot-01.webp`):

- Logika indeks dan autoplay di `src/lib/carousel.ts` (Vitest dengan fake timers), komponen `PhotoCarousel.vue`.
- Scroll-snap bawaan untuk geser, autoplay 5 detik, ditahan saat hover, fokus keyboard, sentuhan, di luar layar,
  dan tab tidak aktif. Tombol jeda karena WCAG 2.2.2. Gerak dikurangi: tanpa autoplay dan tanpa tombol jeda.
- Keputusan: 9 bulatan x 44px ditambah tombol jeda butuh 440px, kolom di 320px hanya 288px. Tinggi area ketuk
  bulatan tetap 44px, lebarnya menyesuaikan (minimal 24px sesuai WCAG 2.5.8, sekitar 27px di 320px), dan 44px
  penuh di layar yang cukup lebar. Test ukuran ketuk landing memakai batas lebar 24px khusus untuk bulatan ini.
- Di desktop carousel selebar kolom banner lama (840px), jadi foto 4:5 setinggi sekitar 1050px.

Letter, size chart: `SizeChart.vue` (tombol dan dialog), dipasang di `RegistrationForm.vue` di samping legend
Size Badan lewat float, supaya area ketuknya tidak menimpa baris radio. Tabel di 320px digeser di dalam
pembungkusnya sendiri. Kontras: teks hijau tua di #dedede 8.43, catatan miring #4a6760 di #dedede 4.59,
baris belang 7.28, header #e8ebef di #1a1c20 di atas 15.

Hasil: `check.sh` lulus (letter Vitest 113 + 2 dilewati, landing Vitest 18). `test-e2e.sh` 127 lulus.
`test-landing-e2e.sh` 23 lulus, 3 dilewati (screenshot opt-in).

Penyesuaian carousel: di bawah 440px bulatan hanya penanda (aria-hidden), navigasi lewat tombol "Foto sebelumnya"
dan "Foto berikutnya" 44x44, dengan teks aria-live yang hanya berubah saat pengunjung sendiri memindah foto. Mulai
440px bulatan kembali jadi tombol 44x44 dan panah disembunyikan (9 bulatan, jeda, dan dua panah butuh 528px). Baris
kontrol selebar kolom termasuk gutter. Carousel di desktop maksimal 560px, di tengah. Pengecualian 24px untuk
bulatan dihapus: semua kontrol 44x44 di semua lebar. Hasil: `check.sh` lulus, `test-landing-e2e.sh` 27 lulus,
3 dilewati.
