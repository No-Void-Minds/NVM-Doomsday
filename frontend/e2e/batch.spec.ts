import { TEST_BATCH } from './db'
import { expect, test } from './fixtures'
import {
  accountField,
  cardHeading,
  fillPerson,
  loginAdmin,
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
  /Batas konfirmasi undangan ini sudah lewat \(.+ pukul \d{2}\.\d{2} WIB\)\. Hubungi admin NVM\./

test('batch belum buka: ditolak di kolom nama akun dengan jam bukanya', async ({ page, db }) => {
  await db.addBatch('Gelombang 2', FUTURE, "'2100-01-31 21:30+07'")
  await db.inviteTo('Gelombang 2', 'regular', 'budi_nanti')
  await openInvite(page)
  await submitAccount(page, 'budi_nanti', { invite: false })
  await expect(page.getByText(`Undangan kamu dibuka ${FUTURE_TEXT}.`)).toBeVisible()
  await expect(accountField(page)).toBeFocused()
  await expect(primaryGroup(page)).toHaveCount(0)
})

test('batch sudah tutup: ditolak dengan batas waktunya', async ({ page, db }) => {
  await db.addBatch('Lama', "'1999-12-01 10:00+07'", "'2000-01-01 10:05+07'")
  await db.inviteTo('Lama', 'vip', 'vip_lama')
  await openInvite(page)
  await submitAccount(page, 'vip_lama', { invite: false })
  await expect(
    page.getByText(
      'Batas konfirmasi undangan ini sudah lewat (Sabtu, 1 Januari 2000 pukul 10.05 WIB). Hubungi admin NVM.',
    ),
  ).toBeVisible()
  await expect(accountField(page)).toBeFocused()
})

test('batch terbuka: batas waktu tampil di langkah 2, di atas Data Kamu, lalu terdaftar', async ({
  page,
  db,
}) => {
  await db.addBatch('Gelombang 3', "now() - interval '1 hour'", FUTURE)
  await db.inviteTo('Gelombang 3', 'regular', 'budi_buka')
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
  await page.getByRole('textbox', { name: 'Nama Akun', exact: true }).fill('andi_lama')
  await page.getByRole('textbox', { name: 'E-mail' }).fill('andi@email.com')
  await page.getByRole('button', { name: 'Tampilkan Kartu' }).click()
  await expect(cardHeading(page)).toBeVisible()
})

test('admin: buat batch, atur jadwal, tambah nama ke batch, pindah batch', async ({ page, db }) => {
  await db.addBatch('Batch 1', null, null)
  await loginAdmin(page)
  const section = page.getByRole('region', { name: 'Batch undangan' })
  const item = (name: string) => section.locator(`li[data-batch="${name}"]`)
  await expect(item('Batch 1')).toContainText('Belum buka. 0 nama aktif, 0 registrasi')

  // Buat batch baru yang sedang terbuka.
  await section.getByLabel('Nama batch baru').fill('Gelombang 2')
  await section.getByLabel('Tanggal buka (WIB)', { exact: true }).fill('2000-01-01')
  await section.getByLabel('Jam buka (WIB)', { exact: true }).fill('09:00')
  await section.getByLabel('Tanggal tutup (WIB)', { exact: true }).fill('2099-12-31')
  await section.getByLabel('Jam tutup (WIB)', { exact: true }).fill('21:30')
  await section.getByRole('button', { name: 'Tambah batch' }).click()
  await expect(item('Gelombang 2')).toContainText('Terbuka. 0 nama aktif, 0 registrasi')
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

  // Nama baru masuk batch terakhir yang dibuat, kecuali admin memilih lain.
  const regular = page.getByRole('region', { name: 'Daftar Regular' })
  const select = regular.getByLabel('Batch untuk nama baru')
  await expect(select.locator('option:checked')).toHaveText('Gelombang 2')
  await regular.getByRole('textbox', { name: 'Nama akun Regular', exact: true }).fill('budi')
  await regular.getByRole('button', { name: 'Tambah ke daftar Regular' }).click()
  const row = regular
    .getByRole('listitem')
    .filter({ hasText: 'budi' })
    .filter({ has: page.getByRole('button') })
  await expect(row).toContainText('Batch: Gelombang 2')
  await expect(item('Gelombang 2')).toContainText('1 nama aktif')

  await row.getByRole('button', { name: 'Pindah batch budi' }).click()
  await row.getByLabel('Batch baru untuk budi').selectOption({ label: 'Batch 1' })
  await row.getByRole('button', { name: 'Simpan batch budi' }).click()
  await expect(row).toContainText('Batch: Batch 1')
  await expect(item('Batch 1')).toContainText('1 nama aktif')
  expect(
    await db.count(
      `SELECT count(*) FROM invited_accounts i JOIN invite_batches b ON b.id = i.batch_id
       WHERE i.account_key = 'budi' AND b.name = 'Batch 1'`,
    ),
  ).toBe(1)
})
