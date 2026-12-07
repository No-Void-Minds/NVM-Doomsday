import type { InviteStatus } from '@/api/types'
import { formatEnglishWIB } from '@/lib/datetime'

export interface StateText {
  // Kalimat utama dalam bahasa Inggris, seperti teks amplop lainnya.
  en: string
  // Satu baris bahasa Indonesia di bawahnya.
  id: string
  // Cap di atas amplop.
  stamp: string
  // Tombol lihat kartu hanya masuk akal kalau pengunjung mungkin sudah mendaftar.
  lookup: boolean
}

// Null untuk undangan yang terbuka: amplop dan halaman tampil seperti biasa.
export function inviteStateText(s: InviteStatus | null): StateText | null {
  switch (s?.state) {
    case 'expired': {
      const at = formatEnglishWIB(s.closes_at)
      return {
        en: at ? `This invitation expired on ${at}.` : 'This invitation has expired.',
        id: 'Batas konfirmasi undangan ini sudah lewat.',
        stamp: 'EXPIRED',
        lookup: true,
      }
    }
    case 'not_open': {
      const at = formatEnglishWIB(s.opens_at)
      return {
        en: at ? `This invitation opens on ${at}.` : 'This invitation is not open yet.',
        id: 'Undangan ini belum bisa dibuka.',
        stamp: 'SEALED',
        lookup: false,
      }
    }
    case 'closed':
      return {
        en: 'Confirmations are closed.',
        id: 'Pendaftaran sedang ditutup.',
        stamp: 'CLOSED',
        lookup: true,
      }
  }
  return null
}
