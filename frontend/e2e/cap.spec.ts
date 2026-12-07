import type { Page } from '@playwright/test'

import { expect, test } from './fixtures'
import { acceptButton, envelopeButton, letterDialog, readLetterButton } from './helpers'

// Ujung V kantong depan, sama dengan komentar MINI_TOP di InviteOpening.vue.
const V_TIP = 0.564

const FIRST_PARAGRAPH = "Agent, we've received intel on an incoming threat."
const MISSION = 'Your mission is simple: show up, take your position, and witness the event.'
const PRESENCE = 'Your presence is'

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

// Kotak tiap baris teks yang tampil di surat mini (dari Range, jadi selebar hurufnya, bukan selebar paragraf),
// selain cap dan teks sr-only.
function textBoxes(page: Page): Promise<(Box & { text: string })[]> {
  return page.locator('[inert] article').evaluate((article) => {
    const out: (Box & { text: string })[] = []
    const walker = document.createTreeWalker(article, NodeFilter.SHOW_TEXT)
    for (let n = walker.nextNode(); n; n = walker.nextNode()) {
      const el = n.parentElement!
      if (
        !n.textContent?.trim() ||
        el.closest('.sr-only') ||
        el.textContent?.trim() === 'CONFIDENTIAL'
      ) {
        continue
      }
      const range = document.createRange()
      range.selectNodeContents(n)
      for (const r of range.getClientRects()) {
        if (r.width > 0 && r.height > 0) {
          out.push({ x: r.x, y: r.y, width: r.width, height: r.height, text: n.textContent.trim() })
        }
      }
    }
    return out
  })
}

const overlaps = (a: Box, b: Box) =>
  a.x < b.x + b.width && b.x < a.x + a.width && a.y < b.y + b.height && b.y < a.y + a.height

const corners = (b: Box) => [
  [b.x, b.y],
  [b.x + b.width, b.y],
  [b.x, b.y + b.height],
  [b.x + b.width, b.y + b.height],
]

for (const width of [320, 360, 375, 390, 414, 430, 768, 1024, 1440]) {
  test(`lebar ${width}px: surat mini utuh, cap di kanan "Your presence is required", tidak tertutup kantong`, async ({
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
    const texts = await textBoxes(page)
    for (const t of [FIRST_PARAGRAPH, MISSION, PRESENCE]) {
      expect(
        texts.some((b) => b.text.startsWith(t.slice(0, 20))),
        `"${t}" tampil`,
      ).toBe(true)
    }
    // Semua teks dan cap di atas garis V kantong depan dan di dalam layar.
    for (const box of [...texts, { ...stamp, text: 'CONFIDENTIAL' }]) {
      for (const [x, y] of corners(box)) {
        expect(y, `"${box.text}" (${x}, ${y}) tertutup kantong`).toBeLessThan(vLineY(pocket, x!))
        expect(y, `"${box.text}" keluar layar`).toBeGreaterThanOrEqual(0)
      }
    }
    for (const t of texts) {
      expect(overlaps(stamp, t), `cap menimpa "${t.text}"`).toBe(false)
    }
    // Cap di kanan kalimat presence, pada baris yang sama.
    const presence = texts.filter((b) => /^Your presence is|^required$/.test(b.text))
    const right = Math.max(...presence.map((b) => b.x + b.width))
    const mid = presence[0]!.y + presence[0]!.height / 2
    expect(stamp.x).toBeGreaterThan(right)
    expect(mid).toBeGreaterThan(stamp.y)
    expect(mid).toBeLessThan(stamp.y + stamp.height)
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

test('surat mini memuat semua teks Inggris, surat lengkap utuh dengan cap di kanan bawah', async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await envelopeButton(page).click()
  await expect(acceptButton(page)).toBeVisible()
  const mini = page.locator('[inert] article')
  await expect(mini.getByText('Dear Special Agent(s)...')).toBeVisible()
  for (const text of [FIRST_PARAGRAPH, MISSION, PRESENCE]) {
    await expect(mini.getByText(text, { exact: false })).toBeVisible()
  }
  await expect(mini.locator('h1')).toBeVisible()
  // Terjemahan dan masa berlaku hanya di surat lengkap.
  for (const el of await mini.locator('.translation, .valid').all()) {
    await expect(el).toHaveCSS('display', 'none')
  }

  await readLetterButton(page).click()
  const dialog = letterDialog(page)
  for (const text of [FIRST_PARAGRAPH, MISSION, PRESENCE]) {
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
