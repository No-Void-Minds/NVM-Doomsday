import type { Locator, Page } from '@playwright/test'

import { E2E_ADMIN_PASSWORD } from './env'
import { expect, test } from './fixtures'
import {
  acceptButton,
  accountField,
  cardHeading,
  CONSENT,
  envelopeButton,
  guestGroup,
  INVITE_HEADING,
  readLetterButton,
  tabTo,
} from './helpers'

test.use({ viewport: { width: 320, height: 640 } })

// Amplop, surat, lalu Accept, semuanya dengan keyboard. Gerak dikurangi supaya tidak menunggu animasi;
// alur beranimasi diuji dengan jam palsu di undangan.spec.ts.
async function openWithKeyboard(page: Page) {
  await page.emulateMedia({ reducedMotion: 'reduce' })
  const envelope = envelopeButton(page)
  await tabTo(page, envelope)
  await expectFocusRing(envelope)
  await page.keyboard.press('Enter')
  await expect(readLetterButton(page)).toBeFocused()
  await page.keyboard.press('Tab')
  await expectFocusRing(acceptButton(page))
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { level: 1, name: INVITE_HEADING })).toBeFocused()
}

// Cincin fokus global: outline krem 2px. Di atas kertas memakai warna tinta.
async function expectFocusRing(target: Locator) {
  await expect(target).toBeFocused()
  await expect(target).toHaveCSS('outline-style', 'solid')
  await expect(target).toHaveCSS('outline-width', '2px')
}

test('alur undangan sampai kartu akses hanya dengan keyboard di 320px', async ({ page, db }) => {
  await db.addVip('vipku')
  await page.goto('/')
  await openWithKeyboard(page)

  // Formulir baru muncul setelah Konfirmasi Kehadiran, dan fokus langsung ke Nama Akun.
  const confirm = page.getByRole('button', { name: 'Konfirmasi Kehadiran' })
  await tabTo(page, confirm)
  await expectFocusRing(confirm)
  await page.keyboard.press('Enter')
  await expect(accountField(page)).toBeFocused()
  await expectFocusRing(accountField(page))
  await page.keyboard.type('vipku')
  await page.keyboard.press('Enter')

  const primary = page.getByRole('group', { name: 'Data Kamu' })
  const name = primary.getByRole('textbox', { name: 'Nama Lengkap' })
  await expect(name).toBeFocused()
  await page.keyboard.type('Vina')
  await page.keyboard.press('Tab')
  await page.keyboard.type('vina@email.com')

  // Tombol Size chart ada sebelum radio, lalu grup radio: Tab masuk ke pilihan pertama, panah berpindah
  // pilihan, Space memilih.
  await page.keyboard.press('Tab')
  const sizeChart = primary.getByRole('button', { name: 'Size chart' })
  await expect(sizeChart).toBeFocused()
  await expectFocusRing(sizeChart)
  await page.keyboard.press('Tab')
  const sizeM = primary.getByRole('radio', { name: 'M', exact: true })
  await expect(sizeM).toBeFocused()
  await page.keyboard.press('Space')
  await page.keyboard.press('ArrowRight')
  await expect(primary.getByRole('radio', { name: 'L', exact: true })).toBeChecked()

  const add = page.getByRole('button', { name: 'Tambah Tamu' })
  await tabTo(page, add)
  await expectFocusRing(add)
  await page.keyboard.press('Enter')
  const guestName = guestGroup(page, 1).getByRole('textbox', { name: 'Nama Lengkap' })
  await expect(guestName).toBeFocused()
  await page.keyboard.press('Enter')
  // Enter di kolom isian mengirim formulir: validasi di browser menahan dan memindah fokus ke kolom salah pertama.
  await expect(guestName).toBeFocused()
  await page.keyboard.type('Tono')
  // Size tamu dipilih lewat keyboard, sama seperti pendaftar utama.
  const guestSizeM = guestGroup(page, 1).getByRole('radio', { name: 'M', exact: true })
  await tabTo(page, guestSizeM)
  await page.keyboard.press('Space')
  await expect(guestSizeM).toBeChecked()

  // Tamu kedua ditambah lalu dihapus: fokus kembali ke tombol tambah tamu.
  await tabTo(page, add)
  await page.keyboard.press('Enter')
  const remove = page.getByRole('button', { name: 'Hapus Tamu 2' })
  await tabTo(page, remove)
  await page.keyboard.press('Enter')
  await expect(add).toBeFocused()

  const consent = page.getByRole('checkbox', { name: CONSENT })
  await tabTo(page, consent)
  await expectFocusRing(consent)
  await page.keyboard.press('Space')
  await expect(consent).toBeChecked()

  // Honeypot tidak boleh terjangkau Tab.
  const submit = page.getByRole('button', { name: 'Kirim Konfirmasi' })
  await page.keyboard.press('Tab')
  await expect(submit).toBeFocused()
  await page.keyboard.press('Enter')
  await expect(cardHeading(page)).toBeFocused()

  const save = page.getByRole('button', { name: 'Simpan Kartu Akses' })
  await tabTo(page, save)
  await expectFocusRing(save)
})

test('FAQ: Enter membuka, Escape menutup dan fokus tetap di pertanyaan', async ({ page }) => {
  await page.goto('/')
  await openWithKeyboard(page)
  const question = page.getByRole('button', { name: 'Ada biayanya?' })
  await tabTo(page, question)
  await expect(question).toHaveAttribute('aria-expanded', 'false')
  await page.keyboard.press('Enter')
  await expect(question).toHaveAttribute('aria-expanded', 'true')
  await expect(
    page.getByText('Tidak. Formulir ini hanya untuk mendata siapa yang datang.'),
  ).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(question).toHaveAttribute('aria-expanded', 'false')
  await expect(question).toBeFocused()
  await page.keyboard.press('Space')
  await expect(question).toHaveAttribute('aria-expanded', 'true')
})

test('admin hanya dengan keyboard di 320px: masuk, unduh, tab Undangan, daftar VIP, keluar', async ({
  page,
}) => {
  await page.goto('/admin')
  const password = page.getByLabel('Sandi admin')
  await expect(password).toBeFocused()
  await page.keyboard.type(E2E_ADMIN_PASSWORD)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { name: 'Rekap pendaftaran' })).toBeFocused()

  const csv = page.getByRole('button', { name: 'Unduh CSV' })
  await tabTo(page, csv)
  await expectFocusRing(csv)
  const download = page.waitForEvent('download')
  await page.keyboard.press('Enter')
  await download

  // Daftar VIP ada di tab Undangan. Tab admin berupa link di "Menu admin", dibuka dengan Enter.
  const undangan = page
    .getByRole('navigation', { name: 'Menu admin' })
    .getByRole('link', { name: 'Undangan' })
  await tabTo(page, undangan, 80, 'Shift+Tab')
  await page.keyboard.press('Enter')
  await expect(page.getByRole('heading', { level: 1, name: 'Undangan' })).toBeVisible()

  const names = page
    .getByRole('region', { name: 'Daftar VIP' })
    .getByRole('textbox', { name: 'Nama akun VIP', exact: true })
  await tabTo(page, names, 150)
  await page.keyboard.type('budi')
  await tabTo(page, page.getByRole('button', { name: 'Tambah ke daftar VIP' }))
  await page.keyboard.press('Enter')
  const off = page.getByRole('button', { name: 'Nonaktifkan budi' })
  await tabTo(page, off)
  await page.keyboard.press('Enter')
  await expect(page.getByRole('button', { name: 'Aktifkan lagi budi' })).toBeVisible()

  // Keluar ada di atas kedua daftar undangan, jadi dicapai mundur dengan Shift+Tab.
  const logout = page.getByRole('button', { name: 'Keluar' })
  await tabTo(page, logout, 150, 'Shift+Tab')
  await page.keyboard.press('Enter')
  await expect(page.getByText('Kamu sudah keluar.')).toBeVisible()
  await expect(password).toBeFocused()
})
