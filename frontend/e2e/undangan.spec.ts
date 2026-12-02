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
  person,
  registerViaApi,
  readLetterButton,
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

    const envelope = envelopeButton(page)
    await envelope.click()
    // Ketukan kedua selama animasi diabaikan, jadi surat tidak dibuka dua kali.
    await envelope.click({ force: true })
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
      await envelopeButton(page).focus()
      await page.keyboard.press(key)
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
    for (const label of [
      'Bioskop',
      'Alamat',
      'Studio',
      'Tanggal',
      'Jam Tayang',
      'Jadwal Tukar Kartu',
    ]) {
      await expect(row(page, label)).toContainText('SOON')
    }
    const labels = await page.locator('dl > div > dt').allTextContents()
    expect(labels.map((l) => l.trim())).toEqual([
      'Bioskop',
      'Alamat',
      'Studio',
      'Tanggal',
      'Jam Tayang',
      'Jadwal Tukar Kartu',
    ])
    // Jam kumpul dan kapasitas tetap ada di data, tapi tidak tampil di kartu acara.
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
    await expect(row(page, 'Jam Tayang')).toContainText('19.00 WIB')
    await expect(page.locator('dl')).not.toContainText('18.15 WIB')
    // Hanya mulai.
    await expect(row(page, 'Jadwal Tukar Kartu').locator('dd')).toHaveText(
      '18 Desember 2026, 17.00 WIB',
    )
    await expect(row(page, 'Alamat')).toContainText('Mall Kota Kasablanka Lantai 2')
    await expect(
      row(page, 'Alamat').getByRole('link', { name: /Lihat di Google Maps/ }),
    ).toHaveAttribute('href', 'https://maps.example/kokas')
  })

  test('jadwal tukar kartu tampil sebagai rentang waktu', async ({ page, db }) => {
    const exchange = page
      .locator('dl > div')
      .filter({ has: page.getByText('Jadwal Tukar Kartu', { exact: true }) })
      .locator('dd')
    await db.setEvent({ exchange_at: '2026-12-16 19:00+07', exchange_until: '2026-12-16 20:00+07' })
    await openInvite(page)
    await expect(exchange).toHaveText('16 Desember 2026, 19.00 - 20.00 WIB')

    // Beda hari menurut WIB.
    await db.setEvent({ exchange_until: '2026-12-17 10:00+07' })
    await page.reload()
    await expect(exchange).toHaveText('16 Desember 2026 19.00 - 17 Desember 2026 10.00 WIB')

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

  test('baris status kursi hanya saat hampir habis, penuh, atau ditutup', async ({
    page,
    db,
    request,
  }) => {
    const notes = [/^Sisa \d+ kursi\.$/, /^Kursi penuh\./, /^Pendaftaran sudah ditutup\.$/]
    const visibleNotes = async () => {
      const found: string[] = []
      for (const re of notes) {
        if ((await page.getByText(re).count()) > 0) found.push(String(re))
      }
      return found
    }

    // 200 kursi kosong: tidak ada baris status.
    await openInvite(page)
    await expect(confirmButton(page)).toBeVisible()
    expect(await visibleNotes()).toEqual([])

    await db.setEvent({ capacity: 21 })
    await registerViaApi(request, [person('andi')])
    await page.reload()
    await expect(page.getByText('Sisa 20 kursi.', { exact: true })).toBeVisible()

    await db.setEvent({ capacity: 1 })
    await page.reload()
    await expect(
      page.getByText('Kursi penuh. Kamu masuk daftar tunggu kalau mendaftar sekarang.'),
    ).toBeVisible()
    await expect(confirmButton(page)).toBeVisible()

    await db.setEvent({ is_open: false })
    await page.reload()
    await expect(page.getByText('Pendaftaran sudah ditutup.', { exact: true })).toBeVisible()
    await expect(confirmButton(page)).toHaveCount(0)
  })

  test('sisa kursi diperbarui saat tab kembali terlihat', async ({ page, db, request }) => {
    await db.setEvent({ capacity: 20 })
    await openInvite(page)
    await expect(page.getByText('Sisa 20 kursi.', { exact: true })).toBeVisible()
    await registerViaApi(request, [person('andi')])
    await page.evaluate(() => {
      Object.defineProperty(document, 'visibilityState', { value: 'visible', configurable: true })
      document.dispatchEvent(new Event('visibilitychange'))
    })
    await expect(page.getByText('Sisa 19 kursi.', { exact: true })).toBeVisible()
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
