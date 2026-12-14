import { randomUUID } from 'node:crypto'

import type { Page } from '@playwright/test'

import { expect, test } from './fixtures'
import {
  accountField,
  cardCode,
  cardHeading,
  openInvite,
  person,
  registerViaApi,
  submitAccount,
  tabTo,
} from './helpers'

const TAKEN =
  'Nama akun ini sudah terdaftar. Kalau ini nama akunmu, lihat kartumu dengan email yang dipakai waktu mendaftar.'
const NO_MATCH = 'Nama akun dan email tidak cocok dengan pendaftaran mana pun.'
const LIMITED = 'Terlalu banyak percobaan. Coba lagi beberapa menit lagi.'

// Batas per nama akun di backend berlaku untuk seluruh proses E2E, jadi tiap test memakai nama sendiri.
const uniqueVip = () => `vip_${randomUUID().slice(0, 8)}`

const lookupButton = (page: Page) => page.getByRole('button', { name: 'Lihat kartu saya' })
const emailField = (page: Page) => page.getByRole('textbox', { name: 'E-mail' })
const showButton = (page: Page) => page.getByRole('button', { name: 'Tampilkan Kartu' })

test('nama akun terdaftar: lihat kartu dengan email, kartu sama dan tersimpan di perangkat', async ({
  page,
  db,
  request,
}) => {
  const vip = uniqueVip()
  await db.addVip(vip)
  const reg = await registerViaApi(request, [person('Vina', vip), person('Tono')])

  await openInvite(page)
  await submitAccount(page, `@${vip.toUpperCase()}`)
  await expect(page.getByText(TAKEN)).toBeVisible()
  await lookupButton(page).click()
  await expect(emailField(page)).toBeFocused()
  await expect(emailField(page)).toHaveAccessibleDescription(
    'Isi email yang kamu pakai waktu mendaftar.',
  )
  // Nama akun terkunci, tombol ganti tetap ada.
  await expect(accountField(page)).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Ganti Nama Akun' })).toBeVisible()

  await emailField(page).fill('  VINA@email.com ')
  await showButton(page).click()
  await expect(cardHeading(page)).toBeFocused()
  expect(await cardCode(page)).toBe(reg.code)
  await expect(page.getByRole('listitem').filter({ hasText: 'Tono' })).toBeVisible()

  // Disimpan seperti setelah mendaftar: muat ulang tetap menampilkan kartu.
  await page.reload()
  await expect(cardHeading(page)).toBeVisible()
  expect(await cardCode(page)).toBe(reg.code)
})

test('email salah: pesan umum di bawah kolom email dan mendapat fokus', async ({
  page,
  db,
  request,
}) => {
  const vip = uniqueVip()
  await db.addVip(vip)
  await registerViaApi(request, [person('Vina', vip)])
  await openInvite(page)
  await submitAccount(page, vip)
  await lookupButton(page).click()
  await emailField(page).fill('salah@email.com')
  await showButton(page).click()
  const error = page.getByText(NO_MATCH)
  await expect(error).toBeVisible()
  await expect(error.locator('xpath=ancestor::p[1]')).toBeFocused()
  await expect(emailField(page)).toHaveAttribute('aria-invalid', 'true')
  await expect(cardHeading(page)).toHaveCount(0)

  // Ganti Nama Akun kembali ke langkah nama akun dengan nama yang bisa diubah.
  await page.getByRole('button', { name: 'Ganti Nama Akun' }).click()
  await expect(accountField(page)).toBeFocused()
  await expect(accountField(page)).toHaveValue(vip)
})

test('terlalu banyak percobaan: pesan rate limit', async ({ page, db, request }) => {
  const vip = uniqueVip()
  await db.addVip(vip)
  await registerViaApi(request, [person('Vina', vip)])
  await openInvite(page)
  await submitAccount(page, vip)
  await lookupButton(page).click()
  for (let i = 0; i < 5; i++) {
    await emailField(page).fill(`tebak${i}@email.com`)
    await showButton(page).click()
    await expect(page.getByText(NO_MATCH)).toBeVisible()
  }
  await emailField(page).fill('vina@email.com')
  await showButton(page).click()
  await expect(page.getByText(LIMITED)).toBeVisible()
  await expect(cardHeading(page)).toHaveCount(0)
})

test('alur lihat kartu hanya dengan keyboard', async ({ page, db, request }) => {
  const vip = uniqueVip()
  await db.addVip(vip)
  const reg = await registerViaApi(request, [person('Vina', vip)])
  await openInvite(page)
  await submitAccount(page, vip)
  await expect(page.getByText(TAKEN)).toBeVisible()

  await tabTo(page, lookupButton(page))
  await page.keyboard.press('Enter')
  await expect(emailField(page)).toBeFocused()
  await page.keyboard.type('vina@email.com')
  await page.keyboard.press('Enter')
  await expect(cardHeading(page)).toBeFocused()
  expect(await cardCode(page)).toBe(reg.code)
})

test('tombol Lihat kartu saya hanya saat nama akun sudah terdaftar', async ({ page }) => {
  await openInvite(page)
  await submitAccount(page, '')
  await expect(page.getByText('Nama akun wajib diisi.')).toBeVisible()
  await expect(lookupButton(page)).toHaveCount(0)
})
