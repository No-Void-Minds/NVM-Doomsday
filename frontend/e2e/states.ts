import { randomUUID } from 'node:crypto'

import type { APIRequestContext, Page } from '@playwright/test'

import { TEST_BATCH, type TestDb } from './db'
import { E2E_ADMIN_PASSWORD } from './env'
import { expect } from './fixtures'
import {
  acceptButton,
  envelopeButton,
  fillPerson,
  letterDialog,
  readLetterButton,
  loginAdmin,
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
  withShipping,
} from './helpers'

interface StateContext {
  page: Page
  db: TestDb
  request: APIRequestContext
}

// Keadaan layar yang diperiksa di setiap lebar. Masing-masing dimulai dari database kosong.
export const states: Record<string, (c: StateContext) => Promise<void>> = {
  amplop: async ({ page }) => {
    await page.goto('/?to=Budi%20Santoso')
    await expect(page.getByRole('button', { name: 'Buka surat panggilan' })).toBeVisible()
  },
  // Posisi akhir: surat kecil menyembul dari amplop, dengan "Read full letter" dan Accept di bawahnya.
  surat: async ({ page, db }) => {
    await db.setEvent({ show_at: '2026-12-16 19:00+07' })
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/?to=Budi%20Santoso%20Wicaksono%20Panjang')
    await envelopeButton(page).click()
    await expect(readLetterButton(page)).toBeFocused()
    await expect(acceptButton(page)).toBeVisible()
  },
  // Dialog surat terbaca dengan nama penerima panjang, supaya kop dan salam diuji di 320px.
  'surat-dialog': async ({ page, db }) => {
    await db.setEvent({ show_at: '2026-12-16 19:00+07' })
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/?to=Budi%20Santoso%20Wicaksono%20Panjang')
    await envelopeButton(page).click()
    await readLetterButton(page).click()
    await expect(letterDialog(page).getByText('INVITATION - 16/12/2026')).toBeVisible()
  },
  undangan: async ({ page, db }) => {
    // Alamat panjang tanpa banyak spasi menguji pembungkusan di 320px.
    // Rundown terisi: tukar tiket dan acara.
    await db.setEvent({
      show_at: '2026-12-18 19:00+07',
      show_until: '2026-12-18 23:00+07',
      exchange_at: '2026-12-18 15:00+07',
      exchange_until: '2026-12-18 18:00+07',
      gather_at: '2026-12-18 18:15+07',
      address:
        'Jl.JenderalSudirmanKavling52-53,SenayanCityLantai6,KebayoranBaru,JakartaSelatan12190',
    })
    await openInvite(page)
    await expect(page.getByRole('button', { name: 'Konfirmasi Kehadiran' })).toBeVisible()
  },
  'formulir-langkah-1': async ({ page }) => {
    await openInvite(page)
    await page.getByRole('button', { name: 'Konfirmasi Kehadiran' }).click()
    await expect(page.getByRole('button', { name: 'Lanjutkan Isi Data' })).toBeVisible()
  },
  // Langkah 2 Regular dengan error di setiap kolom, supaya pesan error ikut dicek kontras dan lebarnya.
  'formulir-regular': async ({ page }) => {
    await openInvite(page)
    await submitAccount(page, 'budi_regular')
    await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
    await expect(page.getByText(/Ada \d isian yang perlu dicek\./)).toBeVisible()
  },
  'formulir-vip-1-tamu': async ({ page, db }) => {
    await db.setEvent({ max_guests_vip: 1 })
    await db.addVip('vipsatu')
    await openInvite(page)
    await submitAccount(page, 'vipsatu')
    await page.getByRole('button', { name: 'Tambah Tamu' }).click()
    await expect(page.getByText('Sudah maksimal 1 tamu.')).toBeVisible()
  },
  'formulir-vip-3-tamu': async ({ page, db }) => {
    await db.addVip('vipku')
    await openInvite(page)
    await submitAccount(page, 'vipku')
    for (let i = 0; i < 3; i++) {
      await page.getByRole('button', { name: 'Tambah Tamu' }).click()
    }
    await fillPerson(primaryGroup(page), withShipping(person('Vina')))
    await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
    await expect(page.getByText(/Ada \d+ isian yang perlu dicek\./)).toBeVisible()
  },
  // Contoh nama akun TikTok di 320px: gambar selebar dialog, isi digulir di dalam dialog.
  'username-tiktok': async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openInvite(page)
    await page.getByRole('button', { name: 'Konfirmasi Kehadiran' }).click()
    await usernameHelpButton(page).click()
    const dialog = usernameHelpDialog(page)
    // Saat tertutup hanya 2 gambar @username di Cara 1. Cara 2 dibuka lewat keyboard supaya axe dan cek ukuran
    // ikut memeriksa crop nama profil di dalamnya.
    await expect(dialog.getByRole('img')).toHaveCount(2)
    await dialog.locator('summary').focus()
    await page.keyboard.press('Enter')
    await expect(dialog.getByRole('img')).toHaveCount(3)
    await expect(dialog.getByRole('img').nth(2)).toBeVisible()
  },
  // Tabel size di 320px: harus muat, atau hanya tabelnya yang bergeser.
  'size-chart': async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await openInvite(page)
    await submitAccount(page, 'budi_size')
    await sizeChartButton(page).click()
    await expect(sizeChartDialog(page).getByRole('row')).toHaveCount(6)
  },
  // Lihat kartu dari perangkat lain, dengan pesan gagal di bawah kolom email.
  'lihat-kartu': async ({ page, db, request }) => {
    // Unik per lebar, karena batas percobaan per nama akun berlaku untuk seluruh proses backend E2E.
    // Panjang (47 karakter) supaya baris nama akun terkunci diuji di 320px.
    const vip = `vipku_nama_yang_cukup_panjang_layar_${randomUUID().slice(0, 8)}`
    await db.addVip(vip)
    await registerViaApi(request, [person('Vina', vip)])
    await openInvite(page)
    await submitAccount(page, vip)
    await page.getByRole('button', { name: 'Lihat kartu saya' }).click()
    await page.getByRole('textbox', { name: 'E-mail' }).fill('salah@email.com')
    await page.getByRole('button', { name: 'Tampilkan Kartu' }).click()
    await expect(page.getByText('Nama akun dan email tidak cocok')).toBeVisible()
  },
  'kartu-akses': async ({ page, db }) => {
    await db.setEvent({ show_at: '2026-12-16 18:00+07', show_until: '2026-12-16 23:00+07' })
    await openInvite(page)
    await registerSolo(page, person('Budi Santoso'))
    await expect(page.getByText('CONFIRMED', { exact: true })).toBeVisible()
  },
  // Nama panjang di kartu, untuk menguji pembungkusan di 320px.
  'kartu-nama-panjang': async ({ page }) => {
    await openInvite(page)
    await registerSolo(page, person('Budi Santoso Wicaksono Panjang Sekali Namanya'))
    await expect(page.getByText('CONFIRMED', { exact: true })).toBeVisible()
  },
  // Nama di luar daftar undangan ditolak di kolom nama akun.
  'nama-tidak-diundang': async ({ page }) => {
    await openInvite(page)
    await submitAccount(page, 'nama_yang_tidak_ada_di_daftar_undangan', { invite: false })
    await expect(
      page.getByText('Nama akun belum ketemu di daftar undangan.', { exact: false }),
    ).toBeVisible()
  },
  // Pesan jadwal batch di kolom nama akun, dengan nama hari dan bulan terpanjang.
  // Batch uji ditutup setelah halaman terbuka, jadi pesannya muncul di kolom nama akun.
  'batch-belum-buka': async ({ page, db }) => {
    await openInvite(page)
    await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
    await db.addBatch('Gelombang 2', "'2099-09-30 21:30+07'", "'2099-10-31 21:30+07'")
    await db.addNames('regular', 'budi_nanti')
    await submitAccount(page, 'budi_nanti', { invite: false })
    await expect(page.getByText('Konfirmasi dibuka lagi')).toBeVisible()
  },
  'batch-tutup': async ({ page, db }) => {
    await openInvite(page)
    await db.setBatch(TEST_BATCH, "'1999-12-01 10:00+07'", "'2000-09-30 10:05+07'")
    await db.addNames('regular', 'budi_lama')
    await submitAccount(page, 'budi_lama', { invite: false })
    await expect(page.getByText('Batas konfirmasi sudah lewat')).toBeVisible()
  },
  // Bagian Batch undangan dengan nama batch panjang, dan daftar Regular dengan nama panjang.
  'admin-batch': async ({ page, db }) => {
    const long = 'Gelombang_kedua_untuk_nama_yang_cukup_panjang_xx'
    await db.addBatch(long, "now() - interval '1 day'", "now() + interval '30 days'")
    await db.addNames('regular', 'nama_akun_regular_yang_cukup_panjang_untuk_layar')
    await loginAdmin(page)
    await expect(page.locator(`li[data-batch="${long}"]`)).toBeVisible()
  },
  // Amplop tersegel dengan cap, teks keadaan, dan tombol lihat kartu (kecuali SEALED).
  'amplop-expired': async ({ page, db }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await db.addBatch('Lama', "'1999-12-01 10:00+07'", "'2000-09-30 10:05+07'")
    await page.goto(`/?b=${await db.linkCode('Lama')}&to=Budi%20Santoso%20Wicaksono%20Panjang`)
    await expect(page.getByText('EXPIRED', { exact: true })).toBeVisible()
  },
  'amplop-sealed': async ({ page, db }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await db.addBatch('Nanti', "'2099-09-30 21:30+07'", "'2099-10-31 21:30+07'")
    await page.goto(`/?b=${await db.linkCode('Nanti')}`)
    await expect(page.getByText('SEALED', { exact: true })).toBeVisible()
  },
  'amplop-closed': async ({ page, db }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await db.setEvent({ is_open: false })
    await page.goto('/')
    await expect(page.getByText('CLOSED', { exact: true })).toBeVisible()
  },
  'admin-masuk': async ({ page }) => {
    await page.goto('/admin')
    await page.getByLabel('Sandi admin').fill(`${E2E_ADMIN_PASSWORD}-salah`)
    await page.getByRole('button', { name: 'Masuk', exact: true }).click()
    await expect(page.getByText('Sandi salah. Coba lagi.')).toBeVisible()
  },
  'admin-rekap': async ({ page, db, request }) => {
    await db.addVip('vipku', 'nama_akun_vip_yang_cukup_panjang_untuk_layar_kecil')
    await registerViaApi(request, [person('vina', 'vipku')])
    await loginAdmin(page)
    await expect(page.getByText('Dipakai NVM-DD-', { exact: false })).toBeVisible()
  },
  'tidak-ditemukan': async ({ page }) => {
    await page.goto('/halaman-yang-tidak-ada')
    await expect(page.getByRole('heading', { name: 'Halaman tidak ditemukan.' })).toBeVisible()
  },
}

// Kontrol yang bisa ditekan atau difokus. Checkbox di dalam label diukur dari labelnya, karena label itulah
// bidang sentuhnya. Elemen di dalam aria-hidden (honeypot) dan yang tidak terlihat dilewati.
export async function smallTargets(page: Page): Promise<string[]> {
  return page.evaluate(() => {
    const selector =
      'a[href], button, input:not([type="hidden"]), select, textarea, summary, [role="button"], [tabindex]:not([tabindex="-1"])'
    const out: string[] = []
    for (const el of Array.from(document.querySelectorAll<HTMLElement>(selector))) {
      if (el.closest('[aria-hidden="true"]')) {
        continue
      }
      const style = getComputedStyle(el)
      if (style.display === 'none' || style.visibility === 'hidden') {
        continue
      }
      const input = el instanceof HTMLInputElement ? el : null
      const label = input && ['checkbox', 'radio'].includes(input.type) ? el.closest('label') : null
      const rect = (label ?? el).getBoundingClientRect()
      if (rect.width === 0 && rect.height === 0) {
        continue
      }
      if (rect.width < 43.5 || rect.height < 43.5) {
        const name = (el.getAttribute('aria-label') ?? el.textContent ?? '').trim().slice(0, 40)
        out.push(
          `<${el.tagName.toLowerCase()}> "${name}" ${rect.width.toFixed(1)}x${rect.height.toFixed(1)}`,
        )
      }
    }
    return out
  })
}

export async function horizontalOverflow(page: Page): Promise<number> {
  return page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  )
}
