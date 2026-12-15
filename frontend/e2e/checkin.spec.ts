import type { Page } from '@playwright/test'

import { expect, test } from './fixtures'
import { loginAdmin, openAdminTab, openInvite, person, registerViaApi } from './helpers'
import { horizontalOverflow, smallTargets } from './states'

const searchField = (page: Page) => page.getByRole('textbox', { name: 'Cari kode atau nama' })
const card = (page: Page, code: string) => page.locator(`li[data-registration="${code}"]`)

test('check-in: cari kode tanpa awalan dan nama tamu, check-in, ditekan admin lain, batal', async ({
  page,
  db,
  request,
}) => {
  await db.addNames('vip', 'vip_rani')
  const vip = await registerViaApi(request, [
    { ...person('Rani Wulandari', 'vip_rani'), size: 'L' },
    { ...person('Tono Sugiarto'), size: 'XL' },
  ])
  const solo = await registerViaApi(request, [person('Budi')])
  const gone = await registerViaApi(request, [person('Citra')])
  await db.query(`UPDATE registrations SET status = 'cancelled' WHERE code = $1`, [gone.code])

  await loginAdmin(page)
  await openAdminTab(page, 'Check-in')
  await expect(page).toHaveURL(/\/admin\?tab=checkin$/)
  // Tiga peserta dari registrasi yang tidak batal: Rani, tamunya, dan Budi.
  await expect(page.getByText('Hadir 0 dari 3 peserta')).toBeVisible()
  await expect(
    page.getByText('Ketik kode registrasi atau nama untuk mencari pendaftar.'),
  ).toBeVisible()

  await searchField(page).fill('zzz-tidak-ada')
  await expect(page.getByText('Tidak ada pendaftar yang cocok.')).toBeVisible()

  // Kode tanpa NVM-DD- dan huruf kecil.
  await searchField(page).fill(vip.code.replace('NVM-DD-', '').toLowerCase())
  const result = card(page, vip.code)
  await expect(result).toBeVisible()
  await expect(page.locator('li[data-registration]')).toHaveCount(1)
  await expect(result).toContainText('VIP +1')
  await expect(result).toContainText('Rani Wulandari, size L')
  await expect(result).toContainText('Tono Sugiarto, size XL')
  await expect(result).toContainText('Belum check-in')

  // Nama tamu, sebagian.
  await searchField(page).fill('sugiar')
  await expect(card(page, vip.code)).toBeVisible()

  // Admin kedua membuka hasil yang sama sebelum admin pertama check-in, jadi tampilannya masih lama.
  const other = await page.context().newPage()
  await other.goto('/admin?tab=checkin')
  await searchField(other).fill(vip.code)
  await expect(card(other, vip.code)).toContainText('Belum check-in')

  const button = result.getByRole('button', { name: /^Check-in/ })
  expect((await button.boundingBox())!.height).toBeGreaterThanOrEqual(48)
  await button.click()
  await expect(result).toContainText('Sudah check-in')
  await expect(result).toContainText(/\d{2}\.\d{2} WIB, \d{2}\/\d{2}\/\d{4}/)
  await expect(page.getByText('Hadir 2 dari 3 peserta')).toBeVisible()
  await expect(button).toHaveCount(0)
  const firstAt = await db.query<{ at: Date }>(
    'SELECT checked_in_at AS at FROM registrations WHERE code = $1',
    [vip.code],
  )

  // Admin kedua tetap menekan: waktu pertama tidak ditimpa, layar menyebut sudah check-in.
  await card(other, vip.code)
    .getByRole('button', { name: /^Check-in/ })
    .click()
  await expect(card(other, vip.code)).toContainText(/Sudah check-in pukul \d{2}\.\d{2} WIB/)
  const afterAt = await db.query<{ at: Date }>(
    'SELECT checked_in_at AS at FROM registrations WHERE code = $1',
    [vip.code],
  )
  expect(afterAt[0]!.at.getTime()).toBe(firstAt[0]!.at.getTime())
  await other.close()

  // Batal check-in dengan konfirmasi. Ditolak dulu, lalu diterima.
  const undo = result.getByRole('button', { name: /^Batalkan check-in/ })
  page.once('dialog', (d) => void d.dismiss())
  await undo.click()
  await expect(result).toContainText('Sudah check-in')
  page.once('dialog', (d) => void d.accept())
  await undo.click()
  await expect(result).toContainText('Belum check-in')
  await expect(page.getByText('Hadir 0 dari 3 peserta')).toBeVisible()

  // Registrasi batal tampil dengan label, tanpa tombol check-in.
  await searchField(page).fill('citra')
  await expect(card(page, gone.code)).toContainText('Registrasi batal')
  await expect(card(page, gone.code).getByRole('button')).toHaveCount(0)

  // Rekap ikut menghitung.
  await searchField(page).fill(solo.code)
  await card(page, solo.code)
    .getByRole('button', { name: /^Check-in/ })
    .click()
  await expect(page.getByText('Hadir 1 dari 3 peserta')).toBeVisible()
  await openAdminTab(page, 'Rekap')
  await expect(page.locator('dl > div').filter({ hasText: 'Sudah check-in' })).toContainText(
    '1 peserta',
  )
})

test('check-in: jaringan putus menampilkan Coba lagi, tombol tidak terkirim dua kali', async ({
  page,
  request,
  allowConsoleError,
}) => {
  allowConsoleError(/ERR_INTERNET_DISCONNECTED/)
  const solo = await registerViaApi(request, [person('Budi')])
  await loginAdmin(page)
  await page.goto('/admin?tab=checkin')
  await searchField(page).fill(solo.code)
  const result = card(page, solo.code)

  let posts = 0
  let release: () => void = () => {}
  const held = new Promise<void>((r) => (release = r))
  await page.route('**/api/admin/registrations/*/checkin', async (route) => {
    posts++
    await held
    await route.abort('internetdisconnected')
  })
  const button = result.getByRole('button', { name: /^(Check-in|Mengirim)/ })
  await button.click()
  await expect(button).toBeDisabled()
  await button.click({ force: true }).catch(() => {})
  release()
  await expect(result.getByRole('alert')).toContainText('Tidak bisa terhubung ke server')
  expect(posts).toBe(1)

  await page.unroute('**/api/admin/registrations/*/checkin')
  await result.getByRole('button', { name: 'Coba lagi' }).click()
  await expect(result).toContainText('Sudah check-in')
  await expect(result.getByRole('alert')).toHaveCount(0)
})

for (const width of [375, 320]) {
  test(`check-in di ${width}px: tanpa scroll halaman, tab Check-in terjangkau, tombol cukup besar`, async ({
    page,
    db,
    request,
  }) => {
    await db.addNames('vip', 'vip_panjang')
    const vip = await registerViaApi(request, [
      { ...person('Nama Pendaftar Yang Cukup Panjang Sekali', 'vip_panjang'), size: 'XL' },
      { ...person('Tamu Dengan Nama Yang Juga Panjang Sekali'), size: 'M' },
    ])
    await page.setViewportSize({ width, height: 800 })
    await loginAdmin(page)
    await openAdminTab(page, 'Check-in')
    await searchField(page).fill('panjang')
    await expect(card(page, vip.code)).toBeVisible()
    expect(await horizontalOverflow(page)).toBe(0)
    expect(await smallTargets(page)).toEqual([])
    const button = card(page, vip.code).getByRole('button', { name: /^Check-in/ })
    expect((await button.boundingBox())!.height).toBeGreaterThanOrEqual(48)
    await button.click()
    await expect(card(page, vip.code)).toContainText('Sudah check-in')
    expect(await horizontalOverflow(page)).toBe(0)
  })
}

test('undangan: blok Refreshment by Ekara Coffee di bawah Rundown, di atas batas berlaku', async ({
  page,
}) => {
  await openInvite(page)
  const block = page.getByTestId('ekara')
  await expect(block).toBeVisible()
  await expect(block).toHaveText('Refreshment by Ekara Coffee')
  const logo = block.locator('img')
  await expect(logo).toHaveAttribute('src', '/doomsday/invite/ekara-logo.svg')
  await expect(logo).toHaveAttribute('alt', '')
  await expect(logo).toHaveAttribute('aria-hidden', 'true')
  expect(await logo.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBeGreaterThan(0)
  expect((await logo.boundingBox())!.height).toBeCloseTo(40, 0)
  await expect(block.getByRole('link')).toHaveCount(0)

  const rundown = page.getByRole('region', { name: /rundown/i })
  const confirm = page.getByRole('button', { name: 'Konfirmasi Kehadiran' })
  const [r, b, c] = await Promise.all([rundown, block, confirm].map((l) => l.boundingBox()))
  expect(r!.y + r!.height).toBeLessThanOrEqual(b!.y)
  expect(b!.y + b!.height).toBeLessThanOrEqual(c!.y)
})
