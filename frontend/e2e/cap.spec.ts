import type { Page } from '@playwright/test'

import { expect, test } from './fixtures'
import { acceptButton, envelopeButton, letterDialog, readLetterButton } from './helpers'

// Ujung V kantong depan, sama dengan komentar MINI_TOP di InviteOpening.vue.
const V_TIP = 0.564

const FIRST_PARAGRAPH = "Agent, we've received intel on an incoming threat."
const PRESENCE = 'Your presence is required'

const miniStamp = (page: Page) => page.locator('[inert] p', { hasText: 'CONFIDENTIAL' })

interface Box {
  x: number
  y: number
  width: number
  height: number
}

// Garis potongan V kantong: dari pojok kiri atas ke ujung V di tengah, lalu ke pojok kanan atas.
function vLineY(box: Box, x: number) {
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

// Kotak setiap elemen di surat mini yang punya teks langsung dan tampil, selain cap dan teks sr-only.
function textBoxes(page: Page): Promise<(Box & { text: string })[]> {
  return page.locator('[inert] article').evaluate((article) =>
    [...article.querySelectorAll<HTMLElement>('*')]
      .filter(
        (el) =>
          !el.closest('.sr-only') &&
          el.textContent?.trim() !== 'CONFIDENTIAL' &&
          el.getClientRects().length > 0 &&
          [...el.childNodes].some((n) => n.nodeType === Node.TEXT_NODE && n.textContent?.trim()),
      )
      .map((el) => {
        const r = el.getBoundingClientRect()
        return { x: r.x, y: r.y, width: r.width, height: r.height, text: el.textContent!.trim() }
      }),
  )
}

const overlaps = (a: Box, b: Box) =>
  a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height

for (const width of [320, 360, 375, 390, 414, 430, 768, 1440]) {
  test(`lebar ${width}px: cap surat mini utuh di atas kantong dan tidak menimpa teks`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: width >= 768 ? 1000 : 800 })
    await page.goto('/?to=Budi%20Santoso%20Wicaksono%20Panjang')
    await envelopeButton(page).click()
    // Tombol baru aktif setelah cap mendarat.
    await expect(readLetterButton(page)).toBeFocused()
    await animationsDone(page)
    await expect(miniStamp(page)).toHaveCSS('opacity', '1')

    const stamp = (await miniStamp(page).boundingBox())!
    const pocket = (await page.locator('img[src*="envelope-front"]').boundingBox())!
    const corners = [
      [stamp.x, stamp.y],
      [stamp.x + stamp.width, stamp.y],
      [stamp.x, stamp.y + stamp.height],
      [stamp.x + stamp.width, stamp.y + stamp.height],
    ]
    for (const [x, y] of corners) {
      expect(y, `sudut cap (${x}, ${y}) di bawah garis V`).toBeLessThan(vLineY(pocket, x!))
    }

    const texts = await textBoxes(page)
    expect(texts.length).toBeGreaterThan(5)
    for (const t of texts) {
      expect(overlaps(stamp, t), `cap menimpa "${t.text}"`).toBe(false)
    }
    // Font cap tetap terbaca di HP: tidak di bawah 12px setelah surat diperkecil.
    if (width >= 375) {
      const scale = await miniStamp(page).evaluate((el) => {
        const r = el.closest('article')!.getBoundingClientRect()
        return r.width / (el.closest('article') as HTMLElement).offsetWidth
      })
      const fontSize = await miniStamp(page).evaluate((el) =>
        parseFloat(getComputedStyle(el).fontSize),
      )
      expect(fontSize * scale).toBeGreaterThanOrEqual(12)
    }
  })
}

test('surat mini ringkas, surat lengkap utuh dengan cap di kanan bawah', async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await envelopeButton(page).click()
  await expect(acceptButton(page)).toBeVisible()
  // Mini: salam, misi, dan judul tampil. Paragraf pertama, presence, terjemahan, masa berlaku display none.
  const mini = page.locator('[inert] article')
  await expect(mini.getByText('Dear Special Agent(s)...')).toBeVisible()
  await expect(mini.getByText('Your mission is simple:', { exact: false })).toBeVisible()
  await expect(mini.locator('h1')).toBeVisible()
  for (const text of [FIRST_PARAGRAPH, PRESENCE]) {
    await expect(mini.getByText(text, { exact: false })).toBeHidden()
  }
  for (const el of await mini.locator('.translation, .valid, .mini-hide').all()) {
    await expect(el).toHaveCSS('display', 'none')
  }
  // Cap mini di bawah judul.
  const [title, stamp] = await Promise.all([
    mini.locator('h1').boundingBox(),
    miniStamp(page).boundingBox(),
  ])
  expect(stamp!.y).toBeGreaterThan(title!.y + title!.height - 4)

  await readLetterButton(page).click()
  const dialog = letterDialog(page)
  for (const text of [FIRST_PARAGRAPH, PRESENCE]) {
    await expect(dialog.getByText(text, { exact: false })).toBeVisible()
  }
  await expect(dialog.locator('.translation')).toHaveCount(4)
  for (const el of await dialog.locator('.translation, .valid').all()) {
    await expect(el).toBeVisible()
  }
  // Cap surat lengkap tetap di kanan bawah: di bawah judul, di separuh kanan surat.
  const [dTitle, dStamp, article] = await Promise.all([
    dialog.getByRole('heading', { name: 'AVENGERS: DOOMSDAY' }).boundingBox(),
    dialog.getByText('CONFIDENTIAL', { exact: true }).boundingBox(),
    dialog.locator('article').boundingBox(),
  ])
  expect(dStamp!.y).toBeGreaterThan(dTitle!.y + dTitle!.height)
  expect(dStamp!.x + dStamp!.width / 2).toBeGreaterThan(article!.x + article!.width / 2)
})
