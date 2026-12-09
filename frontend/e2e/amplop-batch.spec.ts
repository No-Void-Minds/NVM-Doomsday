import type { Page } from '@playwright/test'

import { TEST_BATCH } from './db'
import { expect, test } from './fixtures'
import {
  cardHeading,
  confirmButton,
  envelopeButton,
  INVITE_HEADING,
  loginAdmin,
  openAdminTab,
  openInvite,
  person,
  readLetterButton,
  registerViaApi,
  statusLoaded,
  tapHint,
} from './helpers'

// Backend memakai jam nyata, jadi jadwal dibuat jauh di masa lalu atau masa depan, atau relatif terhadap
// now() database. Gerak dikurangi supaya cap dan surat langsung di tempat.
test.beforeEach(async ({ page }) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
})

const letterHeading = (page: Page) =>
  page.getByRole('heading', { level: 1, name: "There's a Letter for you" })
const stamp = (page: Page, text: string) => page.getByText(text, { exact: true })
const lookupButton = (page: Page) =>
  page.getByRole('button', { name: 'Sudah konfirmasi? Lihat kartu saya' })

const PAST_CLOSE = "'2000-01-01 10:05+07'"
const PAST_CLOSE_EN = 'Saturday, 1 January 2000, 10.05 WIB'
const FUTURE_OPEN = "'2099-12-31 21:30+07'"
const FUTURE_OPEN_EN = 'Thursday, 31 December 2099, 21.30 WIB'

// Amplop tersegel: judul tetap, cap tampil, dan tidak ada tombol amplop sama sekali.
async function expectSealed(page: Page, stampText: string) {
  await expect(letterHeading(page)).toBeVisible()
  await expect(stamp(page, stampText)).toBeVisible()
  await expect(envelopeButton(page)).toHaveCount(0)
  await expect(tapHint(page)).toHaveCount(0)
  await expect(page.locator('.hint-wobble')).toHaveCount(0)
}

test('link batch terbuka membuka surat seperti biasa', async ({ page, db }) => {
  await db.addBatch('Gelombang 2', "now() - interval '1 hour'", "now() + interval '1 day'")
  await page.goto(`/?b=${await db.linkCode('Gelombang 2')}&to=Budi`)
  await expect(page.getByText('For Budi')).toBeVisible()
  await statusLoaded(page)
  await envelopeButton(page).click()
  await expect(readLetterButton(page)).toBeFocused()
})

test('link batch lewat: cap EXPIRED, amplop tidak bisa diklik atau difokus, lihat kartu jalan', async ({
  page,
  db,
  request,
}) => {
  await registerViaApi(request, [person('Andi', 'andi_lama')])
  await db.addBatch('Lama', "'1999-12-01 10:00+07'", PAST_CLOSE)
  await page.goto(`/?b=${await db.linkCode('Lama')}`)
  await expectSealed(page, 'EXPIRED')
  const en = page.getByText(`This invitation expired on ${PAST_CLOSE_EN}.`)
  await expect(en).toBeVisible()
  await expect(en).toHaveAttribute('lang', 'en')
  await expect(page.getByText('Batas konfirmasi undangan ini sudah lewat.')).toBeVisible()
  // Tombol surat masih inert dan amplop tidak punya tombol, jadi Tab pertama langsung ke lihat kartu.
  await page.keyboard.press('Tab')
  await expect(lookupButton(page)).toBeFocused()
  await page.keyboard.press('Enter')

  // Langsung ke nama akun dan email, tanpa cek nama akun yang menolak batch tutup.
  await expect(page.getByRole('heading', { name: 'Lihat Kartu Saya' })).toBeVisible()
  const account = page.getByRole('textbox', { name: 'Nama akun TikTok', exact: true })
  await expect(account).toBeFocused()
  await page.getByRole('button', { name: 'Tampilkan Kartu' }).click()
  await expect(page.getByText('Nama akun wajib diisi.')).toBeVisible()
  await account.fill('andi_lama')
  await page.getByRole('textbox', { name: 'E-mail' }).fill('andi@email.com')
  await page.getByRole('button', { name: 'Tampilkan Kartu' }).click()
  await expect(cardHeading(page)).toBeFocused()
})

test('link batch belum buka: cap SEALED dengan tanggal buka, tanpa lihat kartu', async ({
  page,
  db,
}) => {
  await db.addBatch('Nanti', FUTURE_OPEN, "'2100-01-31 21:30+07'")
  await page.goto(`/?b=${await db.linkCode('Nanti')}`)
  await expectSealed(page, 'SEALED')
  await expect(page.getByText(`This invitation opens on ${FUTURE_OPEN_EN}.`)).toBeVisible()
  await expect(page.getByText('Undangan ini belum bisa dibuka.')).toBeVisible()
  await expect(lookupButton(page)).toHaveCount(0)
})

test('is_open false: cap CLOSED, juga untuk link batch yang terbuka', async ({ page, db }) => {
  await db.setEvent({ is_open: false })
  await page.goto(`/?b=${await db.linkCode(TEST_BATCH)}`)
  await expectSealed(page, 'CLOSED')
  await expect(page.getByText('Confirmations are closed.')).toBeVisible()
  await expect(page.getByText('Pendaftaran sedang ditutup.')).toBeVisible()
  await expect(lookupButton(page)).toBeVisible()
})

test('kartu tersimpan menang atas undangan yang sudah lewat', async ({ page, db, request }) => {
  const result = await registerViaApi(request, [person('Andi', 'andi_simpan')])
  await page.addInitScript((r) => {
    localStorage.setItem(
      'doomsday_card',
      JSON.stringify({ result: r, savedAt: new Date().toISOString() }),
    )
  }, result)
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
  await page.goto('/')
  await expect(cardHeading(page)).toBeVisible()
  await expect(page.getByText(result.code)).toBeVisible()
  await expect(stamp(page, 'EXPIRED')).toHaveCount(0)
})

test('tanpa kode mengikuti aturan umum: batch terdekat yang akan buka, lalu terbuka', async ({
  page,
  db,
}) => {
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
  await db.addBatch('Nanti', FUTURE_OPEN, "'2100-01-31 21:30+07'")
  await db.addBatch('Lebih nanti', "'2100-06-01 10:00+07'", "'2100-06-02 10:00+07'")
  // Kode asing diperlakukan seperti tanpa kode.
  await page.goto('/?b=ZZZZZZZZ')
  await expectSealed(page, 'SEALED')
  await expect(page.getByText(`This invitation opens on ${FUTURE_OPEN_EN}.`)).toBeVisible()

  await db.setBatch('Nanti', "now() - interval '1 hour'", "now() + interval '1 day'")
  await page.reload()
  await statusLoaded(page)
  await expect(envelopeButton(page)).toBeVisible()
})

test('jam tutup lewat saat halaman terbuka: ketukan menampilkan EXPIRED tanpa membuka surat', async ({
  page,
  db,
}) => {
  await page.goto(`/?b=${await db.linkCode(TEST_BATCH)}`)
  await statusLoaded(page)
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '2 minutes'")
  await envelopeButton(page).click()
  await expectSealed(page, 'EXPIRED')
  // Surat tidak dibuka: tombol surat tetap inert.
  await expect(page.locator('[inert]').filter({ has: readLetterButton(page) })).toHaveCount(1)
  await expect(page.getByText(/^This invitation expired on /)).toBeVisible()
  // Tombol amplop hilang, jadi fokus pindah ke teks keadaannya.
  await expect(page.locator(':focus')).toContainText('This invitation expired on')
})

test('halaman undangan tanpa amplop saat batch lewat: teks keadaan dan lihat kartu', async ({
  page,
  db,
}) => {
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
  await openInvite(page)
  await expect(page.getByRole('heading', { level: 1, name: INVITE_HEADING })).toBeVisible()
  await expect(page.getByText('Batas konfirmasi undangan ini sudah lewat.')).toBeVisible()
  await expect(confirmButton(page)).toHaveCount(0)
  await lookupButton(page).click()
  await expect(page.getByRole('heading', { name: 'Lihat Kartu Saya' })).toBeVisible()
})

test('admin menyalin link batch', async ({ page, db, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  await loginAdmin(page)
  await openAdminTab(page, 'Batch')
  const item = page.locator(`li[data-batch="${TEST_BATCH}"]`)
  const link = `${new URL(page.url()).origin}/?b=${await db.linkCode(TEST_BATCH)}`
  await expect(item.getByText(link)).toBeVisible()
  await item.getByRole('button', { name: `Salin link batch ${TEST_BATCH}` }).click()
  await expect(item.getByText('Link disalin.')).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(link)
})
