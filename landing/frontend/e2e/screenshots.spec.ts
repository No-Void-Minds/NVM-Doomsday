import { mkdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

import { expect, test } from '@playwright/test'

// Hanya untuk cek visual manual, tidak ikut suite biasa: SCREENSHOTS=1 npx playwright test screenshots
const OUT = fileURLToPath(new URL('../../../design-ref/hasil/landing/', import.meta.url))
test.skip(!process.env.SCREENSHOTS, 'hanya dengan SCREENSHOTS=1')

const sizes = [
  { width: 375, height: 667 },
  { width: 390, height: 844 },
  { width: 1440, height: 900 },
]

for (const size of sizes) {
  test(`screenshot ${size.width}x${size.height}`, async ({ page }) => {
    mkdirSync(OUT, { recursive: true })
    await page.setViewportSize(size)
    await page.goto('/')
    await expect(page.getByRole('button', { name: 'View all' })).toBeVisible()
    // Semua gambar lazy dimuat dulu supaya screenshot penuh tidak bolong.
    await page.evaluate(async () => {
      for (const img of document.querySelectorAll('img')) {
        img.loading = 'eager'
      }
      await Promise.all([...document.images].map((i) => i.decode().catch(() => {})))
    })
    // Animasi hanya mulai saat terlihat, jadi semuanya digulir ke layar dulu, lalu ditunggu sampai frame
    // terakhir. Jeda tetap boleh di sini karena spec ini hanya alat cek visual, bukan test.
    for (const anim of await page.locator('[data-anim]').all()) {
      await anim.scrollIntoViewIfNeeded()
      await expect(anim).toHaveAttribute('src', /\.webp$/)
    }
    await page.waitForTimeout(5000)
    await page.evaluate(() => window.scrollTo(0, 0))
    const name = `${size.width}x${size.height}`
    await page.screenshot({ path: `${OUT}${name}-penuh.png`, fullPage: true })
    await page.locator('[data-view="marquee"]').screenshot({ path: `${OUT}${name}-marquee.png` })
    await page.getByRole('button', { name: 'View all' }).click()
    await expect(page.locator('[data-view="grid"]')).toBeVisible()
    await page
      .locator('#retail-list')
      .screenshot({ path: `${OUT}${name}-grid.png`, animations: 'disabled' })
  })
}
