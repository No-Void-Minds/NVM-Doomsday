import type { RegistrationType } from '@/api/types'

// Isi kartu akses yang ditampilkan dan disimpan di perangkat. Sengaja tanpa kode registrasi: kode hanya datang
// dari cek kartu setelah admin membukanya, dan tetap di memori saja. Email dan username disimpan supaya kartu
// bisa dicek ulang otomatis saat halaman dibuka lagi.
export interface AccessCardData {
  type: RegistrationType
  // Pendaftar utama, untuk pesan WhatsApp ke admin.
  name: string
  email: string
  // Username TikTok seperti diisi pendaftar. Kosong untuk kartu yang tersimpan sebelum cek kartu ada.
  account: string
  // Indeks 0 pendaftar, sisanya tamu.
  attendees: { full_name: string; size: string }[]
}

export interface StoredCard {
  card: AccessCardData
  savedAt: string
}

// Kunci baru: kartu lama di 'doomsday_card' masih memuat kode asli, jadi dihapus dan tidak dipakai lagi.
export const CARD_KEY = 'doomsday_access_card'
const LEGACY_CARD_KEY = 'doomsday_card'

const isString = (v: unknown): v is string => typeof v === 'string'

// Isi localStorage bisa rusak atau diubah orang, jadi bentuknya diperiksa sebelum dipakai.
export function isStoredCard(v: unknown): v is StoredCard {
  if (typeof v !== 'object' || v === null) return false
  const { card, savedAt } = v as Record<string, unknown>
  if (!isString(savedAt) || typeof card !== 'object' || card === null) return false
  const c = card as Record<string, unknown>
  return (
    (c.type === 'solo' || c.type === 'vip') &&
    isString(c.name) &&
    isString(c.email) &&
    (c.account === undefined || isString(c.account)) &&
    Array.isArray(c.attendees) &&
    c.attendees.length > 0 &&
    c.attendees.every(
      (a) => typeof a === 'object' && a !== null && isString(a.full_name) && isString(a.size),
    )
  )
}

// localStorage bisa diblokir di mode privat atau browser bawaan aplikasi. Kalau gagal, kartu tetap tampil di
// sesi ini, hanya tidak muncul lagi saat link dibuka ulang.
export function readCard(): StoredCard | null {
  try {
    localStorage.removeItem(LEGACY_CARD_KEY)
    const raw = localStorage.getItem(CARD_KEY)
    if (raw === null) return null
    const parsed: unknown = JSON.parse(raw)
    if (!isStoredCard(parsed)) return null
    return { ...parsed, card: { ...parsed.card, account: parsed.card.account ?? '' } }
  } catch {
    return null
  }
}

// Hanya field yang dikenal yang ditulis, supaya tidak ada data lain (apalagi kode) ikut tersimpan.
export function storeCard(card: AccessCardData): StoredCard {
  const stored: StoredCard = {
    card: {
      type: card.type,
      name: card.name,
      email: card.email,
      account: card.account,
      attendees: card.attendees.map(({ full_name, size }) => ({ full_name, size })),
    },
    savedAt: new Date().toISOString(),
  }
  try {
    localStorage.setItem(CARD_KEY, JSON.stringify(stored))
  } catch {
    // Lihat readCard.
  }
  return stored
}
