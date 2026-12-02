import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page } from '@playwright/test'

const viewMore = (page: Page) => page.getByRole('button', { name: /View all|Show less/ })

async function ready(page: Page) {
  await page.goto('/')
  await expect(page.getByRole('link', { name: 'LIMITED Cut Off T-Shirt di Shopee' })).toBeVisible()
}

test('semua bagian tampil', async ({ page }) => {
  await ready(page)
  await expect(page.getByRole('heading', { level: 1 })).toHaveText(
    'No Void Minds x Avengers: Doomsday',
  )
  await expect(page.locator('video')).toHaveAttribute('aria-hidden', 'true')
  await expect(page.locator('video source').first()).toHaveAttribute('src', '/media/hero.webm')
  await expect(page.getByText('THE FUTURE IS IN YOUR HANDS.')).toBeVisible()
  await expect(page.locator('#produk [data-category="limited"]')).toHaveCount(6)
  await expect(
    page.getByRole('img', { name: 'Model memakai jaket DOOM di tengah kota yang hancur' }),
  ).toBeVisible()
  const rundown = page.getByRole('region', { name: 'Rundown' })
  await expect(rundown.getByRole('listitem')).toHaveText([
    /18\.30\s*Open gate & card exchange/,
    /19\.00\s*Screening Avengers: Doomsday/,
  ])
  // Hanya salinan pertama marquee yang terbaca, salinan kedua aria-hidden.
  await expect(
    page.getByRole('region', { name: 'Retail Release' }).getByRole('listitem'),
  ).toHaveCount(7)
  await expect(
    page.getByRole('contentinfo').getByRole('img', { name: 'No Void Minds' }),
  ).toBeVisible()
})

test('kartu dengan link membuka /go/{slug} di tab baru', async ({ page, context }) => {
  await ready(page)
  const card = page.getByRole('link', { name: 'LIMITED Cut Off T-Shirt di Shopee' })
  await expect(card).toHaveAttribute('href', '/go/cut-off-tshirt')
  await expect(card).toHaveAttribute('target', '_blank')
  await expect(card).toHaveAttribute('rel', 'noopener')
  // Tab baru diarahkan backend ke Shopee. Shopee dicegat supaya test tidak keluar ke internet.
  await context.route('https://shopee.co.id/**', (route) =>
    route.fulfill({ status: 200, contentType: 'text/html', body: 'shopee' }),
  )
  const [popup] = await Promise.all([context.waitForEvent('page'), card.click()])
  await popup.waitForURL('https://shopee.co.id/nvm-cut-off-tshirt-i.1.1')
})

test('kartu tanpa link bukan link dan bertuliskan Coming soon', async ({ page }) => {
  await ready(page)
  const card = page.locator('#produk li').filter({ hasText: 'Half Zipped Sweatshirt' })
  await expect(card).toContainText('Coming soon')
  await expect(card.getByRole('link')).toHaveCount(0)
})

test('View all dan Show less: aria-expanded berubah, fokus tetap di tombol', async ({ page }) => {
  await ready(page)
  const button = viewMore(page)
  await button.focus()
  await page.keyboard.press('Enter')
  await expect(button).toHaveText('Show less')
  await expect(button).toHaveAttribute('aria-expanded', 'true')
  await expect(button).toBeFocused()
  await expect(page.locator('[data-view="grid"] li')).toHaveCount(7)
  await expect(page.locator('[data-view="marquee"]')).toHaveCount(0)

  await page.keyboard.press('Space')
  await expect(button).toHaveText('View all')
  await expect(button).toHaveAttribute('aria-expanded', 'false')
  await expect(button).toBeFocused()
  await expect(page.locator('[data-view="marquee"]')).toBeVisible()
})

test('marquee berhenti saat ada fokus keyboard di dalamnya', async ({ page }) => {
  await ready(page)
  const track = page.locator('.marquee-track')
  const state = () => track.evaluate((el) => getComputedStyle(el).animationPlayState)
  expect(await state()).toBe('running')
  // Marquee ada tepat sebelum tombol, jadi Shift+Tab dari tombol masuk ke link terakhir di salinan pertama.
  await viewMore(page).focus()
  await page.keyboard.press('Shift+Tab')
  await expect(page.getByRole('link', { name: 'Supreme Charcoal - OVZ di Shopee' })).toBeFocused()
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
  await expect(row.getByRole('listitem')).toHaveCount(7)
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
  await expect(page.getByRole('link', { name: 'LIMITED Cut Off T-Shirt di Shopee' })).toBeVisible()
  await expect(page.getByRole('alert')).toHaveCount(0)
})

test('/go: link valid 302 ke Shopee, lainnya 302 ke /#produk', async ({ request }) => {
  const go = (slug: string) => request.get(`/go/${slug}`, { maxRedirects: 0 })
  let res = await go('doom')
  expect(res.status()).toBe(302)
  expect(res.headers()['location']).toBe('https://shopee.co.id/nvm-doom-i.1.2')
  // Slug tak dikenal dan produk yang belum punya link.
  for (const slug of ['tidak-ada', 'witch']) {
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
          .filter((r) => r.w < 44 || r.h < 44),
      )
      expect(small).toEqual([])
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
    for (const name of ['Our Limited Release', 'Our Retail Release', 'Rundown']) {
      await expect(page.getByRole('heading', { level: 2, name, exact: true })).toHaveCount(1)
    }
    await expect(page.getByRole('img', { name: 'Avengers: Doomsday', exact: true })).toBeVisible()
    await expect(
      page.getByRole('contentinfo').getByRole('img', { name: 'No Void Minds' }),
    ).toHaveAttribute('src', /logo-nvm\./)
  })

  test('WebP baru dipasang saat elemen masuk layar, logo hero langsung', async ({ page }) => {
    await ready(page)
    await expect(page.locator('[data-anim="logo-avengers-doomsday"]')).toHaveAttribute(
      'src',
      '/media/anim/logo-avengers-doomsday.webp',
    )
    await expect(page.locator('[data-anim="logo-avengers-doomsday"]')).toHaveAttribute(
      'fetchpriority',
      'high',
    )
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
    await expect(anims).toHaveCount(5)
    for (const img of await anims.all()) {
      await expect(img).toHaveAttribute('src', /\.png$/)
      await expect(img).toHaveCSS('opacity', '1')
    }
  })
})

test('foto produk webp 625x625, hanya dua kartu pertama tidak ditunda', async ({ page }) => {
  await ready(page)
  const imgs = page.locator('#produk li img')
  await expect(imgs).toHaveCount(6)
  for (const [i, img] of (await imgs.all()).entries()) {
    await expect(img).toHaveAttribute('src', /^\/products\/limited-[a-z-]+\.webp$/)
    await expect(img).toHaveAttribute('width', '625')
    await expect(img).toHaveAttribute('height', '625')
    await expect(img).toHaveAttribute('decoding', 'async')
    await expect(img).toHaveAttribute('loading', i < 2 ? 'eager' : 'lazy')
  }
  await expect(page.locator('#retail-list img').first()).toHaveAttribute('loading', 'lazy')
})
