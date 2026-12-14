import type { Page } from '@playwright/test'

import { TEST_BATCH } from './db'
import { expect, test } from './fixtures'
import {
  acceptButton,
  cardHeading,
  envelopeButton,
  letterDialog,
  openInvite,
  person,
  readLetterButton,
  registerSolo,
  submitAccount,
} from './helpers'

const rundown = (page: Page) => page.getByRole('region', { name: 'Rundown' })
const confirm = (page: Page) => page.getByRole('button', { name: 'Konfirmasi Kehadiran' })

// Teks yang terlihat dan yang dibacakan (aria-label, alt) di halaman pengunjung tidak boleh menyebut batch.
async function noBatchWord(page: Page) {
  const text = await page.evaluate(() =>
    [
      document.body.innerText,
      ...[...document.querySelectorAll('[aria-label], [alt], [title]')].map(
        (el) =>
          `${el.getAttribute('aria-label') ?? ''} ${el.getAttribute('alt') ?? ''} ${el.getAttribute('title') ?? ''}`,
      ),
      document.title,
      document.querySelector('meta[name="description"]')?.getAttribute('content') ?? '',
    ].join('\n'),
  )
  expect(text).not.toMatch(/batch/i)
}

test.describe('rundown', () => {
  test('tiga baris dari tabel rundown, garis waktu di latar gelap, tanpa batch', async ({
    page,
    db,
  }) => {
    await db.addBatch('Gelombang 2', "'2099-12-01 09:00+07'", "'2099-12-02 21:30+07'")
    await openInvite(page)
    await expect(rundown(page).getByRole('listitem')).toHaveText([
      /^15\.00 - 18\.00 WIB\s*Ticket exchange and get the special package Doomsday Collection$/,
      /^16\.00 WIB\s*Enjoy the Fashion Showcase$/,
      /^18\.00 WIB\s*Witness Avengers: Doomsday$/,
    ])
    // Sorotan hijau 24px tebal di baris highlight.
    const highlight = rundown(page).getByText('Witness Avengers: Doomsday', { exact: true })
    await expect(highlight).toHaveCSS('color', 'rgb(58, 157, 67)')
    await expect(highlight).toHaveCSS('font-size', '24px')
    await expect(highlight).toHaveCSS('font-weight', '700')
    await expect(rundown(page)).not.toContainText(/batch|gelombang|konfirmasi|selesai|sedang buka/i)
    // Bukan kartu abu: latar transparan, garis vertikal di kiri daftar.
    await expect(rundown(page)).toHaveCSS('background-color', 'rgba(0, 0, 0, 0)')
    await expect(rundown(page).locator('ol')).toHaveCSS('border-left-style', 'solid')
    await expect(rundown(page).getByRole('heading', { level: 2, name: 'Rundown' })).toBeVisible()

    // Di antara kartu acara dan tombol Konfirmasi Kehadiran.
    const [card, box, button] = await Promise.all([
      page.locator('article').filter({ hasText: 'Ticket Exchange' }).boundingBox(),
      rundown(page).boundingBox(),
      confirm(page).boundingBox(),
    ])
    expect(card!.y + card!.height).toBeLessThanOrEqual(box!.y)
    expect(box!.y + box!.height).toBeLessThanOrEqual(button!.y)
  })

  test('tabel rundown kosong atau endpoint gagal: bagian Rundown tidak tampil', async ({
    page,
    db,
    allowConsoleError,
  }) => {
    await db.query('TRUNCATE rundown_items')
    await openInvite(page)
    await expect(confirm(page)).toBeVisible()
    await expect(rundown(page)).toHaveCount(0)

    // 500 sengaja dibuat test ini, jadi baris console dari Chrome untuk respons itu diizinkan.
    allowConsoleError(/status of 500/)
    await db.reset()
    await page.route('**/api/event-rundown', (route) => route.fulfill({ status: 500, body: '' }))
    await page.reload()
    await expect(confirm(page)).toBeVisible()
    await expect(rundown(page)).toHaveCount(0)
  })

  test('/api/event-rundown hanya berisi baris rundown', async ({ request }) => {
    const res = await request.get('/api/event-rundown')
    expect(res.headers()['cache-control']).toBe('public, max-age=60')
    const body = await res.json()
    expect(Object.keys(body)).toEqual(['items'])
    for (const item of body.items) {
      expect(Object.keys(item).sort()).toEqual(['highlight', 'time_label', 'title'])
    }
  })

  test('/api/rundown sudah dihapus', async ({ request }) => {
    expect((await request.get('/api/rundown')).status()).toBe(404)
  })
})

test.describe('masa berlaku undangan', () => {
  const EN = 'This invitation is valid until Thursday, 31 December 2099, 21.30 WIB.'
  const ID = 'Undangan ini berlaku sampai Kamis, 31 Desember 2099 pukul 21.30 WIB.'

  test('tanpa kode: di surat kecil, dialog, dan di atas tombol Konfirmasi', async ({
    page,
    db,
  }) => {
    await db.setBatch(TEST_BATCH, "now() - interval '1 day'", "'2099-12-31 21:30+07'")
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto('/')
    await envelopeButton(page).click()
    await expect(readLetterButton(page)).toBeFocused()
    await expect(page.locator('[inert] p', { hasText: EN })).toHaveCSS('display', 'none')
    await expect(page.locator('[inert] p[lang="id"]', { hasText: ID })).toHaveCSS('display', 'none')

    await readLetterButton(page).click()
    const dialog = letterDialog(page)
    await expect(dialog.getByText(EN, { exact: true })).toBeVisible()
    const id = dialog.getByText(ID, { exact: true })
    await expect(id).toHaveAttribute('lang', 'id')
    await expect(id).toHaveCSS('font-style', 'italic')
    await noBatchWord(page)

    await dialog.getByRole('button', { name: 'Accept' }).click()
    const line = page.getByText(ID, { exact: true })
    await expect(line).toBeVisible()
    await expect(page.getByText(EN)).toHaveCount(0)
    const [lineBox, buttonBox] = await Promise.all([
      line.boundingBox(),
      confirm(page).boundingBox(),
    ])
    expect(lineBox!.y + lineBox!.height).toBeLessThanOrEqual(buttonBox!.y)
  })

  test('dengan kode ?b=: jam tutup batch dari link', async ({ page, db }) => {
    await db.addBatch('Gelombang 2', "now() - interval '1 hour'", "'2099-06-30 10:00+07'")
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.goto(`/?b=${await db.linkCode('Gelombang 2')}`)
    await envelopeButton(page).click()
    await readLetterButton(page).click()
    await expect(
      letterDialog(page).getByText(
        'This invitation is valid until Tuesday, 30 June 2099, 10.00 WIB.',
        { exact: true },
      ),
    ).toBeVisible()
    await letterDialog(page).getByRole('button', { name: 'Accept' }).click()
    await expect(
      page.getByText('Undangan ini berlaku sampai Selasa, 30 Juni 2099 pukul 10.00 WIB.'),
    ).toBeVisible()
  })

  test('tidak tampil saat ditutup admin atau kedaluwarsa', async ({ page, db }) => {
    await db.setEvent({ is_open: false })
    await openInvite(page)
    await expect(page.getByText('Pendaftaran sedang ditutup.')).toBeVisible()
    await expect(page.getByText(/berlaku sampai/)).toHaveCount(0)

    await db.setEvent({ is_open: true })
    await db.addBatch('Lama', "'1999-12-01 10:00+07'", "'2000-09-30 10:05+07'")
    await openInvite(page, `/?b=${await db.linkCode('Lama')}`)
    await expect(page.getByText('Batas konfirmasi undangan ini sudah lewat.')).toBeVisible()
    await expect(page.getByText(/berlaku sampai/)).toHaveCount(0)
    await expect(confirm(page)).toHaveCount(0)
  })
})

test('kata "batch" tidak ada di amplop, surat, halaman, formulir, pesan error, FAQ, dan kartu akses', async ({
  page,
  db,
}) => {
  // Amplop tersegel dan kedaluwarsa.
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await db.addBatch('Nanti', "'2099-09-30 21:30+07'", "'2099-10-31 21:30+07'")
  await page.goto(`/?b=${await db.linkCode('Nanti')}`)
  await expect(page.getByText('SEALED', { exact: true })).toBeVisible()
  await noBatchWord(page)
  await db.addBatch('Lama', "'1999-12-01 10:00+07'", "'2000-09-30 10:05+07'")
  await page.goto(`/?b=${await db.linkCode('Lama')}`)
  await expect(page.getByText('EXPIRED', { exact: true })).toBeVisible()
  await noBatchWord(page)

  // Amplop terbuka, surat, lalu halaman undangan dengan FAQ terbuka.
  await page.goto('/?to=Budi')
  await envelopeButton(page).click()
  await readLetterButton(page).click()
  await noBatchWord(page)
  await letterDialog(page).getByRole('button', { name: 'Accept' }).click()
  for (const q of await page.getByRole('button', { name: /\?$/ }).all()) {
    await q.click()
  }
  await noBatchWord(page)

  // Formulir langkah 2 dan pesan error per kolom.
  await submitAccount(page, 'budi_cek')
  await page.getByRole('button', { name: 'Kirim Konfirmasi' }).click()
  await expect(page.getByText(/Ada \d isian yang perlu dicek\./)).toBeVisible()
  await noBatchWord(page)

  // Pesan jadwal di kolom nama akun: jeda sebelum jadwal berikutnya, lalu sudah lewat.
  await openInvite(page)
  await db.setBatch(TEST_BATCH, "now() - interval '2 days'", "now() - interval '1 day'")
  await db.addNames('regular', 'budi_nanti')
  await submitAccount(page, 'budi_nanti', { invite: false })
  await expect(page.getByText('Konfirmasi dibuka lagi')).toBeVisible()
  await noBatchWord(page)
  await db.setBatch('Nanti', "'1999-12-01 10:00+07'", "'2000-01-01 10:05+07'")
  await page.getByRole('button', { name: 'Lanjutkan Isi Data' }).click()
  await expect(page.getByText(/Batas konfirmasi sudah lewat/)).toBeVisible()
  await noBatchWord(page)

  // Kartu akses.
  await db.setBatch(TEST_BATCH, "now() - interval '1 day'", "now() + interval '30 days'")
  await openInvite(page)
  await registerSolo(page, person('Budi'))
  await expect(cardHeading(page)).toBeVisible()
  await noBatchWord(page)
  await expect(acceptButton(page)).toHaveCount(0)
})
