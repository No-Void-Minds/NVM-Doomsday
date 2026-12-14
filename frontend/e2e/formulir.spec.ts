import { randomIp, expect, test, watchConsole } from './fixtures'
import {
  accountField,
  confirmButton,
  CONSENT,
  DEFAULT_PHONE,
  fillPerson,
  guestGroup,
  openForm,
  openInvite,
  person,
  primaryGroup,
  registerSolo,
  registerViaApi,
  sizeChartButton,
  sizeChartDialog,
  SOLO_NOTE,
  submitAccount,
  submitRegistration,
  cardHeading,
  codeOfEmail,
  expectNoRealCode,
  MASKED_CODE,
  usernameHelpButton,
  VIP_NOTE,
  withShipping,
  cardCheckToggle,
} from './helpers'
import { BASE_URL } from './env'

const MSG_SIZE = 'Pilih size badan.'
const SIZE_HINT = 'Untuk appreciation product yang akan kamu dapatkan saat ticket exchange.'
const USERNAME_TAKEN = 'Username TikTok ini sudah terdaftar.'
const CODE = /NVM-DD-[A-HJKMNP-Z2-9]{6}/
const WA_TEXT = (name: string, email: string) =>
  `Halo admin NVM, saya sudah daftar Doomsday Watch Party atas nama ${name} (${email}). Mohon nomor registrasinya.`

const addGuestButton = (page: import('@playwright/test').Page) =>
  page.getByRole('button', { name: 'Tambah Tamu' })
const field = (page: import('@playwright/test').Page, name: string) =>
  primaryGroup(page).getByRole('textbox', { name, exact: true })

test('Regular tanpa ada di daftar: form langsung tampil, No HP dinormalisasi, layar sukses tanpa kode', async ({
  page,
  db,
}) => {
  await openInvite(page)
  await confirmButton(page).click()
  // Langsung data diri, tanpa langkah cek nama.
  await expect(field(page, 'Nama Lengkap')).toBeFocused()
  await expect(page.getByRole('button', { name: 'Lanjutkan Isi Data' })).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Ganti Nama Akun' })).toHaveCount(0)
  await expect(usernameHelpButton(page)).toHaveCount(0)
  await expect(field(page, 'Nama Lengkap')).toHaveAttribute(
    'placeholder',
    'Contoh: Victor Von Doom',
  )
  await expect(field(page, 'No HP')).toHaveAccessibleDescription('Nomor WhatsApp aktif.')
  await expect(field(page, 'No HP')).toHaveAttribute('inputmode', 'tel')
  await expect(accountField(page)).toHaveAccessibleDescription('Contoh: @victorvondoom')
  await expect(page.getByRole('group', { name: 'Size Badan' })).toBeVisible()
  await expect(sizeChartButton(page)).toHaveCount(1)
  // Urutan kolom sesuai permintaan.
  expect(
    await primaryGroup(page)
      .getByRole('textbox')
      .evaluateAll((els) =>
        els.map((el) => (el as HTMLInputElement).labels?.[0]?.textContent?.trim()),
      ),
  ).toEqual(['Nama Lengkap*', 'No HP*', 'Email*', 'Username TikTok*'])

  await fillPerson(primaryGroup(page), {
    name: '  Budi Santoso ',
    email: ' Budi@Email.COM ',
    phone: '+62 812-3456-7890',
    account: 'https://www.tiktok.com/@Budi_NVM?lang=id',
  })
  await expect(page.getByText(SOLO_NOTE)).toBeVisible()
  await expect(page.getByText(VIP_NOTE)).toHaveCount(0)
  await expect(addGuestButton(page)).toHaveCount(0)
  await expect(page.getByText('Nama kamu tidak ditemukan', { exact: false })).toHaveCount(0)

  // Size wajib: kolom salah pertama.
  await submitRegistration(page)
  await expect(primaryGroup(page).getByRole('radio', { name: 'S', exact: true })).toBeFocused()
  await expect(page.getByRole('group', { name: 'Size Badan' })).toHaveAccessibleDescription(
    `${SIZE_HINT} ${MSG_SIZE}`,
  )
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(0)

  await fillPerson(primaryGroup(page), { name: 'Budi Santoso', email: 'budi@email.com', size: 'L' })
  const response = page.waitForResponse('**/api/registrations')
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  const body = await (await response).text()

  await expect(cardHeading(page)).toBeFocused()
  // Kartu akses: slot kode tersamar, info pendaftar, size, dan catatan 1 kursi untuk Regular.
  const card = page.locator('article')
  await expect(card.getByText(MASKED_CODE, { exact: true })).toBeVisible()
  await expect(card.getByText('Kode dirahasiakan', { exact: true })).toBeVisible()
  await expect(card.locator('dl > div').filter({ hasText: 'Tipe' })).toContainText('Regular')
  await expect(card.getByText('Budi Santoso, size L')).toBeVisible()
  await expect(card.getByText('*Undangan berlaku untuk 1 orang (1 kursi)')).toBeVisible()
  await expect(card.getByText('CONFIRMED', { exact: true })).toBeVisible()
  await expect(
    card.getByText('Untuk mendapatkan kode registrasi, hubungi admin NVM lewat WhatsApp.'),
  ).toBeVisible()
  await expect(card.getByText('+62 813-2277-707')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Salin Kode' })).toHaveCount(0)
  const wa = card.getByRole('link', { name: 'Chat admin via WhatsApp' })
  // Tap target minimal 44px.
  expect((await wa.boundingBox())!.height).toBeGreaterThanOrEqual(44)
  await expect(wa).toHaveAttribute(
    'href',
    `https://wa.me/628132277707?text=${encodeURIComponent(WA_TEXT('Budi Santoso', 'budi@email.com'))}`,
  )
  await expect(wa).toHaveAttribute('target', '_blank')

  // Kode registrasi tidak ada di respons maupun di halaman.
  expect(body).not.toMatch(CODE)
  expect(JSON.parse(body)).not.toHaveProperty('code')
  await expect(page.getByText(CODE)).toHaveCount(0)
  await expectNoRealCode(page, await codeOfEmail('budi@email.com'))

  expect(
    await db.count(
      `SELECT count(*) FROM registrations r JOIN attendees a ON a.registration_id = r.id
       WHERE r.type = 'solo' AND r.status = 'confirmed' AND r.invited_account_id IS NULL
       AND r.phone = '6281234567890' AND r.tiktok_username = '@Budi_NVM' AND r.tiktok_key = 'budi_nvm'
       AND a.email = 'budi@email.com' AND a.full_name = 'Budi Santoso' AND a.size = 'L'`,
    ),
  ).toBe(1)
})

test('lookup publik mati: 404 walau data pendaftar benar', async ({ request }) => {
  await registerViaApi(request, [person('vina')])
  const res = await request.post('/api/registrations/lookup', {
    data: { account_name: 'vina', email: 'vina@email.com' },
  })
  expect(res.status()).toBe(404)
  expect(await res.text()).not.toMatch(CODE)
})

test('validasi di browser: pesan per kolom, ringkasan, fokus ke kolom salah pertama', async ({
  page,
}) => {
  await openInvite(page)
  await openForm(page)
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(page.getByText('Ada 6 isian yang perlu dicek.')).toBeVisible()
  for (const msg of [
    'Nama lengkap wajib diisi.',
    'No HP wajib diisi.',
    'Email wajib diisi.',
    'Username TikTok wajib diisi.',
    MSG_SIZE,
    'Centang persetujuan penggunaan data untuk melanjutkan.',
  ]) {
    await expect(page.getByText(msg, { exact: true })).toBeVisible()
  }
  await expect(field(page, 'Nama Lengkap')).toBeFocused()

  await fillPerson(primaryGroup(page), {
    name: 'Budi',
    email: 'budi@email',
    phone: '0812 345',
    account: '@@',
  })
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(field(page, 'No HP')).toBeFocused()
  await expect(field(page, 'No HP')).toHaveAccessibleDescription(
    'Nomor WhatsApp aktif. Format No HP belum benar, contoh: 0812 3456 7890.',
  )
  await expect(field(page, 'Email')).toHaveAccessibleDescription(
    'Format email belum benar, contoh: nama@email.com.',
  )
  await expect(accountField(page)).toHaveAccessibleDescription(
    'Contoh: @victorvondoom Username TikTok harus berisi huruf atau angka, bukan hanya simbol atau emoji.',
  )
})

test('VIP: username di daftar VIP memunculkan blok tamu, tamu wajib nama dan size', async ({
  page,
  db,
}) => {
  await db.addVip('VipKu')
  await openInvite(page)
  await submitAccount(page, ' @vipku ')
  await expect(page.getByText(`${VIP_NOTE} Kamu boleh membawa sampai 3 tamu.`)).toBeVisible()
  await expect(page.getByText(SOLO_NOTE)).toHaveCount(0)
  await expect(page.getByRole('heading', { name: 'Tamu (0 dari 3)' })).toBeVisible()

  const add = addGuestButton(page)
  for (let n = 1; n <= 3; n++) {
    await add.click()
    await expect(guestGroup(page, n).getByRole('textbox', { name: 'Nama Lengkap' })).toBeFocused()
    // Tamu cukup nama lengkap dan size.
    await expect(guestGroup(page, n).getByRole('textbox')).toHaveCount(1)
    await expect(guestGroup(page, n).getByRole('radio')).toHaveCount(5)
  }
  await expect(add).toHaveCount(0)
  await expect(page.getByText('Sudah maksimal 3 tamu.')).toBeVisible()
  await page.getByRole('button', { name: 'Hapus Tamu 2' }).click()
  await expect(add).toBeFocused()
  await page.getByRole('button', { name: 'Hapus Tamu 2' }).click()
  await expect(page.getByRole('heading', { name: 'Tamu (1 dari 3)' })).toBeVisible()

  await fillPerson(primaryGroup(page), { ...person('Vina', ' @vipku '), size: 'XXL' })
  await fillPerson(guestGroup(page, 1), { ...person('Tono') })
  await submitRegistration(page)
  await expect(guestGroup(page, 1).getByRole('radio', { name: 'S', exact: true })).toBeFocused()
  await expect(guestGroup(page, 1).getByText(MSG_SIZE)).toBeVisible()

  await fillPerson(guestGroup(page, 1), { ...person('Tono'), size: 'L' })
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(cardHeading(page)).toBeFocused()
  const card = page.locator('article')
  await expect(card.locator('dl > div').filter({ hasText: 'Tipe' })).toContainText('VIP')
  await expect(card.getByRole('listitem')).toHaveText(['Vina, size XXL', 'Tono, size L (tamu)'])
  await expect(card.getByText('(1 kursi)')).toHaveCount(0)
  await expectNoRealCode(page, await codeOfEmail('vina@email.com'))
  expect(
    await db.count(
      `SELECT count(*) FROM attendees a JOIN registrations r ON r.id = a.registration_id
       WHERE r.type = 'vip' AND r.invited_account_id IS NOT NULL AND r.tiktok_key = 'vipku'
       AND ((a.position = 0 AND a.size = 'XXL' AND a.full_name = 'Vina')
         OR (a.position = 1 AND a.size = 'L' AND a.full_name = 'Tono' AND a.email IS NULL))`,
    ),
  ).toBe(2)
})

test('ganti username: VIP ke bukan VIP menyembunyikan tamu, kembali ke VIP tamunya masih ada', async ({
  page,
  db,
}) => {
  await db.addVip('vipku')
  await openInvite(page)
  await submitAccount(page, 'vipku')
  await addGuestButton(page).click()
  await fillPerson(guestGroup(page, 1), person('Tono'))

  await submitAccount(page, 'bukan_vip')
  await expect(page.getByText(SOLO_NOTE)).toBeVisible()
  await expect(page.getByRole('group', { name: 'Tamu 1' })).toHaveCount(0)

  await submitAccount(page, 'vipku')
  await expect(page.getByText(VIP_NOTE)).toBeVisible()
  await expect(
    guestGroup(page, 1).getByRole('textbox', { name: 'Nama Lengkap', exact: true }),
  ).toHaveValue('Tono')
})

test('username mirip dua nama VIP (ambigu) tidak memblokir: dianggap Regular', async ({
  page,
  db,
}) => {
  await db.addVip('fredi.praseptio', 'fredi_praseptio')
  await openInvite(page)
  await submitAccount(page, 'fredipraseptio')
  await expect(page.getByText(SOLO_NOTE)).toBeVisible()
  await expect(accountField(page)).toHaveAccessibleDescription('Contoh: @victorvondoom')
  await fillPerson(primaryGroup(page), withShipping(person('Fredi', 'fredipraseptio')))
  await submitRegistration(page)
  await expect(cardHeading(page)).toBeFocused()
  expect(
    await db.count(
      `SELECT count(*) FROM registrations WHERE type = 'solo' AND invited_account_id IS NULL`,
    ),
  ).toBe(1)
})

test('VIP dinonaktifkan admin di tengah jalan: server menolak tamu, formulir kembali Regular', async ({
  page,
  db,
}) => {
  await db.addVip('vipku')
  await openInvite(page)
  await submitAccount(page, 'vipku')
  await addGuestButton(page).click()
  await fillPerson(primaryGroup(page), withShipping(person('Vina', 'vipku')))
  await fillPerson(guestGroup(page, 1), withShipping(person('Tono')))

  await db.setInviteActive('vipku', false)
  await submitRegistration(page)
  await expect(
    page.getByText(
      'Username TikTok ini tidak ada di daftar VIP, jadi pendaftaran hanya untuk kamu sendiri.',
    ),
  ).toBeVisible()
  await expect(page.getByText(SOLO_NOTE)).toBeVisible()
  await expect(page.getByRole('group', { name: 'Tamu 1' })).toHaveCount(0)
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(0)

  // Kirim ulang tanpa tamu: terdaftar sebagai Regular.
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(cardHeading(page)).toBeFocused()
  expect(await db.count(`SELECT count(*) FROM registrations WHERE type = 'solo'`)).toBe(1)
})

test('username yang sudah terdaftar ditolak di kolomnya, penulisan lain ikut tertangkap', async ({
  page,
  db,
  request,
}) => {
  await registerViaApi(request, [person('Rani', 'rani_nvm')])
  await openInvite(page)
  await openForm(page)
  await fillPerson(primaryGroup(page), withShipping(person('Lain', 'tiktok.com/@RANI_NVM')))
  await submitRegistration(page)
  await expect(accountField(page)).toBeFocused()
  await expect(accountField(page)).toHaveAccessibleDescription(
    `Contoh: @victorvondoom ${USERNAME_TAKEN}`,
  )
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)
})

test('dua tab dengan username VIP sama: satu berhasil, yang lain ditolak di kolom username', async ({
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
  await fillPerson(primaryGroup(first), withShipping(person('Pertama', 'rebutan')))
  await fillPerson(primaryGroup(second), withShipping(person('Kedua', 'rebutan')))

  await submitRegistration(first)
  await expect(cardHeading(first)).toBeVisible()
  await submitRegistration(second)
  await expect(accountField(second)).toBeFocused()
  await expect(second.getByText(USERNAME_TAKEN)).toBeVisible()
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
  await openForm(page)
  await fillPerson(
    primaryGroup(page),
    withShipping({ name: 'Budi Dua', email: 'BUDI@email.com', account: 'budi2' }),
  )
  await submitRegistration(page)
  await expect(field(page, 'Email')).toHaveAccessibleDescription('Email ini sudah terdaftar.')
  await expect(field(page, 'Email')).toBeFocused()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)
})

test('jawaban hilang karena sinyal putus: kirim ulang tidak membuat registrasi kedua', async ({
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
  await openForm(page)
  await fillPerson(primaryGroup(page), withShipping(person('Budi')))
  await submitRegistration(page)
  await expect(
    page.getByText('Tidak bisa terhubung ke server. Periksa koneksi internetmu, lalu coba lagi.'),
  ).toBeVisible()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)

  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(cardHeading(page)).toBeFocused()
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(1)
})

test('daftarkan orang lain memakai formulir baru', async ({ page, db }) => {
  await openInvite(page)
  await registerSolo(page, person('Budi'))
  await page.getByRole('button', { name: 'Daftarkan orang lain' }).click()
  await expect(field(page, 'Nama Lengkap')).toBeFocused()
  await expect(field(page, 'Nama Lengkap')).toHaveValue('')
  await registerSolo(page, { ...person('Sari'), phone: DEFAULT_PHONE })
  await expect(page.getByRole('link', { name: 'Chat admin via WhatsApp' })).toHaveAttribute(
    'href',
    new RegExp(encodeURIComponent('atas nama Sari (sari@email.com)').replace(/[()]/g, '\\$&')),
  )
  expect(await db.count('SELECT count(*) FROM registrations')).toBe(2)
})

test('Size chart di Regular: dialog berisi 5 ukuran, Escape dan Tutup mengembalikan fokus', async ({
  page,
}) => {
  await openInvite(page)
  await openForm(page)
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

test('Size chart di VIP ada untuk pendaftar utama dan tiap tamu', async ({ page, db }) => {
  await db.addVip('vipku')
  await openInvite(page)
  await submitAccount(page, 'vipku')
  await addGuestButton(page).click()
  await addGuestButton(page).click()
  await expect(sizeChartButton(page)).toHaveCount(3)
  for (const group of [primaryGroup(page), guestGroup(page, 1), guestGroup(page, 2)]) {
    await expect(group.getByRole('button', { name: 'Size chart' })).toBeVisible()
  }
  const opener = guestGroup(page, 2).getByRole('button', { name: 'Size chart' })
  await opener.click()
  await expect(sizeChartDialog(page)).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(sizeChartDialog(page)).toBeHidden()
  await expect(opener).toBeFocused()
})

// Size chart memakai pola panel yang sama: judul, X, dan Tutup tetap di dalam panel di layar pendek, hanya isi
// tengah (tabel dan catatan) yang digulir.
for (const { width, height } of [
  { width: 1280, height: 540 },
  { width: 375, height: 600 },
  // Di dua ukuran di atas isinya muat. 420px memastikan jalur gulir benar-benar terpakai.
  { width: 375, height: 420 },
]) {
  test(`size chart di ${width}x${height}: judul, X, dan Tutup di dalam panel, isi bisa digulir`, async ({
    page,
  }, testInfo) => {
    await page.setViewportSize({ width, height })
    await openInvite(page)
    await openForm(page)
    const button = sizeChartButton(page)
    await button.click()
    const dialog = sizeChartDialog(page)
    await expect(dialog).toBeVisible()
    // Tunggu animasi buka selesai supaya ukuran yang diukur adalah ukuran akhir.
    await dialog.evaluate((el) => Promise.all(el.getAnimations().map((a) => a.finished)))

    const panel = (await dialog.boundingBox())!
    expect(panel.y).toBeGreaterThanOrEqual(0)
    expect(panel.y + panel.height).toBeLessThanOrEqual(height)
    // Area isi yang digulir, bukan dialog atau halaman. Catatan terakhir bisa dicapai dengan menggulirnya.
    const body = dialog.locator('table').locator('xpath=../..')
    const scroll = await body.evaluate((el) => {
      el.scrollTop = el.scrollHeight
      return {
        overflowY: getComputedStyle(el).overflowY,
        overflows: el.scrollHeight > el.clientHeight,
        scrolled: el.scrollTop > 0,
      }
    })
    expect(scroll.overflowY).toBe('auto')
    expect(scroll.scrolled).toBe(scroll.overflows)
    if (height === 420) expect(scroll.overflows).toBe(true)
    testInfo.annotations.push({
      type: 'isi size chart',
      description: scroll.overflows ? 'lebih tinggi dari panel, digulir' : 'muat tanpa digulir',
    })
    const lastNote = dialog.getByText('Rekomendasi berdasarkan tinggi badan')
    const area = (await body.boundingBox())!
    const note = (await lastNote.boundingBox())!
    expect(note.y + note.height).toBeLessThanOrEqual(area.y + area.height + 0.5)

    const close = dialog.getByRole('button', { name: 'Tutup', exact: true }).last()
    const x = dialog.getByRole('button', { name: 'Tutup', exact: true }).first()
    for (const target of [close, x, dialog.getByRole('heading', { level: 2 })]) {
      const box = (await target.boundingBox())!
      expect(box.x).toBeGreaterThanOrEqual(panel.x)
      expect(box.y).toBeGreaterThanOrEqual(panel.y)
      expect(box.x + box.width).toBeLessThanOrEqual(panel.x + panel.width + 0.5)
      expect(box.y + box.height).toBeLessThanOrEqual(panel.y + panel.height + 0.5)
    }
    await close.click()
    await expect(dialog).toBeHidden()
    await expect(button).toBeFocused()
  })
}

test('link cek kartu terlihat di bawah tombol Konfirmasi Kehadiran dan di bawah formulir yang sedang diisi', async ({
  page,
}) => {
  await openInvite(page)
  const toggle = cardCheckToggle(page)
  await expect(confirmButton(page)).toBeVisible()
  await expect(toggle).toBeVisible()
  const below = async (above: import('@playwright/test').Locator) => {
    const a = (await above.boundingBox())!
    const b = (await toggle.boundingBox())!
    expect(b.y).toBeGreaterThanOrEqual(a.y + a.height)
  }
  await below(confirmButton(page))

  await openForm(page)
  await fillPerson(primaryGroup(page), withShipping(person('Budi')))
  await expect(toggle).toBeVisible()
  await below(page.getByRole('button', { name: 'Kirim Konfirmasi' }))
  // Sisi pendaftar tidak memakai kata kupon.
  await expect(page.locator('body')).not.toContainText(/kupon/i)

  await expect(toggle).toHaveAttribute('aria-expanded', 'false')
  await toggle.click()
  await expect(toggle).toHaveAttribute('aria-expanded', 'true')
  const form = page.getByRole('form', { name: 'Cek kartu akses' })
  await expect(form.getByRole('textbox', { name: 'Email', exact: true })).toBeFocused()
  await form.getByRole('button', { name: 'Cek kartu' }).click()
  await expect(form.getByText('Email wajib diisi.')).toBeVisible()
})
