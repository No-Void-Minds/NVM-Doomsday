import { readFile } from 'node:fs/promises'

import type { Page } from '@playwright/test'

import { E2E_ADMIN_PASSWORD } from './env'
import { expect, test } from './fixtures'
import { xlsxText } from './xlsx'
import { loginAdmin, openAdminTab, openInvite, person, registerViaApi } from './helpers'
import type { TestDb } from './db'
import { horizontalOverflow } from './states'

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
  await openAdminTab(page, 'Undangan')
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
  await expect(report).toContainText(
    '@: Nama akun harus berisi huruf atau angka, bukan hanya simbol atau emoji.',
  )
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
  await openAdminTab(page, 'Undangan')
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
  await openAdminTab(page, 'Undangan')
  await expect(
    page.getByRole('region', { name: 'Daftar VIP' }).getByText(`Dipakai ${reg.code}`),
  ).toBeVisible()
})

test('ekspor berisi kolom Size tanpa Alamat, tipe Regular dan VIP', async ({
  page,
  db,
  request,
}, testInfo) => {
  await db.addVip('vipku')
  await registerViaApi(request, [{ ...person('andi'), size: 'S' }])
  await registerViaApi(request, [{ ...person('vina', 'vipku'), size: 'XL' }, person('tamu')])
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
  for (const text of ['Size', 'Regular', 'VIP', 'XL']) {
    expect(xlsx, `XLSX berisi ${text}`).toContain(`>${text}<`)
  }
  expect(xlsx).not.toContain('>Solo<')
  expect(xlsx).not.toContain('>Alamat<')

  const csv = (await read('Unduh CSV')).subarray(3).toString('utf8').split('\r\n')
  expect(csv[0]).toContain('Email,Size,Nama akun')
  expect(csv.find((l) => l.includes('andi@email.com'))).toContain(',Regular,')
  // Tamu tanpa email dan nama akun (migrasi 0014), size wajib sejak 0019. Kolom terakhir: Kode dibuka.
  expect(csv[0]).toMatch(/,Kode dibuka$/)
  const guest = csv.find((l) => l.includes(',vina,tamu,'))
  expect(guest).toContain(',vina,tamu,,M,,')
  expect(guest).toMatch(/,tidak$/)
  expect(csv.join('\n')).not.toContain('tamu@email.com')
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

test.describe('navbar admin', () => {
  const nav = (page: Page) => page.getByRole('navigation', { name: 'Menu admin' })
  const tabLink = (page: Page, label: string) =>
    nav(page).getByRole('link', { name: label, exact: true })

  test('pindah tab lewat klik, keyboard, dan URL; tab tersimpan di ?tab=', async ({ page }) => {
    await loginAdmin(page)
    await expect(nav(page).getByRole('link')).toHaveText(['Rekap', 'Batch', 'Acara', 'Undangan'])
    await expect(tabLink(page, 'Rekap')).toHaveAttribute('aria-current', 'page')
    for (const link of await nav(page).getByRole('link').all()) {
      expect((await link.boundingBox())!.height).toBeGreaterThanOrEqual(44)
    }

    await openAdminTab(page, 'Batch')
    await expect(page).toHaveURL(/\/admin\?tab=batch$/)
    await expect(tabLink(page, 'Batch')).toHaveAttribute('aria-current', 'page')
    await expect(tabLink(page, 'Rekap')).not.toHaveAttribute('aria-current', /.*/)
    await expect(page.getByRole('region', { name: 'Batch undangan' })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Daftar Regular' })).toHaveCount(0)

    // Muat ulang tetap di Batch.
    await page.reload()
    await expect(page.getByRole('heading', { level: 1, name: 'Batch' })).toBeVisible()
    await expect(tabLink(page, 'Batch')).toHaveAttribute('aria-current', 'page')

    // Keyboard: fokus terlihat lalu Enter.
    await tabLink(page, 'Acara').focus()
    await expect(tabLink(page, 'Acara')).toHaveCSS('outline-style', 'solid')
    await page.keyboard.press('Enter')
    await expect(page).toHaveURL(/\?tab=acara$/)
    await expect(page.getByRole('region', { name: 'Detail acara' })).toBeVisible()
    await expect(page.getByRole('region', { name: 'Rundown' })).toBeVisible()

    // Link langsung dan tab tak dikenal.
    await page.goto('/admin?tab=undangan')
    await expect(page.getByRole('heading', { level: 1, name: 'Undangan' })).toBeVisible()
    await page.goto('/admin?tab=entah')
    await expect(page.getByRole('heading', { level: 1, name: 'Rekap pendaftaran' })).toBeVisible()
    await expect(tabLink(page, 'Rekap')).toHaveAttribute('aria-current', 'page')
  })

  test('ubah lokasi di tab Acara, kartu undangan ikut berubah; link maps selain Google ditolak', async ({
    page,
  }) => {
    await loginAdmin(page)
    await openAdminTab(page, 'Acara')
    const form = page.getByRole('region', { name: 'Detail acara' })
    const save = form.getByRole('button', { name: 'Simpan detail acara' })

    await form.getByLabel('Link Google Maps').fill('https://evil.example/maps')
    await save.click()
    await expect(form.getByLabel('Link Google Maps')).toHaveAttribute('aria-invalid', 'true')
    await expect(form.getByText('Link harus dari Google Maps', { exact: false })).toBeVisible()

    await form.getByLabel('Link Google Maps').fill('https://maps.app.goo.gl/cgv')
    await form.getByLabel('Lokasi').fill('CGV Grand Indonesia')
    await form.getByLabel('Tanggal').fill('2026-12-18')
    await form.getByLabel('Waktu mulai').fill('19:00')
    await form.getByLabel('Waktu selesai').fill('18:00')
    await save.click()
    await expect(form.getByText('Waktu selesai harus setelah waktu mulai.')).toBeVisible()

    await form.getByLabel('Waktu selesai').fill('23:00')
    await save.click()
    await expect(form.getByText('Detail acara tersimpan.')).toBeVisible()

    await openInvite(page)
    const row = (label: string) =>
      page.locator('dl > div').filter({ has: page.getByText(label, { exact: true }) })
    await expect(row('Lokasi').locator('dd')).toHaveText('CGV Grand Indonesia')
    await expect(row('Waktu').locator('dd')).toHaveText('19.00 - 23.00 WIB')
  })

  test('Undangan dua kolom di 1280, ditumpuk di 375 dengan Regular di atas', async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 900 })
    await loginAdmin(page)
    await openAdminTab(page, 'Undangan')
    const regular = page.getByRole('region', { name: 'Daftar Regular' })
    const vip = page.getByRole('region', { name: 'Daftar VIP' })
    let [r, v] = [(await regular.boundingBox())!, (await vip.boundingBox())!]
    expect(r.x + r.width).toBeLessThanOrEqual(v.x)
    expect(Math.abs(r.y - v.y)).toBeLessThan(2)

    await page.setViewportSize({ width: 375, height: 800 })
    ;[r, v] = [(await regular.boundingBox())!, (await vip.boundingBox())!]
    expect(r.y + r.height).toBeLessThanOrEqual(v.y)
    expect(Math.abs(r.x - v.x)).toBeLessThan(2)
  })

  test('tidak ada scroll horizontal di 320, 375, 768, dan 1280 untuk semua tab', async ({
    page,
    db,
  }) => {
    await db.addNames('regular', 'nama_akun_regular_yang_cukup_panjang_untuk_layar')
    await db.addBatch(
      'Gelombang_kedua_untuk_nama_yang_cukup_panjang_xx',
      "now() - interval '1 day'",
      "now() + interval '30 days'",
    )
    await loginAdmin(page)
    for (const width of [320, 375, 768, 1280]) {
      await page.setViewportSize({ width, height: 800 })
      for (const [tab, ready] of [
        ['', 'Peserta terkonfirmasi'],
        ['batch', 'Gelombang_kedua_untuk_nama_yang_cukup_panjang_xx'],
        ['acara', 'Simpan detail acara'],
        ['undangan', 'nama_akun_regular_yang_cukup_panjang_untuk_layar'],
      ] as const) {
        await page.goto(tab ? `/admin?tab=${tab}` : '/admin')
        await expect(page.getByText(ready).first()).toBeVisible()
        expect(await horizontalOverflow(page), `${width}px tab ${tab || 'rekap'}`).toBe(0)
      }
    }
  })
})

const releasedAt = async (db: TestDb, code: string) =>
  (
    await db.query<{ at: Date | null }>(
      'SELECT code_released_at AS at FROM registrations WHERE code = $1',
      [code],
    )
  )[0]?.at ?? null

test('registrasi terbaru di atas, pencarian, tampilkan dan sembunyikan kode dengan konfirmasi', async ({
  page,
  db,
  request,
}) => {
  const lama = await registerViaApi(request, [{ ...person('Lama'), phone: '0811 1111 1111' }])
  const baru = await registerViaApi(request, [person('Baru', '@Baru_TikTok')])
  await page.setViewportSize({ width: 1280, height: 900 })
  await loginAdmin(page)
  const rows = page.getByRole('table', { name: /Daftar registrasi/ }).locator('tbody tr')
  await expect(rows).toHaveCount(2)
  await expect(rows.nth(0)).toHaveAttribute('data-registration', baru.code)
  await expect(rows.nth(1)).toHaveAttribute('data-registration', lama.code)

  // Pencarian: kode, nama, email, No HP (format 08...), dan username TikTok, tanpa beda huruf besar.
  const search = page.getByRole('textbox', { name: 'Cari registrasi' })
  for (const [q, code] of [
    [lama.code.toLowerCase(), lama.code],
    ['BARU', baru.code],
    ['lama@EMAIL', lama.code],
    ['0811-1111', lama.code],
    ['@baru_tik', baru.code],
  ] as const) {
    await search.fill(q)
    await expect(rows, q).toHaveCount(1)
    await expect(rows.first()).toHaveAttribute('data-registration', code)
  }
  await search.fill('tidak-ada-yang-cocok')
  await expect(page.getByText('Tidak ada registrasi yang cocok.')).toBeVisible()
  await search.fill('')
  await expect(rows).toHaveCount(2)

  const row = rows.filter({ has: page.getByRole('rowheader', { name: baru.code }) })
  const show = row.getByRole('button', { name: /^Tampilkan kode ke pendaftar/ })

  // Batal di dialog konfirmasi: tidak berubah.
  page.once('dialog', (d) => void d.dismiss())
  await show.click()
  await expect(show).toBeVisible()
  expect(await releasedAt(db, baru.code)).toBeNull()

  page.once('dialog', (d) => {
    expect(d.message()).toContain(baru.code)
    void d.accept()
  })
  await show.click()
  await expect(row.getByText('Kode sudah dibuka')).toBeVisible()
  await expect(show).toHaveCount(0)
  await expect.poll(() => releasedAt(db, baru.code)).not.toBeNull()

  page.once('dialog', (d) => void d.accept())
  await row.getByRole('button', { name: /^Sembunyikan lagi/ }).click()
  await expect(show).toBeVisible()
  await expect.poll(() => releasedAt(db, baru.code)).toBeNull()

  // Status ikut dimuat ulang dari server.
  await page.reload()
  await expect(
    rows.first().getByRole('button', { name: /^Tampilkan kode ke pendaftar/ }),
  ).toBeVisible()

  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'])
  await rows
    .first()
    .getByRole('button', { name: /^Salin kode/ })
    .click()
  await expect(rows.first().getByText('Kode disalin.')).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(baru.code)
})

test('di 375 dan 320 registrasi tampil sebagai kartu, tombol minimal 44px, tanpa scroll horizontal', async ({
  page,
  request,
}) => {
  const r = await registerViaApi(request, [
    {
      ...person('Nama Pendaftar Yang Cukup Panjang Sekali'),
      email: 'alamat.email.yang.panjang.sekali.untuk.layar.kecil@email.com',
      account: '@username_tiktok_yang_panjang_sekali',
    },
  ])
  await page.setViewportSize({ width: 375, height: 800 })
  await loginAdmin(page)
  await expect(page.getByRole('table', { name: /Daftar registrasi/ })).toBeHidden()
  const card = page.locator(`li[data-registration="${r.code}"]`)
  await expect(card).toBeVisible()
  for (const text of [
    r.code,
    'Nama Pendaftar Yang Cukup Panjang Sekali',
    '+62 812-3456-7890',
    '@username_tiktok_yang_panjang_sekali',
    'alamat.email.yang.panjang.sekali.untuk.layar.kecil@email.com',
    'Regular',
    'Terkonfirmasi',
  ]) {
    await expect(card).toContainText(text)
  }
  for (const width of [375, 320]) {
    await page.setViewportSize({ width, height: 800 })
    expect(await horizontalOverflow(page), `${width}px`).toBe(0)
    for (const b of await card.getByRole('button').all()) {
      expect((await b.boundingBox())!.height, `${width}px tombol`).toBeGreaterThanOrEqual(44)
    }
  }

  page.once('dialog', (d) => void d.accept())
  await card.getByRole('button', { name: /^Tampilkan kode ke pendaftar/ }).click()
  await expect(card.getByText('Kode sudah dibuka')).toBeVisible()
  await expect(card.getByRole('button', { name: /^Sembunyikan lagi/ })).toBeVisible()
  expect(await horizontalOverflow(page)).toBe(0)
})
