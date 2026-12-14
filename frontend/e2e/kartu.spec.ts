import { readFile } from 'node:fs/promises'

import { expect, test } from './fixtures'
import {
  CARD_KEY,
  cardHeading,
  expectNoRealCode,
  checkCard,
  MASKED_CODE,
  openInvite,
  person,
  registerSolo,
  registerViaApi,
  setCodeReleased,
} from './helpers'

const FILE_NAME = 'nvm-doomsday-kartu-akses.png'

test('simpan kartu sebagai PNG lewat unduhan, gambarnya juga ditampilkan, tanpa kode asli', async ({
  page,
}, testInfo) => {
  // Menu bagikan hanya ada di HTTPS. Di LAN lewat HTTP, kartu disimpan lewat unduhan biasa.
  await page.addInitScript(() => {
    Object.defineProperty(navigator, 'canShare', { value: undefined, configurable: true })
  })
  await openInvite(page)
  const code = await registerSolo(page, person('Budi'))

  const download = page.waitForEvent('download')
  await page.getByRole('button', { name: 'Simpan Kartu Akses' }).click()
  const file = await download
  // Nama file tidak memuat kode.
  expect(file.suggestedFilename()).toBe(FILE_NAME)
  const path = testInfo.outputPath('kartu.png')
  await file.saveAs(path)
  const png = await readFile(path)
  expect(png.subarray(0, 8)).toEqual(Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]))
  // Lebar dan tinggi di header IHDR. pixelRatio 2, jadi minimal dua kali lebar kartu di layar.
  expect(png.readUInt32BE(16)).toBeGreaterThan(400)
  expect(png.readUInt32BE(20)).toBeGreaterThan(400)
  await testInfo.attach('kartu-akses.png', { path, contentType: 'image/png' })

  await expect(
    page.getByRole('img', { name: 'Gambar kartu akses yang siap disimpan' }),
  ).toBeVisible()
  await expect(page.getByText('Gambar kartu gagal dibuat.')).toHaveCount(0)
  await expectNoRealCode(page, code)
})

test('simpan kartu lewat menu bagikan bila tersedia', async ({ page }) => {
  await page.addInitScript(() => {
    const shared: string[] = []
    Object.assign(window, { __shared: shared })
    Object.defineProperty(navigator, 'canShare', { value: () => true, configurable: true })
    Object.defineProperty(navigator, 'share', {
      value: async (data: { files: File[] }) => {
        shared.push(...data.files.map((f) => `${f.name}|${f.type}|${f.size}`))
      },
      configurable: true,
    })
  })
  await openInvite(page)
  await registerSolo(page, person('Budi'))
  await page.getByRole('button', { name: 'Simpan Kartu Akses' }).click()
  await expect(page.getByRole('button', { name: 'Simpan Kartu Akses' })).toBeEnabled()
  const shared = await page.evaluate(() => (window as unknown as { __shared: string[] }).__shared)
  expect(shared).toHaveLength(1)
  expect(shared[0]).toMatch(/^nvm-doomsday-kartu-akses\.png\|image\/png\|\d{4,}$/)
})

test('kartu dipulihkan dari localStorage saat link dibuka lagi, tanpa amplop dan tanpa kode asli', async ({
  page,
  context,
}) => {
  await openInvite(page)
  const code = await registerSolo(page, { ...person('Budi'), size: 'XL' })
  const stored = await page.evaluate((key) => localStorage.getItem(key), CARD_KEY)
  expect(JSON.parse(stored!)).toEqual({
    card: {
      type: 'solo',
      name: 'Budi',
      email: 'budi@email.com',
      account: 'Budi',
      attendees: [{ full_name: 'Budi', size: 'XL' }],
    },
    savedAt: expect.any(String),
  })

  // Tab baru tidak punya sessionStorage, jadi amplop hanya dilewati karena kartu tersimpan.
  const again = await context.newPage()
  await again.goto('/')
  await expect(again.getByRole('button', { name: 'Buka surat panggilan' })).toHaveCount(0)
  await expect(cardHeading(again)).toBeVisible()
  await expect(again.getByText(MASKED_CODE, { exact: true })).toBeVisible()
  await expect(again.getByText('Budi, size XL')).toBeVisible()
  await expect(again.getByText('Kartu ini tersimpan di perangkat ini sejak')).toBeVisible()
  await expect(again.getByRole('link', { name: 'Chat admin via WhatsApp' })).toBeVisible()
  await expectNoRealCode(again, code)

  // Daftarkan orang lain tetap ada di kartu yang dipulihkan.
  await again.getByRole('button', { name: 'Daftarkan orang lain' }).click()
  await expect(again.getByRole('group', { name: 'Data Kamu' })).toBeVisible()
})

test('kartu lama berisi kode dihapus dari localStorage, isi rusak diabaikan', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem(
      'doomsday_card',
      JSON.stringify({
        result: { code: 'NVM-DD-ABC234', type: 'solo', status: 'confirmed', attendees: ['A'] },
        savedAt: new Date().toISOString(),
      }),
    )
    localStorage.setItem('doomsday_access_card', '{bukan json')
  })
  await openInvite(page)
  await expect(page.getByRole('button', { name: 'Konfirmasi Kehadiran' })).toBeVisible()
  await expect(cardHeading(page)).toHaveCount(0)
  expect(await page.evaluate(() => localStorage.getItem('doomsday_card'))).toBeNull()
  expect(await page.content()).not.toContain('NVM-DD-ABC234')
})

test('cek kartu: tersamar sebelum kode dibuka, kode asli setelah admin membukanya, kode tidak disimpan', async ({
  page,
  context,
  request,
}) => {
  const { code } = await registerViaApi(request, [{ ...person('Rani', '@Rani_NVM'), size: 'L' }])
  await openInvite(page)

  // Data salah: satu pesan umum, tanpa menyebut kolom mana yang salah.
  await checkCard(page, 'rani@email.com', '@orang_lain')
  await expect(page.getByRole('alert')).toHaveText(
    'Data tidak ditemukan. Pastikan email dan username TikTok sama dengan saat daftar.',
  )
  await expect(cardHeading(page)).toHaveCount(0)

  // Email beda huruf besar dan username dalam bentuk link tetap cocok.
  await checkCard(page, ' RANI@email.com', 'https://www.tiktok.com/@rani_nvm')
  await expect(cardHeading(page)).toBeFocused()
  await expect(page.getByText(MASKED_CODE, { exact: true })).toBeVisible()
  await expect(page.getByText('Rani, size L')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Chat admin via WhatsApp' })).toBeVisible()
  await expectNoRealCode(page, code)
  const stored = JSON.parse(
    (await page.evaluate((key) => localStorage.getItem(key), CARD_KEY))!,
  ) as { card: { email: string; account: string } }
  expect(stored.card).toMatchObject({ email: 'rani@email.com', account: '@rani_nvm' })

  const recheck = page.getByRole('button', { name: 'Cek lagi' })
  await recheck.click()
  await expect(page.getByText('Kode belum dibuka admin.', { exact: false })).toBeVisible()

  await setCodeReleased(request, code, true)
  await recheck.click()
  await expect(page.getByTestId('registration-code')).toHaveText(code)
  await expect(page.getByText(MASKED_CODE, { exact: true })).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Chat admin via WhatsApp' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Salin Kode' })).toBeVisible()
  expect(await page.evaluate(() => JSON.stringify({ ...localStorage }))).not.toContain(code)

  // Kartu yang dipulihkan langsung dicek ulang sekali, jadi kode yang sudah dibuka ikut tampil.
  const again = await context.newPage()
  await again.goto('/')
  await expect(again.getByTestId('registration-code')).toHaveText(code)
  expect(await again.evaluate(() => JSON.stringify({ ...localStorage }))).not.toContain(code)

  // Disembunyikan lagi: kartu kembali tersamar.
  await setCodeReleased(request, code, false)
  await again.reload()
  await expect(cardHeading(again)).toBeVisible()
  await expect(again.getByText(MASKED_CODE, { exact: true })).toBeVisible()
  await expectNoRealCode(again, code)
})
