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
  const out: AttendeeInput = {
    full_name: a.full_name.trim(),
    email: a.email.trim().toLowerCase(),
    account_name: a.account_name.trim(),
  }
  // Tamu tidak punya kolom alamat dan size, jadi keduanya tidak ikut terkirim sama sekali.
  if (a.address !== undefined) out.address = a.address.trim()
  if (a.size !== undefined) out.size = a.size
  return out
}

const MSG_ADDRESS = 'Isi alamat lengkap untuk pengiriman merchandise.'
const MSG_SIZE = 'Pilih size badan.'
// Karakter kontrol selain baris baru, karena alamat ditulis di textarea.
const CONTROL_EXCEPT_NEWLINE = /[^\P{Cc}\n\r]/u

// Sama dengan checkShipping di backend: wajib untuk pendaftar utama, dilarang untuk tamu.
function shippingProblems(a: AttendeeInput, primary: boolean, prefix: string, errors: FieldErrors) {
  const address = a.address ?? ''
  if (!primary) {
    if (address !== '') errors[`${prefix}.address`] = 'Alamat hanya diisi pendaftar utama.'
    if (a.size !== undefined && a.size !== '') {
      errors[`${prefix}.size`] = 'Size hanya diisi pendaftar utama.'
    }
    return
  }
  const length = Array.from(address).length
  if (CONTROL_EXCEPT_NEWLINE.test(address)) {
    errors[`${prefix}.address`] = 'Alamat berisi karakter yang tidak valid.'
  } else if (length < 10) {
    errors[`${prefix}.address`] = MSG_ADDRESS
  } else if (length > 300) {
    errors[`${prefix}.address`] = 'Alamat maksimal 300 karakter.'
  }
  if (!(SIZES as readonly string[]).includes(a.size ?? '')) {
    errors[`${prefix}.size`] = MSG_SIZE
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

// Sama dengan NormalizeAccount di backend (internal/registration/account.go): bentuk inilah yang
// dicocokkan dengan daftar VIP. \u0085 ditambahkan karena Go menganggapnya spasi, sedangkan \s di JavaScript tidak.
export function normalizeAccount(value: string): string {
  return value
    .replace(/^[\s\u0085@]+/, '')
    .replace(/[\s\u0085]+$/, '')
    .toLowerCase()
}

// Langkah pertama formulir. "@" saja lolos aturan teks biasa, tapi tidak bisa dicocokkan.
export function validateAccount(raw: string): string | null {
  const value = raw.trim()
  const msg = textProblem(value, 50, 'Nama akun')
  if (msg) {
    return msg
  }
  return normalizeAccount(value) === '' ? 'Nama akun wajib diisi.' : null
}

function rowLabel(i: number): string {
  return i === 0 ? 'data kamu' : `Tamu ${i}`
}

export function validateRegistration(input: {
  attendees: AttendeeInput[]
  consent: boolean
}): FieldErrors {
  const errors: FieldErrors = {}
  const seen = new Map<string, number>()

  input.attendees.forEach((raw, i) => {
    const a = cleanAttendee(raw)
    const prefix = `attendees[${i}]`

    const nameMsg = textProblem(a.full_name, 100, 'Nama lengkap')
    if (nameMsg) errors[`${prefix}.full_name`] = nameMsg

    const emailMsg = emailProblem(a.email)
    const firstUse = seen.get(a.email)
    if (emailMsg) {
      errors[`${prefix}.email`] = emailMsg
    } else if (firstUse !== undefined) {
      errors[`${prefix}.email`] = `Email ini sudah dipakai di ${rowLabel(firstUse)}.`
    } else {
      seen.set(a.email, i)
    }

    const accountMsg = textProblem(a.account_name, 50, 'Nama akun')
    if (accountMsg) errors[`${prefix}.account_name`] = accountMsg

    shippingProblems(a, i === 0, prefix, errors)
  })

  if (!input.consent) {
    errors.consent = 'Centang persetujuan penggunaan data untuk melanjutkan.'
  }
  return errors
}
