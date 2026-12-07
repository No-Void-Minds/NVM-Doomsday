import { expect, test } from './fixtures'
import {
  acceptButton,
  cardHeading,
  envelopeButton,
  INVITE_HEADING,
  letterDialog,
  loginAdmin,
  openInvite,
  person,
  readLetterButton,
  registerSolo,
  submitAccount,
  tabTo,
} from './helpers'

const TRANSLATIONS = [
  'Agen, kami menerima informasi tentang ancaman yang mendekat. Seluruh personel yang tersedia dipanggil untuk pemutaran khusus.',
  'Misimu sederhana: datang, ambil posisimu, dan saksikan acaranya.',
  'Kehadiranmu sangat dibutuhkan.',
]

test('surat: terjemahan Indonesia di bawah tiap paragraf, lang="id", di surat kecil dan dialog', async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/?to=Budi')
  await envelopeButton(page).click()
  await expect(readLetterButton(page)).toBeFocused()
  // Surat kecil (inert) ringkas: terjemahan ada di DOM tapi display none. Surat lengkap di dialog.
  for (const text of TRANSLATIONS) {
    await expect(page.locator('[inert] p[lang="id"]', { hasText: text })).toHaveCSS(
      'display',
      'none',
    )
  }
  await readLetterButton(page).click()
  const dialog = letterDialog(page)
  for (const text of TRANSLATIONS) {
    const p = dialog.getByText(text, { exact: true })
    await expect(p).toBeVisible()
    await expect(p).toHaveAttribute('lang', 'id')
    await expect(p).toHaveCSS('font-style', 'italic')
  }
  // Kop, judul, dan cap tidak diterjemahkan. Baris keempat: masa berlaku undangan.
  await expect(dialog.locator('p[lang="id"]')).toHaveCount(4)
})

test('setelah Accept: h1 difokuskan tanpa garis fokus, tombol tetap punya focus-visible', async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto('/')
  await envelopeButton(page).click()
  await acceptButton(page).click()
  const heading = page.getByRole('heading', { level: 1, name: INVITE_HEADING })
  await expect(heading).toBeFocused()
  await expect(heading).toHaveCSS('outline-style', 'none')

  const confirm = page.getByRole('button', { name: 'Konfirmasi Kehadiran' })
  await tabTo(page, confirm)
  await expect(confirm).toBeFocused()
  expect(await confirm.evaluate((el) => el.matches(':focus-visible'))).toBe(true)
  await expect(confirm).not.toHaveCSS('outline-style', 'none')
})

test('kata "affiliator" tidak ada di halaman mana pun, termasuk meta description', async ({
  page,
}) => {
  const clean = async () => expect(await page.content()).not.toMatch(/affiliat/i)
  await page.goto('/')
  await clean()
  await openInvite(page)
  // FAQ dibuka semua supaya jawabannya ikut dicek.
  for (const q of await page.getByRole('button', { name: /\?$/ }).all()) {
    await q.click()
  }
  await expect(
    page.getByText(
      'Kamu yang nama akunnya sudah ada di daftar undangan No Void Minds. Kalau nama akunmu belum terdaftar, hubungi admin NVM.',
    ),
  ).toBeVisible()
  await clean()
  await expect(
    page.getByText('Kamu diundang nonton bersama No Void Minds di pemutaran AVENGERS: DOOMSDAY.'),
  ).toBeVisible()
  await submitAccount(page, 'budi_cek')
  await clean()
  await page.goto('/halaman-yang-tidak-ada')
  await clean()
  await loginAdmin(page)
  await clean()
})

test('FAQ jam datang dari jadwal tukar tiket dan acara', async ({ page, db }) => {
  await db.setEvent({
    exchange_at: '2026-12-16 15:00+07',
    exchange_until: '2026-12-16 18:00+07',
    show_at: '2026-12-16 18:00+07',
  })
  await openInvite(page)
  await page.getByRole('button', { name: 'Jam berapa harus datang?' }).click()
  await expect(
    page.getByText('Tukar tiket 15.00 sampai 18.00 WIB. Acara mulai 18.00 WIB.'),
  ).toBeVisible()
})

test('kartu acara: waktu rentang dari show_at dan show_until', async ({ page, db }) => {
  const waktu = page
    .locator('dl > div')
    .filter({ has: page.getByText('Waktu', { exact: true }) })
    .locator('dd')
  await db.setEvent({ show_at: '2026-12-16 18:00+07', show_until: '2026-12-16 23:00+07' })
  await openInvite(page)
  await expect(waktu).toHaveText('18.00 - 23.00 WIB')
  await db.setEvent({ show_until: null, show_at: null })
  await page.reload()
  await expect(waktu).toHaveText('SOON')
})

test('VIP dengan max 1 tamu: kalimat tanpa "sampai" di catatan dan bagian Tamu', async ({
  page,
  db,
}) => {
  await db.setEvent({ max_guests_vip: 1 })
  await db.addVip('vip_satu')
  await openInvite(page)
  await submitAccount(page, 'vip_satu')
  await expect(
    page.getByText('Nama akun ini ada di daftar VIP. Kamu boleh membawa 1 tamu.'),
  ).toBeVisible()
  await expect(
    page.getByText('Kamu boleh membawa 1 tamu. Tamu cukup mengisi nama, email, dan nama akun.'),
  ).toBeVisible()
  await expect(page.getByText(/sampai 1 tamu/)).toHaveCount(0)
  await expect(page.getByText(/Undangan Regular berlaku/)).toHaveCount(0)
})

test('Regular: catatan 1 orang di atas Data Kamu', async ({ page }) => {
  await openInvite(page)
  await submitAccount(page, 'budi_regular')
  const note = page.getByText(
    '*Undangan Regular berlaku untuk 1 orang (1 kursi) dan tidak bisa membawa tamu.',
  )
  await expect(note).toBeVisible()
  const [noteBox, groupBox] = await Promise.all([
    note.boundingBox(),
    page.getByRole('group', { name: 'Data Kamu' }).boundingBox(),
  ])
  expect(noteBox!.y).toBeLessThan(groupBox!.y)
})

test('kartu akses: acara Watch Party & Fashion Showcase, jadwal rentang', async ({ page, db }) => {
  await db.setEvent({ show_at: '2026-12-16 18:00+07', show_until: '2026-12-16 23:00+07' })
  await openInvite(page)
  await registerSolo(page, person('Budi'))
  await expect(cardHeading(page)).toBeFocused()
  await expect(cardHeading(page)).toHaveCSS('outline-style', 'none')
  const row = (label: string) =>
    page
      .locator('dl > div')
      .filter({ has: page.getByText(label, { exact: true }) })
      .locator('dd')
  await expect(row('Acara')).toHaveText('Watch Party & Fashion Showcase')
  await expect(row('Jadwal')).toHaveText('Rabu, 16 Desember 2026, 18.00 - 23.00 WIB')
})
