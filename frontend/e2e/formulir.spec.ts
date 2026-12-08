import { randomIp, expect, test, watchConsole } from './fixtures'
import {
  accountField,
  cardCode,
  cardHeading,
  confirmButton,
  CONSENT,
  fillPerson,
  guestGroup,
  openInvite,
  person,
  primaryGroup,
  registerSolo,
  registerViaApi,
  sizeChartButton,
  sizeChartDialog,
  usernameHelpButton,
  usernameHelpDialog,
  submitAccount,
  submitRegistration,
  withShipping,
} from './helpers'
import { BASE_URL } from './env'
import { horizontalOverflow } from './states'

const VIP_NOTE = 'Nama akun ini ada di daftar VIP.'
const TAKEN =
  'Nama akun ini sudah terdaftar. Kalau ini nama akunmu, lihat kartumu dengan email yang dipakai waktu mendaftar.'
const NOT_INVITED =
  'Nama akun belum ketemu di daftar undangan. Coba isi @username tanpa salah ketik, atau pakai nama profil kamu. Masih belum bisa? Hubungi admin NVM.'
const MSG_SIZE = 'Pilih size badan.'
const SIZE_HINT = 'Untuk appreciation product yang akan kamu dapatkan saat penukaran tiket.'

const addGuestButton = (page: import('@playwright/test').Page) =>
  page.getByRole('button', { name: 'Tambah Tamu' })

test('Regular: tanpa alamat, size wajib, error di kolomnya, lalu kartu Regular dengan cap CONFIRMED', async ({
  page,
  db,
}) => {
  await openInvite(page)
  await submitAccount(page, 'budi_solo')
  // Setelah nama akun diterima, fokus langsung ke kolom pertama langkah berikutnya.
  await expect(primaryGroup(page).getByRole('textbox', { name: 'Nama Lengkap' })).toBeFocused()
  await expect(page.getByText(VIP_NOTE)).toHaveCount(0)
  await expect(addGuestButton(page)).toHaveCount(0)

  await fillPerson(primaryGroup(page), { name: '  Budi Santoso ', email: ' Budi@Email.COM ' })
  await submitRegistration(page)
  // Kolom alamat sudah dihapus: kolom salah pertama adalah size.
  await expect(page.getByRole('textbox', { name: 'Alamat Pengiriman' })).toHaveCount(0)
  await expect(primaryGroup(page).getByRole('radio', { name: 'S', exact: true })).toBeFocused()
  await expect(page.getByText(MSG_SIZE)).toBeVisible()
  await expect(page.getByRole('group', { name: 'Size Badan' })).toHaveAccessibleDescription(
    `${SIZE_HINT} ${MSG_SIZE}`,
  )
  await expect(page.getByRole('checkbox', { name: CONSENT })).toBeVisible()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(0)

  // Radio bawaan browser: panah kanan berpindah pilihan.
  await primaryGroup(page)
    .locator('label')
    .filter({ has: page.getByRole('radio', { name: 'M', exact: true }) })
    .click()
  await page.keyboard.press('ArrowRight')
  await expect(primaryGroup(page).getByRole('radio', { name: 'L', exact: true })).toBeChecked()
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()

  await expect(cardHeading(page)).toBeFocused()
  const code = await cardCode(page)
  const card = page.locator('article').filter({ hasText: code })
  await expect(card.locator('dl > div').filter({ hasText: 'Tipe' })).toContainText('Regular')
  await expect(card.getByText('CONFIRMED', { exact: true })).toBeVisible()
  await expect(card.getByText('Budi Santoso', { exact: true })).toBeVisible()

  expect(
    await db.count(
      `SELECT count(*) FROM registrations r JOIN attendees a ON a.registration_id = r.id
       WHERE r.code = $1 AND r.type = 'solo' AND r.status = 'confirmed' AND a.email = 'budi@email.com'
       AND a.account_name = 'budi_solo' AND a.size = 'L'`,
      [code],
    ),
  ).toBe(1)
})

test('validasi di browser: pesan per kolom, ringkasan, fokus ke kolom salah pertama', async ({
  page,
}) => {
  await openInvite(page)
  await page.getByRole('button', { name: 'Konfirmasi Kehadiran' }).click()
  await page.getByRole('button', { name: 'Lanjutkan Isi Data' }).click()
  await expect(page.getByText('Nama akun wajib diisi.')).toBeVisible()
  await expect(accountField(page)).toBeFocused()

  await submitAccount(page, '@@')
  await expect(
    page.getByText('Nama akun harus berisi huruf atau angka, bukan hanya simbol atau emoji.'),
  ).toBeVisible()

  await submitAccount(page, 'budi')
  await primaryGroup(page).getByRole('textbox', { name: 'E-mail' }).fill('budi@email')
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(page.getByText('Ada 4 isian yang perlu dicek.')).toBeVisible()
  await expect(page.getByText('Nama lengkap wajib diisi.')).toBeVisible()
  await expect(page.getByText('Format email belum benar, contoh: nama@email.com.')).toBeVisible()
  await expect(
    page.getByText('Centang persetujuan penggunaan data untuk melanjutkan.'),
  ).toBeVisible()
  await expect(primaryGroup(page).getByRole('textbox', { name: 'Nama Lengkap' })).toBeFocused()
  // Pesan error terbaca sebagai deskripsi kolom oleh pembaca layar.
  await expect(
    primaryGroup(page).getByRole('textbox', { name: 'E-mail' }),
  ).toHaveAccessibleDescription('Format email belum benar, contoh: nama@email.com.')
})

test('VIP: pendaftar utama wajib size, tamu tanpa kolom itu, tambah dan hapus tamu', async ({
  page,
  db,
}) => {
  await db.addVip('VipKu')
  await openInvite(page)
  await submitAccount(page, ' @vipku ')
  await expect(page.getByText(`${VIP_NOTE} Kamu boleh membawa sampai 3 tamu.`)).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Tamu (0 dari 3)' })).toBeVisible()
  await expect(
    page.getByText('Kamu boleh membawa sampai 3 tamu. Tamu cukup mengisi nama lengkap.'),
  ).toBeVisible()
  await expect(page.getByRole('textbox', { name: 'Alamat Pengiriman' })).toHaveCount(0)

  const add = addGuestButton(page)
  for (let n = 1; n <= 3; n++) {
    await add.click()
    await expect(guestGroup(page, n).getByRole('textbox', { name: 'Nama Lengkap' })).toBeFocused()
    // Tamu cukup nama lengkap: tanpa E-mail, Nama Akun, dan size.
    await expect(guestGroup(page, n).getByRole('textbox')).toHaveCount(1)
    await expect(guestGroup(page, n).getByRole('radio')).toHaveCount(0)
  }
  // Tombol tambah hilang saat sudah maksimal.
  await expect(add).toHaveCount(0)
  await expect(page.getByText('Sudah maksimal 3 tamu.')).toBeVisible()

  await page.getByRole('button', { name: 'Hapus Tamu 2' }).click()
  await expect(add).toBeFocused()
  await page.getByRole('button', { name: 'Hapus Tamu 2' }).click()
  await expect(add).toBeFocused()
  await expect(page.getByRole('heading', { name: 'Tamu (1 dari 3)' })).toBeVisible()

  await fillPerson(primaryGroup(page), person('Vina'))
  await fillPerson(guestGroup(page, 1), person('Tono', 'tono_nvm'))
  await submitRegistration(page)
  await expect(primaryGroup(page).getByRole('radio', { name: 'S', exact: true })).toBeFocused()
  await expect(page.getByText(MSG_SIZE)).toBeVisible()

  await fillPerson(primaryGroup(page), withShipping({ ...person('Vina'), size: 'XXL' }))
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(cardHeading(page)).toBeFocused()
  const code = await cardCode(page)
  const card = page.locator('article').filter({ hasText: code })
  await expect(card.locator('dl > div').filter({ hasText: 'Tipe' })).toContainText('VIP')
  await expect(card.getByRole('listitem').filter({ hasText: 'Tono' })).toBeVisible()
  expect(
    await db.count(
      `SELECT count(*) FROM attendees a JOIN registrations r ON r.id = a.registration_id
       WHERE r.code = $1 AND r.type = 'vip' AND r.invited_account_id IS NOT NULL
       AND ((a.position = 0 AND a.size = 'XXL')
         OR (a.position = 1 AND a.size IS NULL AND a.email IS NULL AND a.account_name IS NULL))`,
      [code],
    ),
  ).toBe(2)
})

test('Ganti Nama Akun kembali ke langkah 1, data tamu tetap tersimpan', async ({ page, db }) => {
  await db.addVip('vipku')
  await openInvite(page)
  await submitAccount(page, 'vipku')
  await addGuestButton(page).click()
  await fillPerson(guestGroup(page, 1), person('Tono'))

  await page.getByRole('button', { name: 'Ganti Nama Akun' }).click()
  await expect(accountField(page)).toBeFocused()
  await expect(accountField(page)).toHaveValue('vipku')
  await expect(primaryGroup(page)).toHaveCount(0)

  await submitAccount(page, 'bukan_vip')
  await expect(page.getByRole('group', { name: 'Tamu 1' })).toHaveCount(0)
  await page.getByRole('button', { name: 'Ganti Nama Akun' }).click()
  await submitAccount(page, 'vipku')
  await expect(
    guestGroup(page, 1).getByRole('textbox', { name: 'Nama Lengkap', exact: true }),
  ).toHaveValue('Tono')
})

test('nama VIP yang sudah dipakai ditolak di langkah 1', async ({ page, db, request }) => {
  await db.addVip('vipku')
  await registerViaApi(request, [person('vina', 'vipku')])
  await openInvite(page)
  await submitAccount(page, '@VIPKU')
  await expect(page.getByText(TAKEN)).toBeVisible()
  await expect(accountField(page)).toBeFocused()
  await expect(primaryGroup(page)).toHaveCount(0)
})

test('nama VIP dinonaktifkan admin di tengah jalan: kembali ke langkah 1 dengan pesan', async ({
  page,
  db,
}) => {
  await db.addVip('vipku')
  await openInvite(page)
  await submitAccount(page, 'vipku')
  await addGuestButton(page).click()
  await fillPerson(primaryGroup(page), withShipping(person('Vina')))
  await fillPerson(guestGroup(page, 1), person('Tono'))

  await db.setInviteActive('vipku', false)
  await submitRegistration(page)
  await expect(page.getByText(NOT_INVITED)).toBeVisible()
  await expect(accountField(page)).toBeFocused()
  // Nama nonaktif bukan nama yang sudah terdaftar, jadi tidak ada tawaran Lihat kartu saya.
  await expect(page.getByRole('button', { name: 'Lihat kartu saya' })).toHaveCount(0)
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(0)

  await page.getByRole('button', { name: 'Lanjutkan Isi Data' }).click()
  await expect(page.getByText(NOT_INVITED)).toBeVisible()
  await expect(page.getByText(VIP_NOTE)).toHaveCount(0)
})

test('nama di luar daftar undangan ditolak di langkah 1, di kolom nama akun', async ({
  page,
  db,
}) => {
  await openInvite(page)
  await submitAccount(page, 'orang_asing', { invite: false })
  await expect(accountField(page)).toHaveAccessibleDescription(
    new RegExp(NOT_INVITED.replace(/[.?]/g, '\\$&')),
  )
  await expect(accountField(page)).toBeFocused()
  await expect(primaryGroup(page)).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Lihat kartu saya' })).toHaveCount(0)
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(0)
})

test('nama dari daftar Regular mendapat formulir Regular tanpa tamu', async ({ page, db }) => {
  await db.addRegular('reguler_nvm')
  await openInvite(page)
  await submitAccount(page, '@Reguler_NVM', { invite: false })
  await expect(primaryGroup(page)).toBeVisible()
  await expect(page.getByText(VIP_NOTE)).toHaveCount(0)
  await expect(addGuestButton(page)).toHaveCount(0)
  await fillPerson(primaryGroup(page), withShipping(person('Rani')))
  await submitRegistration(page)
  await expect(cardHeading(page)).toBeFocused()
  const code = await cardCode(page)
  const card = page.locator('article').filter({ hasText: code })
  await expect(card.locator('dl > div').filter({ hasText: 'Tipe' })).toContainText('Regular')
  await expect(page.getByText('CONFIRMED', { exact: true })).toBeVisible()
})

test('nama Regular yang sudah terdaftar: ditolak, lalu Lihat kartu saya membuka kartunya', async ({
  page,
  db,
  request,
}) => {
  await db.addRegular('reguler_dipakai')
  const reg = await registerViaApi(request, [person('Rani', 'reguler_dipakai')])
  await openInvite(page)
  await submitAccount(page, 'reguler_dipakai', { invite: false })
  await expect(page.getByText(TAKEN)).toBeVisible()
  await page.getByRole('button', { name: 'Lihat kartu saya' }).click()
  await page.getByRole('textbox', { name: 'E-mail' }).fill('rani@email.com')
  await page.getByRole('button', { name: 'Tampilkan Kartu' }).click()
  await expect(cardHeading(page)).toBeFocused()
  expect(await cardCode(page)).toBe(reg.code)
})

test('dua tab dengan nama VIP sama: satu dapat kartu, yang lain kembali ke langkah 1', async ({
  browser,
  db,
}, testInfo) => {
  await db.addVip('rebutan')
  const problems: string[] = []
  const tabs = await Promise.all(
    [0, 1].map(async () => {
      const context = await browser.newContext({
        baseURL: BASE_URL,
        extraHTTPHeaders: { 'X-Forwarded-For': randomIp() },
      })
      const page = await context.newPage()
      watchConsole(page, testInfo, problems)
      await openInvite(page)
      await submitAccount(page, 'rebutan')
      await expect(page.getByText(VIP_NOTE)).toBeVisible()
      return page
    }),
  )
  const [first, second] = tabs as [(typeof tabs)[0], (typeof tabs)[0]]
  await fillPerson(primaryGroup(first), withShipping(person('Pertama')))
  await fillPerson(primaryGroup(second), withShipping(person('Kedua')))

  await submitRegistration(first)
  await expect(cardHeading(first)).toBeVisible()
  await submitRegistration(second)
  await expect(second.getByText(TAKEN)).toBeVisible()
  await expect(accountField(second)).toBeFocused()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)
  expect(problems).toEqual([])
  await Promise.all(tabs.map((p) => p.context().close()))
})

test('email yang sudah terdaftar: pesan di kolomnya, fokus ke sana, tanpa baris baru', async ({
  page,
  db,
  request,
}) => {
  await registerViaApi(request, [person('budi')])
  await openInvite(page)
  await submitAccount(page, 'budi2')
  await fillPerson(primaryGroup(page), withShipping({ name: 'Budi Dua', email: 'BUDI@email.com' }))
  await submitRegistration(page)
  const email = primaryGroup(page).getByRole('textbox', { name: 'E-mail' })
  await expect(email).toHaveAccessibleDescription('Email ini sudah terdaftar.')
  await expect(email).toBeFocused()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)
})

test('jawaban hilang karena sinyal putus: kirim ulang memberi kode yang sama', async ({
  page,
  db,
  allowConsoleError,
}) => {
  allowConsoleError(/ERR_INTERNET_DISCONNECTED/)
  let dropped = false
  await page.route('**/api/registrations', async (route) => {
    if (dropped) {
      return route.continue()
    }
    dropped = true
    // Server sempat memproses kiriman pertama, tapi jawabannya tidak pernah sampai ke browser.
    await route.fetch()
    return route.abort('internetdisconnected')
  })
  await openInvite(page)
  await submitAccount(page, 'budi')
  await fillPerson(primaryGroup(page), withShipping(person('Budi')))
  await submitRegistration(page)
  await expect(
    page.getByText('Tidak bisa terhubung ke server. Periksa koneksi internetmu, lalu coba lagi.'),
  ).toBeVisible()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)

  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  const code = await cardCode(page)
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)
  expect(await db.count('SELECT count(*) FROM registrations WHERE code = $1', [code])).toBe(1)
})

test('daftarkan orang lain memakai formulir baru', async ({ page }) => {
  await openInvite(page)
  await registerSolo(page, person('Budi'))
  await page.getByRole('button', { name: 'Daftarkan orang lain' }).click()
  await expect(accountField(page)).toBeFocused()
  await registerSolo(page, person('Sari'))
  await expect(page.getByText('Sari', { exact: true })).toBeVisible()
})

test('Size chart di Regular: dialog berisi 5 ukuran, Escape dan Tutup mengembalikan fokus', async ({
  page,
}) => {
  await openInvite(page)
  await submitAccount(page, 'budi_size')
  await expect(sizeChartButton(page)).toHaveCount(1)
  await expect(primaryGroup(page).getByRole('button', { name: 'Size chart' })).toBeVisible()

  const dialog = sizeChartDialog(page)
  await sizeChartButton(page).click()
  await expect(dialog).toBeVisible()
  await expect(
    dialog.getByRole('table', { name: 'Panduan ukuran Regular T-Shirt dalam sentimeter' }),
  ).toBeVisible()
  // Baris isi saja: baris header tidak punya rowheader.
  const body = dialog.getByRole('row').filter({ has: page.getByRole('rowheader') })
  await expect(body).toHaveCount(5)
  await expect(body.first()).toHaveText(/S\s*48\s*65\s*21\s*di bawah 160/)
  await expect(body.last()).toHaveText(/XXL\s*60\s*77\s*25\s*di atas 190/)
  await expect(dialog.getByRole('columnheader')).toHaveText([
    'Ukuran',
    'Lebar Badan',
    'Panjang Badan',
    'Panjang Lengan',
    'Rekomendasi Tinggi',
  ])

  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  await expect(sizeChartButton(page)).toBeFocused()

  // Dua tombol bernama Tutup: X di pojok dan teks di bawah.
  for (const pick of ['first', 'last'] as const) {
    await sizeChartButton(page).click()
    await dialog.getByRole('button', { name: 'Tutup', exact: true })[pick]().click()
    await expect(dialog).toBeHidden()
    await expect(sizeChartButton(page)).toBeFocused()
  }
})

test('Size chart di VIP hanya untuk pendaftar utama, tidak di tamu', async ({ page, db }) => {
  await db.addVip('vipku')
  await openInvite(page)
  await submitAccount(page, 'vipku')
  await addGuestButton(page).click()
  await addGuestButton(page).click()
  await expect(sizeChartButton(page)).toHaveCount(1)
  await expect(primaryGroup(page).getByRole('button', { name: 'Size chart' })).toBeVisible()
  for (const n of [1, 2]) {
    await expect(guestGroup(page, n).getByRole('button', { name: 'Size chart' })).toHaveCount(0)
  }
  await primaryGroup(page).getByRole('button', { name: 'Size chart' }).click()
  await expect(sizeChartDialog(page)).toBeVisible()
})

test('contoh nama akun TikTok di langkah 1: @username utama, nama profil cadangan di bawahnya, Escape dan Tutup mengembalikan fokus', async ({
  page,
}) => {
  await openInvite(page)
  await confirmButton(page).click()
  await expect(accountField(page)).toHaveAccessibleDescription('Isi @username TikTok kamu.')
  const button = usernameHelpButton(page)
  const dialog = usernameHelpDialog(page)
  await button.click()
  await expect(dialog).toBeVisible()
  await expect(dialog.getByRole('heading', { level: 3 })).toHaveText([
    'Cara 1: @username',
    'Cara 2: Nama profil (kalau cara 1 tidak ketemu)',
  ])
  // Cara 1: dua gambar @username tampil sekaligus, masing-masing dengan caption. Cara 2: satu gambar.
  const images = dialog.getByRole('img')
  await expect(images).toHaveCount(3)
  await expect(images.nth(0)).toHaveAttribute(
    'src',
    '/doomsday/invite/contoh-username-tiktok-hp.webp',
  )
  await expect(images.nth(1)).toHaveAttribute('src', '/doomsday/invite/contoh-username-tiktok.webp')
  await expect(images.nth(0)).toHaveAccessibleName(/@novoidmindspixar di bawah nama NVM Pixar/)
  await expect(images.nth(1)).toHaveAccessibleName(/tiktok\.com\/@novoidmindspixar/)
  await expect(dialog.locator('figcaption')).toHaveText([
    'Tulisan setelah @ di bawah nama profil.',
    'Atau lihat di link profil tiktok.com/@username.',
  ])
  await expect(dialog).toContainText(
    'Tanda @ boleh ditulis atau tidak. Link profil juga boleh langsung ditempel.',
  )
  await expect(dialog).not.toContainText('Kalau cara 1 tidak ketemu, coba cara 2')
  // Tiap gambar bisa dibuka ukuran penuh di tab baru.
  const links = dialog.getByRole('link', { name: 'Buka gambar contoh ukuran penuh' })
  await expect(links).toHaveCount(3)
  await expect(links.first()).toHaveAttribute(
    'href',
    '/doomsday/invite/contoh-username-tiktok-hp.webp',
  )
  await expect(links.first()).toHaveAttribute('target', '_blank')
  await expect(links.first()).toHaveAttribute('rel', 'noopener')

  // Cara 2 langsung tampil, satu gambar HP dipotong ke baris nama profil, tanpa <details> dan <picture>.
  await expect(dialog.locator('details, picture')).toHaveCount(0)
  await expect(
    dialog.locator('[src*="contoh-nama-tiktok.webp"], [href*="contoh-nama-tiktok.webp"]'),
  ).toHaveCount(0)
  const profileImage = images.nth(2)
  await expect(profileImage).toBeVisible()
  await expect(profileImage).toHaveAccessibleName(
    'Contoh profil TikTok, nama tampilan NVM Pixar dilingkari',
  )
  await expect(profileImage).toHaveAttribute('src', '/doomsday/invite/contoh-nama-tiktok-hp.webp')
  await expect(links.nth(2)).toHaveAttribute('href', '/doomsday/invite/contoh-nama-tiktok-hp.webp')
  await expect(dialog).toContainText(
    'Nama besar di profil. Simbol, emoji, dan spasi boleh tidak ditulis.',
  )
  // Gambar benar-benar termuat, bukan link putus.
  for (const img of await images.all()) {
    expect(await img.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBeGreaterThan(0)
  }

  await page.keyboard.press('Escape')
  await expect(dialog).toBeHidden()
  await expect(button).toBeFocused()

  // Dua tombol bernama Tutup: X di pojok dan teks di bawah.
  for (const pick of ['first', 'last'] as const) {
    await button.click()
    await dialog.getByRole('button', { name: 'Tutup', exact: true })[pick]().click()
    await expect(dialog).toBeHidden()
    await expect(button).toBeFocused()
  }
})

// Gambar Cara 2 dipotong ke baris nama profil: lebar penuh (cover mengikuti lebar), tinggi masih memuat lingkaran
// merah yang di gambar asli berakhir di sekitar y 72 dari 540 lebar. Tanpa scroll horizontal di HP kecil.
for (const width of [320, 375]) {
  test(`gambar Cara 2 di ${width}px: lingkaran nama profil utuh, tanpa scroll horizontal`, async ({
    page,
  }, testInfo) => {
    await page.setViewportSize({ width, height: 800 })
    await openInvite(page)
    await confirmButton(page).click()
    await usernameHelpButton(page).click()
    const dialog = usernameHelpDialog(page)
    const crop = dialog.getByRole('link', { name: 'Buka gambar contoh ukuran penuh' }).nth(2)
    const img = crop.getByRole('img')
    await expect(img).toBeVisible()
    expect(await img.evaluate((el: HTMLImageElement) => el.naturalWidth)).toBeGreaterThan(0)
    const box = await crop.evaluate((a: HTMLElement) => {
      const style = getComputedStyle(a.querySelector('img')!)
      return {
        w: a.clientWidth,
        h: a.clientHeight,
        fit: style.objectFit,
        pos: style.objectPosition,
        overflow: getComputedStyle(a).overflow,
      }
    })
    testInfo.annotations.push({
      type: 'tinggi gambar Cara 2',
      description: `${box.h}px di ${width}px`,
    })
    expect(box).toMatchObject({ fit: 'cover', pos: '0% 0%', overflow: 'hidden' })
    expect(box.h).toBeGreaterThanOrEqual(Math.ceil((box.w * 72) / 540))
    expect(box.h).toBeLessThanOrEqual(Math.ceil((box.w * 110) / 540))
    // Sama lebar dengan gambar Cara 1.
    const first = dialog.getByRole('link', { name: 'Buka gambar contoh ukuran penuh' }).first()
    expect(await first.evaluate((a: HTMLElement) => a.clientWidth)).toBe(box.w)
    expect(await horizontalOverflow(page)).toBe(0)
    expect(await dialog.evaluate((el) => el.scrollWidth - el.clientWidth)).toBe(0)
  })
}
