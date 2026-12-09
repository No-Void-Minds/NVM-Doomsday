import { describe, expect, it } from 'vitest'

import type { EventInfo } from '@/api/types'
import { buildFaq } from '@/content/faq'

const answer = (event: Partial<EventInfo> | null) =>
  buildFaq(event as EventInfo).find((f) => f.question === 'Jam berapa harus datang?')?.answer

describe('FAQ jam datang', () => {
  it('dari jadwal ticket exchange dan acara', () => {
    expect(
      answer({
        exchange_at: '2026-12-16T08:00:00Z',
        exchange_until: '2026-12-16T11:00:00Z',
        show_at: '2026-12-16T11:00:00Z',
      }),
    ).toBe('Ticket exchange dibuka 15.00 sampai 18.00 WIB. Acara mulai 18.00 WIB.')
  })

  it('kosong jadi Menyusul', () => {
    expect(answer({ exchange_at: null, exchange_until: null, show_at: null })).toBe('Menyusul.')
    expect(answer(null)).toBe('Menyusul.')
  })
})
