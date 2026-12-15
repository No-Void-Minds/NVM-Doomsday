// Kontrak dengan backend (SRS bagian 7). Nama field mengikuti JSON dari Go, jadi memakai snake_case.

export interface EventInfo {
  title: string
  film_title: string
  cinema_name: string | null
  address: string | null
  city: string | null
  studio: string | null
  // ISO 8601 dalam UTC. Ditampilkan sebagai WIB oleh frontend.
  gather_at: string | null
  show_at: string | null
  // Akhir acara. Null berarti hanya jam mulai yang diketahui.
  show_until: string | null
  // Jadwal tukar kartu akses jadi tiket bioskop.
  exchange_at: string | null
  // Akhir penukaran. Null berarti hanya jam mulai yang diketahui.
  exchange_until: string | null
  map_url: string | null
  max_guests_vip: number
  is_open: boolean
  // Footnote di bawah kartu acara, diubah admin. Null berarti tidak tampil.
  event_note: string | null
}

// Form Detail acara di admin. Tanggal "YYYY-MM-DD" dan jam "HH:MM" dalam WIB, string kosong berarti kosong.
// Semua jam memakai tanggal yang sama.
export interface EventDetails {
  cinema_name: string
  address: string
  map_url: string
  date: string
  show_at: string
  show_until: string
  exchange_at: string
  exchange_until: string
  event_note: string
}

// Satu baris rundown halaman undangan, diubah admin. Hanya satu baris yang highlight.
export interface RundownItem {
  time_label: string
  title: string
  highlight: boolean
}

export type RegistrationType = 'solo' | 'vip'
// 'waitlisted' hanya untuk registrasi lama dari sebelum daftar tunggu dihapus. Kartu selalu tampil CONFIRMED.
export type RegistrationStatus = 'confirmed' | 'waitlisted'

// Daftar undangan. Tier Regular mendapat registrasi tipe 'solo', VIP mendapat 'vip'.
export type InviteTier = 'regular' | 'vip'

// Sama dengan enum clothing_size di backend. Semua size tetap dipakai rekap admin, supaya registrasi lama
// dengan S atau XXL tetap terhitung.
export const SIZES = ['S', 'M', 'L', 'XL', 'XXL'] as const
export type ClothingSize = (typeof SIZES)[number]
// Size yang bisa dipilih untuk registrasi baru, sama dengan OpenSizes di backend.
export const OPEN_SIZES = ['M', 'L', 'XL'] as const satisfies readonly ClothingSize[]

export interface AttendeeInput {
  full_name: string
  // Hanya pendaftar utama. Tamu cukup nama lengkap.
  email?: string
  account_name?: string
  // Hanya pendaftar utama, untuk appreciation product saat tukar tiket. Tamu tidak mengirimnya.
  size?: string
}

// Tipe Regular (solo) atau VIP tidak dikirim. Server menentukannya dari nama akun pendaftar (attendees[0]).
export interface RegistrationRequest {
  // Indeks 0 selalu pendaftar, sisanya tamu.
  attendees: AttendeeInput[]
  consent: boolean
  idempotency_key: string
  // Honeypot, selalu dikirim kosong oleh formulir asli.
  website: string
}

// Hasil langkah pertama formulir. Hanya petunjuk tampilan, karena server memutuskan ulang saat mendaftar.
export interface AccountCheckResult {
  tier: InviteTier
  // Hanya untuk VIP: batas tamu saat ini.
  max_guests?: number
  // Menit terakhir batch masih terbuka (berlaku sampai akhir menit itu), ISO 8601 UTC.
  closes_at: string
}

export interface RegistrationResult {
  code: string
  type: RegistrationType
  status: RegistrationStatus
  attendees: string[]
}

export interface AdminSummary {
  confirmed_attendees: number
  regular_registrations: number
  vip_registrations: number
  cancelled_registrations: number
  // Peserta (termasuk tamu) dari registrasi tidak batal yang sudah check-in.
  checked_in_attendees: number
  // Size badan pendaftar utama yang terkonfirmasi, untuk menyiapkan merchandise.
  sizes: Record<ClothingSize, number>
  // Peserta terkonfirmasi per batch undangan.
  batches: { name: string; confirmed_attendees: number }[]
}

// Status dihitung server dengan aturan yang sama dengan pendaftaran.
export type BatchState = 'not_open' | 'open' | 'closed'

// Keadaan undangan untuk amplop. expired: batch sudah lewat. closed: pendaftaran ditutup admin (is_open).
export type InviteState = 'open' | 'not_open' | 'expired' | 'closed'

export interface InviteStatus {
  state: InviteState
  opens_at: string | null
  closes_at: string | null
}

export interface InviteBatch {
  id: string
  name: string
  // Kode di link undangan batch: /?b={link_code}.
  link_code: string
  opens_at: string | null
  closes_at: string | null
  state: BatchState
  active_registrations: number
  confirmed_attendees: number
}

// Dikirim saat membuat atau mengubah batch. Jadwal null berarti dikosongkan (batch belum buka).
export interface BatchInput {
  name: string
  opens_at: string | null
  closes_at: string | null
}

export interface InviteAccount {
  id: string
  account_name: string
  tier: InviteTier
  is_active: boolean
  // Kode registrasi yang belum batal dan memakai nama ini. null kalau belum dipakai.
  registration_code: string | null
  created_at: string
}

export interface InviteAddResult {
  added: string[]
  reactivated: string[]
  existing: string[]
  rejected: { account_name: string; message: string }[]
  // Ditambahkan, tapi kunci longgarnya sama dengan nama lain di daftar.
  similar: { account_name: string; similar_to: string[] }[]
}

// Kode dari backend, ditambah dua kode yang hanya muncul di sisi browser (network_error, timeout).
export type ErrorCode =
  | 'validation_failed'
  | 'not_found'
  | 'registration_closed'
  | 'duplicate_email'
  | 'account_taken'
  | 'account_not_invited'
  | 'account_ambiguous'
  | 'invite_in_use'
  | 'invite_not_open'
  | 'invite_expired'
  | 'registration_cancelled'
  | 'rate_limited'
  | 'internal_error'
  | 'unauthorized'
  | 'invalid_password'
  | 'network_error'
  | 'timeout'

export interface FieldError {
  // Path sama dengan body JSON, misalnya "attendees[1].email".
  field: string
  message: string
}

export interface ApiError {
  code: ErrorCode
  message: string
  fields: FieldError[]
}

export type ApiResult<T> =
  { ok: true; status: number; data: T } | { ok: false; status: number; error: ApiError }

// Check-in di hari acara, per registrasi: tamu ikut status pendaftar utamanya.
export interface CheckinResult {
  id: string
  code: string
  type: RegistrationType
  status: 'confirmed' | 'waitlisted' | 'cancelled'
  checked_in_at: string | null
  // Indeks 0 pendaftar utama, sisanya tamu. size kosong untuk tamu lama.
  attendees: { full_name: string; size: string }[]
}

// Per orang termasuk tamu, hanya registrasi yang tidak batal.
export interface CheckinSummary {
  checked_in: number
  total: number
}
