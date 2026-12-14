import { readFileSync } from 'node:fs'

import { describe, expect, it } from 'vitest'

import type { AttendeeInput } from '@/api/types'
import {
  cleanAttendee,
  MSG_USERNAME_NO_KEY,
  cleanAccount,
  MSG_PHONE_FORMAT,
  MSG_PHONE_REQUIRED,
  normalizePhone,
  rundownProblems,
  looseAccount,
  normalizeAccount,
  validateUsername,
  validateRegistration,
} from '@/lib/validation'

// File kasus yang sama dibaca test Go di backend/internal/registration, jadi kedua sisi diuji dengan data
// yang persis sama. Kalau salah satu sisi berubah, test di sisi lain ikut gagal.
function readShared<T>(name: string): T {
  return JSON.parse(readFileSync(new URL(`../../../../testdata/${name}`, import.meta.url), 'utf8'))
}

interface ValidationCase {
  nama: string
  attendees: AttendeeInput[]
  consent: boolean
  errors: Record<string, string>
}

const validation = readShared<{ kasus: ValidationCase[] }>('validasi-pendaftaran.json').kasus
interface NormalizationCase {
  input: string
  hasil: string
  catatan?: string
  // Hanya diuji di Go. Alasannya tertulis di field alasan pada file kasus.
  go_only?: boolean
  alasan?: string
}

const normalization = readShared<{ kasus: NormalizationCase[] }>('normalisasi-nama-akun.json').kasus

describe('validateRegistration sama dengan Validate di backend', () => {
  it.each(validation.map((c) => [c.nama, c] as const))('%s', (_, c) => {
    expect(validateRegistration({ attendees: c.attendees, consent: c.consent })).toEqual(c.errors)
  })
})

// Banyak kasus berisi karakter tak terlihat, jadi nama test ditulis sebagai escape \uXXXX.
const visible = (s: string) =>
  JSON.stringify(s).replace(
    /[^ -~]/g,
    (ch) => `\\u${ch.charCodeAt(0).toString(16).padStart(4, '0')}`,
  )

describe('normalizeAccount sama dengan NormalizeAccount di backend', () => {
  const shared = normalization.filter((c) => !c.go_only)
  it.each(shared.map((c) => [visible(c.input), c] as const))('%s', (_, c) => {
    expect(normalizeAccount(c.input)).toBe(c.hasil)
  })

  // Dilewati, bukan dihapus, supaya tetap terlihat di laporan Vitest beserta alasannya.
  it.skip.each(normalization.filter((c) => c.go_only).map((c) => [visible(c.input), c.alasan]))(
    '%s (khusus Go: %s)',
    () => {},
  )
})

const loosePairs = readShared<{
  pasangan: { daftar: string; ketik: string; longgar: string; cocok: boolean }[]
}>('kunci-longgar.json').pasangan

describe('looseAccount sama dengan LooseKey di backend', () => {
  it.each(loosePairs.map((c) => [`${c.daftar} vs ${c.ketik}`, c] as const))('%s', (_, c) => {
    expect(looseAccount(c.daftar)).toBe(c.longgar)
    expect(looseAccount(c.daftar) === looseAccount(c.ketik)).toBe(c.cocok)
  })
})

describe('validateUsername', () => {
  // Pesan sama dengan ValidateUsername di backend.
  it.each([
    ['', 'Username TikTok wajib diisi.'],
    ['   ', 'Username TikTok wajib diisi.'],
    ['@', MSG_USERNAME_NO_KEY],
    ['@@', MSG_USERNAME_NO_KEY],
    // Simbol atau emoji saja: kuncinya kosong.
    ['\u{1F525} \u2728 \u00b0', MSG_USERNAME_NO_KEY],
    ['a'.repeat(51), 'Username TikTok maksimal 50 karakter.'],
    ['bu\u0007di', 'Username TikTok berisi karakter yang tidak valid.'],
  ])('%j ditolak', (input, message) => {
    expect(validateUsername(input)).toBe(message)
  })

  it.each([' budi ', ' @Budi ', 'a'.repeat(50), '\u00e9'.repeat(50)])('%j lolos', (input) => {
    expect(validateUsername(input)).toBeNull()
  })
})

describe('panjang dihitung per karakter seperti backend', () => {
  const base: AttendeeInput = {
    full_name: 'Budi',
    email: 'budi@email.com',
    account_name: 'budi',
    phone: '081234567890',
    size: 'M',
  }
  const check = (a: Partial<AttendeeInput>) =>
    validateRegistration({ attendees: [{ ...base, ...a }], consent: true })

  it('nama 100 huruf beraksen lolos, 101 ditolak', () => {
    expect(check({ full_name: '\u00e9'.repeat(100) })).toEqual({})
    expect(check({ full_name: 'a'.repeat(101) })).toEqual({
      'attendees[0].full_name': 'Nama lengkap maksimal 100 karakter.',
    })
  })

  it('emoji dihitung satu karakter, bukan dua unit UTF-16', () => {
    expect(check({ full_name: '\u{1F600}'.repeat(100) })).toEqual({})
  })

  it('nama akun 51 ditolak', () => {
    expect(check({ account_name: 'a'.repeat(51) })).toEqual({
      'attendees[0].account_name': 'Username TikTok maksimal 50 karakter.',
    })
  })

  it('email 255 karakter terlalu panjang', () => {
    const email = `${'a'.repeat(64)}@${'b'.repeat(186)}.com`
    expect(email).toHaveLength(255)
    expect(check({ email })).toEqual({ 'attendees[0].email': 'Email terlalu panjang.' })
  })
})

describe('cleanAttendee', () => {
  it('memangkas spasi dan mengecilkan email, nama akun tetap seperti diketik', () => {
    expect(
      cleanAttendee({ full_name: '  Budi ', email: ' Budi@Email.COM ', account_name: ' @Budi ' }),
    ).toEqual({ full_name: 'Budi', email: 'budi@email.com', account_name: '@Budi' })
  })
})

describe('cleanAttendee untuk size', () => {
  it('size pendaftar utama ikut terkirim, tamu tanpa size tidak membawa field kosong', () => {
    expect(
      cleanAttendee({ full_name: 'Budi', email: 'b@email.com', account_name: 'b', size: 'L' }),
    ).toEqual({ full_name: 'Budi', email: 'b@email.com', account_name: 'b', size: 'L' })
    // Tamu cukup nama lengkap: email dan nama akun tidak ikut terkirim.
    expect(cleanAttendee({ full_name: ' Sari ' })).toEqual({ full_name: 'Sari' })
  })
})

describe('cleanAccount', () => {
  it('link profil diambil @username-nya, link panjang lolos batas 50 karakter', () => {
    const link =
      'https://www.tiktok.com/@novoidmindspixar?is_from_webapp=1&sender_device=pc&lang=id'
    expect(link.length).toBeGreaterThan(50)
    expect(cleanAccount(link)).toBe('@novoidmindspixar')
    expect(validateUsername(link)).toBeNull()
  })

  it('@username, tanpa @, dan link jadi kunci yang sama', () => {
    for (const input of [
      '@novoidmindspixar',
      'novoidmindspixar',
      'https://www.tiktok.com/@novoidmindspixar?lang=id',
    ]) {
      expect(normalizeAccount(input)).toBe('novoidmindspixar')
    }
  })

  it('nama profil biasa hanya dipangkas', () => {
    expect(cleanAccount('  NVM Pixar ')).toBe('NVM Pixar')
  })
})

describe('rundownProblems sama dengan eventcontent.ValidateItems di backend', () => {
  const row = (time_label: string, title: string, highlight = false) => ({
    time_label,
    title,
    highlight,
  })

  it('menerima rundown kosong dan batas pas, dihitung per karakter', () => {
    expect(rundownProblems([])).toEqual({})
    expect(rundownProblems([row('é'.repeat(40), 'é'.repeat(120), true)])).toEqual({})
  })

  it('pesan per field, nama field sama dengan backend', () => {
    expect(rundownProblems([row(' ', 'A'), row('1', 'a'.repeat(121))])).toEqual({
      'items[0].time_label': 'Waktu wajib diisi.',
      'items[1].title': 'Judul maksimal 120 karakter.',
    })
    expect(rundownProblems([row('a'.repeat(41), '')])).toEqual({
      'items[0].time_label': 'Waktu maksimal 40 karakter.',
      'items[0].title': 'Judul wajib diisi.',
    })
  })

  it('paling banyak 12 baris dan satu highlight', () => {
    expect(rundownProblems(Array.from({ length: 13 }, () => row('1', 'A')))).toEqual({
      items: 'Rundown maksimal 12 baris.',
    })
    expect(rundownProblems([row('1', 'A', true), row('2', 'B', true)])).toEqual({
      items: 'Pilih paling banyak satu baris highlight.',
    })
  })
})

// Pasangan yang sama dengan TestNormalizePhone di backend.
describe('normalizePhone sama dengan NormalizePhone di backend', () => {
  it.each([
    ['081234567890', '6281234567890'],
    [' 0812-3456-7890 ', '6281234567890'],
    ['6281234567890', '6281234567890'],
    ['+62 812 3456 7890', '6281234567890'],
    ['+62-812-3456-7890', '6281234567890'],
    ['0812345678', '62812345678'],
    ['08123456789012', '628123456789012'],
  ])('%j jadi %s', (input, phone) => {
    expect(normalizePhone(input)).toEqual({ phone, problem: null })
  })

  it.each([
    ['', MSG_PHONE_REQUIRED],
    ['   ', MSG_PHONE_REQUIRED],
    ['081234567', MSG_PHONE_FORMAT],
    ['081234567890123', MSG_PHONE_FORMAT],
    ['0212345678', MSG_PHONE_FORMAT],
    ['81234567890', MSG_PHONE_FORMAT],
    ['+6281234567890a', MSG_PHONE_FORMAT],
    ['(0812) 3456 7890', MSG_PHONE_FORMAT],
    ['0812.3456.7890', MSG_PHONE_FORMAT],
    ['0812-3456-7890-12345', MSG_PHONE_FORMAT],
  ])('%j ditolak', (input, problem) => {
    expect(normalizePhone(input)).toEqual({ phone: '', problem })
  })
})
