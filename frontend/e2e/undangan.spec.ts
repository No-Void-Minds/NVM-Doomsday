import type { Page } from '@playwright/test'

import { expect, test } from './fixtures'
import { BASE_URL } from './env'
import {
  acceptButton,
  accountField,
  confirmButton,
  envelopeButton,
  INVITE_HEADING,
  letterDialog,
  miniLetterButton,
  openInvite,
  openingStarted,
  person,
  registerViaApi,
  readLetterButton,
  statusLoaded,
} from './helpers'

test.describe('amplop pembuka', () => {
  // Segel 200 ms, tutup 350 ms, surat naik 500 ms.
  const OPEN_MS = 1050
  // Judul per huruf 1080 ms, lalu cap 180 ms. Tombol baru aktif saat cap mendarat.
  const TITLE_MS = 1080
  const STAMP_MS = 180
  const heading = (page: Page) => page.getByRole('heading', { level: 1, name: INVITE_HEADING })

  test('mengetuk amplop: surat menyembul, tombol aktif setelah cap, fokus ke Read full letter', async ({
    page,
  }) => {
    await page.clock.install()
    await page.goto('/?to=Budi%20Santoso')
    await expect(
      page.getByRole('heading', { level: 1, name: "There's a Letter for you" }),
    ).toBeVisible()
    await expect(page.getByText('For Budi Santoso')).toBeVisible()
    await expect(page.getByText('Tap to open')).toBeVisible()
    await statusLoaded(page)

    const envelope = envelopeButton(page)
    await envelope.click()
    // Ketukan kedua selama cek ulang dan animasi diabaikan, jadi surat tidak dibuka dua kali.
    await envelope.click({ force: true })
    await openingStarted(page)
    await page.clock.runFor(OPEN_MS)
    await expect(envelope).toHaveCount(0)

    // Sebelum cap mendarat, kedua tombol belum bisa ditekan.
    const actions = page.locator('[inert]').filter({ has: page.getByText('Accept') })
    await expect(actions).toHaveCount(1)
    await page.clock.runFor(TITLE_MS)
    await expect(actions).toHaveCount(1)
    await page.clock.runFor(STAMP_MS + 300)
    await expect(actions).toHaveCount(0)

    await expect(readLetterButton(page)).toBeFocused()
    await acceptButton(page).click()
    await expect(heading(page)).toBeFocused()
  })

  for (const key of ['Enter', 'Space']) {
    test(`${key} pada amplop membuka surat`, async ({ page }) => {
      await page.clock.install()
      await page.goto('/')
      await statusLoaded(page)
      await envelopeButton(page).focus()
      await page.keyboard.press(key)
      await openingStarted(page)
      await page.clock.runFor(OPEN_MS + TITLE_MS + STAMP_MS + 300)
      await expect(readLetterButton(page)).toBeFocused()
      await page.keyboard.press('Tab')
      await expect(acceptButton(page)).toBeFocused()
    })
  }

  test('goyang jalan tepat dua kali lalu berhenti', async ({ page }) => {
    await page.clock.install()
    await page.goto('/')
    const wobble = page.locator('.hint-wobble')
    await expect(wobble).toHaveCount(0)
    // Goyang dijadwalkan setelah status open dimuat.
    await statusLoaded(page)
    for (let run = 0; run < 2; run++) {
      await page.clock.runFor(run === 0 ? 1500 : 2500)
      await expect(wobble).toHaveCount(1)
      await page.clock.runFor(1100)
      await expect(wobble).toHaveCount(0)
    }
    await page.clock.runFor(30_000)
    await expect(wobble).toHaveCount(0)
  })

  test('goyang tidak jalan sama sekali kalau pengunjung menggulir sebelum mulai', async ({
    page,
  }) => {
    await page.clock.install()
    await page.goto('/')
    await statusLoaded(page)
    // Di layar tinggi halaman amplop tidak bisa digulir, jadi event scroll dikirim langsung.
    await page.evaluate(() => window.dispatchEvent(new Event('scroll')))
    for (let i = 0; i < 6; i++) {
      await page.clock.runFor(1000)
      await expect(page.locator('.hint-wobble')).toHaveCount(0)
    }
  })

  test('gerak dikurangi: surat langsung di posisi akhir dengan cap dan kedua tombol', async ({
    page,
  }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/')
    await envelopeButton(page).click()
    await expect(readLetterButton(page)).toBeFocused()
    await expect(acceptButton(page)).toBeVisible()
    await expect(page.locator('[inert]').filter({ has: page.getByText('Accept') })).toHaveCount(0)
    // Cap di surat kecil sudah di tempat tanpa dicap ulang.
    await expect(page.getByText('CONFIDENTIAL').first()).toHaveCSS('opacity', '1')
  })

  test('Read full letter membuka dialog dengan judul, tanggal, dan salam; Escape menutup', async ({
    page,
    db,
  }) => {
    await db.setEvent({ show_at: '2026-12-16 19:00+07' })
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/?to=Budi%20Santoso')
    await envelopeButton(page).click()
    await readLetterButton(page).click()

    const dialog = letterDialog(page)
    await expect(dialog).toBeVisible()
    // Huruf judul di surat kecil dibungkus satu per satu, tapi di dialog nama aksesibelnya kata utuh.
    await expect(
      dialog.getByRole('heading', { level: 1, name: 'AVENGERS: DOOMSDAY' }),
    ).toBeVisible()
    await expect(dialog.getByText('INVITATION - 16/12/2026')).toBeVisible()
    await expect(dialog.getByText('16/12/26', { exact: true })).toBeVisible()
    await expect(dialog.getByText('Dear Agent Budi Santoso...')).toBeVisible()

    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()
    await expect(readLetterButton(page)).toBeFocused()
  })

  test('mengetuk surat kecil membuka dialog yang sama, Close menutup dan fokus kembali', async ({
    page,
  }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/')
    await envelopeButton(page).click()
    await expect(page.getByText('INVITATION - TBA').first()).toBeVisible()
    await miniLetterButton(page).click()

    const dialog = letterDialog(page)
    await expect(dialog.getByText('INVITATION - TBA')).toBeVisible()
    await expect(dialog.getByText('Dear Special Agent(s)...')).toBeVisible()
    // Dua tombol Close: ikon X di pojok kanan atas dan teks di bawah kartu.
    await dialog.getByRole('button', { name: 'Close' }).last().click()
    await expect(dialog).toBeHidden()
    await expect(miniLetterButton(page)).toBeFocused()

    await readLetterButton(page).click()
    await dialog.getByRole('button', { name: 'Close' }).first().click()
    await expect(dialog).toBeHidden()
    await expect(readLetterButton(page)).toBeFocused()
  })

  test('Accept di dalam dialog membuka halaman undangan', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/')
    await envelopeButton(page).click()
    await readLetterButton(page).click()
    await letterDialog(page).getByRole('button', { name: 'Accept' }).click()
    await expect(heading(page)).toBeFocused()
  })

  test('diingat per sesi: muat ulang tidak menampilkan amplop, tab baru menampilkannya lagi', async ({
    page,
    context,
  }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/')
    await envelopeButton(page).click()
    await acceptButton(page).click()
    await page.reload()
    await expect(heading(page)).toBeVisible()
    await expect(envelopeButton(page)).toHaveCount(0)

    // sessionStorage tidak dibagi antar tab.
    const other = await context.newPage()
    await other.goto('/')
    await expect(envelopeButton(other)).toBeVisible()
  })

  test('nama ganda di ?to= diabaikan', async ({ page }) => {
    await page.goto('/?to=Budi&to=Sari')
    await expect(
      page.getByRole('heading', { level: 1, name: "There's a Letter for you" }),
    ).toBeVisible()
    await expect(page.getByText(/^For /)).toHaveCount(0)
  })
})

test.describe('halaman undangan', () => {
  const row = (page: Page, label: string) =>
    page.locator('dl > div').filter({ has: page.getByText(label, { exact: true }) })

  test('kartu acara: SOON untuk data kosong, nilai dari database saat terisi', async ({
    page,
    db,
  }) => {
    await openInvite(page)
    await expect(page.getByRole('img', { name: 'Avengers: Doomsday' })).toBeVisible()
    for (const label of ['Lokasi', 'Alamat', 'Tanggal', 'Waktu', 'Ticket Exchange']) {
      await expect(row(page, label)).toContainText('SOON')
    }
    const labels = await page.locator('dl > div > dt').allTextContents()
    expect(labels.map((l) => l.trim())).toEqual([
      'Lokasi',
      'Alamat',
      'Tanggal',
      'Waktu',
      'Ticket Exchange',
    ])
    // Catatan acara jadi footnote di bawah kartu, bukan baris Bonus.
    await expect(row(page, 'Bonus')).toHaveCount(0)
    const footnote = page
      .locator('article')
      .getByText('*Free food & beverage for the first 100 people', { exact: true })
    await expect(footnote).toBeVisible()
    await expect(footnote).toHaveCSS('font-size', '14px')
    await expect(footnote).toHaveCSS('color', 'rgb(74, 103, 96)')
    // Satu garis per pemisah: baris berimpit tanpa celah, hanya garis atas, kecuali baris terakhir yang juga
    // bergaris bawah.
    const lines = await page.locator('dl > div').evaluateAll((rows) =>
      rows.map((r) => {
        const s = getComputedStyle(r)
        const box = r.getBoundingClientRect()
        return { top: s.borderTopWidth, bottom: s.borderBottomWidth, y: box.top, end: box.bottom }
      }),
    )
    lines.forEach((l, i) => {
      expect(l.top).toBe('1px')
      expect(l.bottom).toBe(i === lines.length - 1 ? '1px' : '0px')
      if (i > 0) {
        expect(Math.abs(l.y - lines[i - 1]!.end)).toBeLessThan(1)
      }
    })
    // Teks highlight di bawah logo, label lama "Watch Party:" sudah tidak ada.
    const highlight = page.getByText('Watch Party & Fashion Showcase', { exact: true }).first()
    await expect(highlight).toHaveCSS('text-transform', 'uppercase')
    await expect(highlight).toHaveCSS('font-weight', '700')
    await expect(page.getByText('Watch Party:')).toHaveCount(0)
    // Jam kumpul, studio, dan kapasitas tetap ada di data, tapi tidak tampil di kartu acara.
    await expect(row(page, 'Studio')).toHaveCount(0)
    await expect(row(page, 'Jam Kumpul')).toHaveCount(0)
    await expect(row(page, 'Kapasitas Kursi')).toHaveCount(0)

    await db.setEvent({
      show_at: '2026-12-18 19:00+07',
      gather_at: '2026-12-18 18:15+07',
      exchange_at: '2026-12-18 17:00+07',
      address: 'Mall Kota Kasablanka Lantai 2, Jakarta Selatan 12870',
    })
    await db.query(`UPDATE event_config SET map_url = 'https://maps.example/kokas'`)
    await page.reload()
    await expect(row(page, 'Tanggal')).toContainText('Jumat, 18 Desember 2026')
    // show_until kosong: cukup jam mulai.
    await expect(row(page, 'Waktu').locator('dd')).toHaveText('19.00 WIB')
    await expect(page.locator('dl')).not.toContainText('18.15 WIB')
    // Hanya mulai.
    await expect(row(page, 'Ticket Exchange').locator('dd')).toHaveText('17.00 WIB')
    await expect(row(page, 'Alamat')).toContainText('Mall Kota Kasablanka Lantai 2')
    await expect(
      row(page, 'Alamat').getByRole('link', { name: /Lihat di Google Maps/ }),
    ).toHaveAttribute('href', 'https://maps.example/kokas')
  })

  test('ticket exchange tampil sebagai rentang jam, footnote hilang kalau catatan kosong', async ({
    page,
    db,
  }) => {
    const exchange = row(page, 'Ticket Exchange').locator('dd')
    await db.setEvent({
      exchange_at: '2026-12-16 15:00+07',
      exchange_until: '2026-12-16 18:00+07',
      event_note: null,
    })
    await openInvite(page)
    await expect(exchange).toHaveText('15.00 - 18.00 WIB')
    await expect(page.locator('article').getByText(/^\*/)).toHaveCount(0)

    await db.setEvent({ exchange_until: null, exchange_at: null })
    await page.reload()
    await expect(exchange).toHaveText('SOON')
  })

  test('formulir tersembunyi sampai Konfirmasi Kehadiran diklik, lalu fokus ke Nama Akun', async ({
    page,
  }) => {
    await openInvite(page)
    await expect(accountField(page)).toHaveCount(0)
    await confirmButton(page).click()
    await expect(confirmButton(page)).toHaveCount(0)
    await expect(page.getByRole('heading', { name: 'Konfirmasi Kehadiran' })).toBeVisible()
    await expect(accountField(page)).toBeFocused()
  })

  test('tanpa baris status kursi, hanya catatan saat pendaftaran ditutup', async ({
    page,
    db,
    request,
  }) => {
    await registerViaApi(request, [person('andi')])
    await openInvite(page)
    await expect(confirmButton(page)).toBeVisible()
    await expect(page.locator('main')).not.toContainText(/kursi|daftar tunggu|kapasitas/i)

    await db.setEvent({ is_open: false })
    await page.reload()
    await expect(page.getByText('Pendaftaran sedang ditutup.', { exact: true })).toBeVisible()
    await expect(confirmButton(page)).toHaveCount(0)
  })

  test('status ditutup diperbarui saat tab kembali terlihat', async ({ page, db }) => {
    await openInvite(page)
    await expect(confirmButton(page)).toBeVisible()
    await db.setEvent({ is_open: false })
    await page.evaluate(() => {
      Object.defineProperty(document, 'visibilityState', { value: 'visible', configurable: true })
      document.dispatchEvent(new Event('visibilitychange'))
    })
    await expect(page.getByText('Pendaftaran sedang ditutup.', { exact: true })).toBeVisible()
  })

  test('hero memakai video, dan gambar diam saat gerak dikurangi', async ({ page, browser }) => {
    await openInvite(page)
    const video = page.locator('video')
    await expect(video).toHaveCount(1)
    await expect(video).toHaveAttribute('poster', '/doomsday/invite/hero-poster.jpg')
    expect(await video.evaluate((v: HTMLVideoElement) => v.muted && v.loop && v.autoplay)).toBe(
      true,
    )

    const context = await browser.newContext({ reducedMotion: 'reduce', baseURL: BASE_URL })
    const reduced = await context.newPage()
    await openInvite(reduced)
    await expect(reduced.locator('video')).toHaveCount(0)
    await expect(reduced.locator('img[src="/doomsday/invite/hero-poster.jpg"]')).toBeVisible()
    await context.close()
  })

  test('detail acara gagal dimuat, lalu pulih dengan Coba lagi', async ({
    page,
    allowConsoleError,
  }) => {
    // 502 sengaja dibuat test ini, jadi baris console dari Chrome untuk respons itu diizinkan.
    allowConsoleError(/status of 502/)
    let fail = true
    await page.route('**/api/event', (route) =>
      fail ? route.fulfill({ status: 502, body: 'Bad Gateway' }) : route.continue(),
    )
    await openInvite(page)
    await expect(page.getByRole('alert')).toContainText('Detail acara gagal dimuat.')
    fail = false
    await page.getByRole('button', { name: 'Coba lagi' }).click()
    await expect(page.getByRole('img', { name: 'Avengers: Doomsday' })).toBeVisible()
  })
})
