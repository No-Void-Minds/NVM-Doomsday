import { randomUUID } from 'node:crypto'

import type { APIRequestContext, Locator, Page } from '@playwright/test'

import { accountKey, TestDb } from './db'
import { E2E_ADMIN_PASSWORD } from './env'
import { expect } from './fixtures'

export const INVITE_HEADING = "You're Invited"
export const CONSENT = 'Data ini hanya dipakai untuk acara nonton bareng ini.'

export interface Person {
  name: string
  email: string
  account?: string
  // Hanya pendaftar utama. Diisi otomatis oleh registerSolo dan registerViaApi kalau kosong.
  size?: string
}

export function person(name: string, account = name): Person {
  return { name, email: `${name.toLowerCase().replace(/\s+/g, '.')}@email.com`, account }
}

// Amplop dilewati lewat sessionStorage, sama seperti pengunjung yang sudah membukanya di sesi ini.
export async function openInvite(page: Page, path = '/') {
  await page.addInitScript(() => sessionStorage.setItem('doomsday_opened', '1'))
  await page.goto(path)
  await expect(page.getByRole('heading', { level: 1, name: INVITE_HEADING })).toBeVisible()
}

export const confirmButton = (page: Page) =>
  page.getByRole('button', { name: 'Konfirmasi Kehadiran' })
export const accountField = (page: Page) => page.getByRole('textbox', { name: 'Nama', exact: true })

// Hanya nama undangan yang bisa mendaftar. Nama yang belum ada di daftar mana pun dimasukkan ke daftar Regular,
// supaya test yang tidak menguji daftar undangan tetap ringkas. Nama VIP disiapkan test dengan db.addVip lebih
// dulu. Nama yang memang tidak valid (kosong, hanya @, terlalu panjang) dilewati: test itu menguji validasinya.
export async function inviteAsRegular(...names: string[]) {
  const valid = names.filter((n) => accountKey(n) !== '' && n.trim().length <= 50)
  await new TestDb().addRegular(...valid)
}

// Formulir baru muncul setelah Konfirmasi Kehadiran diklik, jadi tombol itu diklik dulu kalau masih ada.
// invite: false untuk test nama yang memang tidak ada di daftar undangan.
export async function submitAccount(page: Page, account: string, opts = { invite: true }) {
  if (opts.invite) {
    await inviteAsRegular(account)
  }
  // Tunggu data acara selesai dimuat, baru tahu formulir sudah terbuka atau belum.
  await expect(confirmButton(page).or(accountField(page))).toBeVisible()
  if (await confirmButton(page).isVisible()) {
    await confirmButton(page).click()
  }
  await accountField(page).fill(account)
  await page.getByRole('button', { name: 'Lanjutkan Isi Data' }).click()
}

export const primaryGroup = (page: Page) => page.getByRole('group', { name: 'Data Kamu' })
export const guestGroup = (page: Page, n: number) =>
  page.getByRole('group', { name: `Tamu ${n}`, exact: true })

export async function fillPerson(scope: Locator, p: Person) {
  await scope.getByRole('textbox', { name: 'Nama Lengkap', exact: true }).fill(p.name)
  // Tamu hanya punya Nama Lengkap: E-mail dan Nama Akun diisi kalau kolomnya ada.
  const email = scope.getByRole('textbox', { name: 'E-mail', exact: true })
  if ((await email.count()) > 0) {
    await email.fill(p.email)
  }
  const account = scope.getByRole('textbox', { name: 'Nama', exact: true })
  if (p.account !== undefined && (await account.count()) > 0) {
    await account.fill(p.account)
  }
  if (p.size !== undefined) {
    // Radio asli tersembunyi di dalam pil, jadi yang diklik pilnya, seperti pengunjung.
    await scope
      .locator('label')
      .filter({ has: scope.page().getByRole('radio', { name: p.size, exact: true }) })
      .click()
    await expect(scope.getByRole('radio', { name: p.size, exact: true })).toBeChecked()
  }
}

// Pendaftar utama atau tamu dengan size yang sah, untuk test yang tidak menguji kolom itu.
export function withShipping(p: Person): Person {
  return { size: 'M', ...p }
}

export async function submitRegistration(page: Page) {
  await page.getByRole('checkbox', { name: CONSENT }).check()
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
}

export const cardHeading = (page: Page) => page.getByRole('heading', { name: 'YOUR ACCESS CODE' })

export async function cardCode(page: Page): Promise<string> {
  const code = page.getByText(/^\s*NVM-DD-[A-HJKMNP-Z2-9]{6}\s*$/)
  await expect(code).toBeVisible()
  return (await code.textContent())?.trim() ?? ''
}

// Seluruh pendaftaran Regular dari langkah nama akun sampai kartu akses.
export async function registerSolo(page: Page, p: Person): Promise<string> {
  await submitAccount(page, p.account ?? p.name)
  await fillPerson(primaryGroup(page), withShipping(p))
  await submitRegistration(page)
  await expect(cardHeading(page)).toBeFocused()
  return cardCode(page)
}

// Untuk menyiapkan keadaan lewat API asli, dengan header yang sama dengan halaman (termasuk IP uji).
export async function registerViaApi(request: APIRequestContext, people: Person[]) {
  await inviteAsRegular(people[0]?.account ?? people[0]?.name ?? '')
  const res = await request.post('/api/registrations', {
    data: {
      attendees: people.map((p, i) => ({
        full_name: p.name,
        email: p.email,
        account_name: p.account ?? p.name,
        // Size wajib untuk pendaftar utama dan tamu (migrasi 0019).
        size: p.size ?? 'M',
      })),
      consent: true,
      idempotency_key: randomUUID(),
      website: '',
    },
  })
  expect(res.status(), await res.text()).toBe(201)
  return (await res.json()) as { code: string; status: string; type: string }
}

export async function loginAdmin(page: Page) {
  await page.goto('/admin')
  await page.getByLabel('Sandi admin').fill(E2E_ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Masuk', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Rekap pendaftaran' })).toBeFocused()
}

// Pindah tab di navbar admin. Judul halaman ikut berganti dan menerima fokus.
export async function openAdminTab(
  page: Page,
  label: 'Rekap' | 'Batch' | 'Acara' | 'Undangan' | 'Check-in',
) {
  await page
    .getByRole('navigation', { name: 'Menu admin' })
    .getByRole('link', { name: label, exact: true })
    .click()
  await expect(page.getByRole('heading', { level: 1 })).toBeFocused()
}

// Menekan Tab sampai target terfokus. Gagal kalau target tidak terjangkau keyboard.
export async function tabTo(page: Page, target: Locator, max = 80, key = 'Tab') {
  for (let i = 0; i < max; i++) {
    if (await target.evaluate((el) => el === document.activeElement).catch(() => false)) {
      return
    }
    await page.keyboard.press(key)
  }
  throw new Error(`tidak terjangkau dengan ${key} dalam ${max} langkah: ${target}`)
}

// Layar pembuka: amplop, surat kecil yang menyembul, lalu "Read full letter" dan Accept.
export const envelopeButton = (page: Page) =>
  page.getByRole('button', { name: 'Buka surat panggilan' })
// Dua tombol bernama sama: teks di bawah amplop (ada di urutan Tab) dan lapisan di atas surat kecil (tabindex -1).
export const readLetterButton = (page: Page) =>
  page.getByRole('button', { name: 'Read full letter' }).and(page.locator(':not([tabindex="-1"])'))
export const miniLetterButton = (page: Page) =>
  page.getByRole('button', { name: 'Read full letter' }).and(page.locator('[tabindex="-1"]'))
export const acceptButton = (page: Page) => page.getByRole('button', { name: 'Accept' })

// Amplop memuat status undangan dulu, dan mengeceknya ulang saat diketuk sebelum dianimasikan. Dengan
// page.clock, waktu baru dimajukan setelah keadaan ini tercapai, karena timernya dijadwalkan sesudah jawaban
// server datang. Petunjuk "Tap to open" tampil setelah status open dimuat, dan memudar saat animasi mulai.
export const tapHint = (page: Page) => page.getByText('Tap to open')
export const statusLoaded = (page: Page) => expect(tapHint(page)).not.toHaveClass(/opacity-0/)
export const openingStarted = (page: Page) => expect(tapHint(page)).toHaveClass(/opacity-0/)
export const letterDialog = (page: Page) => page.getByRole('dialog', { name: 'Full letter' })

export const sizeChartButton = (page: Page) => page.getByRole('button', { name: 'Size chart' })
export const sizeChartDialog = (page: Page) => page.getByRole('dialog', { name: 'Regular T-Shirt' })

// Bantuan nama akun disembunyikan sejak 10 Des 2026. Dipakai untuk memastikan tombolnya tidak tampil.
export const usernameHelpButton = (page: Page) =>
  page.getByRole('button', { name: 'Di mana lihat nama akun TikTok?' })
