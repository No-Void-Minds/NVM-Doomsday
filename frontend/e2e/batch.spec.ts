import { TEST_BATCH } from './db'
import { expect, test } from './fixtures'
import {
  accountField,
  cardHeading,
  fillPerson,
  loginAdmin,
  openAdminTab,
  openInvite,
  person,
  primaryGroup,
  registerViaApi,
  submitAccount,
  submitRegistration,
  withShipping,
} from './helpers'

// Backend memutuskan buka atau tutup dengan jam nyata, jadi jadwal dibuat jauh di masa lalu atau masa depan,
// atau relatif terhadap now() database. Jam browser tidak ikut menentukan.
const FUTURE = "'2099-12-31 21:30+07'"
const FUTURE_TEXT = 'Kamis, 31 Desember 2099 pukul 21.30 WIB'
const CLOSED_MSG =
  /Batas konfirmasi sudah lewat \(.+ pukul \d{2}\.\d{2} WIB\)\. Hubungi admin NVM\./

const batchOf = (code: string) =>
  `SELECT b.name FROM registrations r JOIN invite_batches b ON b.id = r.batch_id WHERE r.code = '${code}'`

test('nama mana pun bisa daftar di batch terbuka mana pun, batas waktu dari batch yang tutup paling akhir', async ({
  page,
  db,
  request,
}) => {
  // Dua batch terbuka: batch uji (tutup 30 hari lagi) dan Gelombang 2 (tutup 2099).
  await db.addBatch('Gelombang 2', "now() - interval '1 hour'", FUTURE)
  await db.addNames('regular', 'budi_buka')
  await openInvite(page)
  await submitAccount(page, 'budi_buka', { invite: false })
  const deadline = page.getByText(`Konfirmasi sebelum ${FUTURE_TEXT}.`)
  await expect(deadline).toBeVisible()
  const above = await deadline.boundingBox()
  const group = await primaryGroup(page).boundingBox()
  expect(above!.y).toBeLessThan(group!.y)

  await fillPerson(primaryGroup(page), withShipping(person('Budi')))
  await submitRegistration(page)
  await expect(cardHeading(page)).toBeFocused()
  // Dicatat di batch terbuka yang tutup paling awal.
  const [first] = await db.query<{ code: string }>('SELECT code FROM registrations')
  expect(await db.query(batchOf(first!.code))).toEqual([{ name: TEST_BATCH }])

  // Batch uji tutup: nama lain tetap bisa daftar, tercatat di Gelombang 2.
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
  const reg = await registerViaApi(request, [person('Vina', 'vina_lain')])
  expect(await db.query(batchOf(reg.code))).toEqual([{ name: 'Gelombang 2' }])
})

test('jeda antar batch: ditolak di kolom nama akun dengan jam buka batch berikutnya', async ({
  page,
  db,
}) => {
  // Halaman dibuka saat batch uji masih buka, lalu batch itu tutup sebelum nama dicek.
  await openInvite(page)
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
  await db.addBatch('Gelombang 2', FUTURE, "'2100-01-31 21:30+07'")
  await db.addNames('regular', 'budi_nanti')
  await submitAccount(page, 'budi_nanti', { invite: false })
  await expect(page.getByText(`Konfirmasi dibuka lagi ${FUTURE_TEXT}.`)).toBeVisible()
  await expect(accountField(page)).toBeFocused()
  await expect(primaryGroup(page)).toHaveCount(0)
})

test('setelah batch terakhir tutup: ditolak dengan batas waktunya', async ({ page, db }) => {
  await openInvite(page)
  await db.setBatch(TEST_BATCH, "'1999-12-01 10:00+07'", "'2000-01-01 10:05+07'")
  await db.addNames('vip', 'vip_lama')
  await submitAccount(page, 'vip_lama', { invite: false })
  await expect(
    page.getByText(
      'Batas konfirmasi sudah lewat (Sabtu, 1 Januari 2000 pukul 10.05 WIB). Hubungi admin NVM.',
    ),
  ).toBeVisible()
  await expect(accountField(page)).toBeFocused()
})

test('kirim tepat setelah batch tutup: ditolak, kembali ke nama akun, tanpa registrasi', async ({
  page,
  db,
}) => {
  await openInvite(page)
  await submitAccount(page, 'budi_telat')
  await fillPerson(primaryGroup(page), withShipping(person('Budi')))
  // Admin menutup batch di antara cek nama dan kirim. Jam tutup berlaku sampai akhir menitnya, jadi mundur
  // dua menit supaya pasti lewat.
  await db.setBatch(TEST_BATCH, "now() - interval '1 day'", "now() - interval '2 minutes'")
  await submitRegistration(page)
  await expect(page.getByText(CLOSED_MSG)).toBeVisible()
  await expect(accountField(page)).toBeFocused()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(0)
})

test('lihat kartu tetap jalan setelah batch tutup', async ({ page, db, request }) => {
  await registerViaApi(request, [person('Andi', 'andi_lama')])
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
  // Semua batch lewat, jadi halaman menawarkan lihat kartu langsung, tanpa cek nama akun.
  await openInvite(page)
  await page.getByRole('button', { name: 'Sudah konfirmasi? Lihat kartu saya' }).click()
  await page.getByRole('textbox', { name: 'Nama akun TikTok', exact: true }).fill('andi_lama')
  await page.getByRole('textbox', { name: 'E-mail' }).fill('andi@email.com')
  await page.getByRole('button', { name: 'Tampilkan Kartu' }).click()
  await expect(cardHeading(page)).toBeVisible()
})

test('admin: buat batch, atur jadwal, jumlah registrasi per batch, nama tanpa batch', async ({
  page,
  db,
  request,
}) => {
  await db.addBatch('Batch 1', null, null)
  await registerViaApi(request, [person('Andi', 'andi')])
  await loginAdmin(page)
  await openAdminTab(page, 'Batch')
  const section = page.getByRole('region', { name: 'Batch undangan' })
  const item = (name: string) => section.locator(`li[data-batch="${name}"]`)
  await expect(
    section.getByText(
      'Semua nama di daftar Regular dan VIP bisa konfirmasi selama ada batch yang sedang buka. Kirim link batch yang sedang buka ke undanganmu.',
      { exact: false },
    ),
  ).toBeVisible()
  await expect(item('Batch 1')).toContainText('Belum buka. 0 registrasi')
  await expect(item(TEST_BATCH)).toContainText('Terbuka. 1 registrasi')

  // Buat batch baru yang sedang terbuka.
  await section.getByLabel('Nama batch baru').fill('Gelombang 2')
  await section.getByLabel('Tanggal buka (WIB)', { exact: true }).fill('2000-01-01')
  await section.getByLabel('Jam buka (WIB)', { exact: true }).fill('09:00')
  await section.getByLabel('Tanggal tutup (WIB)', { exact: true }).fill('2099-12-31')
  await section.getByLabel('Jam tutup (WIB)', { exact: true }).fill('21:30')
  await section.getByRole('button', { name: 'Tambah batch' }).click()
  await expect(item('Gelombang 2')).toContainText('Terbuka. 0 registrasi')
  expect(
    await db.count(
      `SELECT count(*) FROM invite_batches WHERE name = 'Gelombang 2'
       AND opens_at = '2000-01-01 09:00+07' AND closes_at = '2099-12-31 21:30+07'`,
    ),
  ).toBe(1)

  // Jadwal Batch 1: jam buka sesudah jam tutup ditolak, lalu disimpan dengan benar.
  await section.getByLabel('Tanggal buka (WIB) Batch 1').fill('2099-01-02')
  await section.getByLabel('Jam buka (WIB) Batch 1').fill('10:00')
  await section.getByLabel('Tanggal tutup (WIB) Batch 1').fill('2099-01-01')
  await section.getByLabel('Jam tutup (WIB) Batch 1').fill('10:00')
  await section.getByRole('button', { name: 'Simpan batch Batch 1' }).click()
  await expect(item('Batch 1')).toContainText('Jam buka harus sebelum jam tutup.')
  await section.getByLabel('Tanggal tutup (WIB) Batch 1').fill('2099-01-03')
  await section.getByRole('button', { name: 'Simpan batch Batch 1' }).click()
  await expect(item('Batch 1')).toContainText('Jadwal tersimpan.')
  expect(
    await db.count(
      `SELECT count(*) FROM invite_batches WHERE name = 'Batch 1'
       AND opens_at = '2099-01-02 10:00+07' AND closes_at = '2099-01-03 10:00+07'`,
    ),
  ).toBe(1)

  // Nama baru tidak memilih batch, dan keterangannya cukup status pemakaian.
  await openAdminTab(page, 'Undangan')
  const regular = page.getByRole('region', { name: 'Daftar Regular' })
  await expect(regular.getByLabel('Batch untuk nama baru')).toHaveCount(0)
  await regular.getByRole('textbox', { name: 'Nama akun Regular', exact: true }).fill('budi')
  await regular.getByRole('button', { name: 'Tambah ke daftar Regular' }).click()
  const row = (name: string) =>
    regular
      .getByRole('listitem')
      .filter({ hasText: name })
      .filter({ has: page.getByRole('button') })
  await expect(row('budi')).toContainText('Belum dipakai')
  await expect(row('andi')).toContainText(/Dipakai NVM-DD-/)
  await expect(regular.getByRole('button', { name: /^Pindah batch/ })).toHaveCount(0)
})
