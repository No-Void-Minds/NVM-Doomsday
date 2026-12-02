import { readFile } from 'node:fs/promises'

import type { Page } from '@playwright/test'

import { E2E_ADMIN_PASSWORD } from './env'
import { expect, test } from './fixtures'
import { xlsxText } from './xlsx'
import { loginAdmin, person, registerViaApi } from './helpers'

const passwordField = (page: Page) => page.getByLabel('Sandi admin')
const loginButton = (page: Page) => page.getByRole('button', { name: 'Masuk', exact: true })

test('masuk: kosong, sandi salah, lalu benar dan fokus ke rekap', async ({ page }) => {
  await page.goto('/admin')
  await expect(passwordField(page)).toBeFocused()
  await loginButton(page).click()
  await expect(page.getByText('Isi sandi admin.')).toBeVisible()

  await passwordField(page).fill('sandi-yang-salah')
  await loginButton(page).click()
  await expect(page.getByText('Sandi salah. Coba lagi.')).toBeVisible()
  await expect(passwordField(page)).toBeFocused()

  await passwordField(page).fill(E2E_ADMIN_PASSWORD)
  await loginButton(page).click()
  await expect(page.getByRole('heading', { name: 'Rekap pendaftaran' })).toBeFocused()
  await expect(
    page.getByText('Belum ada peserta. File unduhan hanya berisi judul kolom.'),
  ).toBeVisible()

  // Cookie 8 jam: muat ulang langsung ke rekap tanpa sandi.
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Rekap pendaftaran' })).toBeVisible()
})

test('batas percobaan: setelah 5 sandi salah, percobaan berikutnya ditahan', async ({ page }) => {
  await page.goto('/admin')
  for (let i = 0; i < 5; i++) {
    await passwordField(page).fill(`salah-${i}`)
    await loginButton(page).click()
    await expect(page.getByText('Sandi salah. Coba lagi.')).toBeVisible()
  }
  await passwordField(page).fill(E2E_ADMIN_PASSWORD)
  await loginButton(page).click()
  await expect(
    page.getByText('Terlalu banyak percobaan. Tunggu sebentar, lalu coba lagi.'),
  ).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Rekap pendaftaran' })).toHaveCount(0)
})

test('rekap cocok dengan database, tanpa kapasitas dan daftar tunggu', async ({
  page,
  db,
  request,
}) => {
  await db.addVip('vipa')
  await registerViaApi(request, [person('a0', 'vipa'), person('a1')])
  await registerViaApi(request, [person('b0')])
  await registerViaApi(request, [person('c0')])
  await db.query(`UPDATE registrations SET status = 'cancelled' WHERE id IN
    (SELECT registration_id FROM attendees WHERE email = 'b0@email.com')`)

  await loginAdmin(page)
  const row = (label: string) => page.locator('dl > div').filter({ hasText: label })
  await expect(row('Peserta terkonfirmasi')).toContainText('3 peserta')
  await expect(row('Registrasi Regular')).toContainText('1 registrasi')
  await expect(row('Registrasi VIP')).toContainText('1 registrasi')
  await expect(row('Batal')).toContainText('1 registrasi')
  await expect(page.locator('main')).not.toContainText(/daftar tunggu|kapasitas|kursi|Solo/i)
})

test('unduh Excel dan CSV dengan nama file dari server', async ({ page, request }, testInfo) => {
  await registerViaApi(request, [{ name: '=1+1', email: 'rumus@email.com', account: '@uji2' }])
  await loginAdmin(page)

  for (const [label, ext] of [
    ['Unduh Excel', 'xlsx'],
    ['Unduh CSV', 'csv'],
  ] as const) {
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: label }).click()
    const file = await download
    expect(file.suggestedFilename()).toMatch(
      new RegExp(`^nvm-doomsday-peserta-\\d{8}-\\d{4}\\.${ext}$`),
    )
    const path = testInfo.outputPath(file.suggestedFilename())
    await file.saveAs(path)
    const bytes = await readFile(path)
    if (ext === 'xlsx') {
      // XLSX adalah arsip ZIP. Error JSON yang tersimpan sebagai .xlsx akan diawali "{".
      expect(bytes.subarray(0, 2).toString()).toBe('PK')
    } else {
      expect(bytes.subarray(0, 3)).toEqual(Buffer.from([0xef, 0xbb, 0xbf]))
      const text = bytes.subarray(3).toString('utf8')
      expect(text.startsWith('Kode registrasi,Status,')).toBe(true)
      expect(text).toContain("'=1+1")
      expect(text).toContain("'@uji2")
      expect(text).toContain('\r\n')
    }
  }
})

test('sesi habis saat mengunduh: kembali ke form masuk, tanpa file rusak', async ({
  page,
  context,
}) => {
  await loginAdmin(page)
  let downloaded = false
  page.on('download', () => {
    downloaded = true
  })
  await context.clearCookies()
  await page.getByRole('button', { name: 'Unduh CSV' }).click()
  await expect(page.getByText('Sesi admin berakhir. Masuk lagi.')).toBeVisible()
  await expect(passwordField(page)).toBeFocused()
  await page.waitForTimeout(500)
  expect(downloaded).toBe(false)
})

test('keluar menghapus sesi', async ({ page, context }) => {
  await loginAdmin(page)
  await page.getByRole('button', { name: 'Keluar' }).click()
  await expect(page.getByText('Kamu sudah keluar.')).toBeVisible()
  await expect(passwordField(page)).toBeFocused()
  expect((await context.cookies()).filter((c) => c.name === 'doomsday_admin')).toEqual([])
  await page.reload()
  await expect(passwordField(page)).toBeVisible()
})

test('dua kotak daftar undangan: tempel dari Excel, laporan, cari, nonaktifkan', async ({
  page,
  db,
}) => {
  await loginAdmin(page)
  await expect(page.getByText('Nama di luar kedua daftar tidak bisa mendaftar.')).toBeVisible()
  const regular = page.getByRole('region', { name: 'Daftar Regular' })
  const vip = page.getByRole('region', { name: 'Daftar VIP' })
  await expect(
    regular.getByText('Nama akun di daftar ini mendapat formulir Regular.'),
  ).toBeVisible()
  await expect(
    vip.getByText('Nama akun di daftar ini mendapat formulir VIP dan boleh membawa tamu.'),
  ).toBeVisible()
  await expect(regular.getByText('Belum ada nama di daftar Regular.')).toBeVisible()
  await expect(vip.getByText('Belum ada nama di daftar VIP.')).toBeVisible()

  // Tiga kolom tersalin dari Excel: hanya kolom pertama yang dipakai.
  const textarea = regular.getByRole('textbox', { name: 'Nama akun Regular', exact: true })
  await textarea.fill('budi\tBudi Santoso\t0812\r\n@Sari\tSari\r\n\r\n@\r\nBUDI\r\n')
  await regular.getByRole('button', { name: 'Tambah ke daftar Regular' }).click()
  const report = regular.getByRole('status').filter({ hasText: 'Ditambah' })
  await expect(report).toContainText('Ditambah: 2 nama.')
  await expect(report).toContainText(
    'Ditolak: 1 nama. Perbaiki di kotak di atas, lalu tambah lagi.',
  )
  await expect(report).toContainText('@: Nama akun wajib diisi.')
  // Hanya baris yang ditolak yang tersisa di kotak, supaya admin tinggal membetulkannya.
  await expect(textarea).toHaveValue('@')
  await expect(regular.getByText('2 aktif dari 2 nama')).toBeVisible()
  expect(await db.count(`SELECT count(*) FROM invited_accounts WHERE tier = 'regular'`)).toBe(2)

  // Nama yang ada di daftar Regular ditolak di kotak VIP dengan menyebut daftarnya.
  await vip.getByRole('textbox', { name: 'Nama akun VIP', exact: true }).fill('budi\nvipku')
  await vip.getByRole('button', { name: 'Tambah ke daftar VIP' }).click()
  await expect(vip.getByRole('status').filter({ hasText: 'Ditambah' })).toContainText(
    'budi: Sudah ada di daftar Regular.',
  )

  await regular.getByRole('textbox', { name: 'Cari nama akun Regular' }).fill(' @SAR')
  // Laporan nama yang ditolak juga berupa daftar, jadi baris nama dikenali dari tombolnya.
  const rows = regular.getByRole('listitem').filter({ has: page.getByRole('button') })
  await expect(rows).toHaveCount(1)
  await expect(rows).toContainText('@Sari')
  await expect(rows).toContainText('Belum dipakai')

  // Nama akun ikut dibacakan, supaya pembaca layar tahu tombol ini untuk nama yang mana.
  await regular.getByRole('button', { name: 'Nonaktifkan @Sari' }).click()
  await expect(regular.getByRole('button', { name: 'Aktifkan lagi @Sari' })).toBeVisible()
  await expect(rows).toContainText('Nonaktif')
  expect(
    await db.count(
      `SELECT count(*) FROM invited_accounts WHERE account_key = 'sari' AND NOT is_active`,
    ),
  ).toBe(1)

  await regular.getByRole('textbox', { name: 'Cari nama akun Regular' }).fill('tidak-ada')
  await expect(regular.getByText('Tidak ada nama yang cocok dengan pencarian.')).toBeVisible()
})

test('pindah tier: nama bebas pindah ke kotak lain, nama yang dipakai ditolak', async ({
  page,
  db,
  request,
}) => {
  await db.addRegular('reguler_bebas')
  await db.addVip('vip_dipakai')
  await registerViaApi(request, [person('vina', 'vip_dipakai')])
  await loginAdmin(page)
  const regular = page.getByRole('region', { name: 'Daftar Regular' })
  const vip = page.getByRole('region', { name: 'Daftar VIP' })

  await regular.getByRole('button', { name: 'Pindah ke VIP reguler_bebas' }).click()
  // Baris daftar dikenali dari tombolnya; nama akun juga ada di teks tombol untuk pembaca layar.
  const named = (panel: typeof vip) =>
    panel
      .getByRole('listitem')
      .filter({ hasText: 'reguler_bebas' })
      .filter({ has: page.getByRole('button') })
  await expect(named(vip)).toHaveCount(1)
  await expect(named(regular)).toHaveCount(0)
  expect(
    await db.count(
      `SELECT count(*) FROM invited_accounts WHERE account_key = 'reguler_bebas' AND tier = 'vip'`,
    ),
  ).toBe(1)

  await vip.getByRole('button', { name: 'Pindah ke Regular vip_dipakai' }).click()
  await expect(
    vip.getByText(
      'Nama ini sedang dipakai registrasi aktif, jadi tidak bisa dipindah. Batalkan registrasinya dulu.',
    ),
  ).toBeVisible()
  expect(
    await db.count(
      `SELECT count(*) FROM invited_accounts WHERE account_key = 'vip_dipakai' AND tier = 'vip'`,
    ),
  ).toBe(1)
})

test('Daftar VIP menampilkan kode registrasi yang memakai nama itu', async ({
  page,
  db,
  request,
}) => {
  await db.addVip('vipku')
  const reg = await registerViaApi(request, [person('vina', 'vipku')])
  await loginAdmin(page)
  await expect(
    page.getByRole('region', { name: 'Daftar VIP' }).getByText(`Dipakai ${reg.code}`),
  ).toBeVisible()
})

test('ekspor berisi kolom Alamat dan Size, tipe Regular dan VIP', async ({
  page,
  db,
  request,
}, testInfo) => {
  await db.addVip('vipku')
  await registerViaApi(request, [
    { ...person('andi'), address: 'Jl. Andi No. 1, Bandung 40111', size: 'S' },
  ])
  await registerViaApi(request, [
    { ...person('vina', 'vipku'), address: 'Jl. Vina No. 2, Jakarta 10110', size: 'XL' },
    person('tamu'),
  ])
  await loginAdmin(page)

  const read = async (label: string) => {
    const download = page.waitForEvent('download')
    await page.getByRole('button', { name: label }).click()
    const file = await download
    const path = testInfo.outputPath(file.suggestedFilename())
    await file.saveAs(path)
    return readFile(path)
  }

  const xlsx = xlsxText(await read('Unduh Excel'))
  for (const text of ['Alamat', 'Size', 'Regular', 'VIP', 'Jl. Andi No. 1, Bandung 40111', 'XL']) {
    expect(xlsx, `XLSX berisi ${text}`).toContain(`>${text}<`)
  }
  expect(xlsx).not.toContain('>Solo<')

  const csv = (await read('Unduh CSV')).subarray(3).toString('utf8').split('\r\n')
  expect(csv[0]).toContain('Email,Alamat,Size,Nama akun')
  expect(csv.find((l) => l.includes('andi@email.com'))).toContain(',Regular,')
  expect(csv.find((l) => l.includes('andi@email.com'))).toContain('Jl. Andi No. 1')
  // Tamu tidak punya alamat dan size.
  expect(csv.find((l) => l.includes('tamu@email.com'))).toContain('tamu@email.com,,,tamu')
})

test('ringkasan menampilkan jumlah size badan dalam satu baris terkonfirmasi', async ({
  page,
  request,
}) => {
  await registerViaApi(request, [{ ...person('andi'), size: 'M' }])
  await registerViaApi(request, [{ ...person('budi'), size: 'M' }])
  await registerViaApi(request, [{ ...person('citra'), size: 'XXL' }])
  await loginAdmin(page)

  const table = page.getByRole('table', { name: 'Size badan' })
  await expect(table.getByRole('row', { name: /^Terkonfirmasi/ })).toHaveText(
    /Terkonfirmasi\s*0\s*2\s*0\s*0\s*1/,
  )
  // Baris judul dan satu baris terkonfirmasi.
  await expect(table.getByRole('row')).toHaveCount(2)
})
