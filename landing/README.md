# Landing: No Void Minds x Avengers: Doomsday

Satu halaman produk untuk `doomsday.novoidminds.com`. Terpisah dari aplikasi letter di root repo: punya
backend, frontend, dan docker-compose sendiri. Tidak ada database.

```
landing/
  backend/    Go + Gin. Membaca data/catalog.json, melayani /api/catalog dan /go/{slug}
  frontend/   Vue 3 + Vite + Tailwind v4. Satu halaman, tanpa router
  deploy/     docker-compose.yml dan contoh .env untuk VM
```

## Isi katalog: link Shopee atau TikTok Shop, dan rundown

Semua isi yang berubah ada di [backend/data/catalog.json](backend/data/catalog.json).

Produk:

```json
{
  "slug": "doom",
  "name": "Doom",
  "variant": "Charcoal - OVZ",
  "image": "/products/retail-v2-doom-front.webp",
  "shopee_url": "https://shopee.co.id/..."
}
```

- `image` gambar depan. `image_back` opsional, gambar belakang, contoh `"image_back": "/products/retail-v2-witch-back.webp"`. Keduanya 520x520 transparan di
  `frontend/public/products/`. Kalau `image_back` ada, kartu menampilkan penanda Depan/Belakang dan bisa
  berganti sisi (hover di desktop, otomatis tiap 3 detik di layar sentuh, ketuk gambar). Kalau tidak ditulis,
  kartu hanya sisi depan. Test `TestLoad_FileData` memastikan file kedua gambar benar-benar ada.
- `shopee_url` kosong (`""`) berarti kartu hanya menampilkan nama dan warna, dan tidak bisa diklik.
- Isi `shopee_url` dengan link https ke `shopee.co.id`, `s.shopee.co.id`, atau `id.shp.ee`. Domain lain
  ditolak, supaya `/go/{slug}` tidak bisa dipakai untuk mengalihkan ke situs lain.
- Link TikTok Shop juga diisi di `shopee_url` (nama field lama dipertahankan supaya katalog lama tetap
  terbaca). Host yang diterima: `shop.tiktok.com`, `www.tiktok.com`, `vt.tiktok.com`, `vm.tiktok.com`, wajib https.
  Contoh:

  ```json
  "shopee_url": "https://vt.tiktok.com/ZSxxxxxx/",
  "platform": "tiktok"
  ```

- `platform` opsional, `shopee` atau `tiktok`. Kalau kosong atau tidak ditulis, diisi dari host link. Kalau
  ditulis, harus cocok dengan host link, misalnya `tiktok` dengan link `shopee.co.id` ditolak. Nilai ini
  menentukan nama kartu untuk pembaca layar: "Doom Charcoal - OVZ di Shopee" atau "... di TikTok Shop".
- Browser tidak pernah melihat link toko. Kartu menuju `/go/{slug}`, backend mencatat klik di log
  (waktu dan slug, tanpa IP), lalu mengalihkan ke Shopee atau TikTok Shop.
- Semua produk tampil di Retail Release (marquee). Urutan di file adalah urutan tampil. Field `category` dan
  `label` (dulu untuk Limited) sudah dihapus dan ditolak kalau masih ditulis.
- Gambar baru diletakkan di `frontend/public/products/` (520x520, latar transparan, webp; jpg dan png juga diterima), lalu `image`
  diisi `/products/nama-file.webp`. Gambar baru butuh build ulang frontend.

Rundown:

```json
"rundown": [
  { "time": "15.00 - 19.00 WIB", "title": "Ticket exchange and get the special package Doomsday Collection" },
  { "time": "20.00 WIB", "title": "Witness Avengers: Doomsday", "highlight": true },
  { "time": "22.45 WIB", "title": "Gratitude speech" }
]
```

`highlight` opsional. Baris dengan `"highlight": true` tampil hijau besar, paling banyak satu baris (lebih dari satu
ditolak saat katalog dibaca). Tanpa `highlight` tidak ada baris yang disorot.

Panel Rundown tampil setelah carousel foto (`frontend/public/slides/`), sebelum Retail Release. `time` boleh teks bebas dan
ditampilkan di atas `title`.

Rundown kosong (`[]`) tampil sebagai "SOON".

Server menolak start kalau isi file tidak valid, dan menyebut nomor baris serta alasannya, misalnya:

```
katalog tidak valid:
  baris 12: shopee_url "https://tokopedia.com/x" harus kosong atau https ke shopee.co.id, s.shopee.co.id, id.shp.ee, shop.tiktok.com, www.tiktok.com, vt.tiktok.com, atau vm.tiktok.com
```

Setelah mengubah katalog di server: `docker compose restart landing-backend` (file dibaca saat start, dipasang
read-only lewat volume, tanpa build ulang). Respons `/api/catalog` disimpan cache browser 60 detik.

## Jalan di laptop

Butuh Go (sesuai `backend/go.mod`) dan Node (sesuai `frontend/package.json`).

```bash
# Terminal 1: backend di 127.0.0.1:8082
cd landing/backend
go run ./cmd/server

# Terminal 2: Vite di 127.0.0.1:5175, /api dan /go diproksi ke 8082
cd landing/frontend
npm ci
npm run dev
```

Buka http://127.0.0.1:5175. Variabel lingkungan backend ada di [backend/.env.example](backend/.env.example);
bawaannya sudah cocok untuk laptop, jadi tidak perlu file `.env`.

Font DIN berlisensi berbayar dan tidak ada di repo. Salin manual ke `frontend/public/fonts/din/`
(DIN-Light, DIN-Regular, DIN-Medium, DIN-Bold dalam woff2, sama dengan letter). Tanpa file itu halaman memakai D-DIN.

## Test

```bash
./scripts/check.sh              # termasuk gofmt, vet, staticcheck, go test, type check, eslint, prettier, vitest landing
./scripts/test-landing-e2e.sh   # Playwright Chromium + axe, backend 8082 dan Vite 5175 dijalankan sendiri
```

E2E memakai katalog uji [frontend/e2e/fixtures/catalog.json](frontend/e2e/fixtures/catalog.json), bukan
katalog asli. Screenshot cek visual (375x667, 390x844, 1440x900) ke `design-ref/hasil/landing/`:

```bash
cd landing/frontend && SCREENSHOTS=1 npx playwright test screenshots
```

## Deploy

```bash
cd landing/deploy
cp .env.example .env            # APP_ENV=production, TRUSTED_PROXIES=172.30.95.0/24
# salin font DIN ke ../frontend/public/fonts/din/ sebelum build
docker compose up -d --build
```

- Frontend (Nginx) hanya di `127.0.0.1:${LANDING_PORT:-8091}`. Akses publik lewat Cloudflare Tunnel yang
  mengarah ke port itu.
- Network sendiri `172.30.95.0/24` dengan gateway `172.30.95.1`. Nginx hanya mempercayai `CF-Connecting-IP`
  dari gateway itu, dan backend hanya mempercayai `X-Forwarded-For` dari subnet itu. Kalau subnet diganti,
  ubah juga `set_real_ip_from` di `frontend/nginx.conf` dan `TRUSTED_PROXIES`.
- Log klik: `docker compose logs landing-backend | grep "klik produk"`.
