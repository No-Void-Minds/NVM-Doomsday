import { SIZES, type AttendeeInput } from '@/api/types'

// Aturan dan pesan disamakan dengan backend (internal/registration/validate.go), supaya pendaftar melihat
// kalimat yang sama di mana pun kesalahannya tertangkap. Backend tetap penentu akhir.

const CONTROL = /\p{Cc}/u
// Selaras dengan mail.ParseAddress di backend untuk alamat polos: tanpa titik di awal, di akhir, atau berurutan,
// tanpa karakter khusus RFC 5322, dan domain wajib bertitik.
const ATOM = String.raw`[^\s@."(),:;<>[\]\\]+`
const EMAIL = new RegExp(`^${ATOM}(\\.${ATOM})*@${ATOM}(\\.${ATOM})+$`)

export type FieldErrors = Record<string, string>

export function cleanAttendee(a: AttendeeInput): AttendeeInput {
  const out: AttendeeInput = { full_name: a.full_name.trim() }
  // Tamu tidak punya email dan nama akun, jadi keduanya tidak ikut terkirim.
  if (a.email !== undefined) out.email = a.email.trim().toLowerCase()
  if (a.account_name !== undefined) out.account_name = a.account_name.trim()
  if (a.phone !== undefined) out.phone = a.phone.trim()
  if (a.size !== undefined) out.size = a.size
  return out
}

// Sama dengan checkSize di backend: wajib untuk pendaftar utama dan tamu pada registrasi baru.
function sizeProblems(a: AttendeeInput, prefix: string, errors: FieldErrors) {
  if (!(SIZES as readonly string[]).includes(a.size ?? '')) {
    errors[`${prefix}.size`] = 'Pilih size badan.'
  }
}

function textProblem(value: string, max: number, label: string): string | null {
  if (value === '') {
    return `${label} wajib diisi.`
  }
  if (CONTROL.test(value)) {
    return `${label} berisi karakter yang tidak valid.`
  }
  // Dihitung per karakter, sama seperti backend dan varchar di Postgres.
  if (Array.from(value).length > max) {
    return `${label} maksimal ${max} karakter.`
  }
  return null
}

export function emailProblem(email: string): string | null {
  if (email === '') {
    return 'Email wajib diisi.'
  }
  if (email.length > 254) {
    return 'Email terlalu panjang.'
  }
  if (!EMAIL.test(email)) {
    return 'Format email belum benar, contoh: nama@email.com.'
  }
  return null
}

// Sama dengan NormalizeAccount di backend (internal/registration/account.go): huruf kotak dan bulat hitam ke
// A sampai Z (NFKC tidak menguraikannya), NFKC, huruf kecil, lalu hanya huruf, angka, titik, dan garis bawah. Di frontend hanya untuk
// pencarian dan cek kosong, kunci yang menentukan cocok tidaknya dihitung backend.
const ENCLOSED = /[\u{1F150}-\u{1F169}\u{1F170}-\u{1F189}]/gu

// Sama dengan CleanAccount di backend: tepi dipangkas, link profil tiktok.com/@username diambil @username-nya.
const PROFILE_LINK = /^(?:https?:\/\/)?(?:www\.|m\.)?tiktok\.com\/@([^/?#\s]+)/i

export function cleanAccount(value: string): string {
  const s = value.trim()
  const m = PROFILE_LINK.exec(s)
  return m ? `@${m[1]}` : s
}

export function normalizeAccount(value: string): string {
  return cleanAccount(value)
    .replace(ENCLOSED, (ch) => {
      const cp = ch.codePointAt(0)!
      return String.fromCharCode(65 + ((cp - 0x1f150) % 0x20))
    })
    .normalize('NFKC')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}._]/gu, '')
}

// Sama dengan LooseKey di backend dan kolom loose_key (migrasi 0017): kunci tanpa titik dan garis bawah, jadi
// "Iben M.D." dan "iben_md" sama-sama "ibenmd".
export function looseAccount(value: string): string {
  return normalizeAccount(value).replace(/[._]/g, '')
}

export const MSG_USERNAME_NO_KEY =
  'Username TikTok harus berisi huruf atau angka, bukan hanya simbol atau emoji.'

// Sama dengan ValidateUsername di backend. Isian yang kuncinya kosong (simbol atau emoji saja) tidak bisa
// dicocokkan dengan daftar VIP maupun dicegah terdaftar dua kali.
export function validateUsername(raw: string): string | null {
  const value = cleanAccount(raw)
  const msg = textProblem(value, 50, 'Username TikTok')
  if (msg) {
    return msg
  }
  return normalizeAccount(value) === '' ? MSG_USERNAME_NO_KEY : null
}

export const MSG_PHONE_REQUIRED = 'No HP wajib diisi.'
export const MSG_PHONE_FORMAT = 'Format No HP belum benar, contoh: 0812 3456 7890.'

// Sama dengan NormalizePhone di backend: 08..., 628..., atau +628..., boleh berspasi atau bertanda hubung.
// Hasilnya 628... dengan 9 sampai 13 digit setelah 62.
export function normalizePhone(raw: string): { phone: string; problem: string | null } {
  const trimmed = raw.trim()
  if (trimmed === '') {
    return { phone: '', problem: MSG_PHONE_REQUIRED }
  }
  if (trimmed.length > 24) {
    return { phone: '', problem: MSG_PHONE_FORMAT }
  }
  const m = /^(?:\+62|62|0)(8\d{8,12})$/.exec(trimmed.replace(/[ -]/g, ''))
  return m ? { phone: `62${m[1]}`, problem: null } : { phone: '', problem: MSG_PHONE_FORMAT }
}

export function validateRegistration(input: {
  attendees: AttendeeInput[]
  consent: boolean
}): FieldErrors {
  const errors: FieldErrors = {}

  input.attendees.forEach((raw, i) => {
    const a = cleanAttendee(raw)
    const prefix = `attendees[${i}]`

    const nameMsg = textProblem(a.full_name, 100, 'Nama lengkap')
    if (nameMsg) errors[`${prefix}.full_name`] = nameMsg

    // Sama dengan backend: tamu cukup nama lengkap dan size, email, username, dan No HP-nya tidak dicek.
    if (i === 0) {
      const accountMsg = validateUsername(a.account_name ?? '')
      if (accountMsg) errors[`${prefix}.account_name`] = accountMsg
      const emailMsg = emailProblem(a.email ?? '')
      if (emailMsg) errors[`${prefix}.email`] = emailMsg
      const { problem } = normalizePhone(a.phone ?? '')
      if (problem) errors[`${prefix}.phone`] = problem
    }

    sizeProblems(a, prefix, errors)
  })

  if (!input.consent) {
    errors.consent = 'Centang persetujuan penggunaan data untuk melanjutkan.'
  }
  return errors
}

// Sama dengan eventcontent.ValidateItems dan ValidateNote di backend: batas dan nama field yang sama, supaya pesan
// muncul di dekat isian yang salah sebelum dikirim.
export const RUNDOWN_MAX_ITEMS = 12

export function rundownProblems(
  items: { time_label: string; title: string; highlight: boolean }[],
): FieldErrors {
  const errors: FieldErrors = {}
  if (items.length > RUNDOWN_MAX_ITEMS) {
    errors.items = `Rundown maksimal ${RUNDOWN_MAX_ITEMS} baris.`
  }
  items.forEach((it, i) => {
    const time = textProblem(it.time_label.trim(), 40, 'Waktu')
    if (time) errors[`items[${i}].time_label`] = time
    const title = textProblem(it.title.trim(), 120, 'Judul')
    if (title) errors[`items[${i}].title`] = title
  })
  if (items.filter((it) => it.highlight).length > 1) {
    errors.items = 'Pilih paling banyak satu baris highlight.'
  }
  return errors
}
