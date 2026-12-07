import { join } from 'node:path'

import AxeBuilder from '@axe-core/playwright'

import { expect, test } from './fixtures'
import { openInvite } from './helpers'
import { horizontalOverflow, smallTargets, states } from './states'

const WIDTHS = [320, 375, 768, 1024, 1360, 1440]
const HEIGHT = 900
const WCAG = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22a', 'wcag22aa']

for (const width of WIDTHS) {
  test.describe(`lebar ${width}px`, () => {
    test.use({ viewport: { width, height: HEIGHT } })

    for (const [name, reach] of Object.entries(states)) {
      test(`${name}: axe, tanpa scroll horizontal, kontrol minimal 44x44`, async ({
        page,
        db,
        request,
      }, testInfo) => {
        await reach({ page, db, request })
        // Fokus dari alur di atas dilepas, supaya screenshot dan axe melihat tampilan biasa.
        await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur())

        const shot = join(testInfo.project.outputDir, 'screenshots', `${name}-${width}.png`)
        await page.screenshot({ path: shot, fullPage: true })
        await testInfo.attach(`${name}-${width}.png`, { path: shot, contentType: 'image/png' })

        // Batas kursi dan daftar tunggu sudah dihapus: tidak boleh tersisa di halaman mana pun. "1 kursi" di
        // catatan Regular boleh, karena itu jatah per undangan, bukan sisa kursi.
        await expect(page.locator('body')).not.toContainText(
          /daftar tunggu|waitlist|kapasitas|sisa kursi|kursi (tersisa|penuh)/i,
        )
        expect(await horizontalOverflow(page), 'lebar konten melebihi layar').toBe(0)
        expect(await smallTargets(page), 'kontrol lebih kecil dari 44x44 px').toEqual([])

        const axe = await new AxeBuilder({ page }).withTags(WCAG).analyze()
        const violations = axe.violations.map(
          (v) => `${v.id} (${v.impact}): ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`,
        )
        expect(violations, 'pelanggaran axe-core').toEqual([])
      })
    }
  })
}
