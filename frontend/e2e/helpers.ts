import { randomUUID } from 'node:crypto'

import type { APIRequestContext, Locator, Page } from '@playwright/test'

import { TestDb } from './db'
import { E2E_ADMIN_PASSWORD } from './env'
import { expect } from './fixtures'

export const INVITE_HEADING = "You're Invited"
export const CONSENT = 'Data ini hanya dipakai untuk acara nonton bareng ini.'

export interface Person {
  name: string
  email: string
  // Username TikTok. Hanya pendaftar utama.
  account?: string
  // Hanya pendaftar utama. Diisi otomatis oleh registerSolo dan registerViaApi kalau kosong.
  phone?: string
  size?: string
}

export const DEFAULT_PHONE = '0812 3456 7890'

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
export const primaryGroup = (page: Page) => page.getByRole('group', { name: 'Data Kamu' })
export const accountField = (page: Page) =>
  primaryGroup(page).getByRole('textbox', { name: 'Username TikTok', exact: true })
export const guestGroup = (page: Page, n: number) =>
  page.getByRole('group', { name: `Tamu ${n}`, exact: true })
export const VIP_NOTE = 'Username ini ada di daftar VIP.'
export const SOLO_NOTE = '*Undangan berlaku untuk 1 orang (1 kursi)'

// Formulir muncul setelah Konfirmasi Kehadiran diklik, jadi tombol itu diklik dulu kalau masih ada.
export async function openForm(page: Page) {
  // Tunggu data acara selesai dimuat, baru tahu formulir sudah terbuka atau belum.
  await expect(confirmButton(page).or(primaryGroup(page))).toBeVisible()
  if (await confirmButton(page).isVisible()) {
    await confirmButton(page).click()
  }
  await expect(primaryGroup(page)).toBeVisible()
}

// Mengisi username TikTok lalu keluar dari kolomnya, seperti pengunjung. Cek VIP berjalan saat kolom ditinggal.
export async function submitAccount(page: Page, account: string) {
  await openForm(page)
  const check = page.waitForResponse('**/api/account-check').catch(() => null)
  await accountField(page).fill(account)
  await accountField(page).blur()
  await check
}

export async function fillPerson(scope: Locator, p: Person) {
  await scope.getByRole('textbox', { name: 'Nama Lengkap', exact: true }).fill(p.name)
  // Tamu hanya punya Nama Lengkap: No HP, Email, dan Username TikTok diisi kalau kolomnya ada.
  const phone = scope.getByRole('textbox', { name: 'No HP', exact: true })
  if ((await phone.count()) > 0) {
    await phone.fill(p.phone ?? DEFAULT_PHONE)
  }
  const email = scope.getByRole('textbox', { name: 'Email', exact: true })
  if ((await email.count()) > 0) {
    await email.fill(p.email)
  }
  const account = scope.getByRole('textbox', { name: 'Username TikTok', exact: true })
  if (p.account !== undefined && (await account.count()) > 0) {
    await account.fill(p.account)
    await account.blur()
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

// Kartu akses setelah mendaftar. Kode asli sengaja tidak tampil (tersamar): pendaftar memintanya ke admin lewat
// WhatsApp.
export const cardHeading = (page: Page) => page.getByRole('heading', { name: 'YOUR ACCESS CODE' })
export const MASKED_CODE = 'NVM-DD-\u25CF\u25CF\u25CF\u25CF\u25CF\u25CF'
export const CARD_KEY = 'doomsday_access_card'

// Kode asli tidak boleh ada di DOM maupun localStorage.
export async function expectNoRealCode(page: Page, code: string) {
  expect(code).toMatch(/^NVM-DD-[A-HJKMNP-Z2-9]{6}$/)
  expect(await page.content()).not.toContain(code)
  const stored = await page.evaluate(() => JSON.stringify({ ...localStorage }))
  expect(stored).not.toContain(code)
  expect(stored).not.toMatch(/NVM-DD-[A-HJKMNP-Z2-9]{6}/)
}

// Kode hanya bisa dibaca dari database (atau halaman admin), tidak dari halaman publik.
export async function codeOfEmail(email: string): Promise<string> {
  const rows = await new TestDb().query<{ code: string }>(
    `SELECT r.code FROM registrations r JOIN attendees a ON a.registration_id = r.id
     WHERE a.position = 0 AND a.email = $1 AND r.status <> 'cancelled'`,
    [email.trim().toLowerCase()],
  )
  return rows[0]?.code ?? ''
}

// Seluruh pendaftaran Regular sampai kartu akses. Kode diambil dari database.
export async function registerSolo(page: Page, p: Person): Promise<string> {
  await openForm(page)
  await fillPerson(primaryGroup(page), withShipping(p))
  await submitRegistration(page)
  await expect(cardHeading(page)).toBeFocused()
  return codeOfEmail(p.email)
}

// Untuk menyiapkan keadaan lewat API asli, dengan header yang sama dengan halaman (termasuk IP uji).
// Pendaftaran terbuka untuk umum, jadi tidak perlu undangan. Kode diambil dari database karena respons publik
// tidak memuatnya.
export async function registerViaApi(request: APIRequestContext, people: Person[]) {
  const res = await request.post('/api/registrations', {
    data: {
      attendees: people.map((p, i) =>
        i === 0
          ? {
              full_name: p.name,
              email: p.email,
              account_name: p.account ?? p.name,
              phone: p.phone ?? DEFAULT_PHONE,
              size: p.size ?? 'M',
            }
          : { full_name: p.name, size: p.size ?? 'M' },
      ),
      consent: true,
      idempotency_key: randomUUID(),
      website: '',
    },
  })
  expect(res.status(), await res.text()).toBe(201)
  const body = (await res.json()) as { status: string; type: string }
  return { ...body, code: await codeOfEmail(people[0]?.email ?? '') }
}

// Membuka atau menyembunyikan kode lewat API admin asli, seperti tombol di tab Rekap.
export async function setCodeReleased(request: APIRequestContext, code: string, released: boolean) {
  const login = await request.post('/api/admin/login', { data: { password: E2E_ADMIN_PASSWORD } })
  expect(login.status()).toBe(204)
  const [row] = await new TestDb().query<{ id: string }>(
    'SELECT id::text FROM registrations WHERE code = $1',
    [code],
  )
  const path = `/api/admin/registrations/${row!.id}/release-code`
  const res = released ? await request.post(path) : await request.delete(path)
  expect(res.status(), await res.text()).toBe(204)
}

export const cardCheckToggle = (page: Page) =>
  page.getByRole('button', { name: 'Sudah pernah daftar? Cek kartu akses kamu di sini' })

// Membuka form cek kartu di bawah formulir, mengisi, lalu menekan Cek kartu.
export async function checkCard(page: Page, email: string, account: string) {
  const form = page.getByRole('form', { name: 'Cek kartu akses' })
  if (!(await form.isVisible())) {
    await cardCheckToggle(page).click()
  }
  await form.getByRole('textbox', { name: 'Email', exact: true }).fill(email)
  await form.getByRole('textbox', { name: 'Username TikTok', exact: true }).fill(account)
  await form.getByRole('button', { name: 'Cek kartu' }).click()
}

export async function loginAdmin(page: Page) {
  await page.goto('/admin')
  await page.getByLabel('Sandi admin').fill(E2E_ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Masuk', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'Rekap pendaftaran' })).toBeFocused()
}

// Pindah tab di navbar admin. Judul halaman ikut berganti dan menerima fokus.
export async function openAdminTab(page: Page, label: 'Rekap' | 'Batch' | 'Acara' | 'Undangan') {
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
