import type { EventInfo } from '@/api/types'
import type { AccordionItem } from '@/components/accordion'
import { formatTimeWIB } from '@/lib/datetime'

// Jam dibaca dari data acara, bukan ditulis mati, supaya FAQ ikut berubah saat admin mengubahnya lewat CLI.
// Selama data acara belum dimuat, jawabannya "Menyusul."
export function buildFaq(event: EventInfo | null): AccordionItem[] {
  const start = formatTimeWIB(event?.exchange_at ?? null)
  const until = formatTimeWIB(event?.exchange_until ?? null)
  // "15.00 sampai 18.00 WIB": WIB cukup sekali di akhir.
  const exchange = start && until ? `${start.replace(' WIB', '')} sampai ${until}` : start
  const show = formatTimeWIB(event?.show_at ?? null)
  const arrive = [exchange && `Ticket exchange dibuka ${exchange}.`, show && `Acara mulai ${show}.`]
    .filter(Boolean)
    .join(' ')

  return [
    {
      question: 'Siapa yang boleh daftar?',
      answer:
        'Kamu yang nama akunnya sudah ada di daftar undangan No Void Minds. Kalau nama akunmu belum terdaftar, hubungi admin NVM.',
    },
    {
      question: 'Ada biayanya?',
      answer: 'Tidak. Formulir ini hanya untuk mendata siapa yang datang.',
    },
    { question: 'Jam berapa harus datang?', answer: arrive || 'Menyusul.' },
  ]
}
