import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page } from '@playwright/test'

const carousel = (page: Page) =>
  page.getByRole('region', { name: 'Foto photoshoot koleksi Doomsday' })
const dot = (page: Page, n: number) => page.getByRole('button', { name: `Foto ${n} dari 9` })
const viewMore = (page: Page) => page.getByRole('button', { name: /View all|Show less/ })

async function ready(page: Page) {
  await page.goto('/')
  await expect(
    page.getByRole('link', { name: 'Doom Charcoal - OVZ di Shopee' }).first(),
  ).toBeVisible()
}

test('semua bagian tampil', async ({ page }) => {
  await ready(page)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(
    'No Void Minds x Avengers: Doomsday',
  )
  await expect(page.locator('video')).toHaveAttribute('aria-hidden', 'true')
  await expect(page.locator('video source').first()).toHaveAttribute('src', '/media/hero.webm')
  await expect(page.getByText('THE FUTURE IS IN YOUR HANDS.')).toBeVisible()
  // Section Limited sudah dihapus, yang tersisa hanya Retail.
  await expect(page.getByText(/limited/i)).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Our Limited Release' })).toHaveCount(0)
  await expect(carousel(page)).toBeVisible()
  const rundown = page.getByRole('region', { name: 'Rundown' })
  await expect(rundown.getByRole('listitem')).toHaveText([
    /^15\.00 - 19\.00 WIB\s*Ticket exchange and get the special package Doomsday Collection$/,
    /^20\.00 WIB\s*Witness Avengers: Doomsday$/,
    /^22\.45 WIB\s*Gratitude speech$/,
  ])
  await expect(rundown.getByText('Witness Avengers: Doomsday', { exact: true })).toHaveCSS(
    'color',
    'rgb(58, 157, 67)',
  )
  // Baris terakhir tidak lagi otomatis hijau.
  await expect(rundown.getByText('Gratitude speech', { exact: true })).not.toHaveCSS(
    'color',
    'rgb(58, 157, 67)',
  )
  // Posisi semula: setelah carousel photoshoot, sebelum Retail Release.
  const [carouselBox, rundownBox, retailBox] = await Promise.all(
    [carousel(page), rundown, page.getByRole('heading', { name: 'Our Retail Release' })].map((l) =>
      l.boundingBox(),
    ),
  )
  expect(carouselBox!.y + carouselBox!.height).toBeLessThanOrEqual(rundownBox!.y)
  expect(rundownBox!.y + rundownBox!.height).toBeLessThanOrEqual(retailBox!.y)
  // Hanya salinan pertama marquee yang terbaca, salinan kedua aria-hidden.
  await expect(
    page.getByRole('region', { name: 'Retail Release' }).getByRole('listitem'),
  ).toHaveCount(21)
  // Urutan tampil retail mengikuti katalog.
  const retailNames = page.locator('[data-view="marquee"] ul:not([aria-hidden]) li')
  await expect(retailNames.first()).toContainText('Doom')
  await expect(retailNames.nth(7)).toContainText('Doctor Doom')
  await expect(retailNames.last()).toContainText('Spider-Man')
  await expect(page.locator('main')).not.toContainText(/batch|Double Zip/i)
  // Durasi satu putaran ikut jumlah kartu: 21 x 40/7 detik, kecepatan per kartu sama seperti 7 kartu.
  await expect(page.locator('.marquee-track')).toHaveCSS('animation-duration', '120s')
  await expect(
    page.getByRole('contentinfo').getByRole('img', { name: 'No Void Minds' }),
  ).toBeVisible()
})

test('kartu dengan link membuka /go/{slug} di tab baru', async ({ page, context }) => {
  await ready(page)
  const card = page
    .locator('[data-view="marquee"] ul:not([aria-hidden])')
    .getByRole('link', { name: 'Doom Charcoal - OVZ di Shopee' })
  await expect(card).toHaveAttribute('href', '/go/doom')
  await expect(card).toHaveAttribute('target', '_blank')
  await expect(card).toHaveAttribute('rel', 'noopener')
  // Tab baru diarahkan backend ke Shopee. Shopee dicegat supaya test tidak keluar ke internet.
  await context.route('https://shopee.co.id/**', (route) =>
    route.fulfill({ status: 200, contentType: 'text/html', body: 'shopee' }),
  )
  // Kursor di atas pita menghentikan marquee, seperti pengunjung asli. Tanpa ini kartu terus bergerak dan
  // Playwright tidak pernah menganggapnya stabil untuk diklik.
  await page.locator('[data-view="marquee"]').hover()
  const [popup] = await Promise.all([context.waitForEvent('page'), card.click()])
  await popup.waitForURL('https://shopee.co.id/nvm-doom-i.1.2')
})

test('kartu TikTok Shop mengarah ke /go/{slug} dengan nama "di TikTok Shop"', async ({ page }) => {
  await ready(page)
  await page.getByRole('button', { name: /View all/ }).click()
  const card = page.getByRole('link', { name: 'Witch Charcoal - OVZ di TikTok Shop' })
  await expect(card).toHaveAttribute('href', '/go/witch')
  await expect(card).toHaveAttribute('target', '_blank')
})

test('kartu tanpa link bukan link dan tanpa label pengganti', async ({ page }) => {
  await ready(page)
  await page.getByRole('button', { name: /View all/ }).click()
  const card = page
    .locator('[data-view="grid"] li')
    .filter({ has: page.getByText('Mask', { exact: true }) })
  await expect(card).not.toContainText('Coming soon')
  await expect(card.getByRole('link')).toHaveCount(0)
})

test('6 produk punya sisi belakang: ketuk gambar menukar sisi, tanpa Coming soon', async ({
  page,
}) => {
  await ready(page)
  await page.getByRole('button', { name: /View all/ }).click()
  const grid = page.locator('[data-view="grid"]')
  await expect(grid.getByRole('button', { name: / tampak (depan|belakang)$/ })).toHaveCount(6)
  await expect(grid.locator('[data-side-dots]')).toHaveCount(6)
  await expect(grid).not.toContainText('Coming soon')
  // Mouse di atas kartu menampilkan sisi belakang, klik gambar kembali ke depan, link tidak terbuka.
  const witch = grid.getByRole('button', { name: /^Witch tampak (depan|belakang)$/ })
  await witch.hover()
  await expect(witch).toHaveAccessibleName('Witch tampak belakang')
  await witch.click()
  await expect(witch).toHaveAccessibleName('Witch tampak depan')
  await expect(page).toHaveURL('/')
})

test('View all dan Show less: aria-expanded berubah, fokus tetap di tombol', async ({ page }) => {
  await ready(page)
  const button = viewMore(page)
  await button.focus()
  await page.keyboard.press('Enter')
  await expect(button).toHaveText('Show less')
  await expect(button).toHaveAttribute('aria-expanded', 'true')
  await expect(button).toBeFocused()
  await expect(page.locator('[data-view="grid"] li')).toHaveCount(21)
  await expect(page.locator('[data-view="marquee"]')).toHaveCount(0)

  await page.keyboard.press('Space')
  await expect(button).toHaveText('View all')
  await expect(button).toHaveAttribute('aria-expanded', 'false')
  await expect(button).toBeFocused()
  await expect(page.locator('[data-view="marquee"]')).toBeVisible()
})

test('View all di 320px: 21 kartu dua kolom, kartu terakhir di tengah, tanpa overflow', async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 800 })
  await ready(page)
  await viewMore(page).click()
  const items = page.locator('[data-view="grid"] li')
  await expect(items).toHaveCount(21)
  const grid = await page.locator('[data-view="grid"]').boundingBox()
  const last = await items.last().boundingBox()
  expect(Math.abs(last!.x + last!.width / 2 - (grid!.x + grid!.width / 2))).toBeLessThan(2)
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
  ).toBeLessThanOrEqual(0)
})

test('marquee berhenti saat ada fokus keyboard di dalamnya', async ({ page }) => {
  await ready(page)
  const track = page.locator('.marquee-track')
  const state = () => track.evaluate((el) => getComputedStyle(el).animationPlayState)
  expect(await state()).toBe('running')
  // Marquee ada tepat sebelum tombol, jadi Shift+Tab dari tombol masuk ke elemen fokus terakhir di salinan
  // pertama: tombol gambar Iron Mask (kartu bersisi belakang punya tombol tukar sisi).
  await viewMore(page).focus()
  await page.keyboard.press('Shift+Tab')
  await expect(
    page
      .locator('[data-view="marquee"] ul:not([aria-hidden])')
      .getByRole('button', { name: /^Iron Mask tampak (depan|belakang)$/ }),
  ).toBeFocused()
  expect(await state()).toBe('paused')
  await viewMore(page).focus()
  expect(await state()).toBe('running')
})

test('gerak dikurangi: gambar diam, tanpa marquee bergerak', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await ready(page)
  await expect(page.locator('video')).toHaveCount(0)
  await expect(page.locator('main img[src="/media/hero-poster.jpg"]')).toBeVisible()
  await expect(page.locator('.marquee-track')).toHaveCount(0)
  const row = page.locator('[data-view="row"]')
  await expect(row.getByRole('listitem')).toHaveCount(21)
  expect(await row.evaluate((el) => getComputedStyle(el).overflowX)).toBe('auto')
})

test('katalog gagal dimuat, Try again memuat ulang', async ({ page }) => {
  let fail = true
  await page.route('**/api/catalog', (route) =>
    fail ? route.fulfill({ status: 500, body: '{}' }) : route.continue(),
  )
  await page.goto('/')
  const alert = page.getByRole('alert')
  await expect(alert).toContainText('load the collection')
  fail = false
  await alert.getByRole('button', { name: 'Try again' }).click()
  await expect(
    page.getByRole('link', { name: 'Doom Charcoal - OVZ di Shopee' }).first(),
  ).toBeVisible()
  await expect(page.getByRole('alert')).toHaveCount(0)
})

test('/go: link valid 302 ke Shopee, lainnya 302 ke /#produk', async ({ request }) => {
  const go = (slug: string) => request.get(`/go/${slug}`, { maxRedirects: 0 })
  let res = await go('doom')
  expect(res.status()).toBe(302)
  expect(res.headers()['location']).toBe('https://shopee.co.id/nvm-doom-i.1.2')
  // Link TikTok Shop juga lewat /go.
  res = await go('witch')
  expect(res.status()).toBe(302)
  expect(res.headers()['location']).toBe('https://vt.tiktok.com/ZSnvmwitch/')
  // Slug tak dikenal dan produk yang belum punya link.
  for (const slug of ['tidak-ada', 'mask']) {
    res = await go(slug)
    expect(res.status()).toBe(302)
    expect(res.headers()['location']).toBe('/#produk')
  }
})

for (const width of [320, 375, 768, 1024, 1440]) {
  test(`lebar ${width}px: axe, tanpa scroll horizontal, kontrol minimal 44x44`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 })
    await ready(page)
    const check = async () => {
      const axe = await new AxeBuilder({ page }).analyze()
      expect(axe.violations.map((v) => `${v.id}: ${v.help}`)).toEqual([])
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
      ).toBeLessThanOrEqual(0)
      const small = await page.evaluate(() =>
        [...document.querySelectorAll('a[href], button')]
          .filter((el) => !el.closest('[inert]'))
          .map((el) => {
            const r = el.getBoundingClientRect()
            return { text: el.textContent?.trim(), w: r.width, h: r.height }
          })
          // Kontrol yang disembunyikan CSS (bulatan di bawah 440px, panah mulai 440px) berukuran 0.
          .filter((r) => r.w + r.h > 0)
          .filter((r) => r.w < 44 || r.h < 44),
      )
      expect(small).toEqual([])
      // Teks hijau di panel Rundown hanya 3.13:1, jadi harus teks besar WCAG: 24px, atau 18.66px tebal.
      const accent = await page
        .getByRole('region', { name: 'Rundown' })
        .locator('span')
        .evaluateAll((els) =>
          els
            .filter((el) => getComputedStyle(el).color === 'rgb(58, 157, 67)')
            .map((el) => ({
              size: parseFloat(getComputedStyle(el).fontSize),
              weight: Number(getComputedStyle(el).fontWeight),
            })),
        )
      expect(accent.length).toBeGreaterThan(0)
      for (const { size, weight } of accent) {
        expect(size >= 24 || (size >= 18.66 && weight >= 700)).toBe(true)
      }
    }
    await check()
    await viewMore(page).click()
    // axe dijalankan setelah fade selesai, di tengah fade teks memang masih transparan.
    await expect(page.locator('[data-view="grid"]')).toHaveCSS('opacity', '1')
    await check()
  })
}

test.describe('animasi desainer', () => {
  test('judul section dan logo punya nama aksesibel', async ({ page }) => {
    await ready(page)
    for (const name of ['Our Retail Release', 'Rundown']) {
      await expect(page.getByRole('heading', { level: 2, name, exact: true })).toHaveCount(1)
    }
    await expect(page.getByRole('img', { name: 'Avengers: Doomsday', exact: true })).toBeVisible()
    await expect(
      page.getByRole('contentinfo').getByRole('img', { name: 'No Void Minds' }),
    ).toHaveAttribute('src', /logo-nvm\./)
  })

  test('logo Avengers resmi berupa gambar diam, tanpa animasi', async ({ page }) => {
    await ready(page)
    const logo = page.getByRole('img', { name: 'Avengers: Doomsday', exact: true })
    await expect(logo).toHaveAttribute('src', '/media/avengers-doomsday-logo.png')
    await expect(logo).toHaveAttribute('fetchpriority', 'high')
    await expect(logo).toHaveAttribute('width', '935')
    await expect(logo).toHaveAttribute('height', '526')
    await expect(logo).not.toHaveAttribute('data-anim')
    // Logo berlisensi tidak boleh diberi efek apa pun.
    expect(await logo.evaluate((el) => getComputedStyle(el).filter)).toBe('none')
    expect(await logo.evaluate((el) => getComputedStyle(el).opacity)).toBe('1')
  })

  test('WebP baru dipasang saat elemen masuk layar', async ({ page }) => {
    await ready(page)
    const retail = page.locator('[data-anim="heading-retail-release"]')
    // Ruangnya sudah ada sebelum terlihat: PNG dengan ukuran tetap, transparan.
    await expect(retail).toHaveAttribute('src', '/media/anim/heading-retail-release.png')
    await expect(retail).toHaveCSS('opacity', '0')
    await retail.scrollIntoViewIfNeeded()
    await expect(retail).toHaveAttribute('src', '/media/anim/heading-retail-release.webp')
    await expect(retail).toHaveCSS('opacity', '1')
    // Tidak diulang saat di-scroll kembali.
    await page.evaluate(() => window.scrollTo(0, 0))
    await retail.scrollIntoViewIfNeeded()
    await expect(retail).toHaveAttribute('src', '/media/anim/heading-retail-release.webp')
  })

  test('gerak dikurangi: semua memakai PNG dan langsung terlihat', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await ready(page)
    const anims = page.locator('[data-anim]')
    await expect(anims).toHaveCount(3)
    for (const img of await anims.all()) {
      await expect(img).toHaveAttribute('src', /\.png$/)
      await expect(img).toHaveCSS('opacity', '1')
    }
  })
})

test('foto produk webp 520x520, hanya empat kartu retail pertama tidak ditunda', async ({
  page,
}) => {
  await ready(page)
  // Retail: 4 kartu pertama langsung, sisanya dan seluruh salinan marquee ditunda.
  // Hanya gambar depan; gambar belakang selalu lazy.
  const retail = page.locator('[data-view="marquee"] ul:not([aria-hidden]) img[src$="-front.webp"]')
  await expect(retail).toHaveCount(21)
  for (const [i, img] of (await retail.all()).entries()) {
    await expect(img).toHaveAttribute('src', /^\/products\/retail-v2-[a-z-]+-front\.webp$/)
    await expect(img).toHaveAttribute('width', '520')
    await expect(img).toHaveAttribute('height', '520')
    await expect(img).toHaveAttribute('decoding', 'async')
    await expect(img).toHaveAttribute('loading', i < 4 ? 'eager' : 'lazy')
  }
  for (const img of await page
    .locator(
      '[data-view="marquee"] ul[aria-hidden] img, [data-view="marquee"] img[src$="-back.webp"]',
    )
    .all()) {
    await expect(img).toHaveAttribute('loading', 'lazy')
  }
})

test.describe('carousel photoshoot', () => {
  // Viewport tinggi supaya carousel langsung terlihat dan tidak ditahan IntersectionObserver.
  const tall = { width: 1280, height: 4000 }
  const current = (page: Page) => carousel(page).locator('button[aria-current="true"]')

  test('9 foto berurutan dengan alt, srcset, dan hanya foto pertama tidak ditunda', async ({
    page,
  }) => {
    await ready(page)
    const imgs = carousel(page).getByRole('img')
    await expect(imgs).toHaveCount(9)
    const model = 'Model memakai kaos Doomsday No Void Minds di set bertema Avengers: Doomsday'
    const alts = Array<string>(9).fill(model)
    alts[5] = 'Doomsday T-Shirt Vol. 3, latest drop, enam desain kaos'
    alts[7] = 'Logo Marvel Studios Avengers: Doomsday'
    for (const [i, alt] of alts.entries()) {
      await expect(imgs.nth(i)).toHaveAccessibleName(alt)
    }
    for (const [i, img] of (await imgs.all()).entries()) {
      const n = String(i + 1).padStart(2, '0')
      await expect(img).toHaveAttribute(
        'srcset',
        `/slides/doomsday-feed-${n}-640.webp 640w, /slides/doomsday-feed-${n}.webp 1080w`,
      )
      await expect(img).toHaveAttribute('src', `/slides/doomsday-feed-${n}.webp`)
      await expect(img).toHaveAttribute('width', '1080')
      await expect(img).toHaveAttribute('height', '1350')
      await expect(img).toHaveAttribute('loading', i === 0 ? 'eager' : 'lazy')
    }
    await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
      'content',
      'https://doomsday.novoidminds.com/slides/doomsday-feed-01.webp',
    )
  })

  test('bulatan memindahkan foto dan aria-current ikut', async ({ page }) => {
    await ready(page)
    await expect(current(page)).toHaveAccessibleName('Foto 1 dari 9')
    await dot(page, 4).click()
    await expect(dot(page, 4)).toHaveAttribute('aria-current', 'true')
    await expect(current(page)).toHaveCount(1)
    const track = carousel(page).locator('.carousel-track')
    await expect
      .poll(() => track.evaluate((el) => Math.round(el.scrollLeft / el.clientWidth)))
      .toBe(3)
  })

  test('autoplay maju tiap 5 detik, jeda menghentikannya', async ({ page }) => {
    await page.clock.install()
    await page.setViewportSize(tall)
    await ready(page)
    await page.mouse.move(0, 0)
    await page.clock.runFor(5000)
    await expect(current(page)).toHaveAccessibleName('Foto 2 dari 9')

    const pause = carousel(page).getByRole('button', { name: 'Jeda slide' })
    await expect(pause).toHaveAttribute('aria-pressed', 'false')
    await pause.click()
    await page.mouse.move(0, 0)
    const play = carousel(page).getByRole('button', { name: 'Putar slide' })
    await expect(play).toHaveAttribute('aria-pressed', 'true')
    await page.clock.runFor(30000)
    await expect(current(page)).toHaveAccessibleName('Foto 2 dari 9')

    await play.click()
    await page.mouse.move(0, 0)
    await page.clock.runFor(5000)
    await expect(current(page)).toHaveAccessibleName('Foto 3 dari 9')
  })

  test('panah kiri dan kanan memindahkan foto saat fokus di carousel', async ({ page }) => {
    await ready(page)
    await carousel(page).locator('.carousel-track').focus()
    await page.keyboard.press('ArrowRight')
    await expect(current(page)).toHaveAccessibleName('Foto 2 dari 9')
    await page.keyboard.press('ArrowLeft')
    await page.keyboard.press('ArrowLeft')
    await expect(current(page)).toHaveAccessibleName('Foto 9 dari 9')
  })

  test('di bawah 440px: bulatan hanya penanda, navigasi lewat tombol panah', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 800 })
    await ready(page)
    // Bulatan tombol tersembunyi, bulatan penanda aria-hidden.
    await expect(carousel(page).getByRole('button', { name: /^Foto \d dari 9$/ })).toHaveCount(0)
    const prev = carousel(page).getByRole('button', { name: 'Foto sebelumnya' })
    const next = carousel(page).getByRole('button', { name: 'Foto berikutnya' })
    await expect(prev).toBeVisible()
    await expect(next).toBeVisible()
    const live = carousel(page).locator('[aria-live="polite"]')

    await next.click()
    await expect(live).toHaveText('Foto 2 dari 9')
    const track = carousel(page).locator('.carousel-track')
    await expect
      .poll(() => track.evaluate((el) => Math.round(el.scrollLeft / el.clientWidth)))
      .toBe(1)
    await prev.click()
    await prev.click()
    await expect(live).toHaveText('Foto 9 dari 9')
  })

  test('mulai 440px: bulatan tombol 44x44, panah tersembunyi', async ({ page }) => {
    await page.setViewportSize({ width: 440, height: 800 })
    await ready(page)
    await expect(carousel(page).getByRole('button', { name: /^Foto \d dari 9$/ })).toHaveCount(9)
    await expect(carousel(page).getByRole('button', { name: 'Foto berikutnya' })).toBeHidden()
    const box = await dot(page, 9).boundingBox()
    expect(box?.width).toBeGreaterThanOrEqual(44)
    expect(box?.height).toBeGreaterThanOrEqual(44)
  })

  test('autoplay tidak mengubah teks yang dibacakan', async ({ page }) => {
    await page.clock.install()
    await page.setViewportSize(tall)
    await ready(page)
    await page.mouse.move(0, 0)
    await page.clock.runFor(5000)
    await expect(current(page)).toHaveAccessibleName('Foto 2 dari 9')
    await expect(carousel(page).locator('[aria-live="polite"]')).toHaveText('')
  })

  test('carousel di desktop maksimal 560px dan di tengah', async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 })
    await ready(page)
    const box = await carousel(page).boundingBox()
    expect(box!.width).toBeLessThanOrEqual(560)
    expect(Math.abs(box!.x + box!.width / 2 - 720)).toBeLessThanOrEqual(1)
  })

  test('gerak dikurangi: tanpa autoplay dan tombol jeda, bulatan tetap jalan', async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.clock.install()
    await page.setViewportSize(tall)
    await ready(page)
    await expect(carousel(page).getByRole('button', { name: /slide$/ })).toHaveCount(0)
    await page.clock.runFor(30000)
    await expect(current(page)).toHaveAccessibleName('Foto 1 dari 9')
    await dot(page, 3).click()
    await expect(current(page)).toHaveAccessibleName('Foto 3 dari 9')
  })
})
