import type { Page } from '@playwright/test'

import { expect, test } from './fixtures'
import { acceptButton, envelopeButton, letterDialog, readLetterButton } from './helpers'

// Ujung V kantong depan, sama dengan komentar MINI_TOP di InviteOpening.vue.
const V_TIP = 0.564

const miniStamp = (page: Page) => page.locator('[inert] p', { hasText: 'CONFIDENTIAL' })

// Garis potongan V kantong: dari pojok kiri atas ke ujung V di tengah, lalu ke pojok kanan atas.
function vLineY(box: { x: number; y: number; width: number; height: number }, x: number) {
  const half = box.width / 2
  const fromEdge = Math.min(x - box.x, box.x + box.width - x)
  return box.y + (Math.max(fromEdge, 0) / half) * V_TIP * box.height
}

// Menunggu semua animasi terbatas selesai (cap, getar, judul), supaya kotak yang diukur posisi akhir.
async function animationsDone(page: Page) {
  await page.evaluate(() =>
    Promise.all(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().iterations !== Infinity)
        .map((a) => a.finished),
    ),
  )
}

for (const width of [320, 360, 375, 390, 414, 430, 1440]) {
  test(`lebar ${width}px: cap surat mini utuh di atas garis V kantong depan`, async ({ page }) => {
    await page.setViewportSize({ width, height: width === 1440 ? 900 : 800 })
    await page.goto('/?to=Budi%20Santoso%20Wicaksono%20Panjang')
    await envelopeButton(page).click()
    // Tombol baru aktif setelah cap mendarat.
    await expect(readLetterButton(page)).toBeFocused()
    await animationsDone(page)

    const stamp = await miniStamp(page).boundingBox()
    const pocket = await page.locator('img[src*="envelope-front"]').boundingBox()
    expect(stamp && pocket).toBeTruthy()
    const corners = [
      [stamp!.x, stamp!.y],
      [stamp!.x + stamp!.width, stamp!.y],
      [stamp!.x, stamp!.y + stamp!.height],
      [stamp!.x + stamp!.width, stamp!.y + stamp!.height],
    ]
    for (const [x, y] of corners) {
      expect(y, `sudut cap (${x}, ${y}) di bawah garis V`).toBeLessThan(vLineY(pocket!, x!))
    }
    // Cap terbaca: tidak lebih kecil dari teks kecil biasa.
    expect(stamp!.height).toBeGreaterThanOrEqual(14)
  })
}

test('surat mini ringkas: terjemahan dan masa berlaku display none, surat lengkap utuh dengan cap di bawah', async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await envelopeButton(page).click()
  await expect(acceptButton(page)).toBeVisible()
  for (const el of await page.locator('[inert] .translation, [inert] .valid').all()) {
    await expect(el).toHaveCSS('display', 'none')
  }
  await expect(page.locator('[inert] .translation')).toHaveCount(4)
  await expect(page.locator('[inert] .valid')).toHaveCount(1)

  await readLetterButton(page).click()
  const dialog = letterDialog(page)
  await expect(dialog.locator('.translation')).toHaveCount(4)
  for (const el of await dialog.locator('.translation, .valid').all()) {
    await expect(el).toBeVisible()
  }
  // Cap surat lengkap tetap di kanan bawah, di bawah judul.
  const [title, stamp] = await Promise.all([
    dialog.getByRole('heading', { name: 'AVENGERS: DOOMSDAY' }).boundingBox(),
    dialog.getByText('CONFIDENTIAL', { exact: true }).boundingBox(),
  ])
  expect(stamp!.y).toBeGreaterThan(title!.y + title!.height)
})
