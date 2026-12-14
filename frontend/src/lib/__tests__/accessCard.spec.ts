import { beforeEach, describe, expect, it, vi } from 'vitest'

import { CARD_KEY, isStoredCard, readCard, storeCard } from '@/lib/accessCard'

const card = {
  type: 'vip' as const,
  name: 'Vina',
  email: 'vina@email.com',
  account: '@Vina_NVM',
  attendees: [
    { full_name: 'Vina', size: 'XL' },
    { full_name: 'Tono', size: 'L' },
  ],
}

describe('kartu akses di localStorage', () => {
  // Vitest berjalan di Node tanpa DOM, jadi localStorage diganti Map sederhana.
  beforeEach(() => {
    const m = new Map<string, string>()
    vi.stubGlobal('localStorage', {
      getItem: (k: string) => m.get(k) ?? null,
      setItem: (k: string, v: string) => void m.set(k, v),
      removeItem: (k: string) => void m.delete(k),
    })
  })

  it('hanya field yang dikenal yang disimpan, tanpa kode', () => {
    storeCard({ ...card, code: 'NVM-DD-ABC234' } as typeof card)
    const raw = localStorage.getItem(CARD_KEY)!
    expect(raw).not.toContain('NVM-DD')
    expect(readCard()?.card).toEqual(card)
  })

  it('kartu lama berisi kode dihapus dan tidak dipakai', () => {
    localStorage.setItem(
      'doomsday_card',
      JSON.stringify({ result: { code: 'NVM-DD-ABC234' }, savedAt: 'x' }),
    )
    expect(readCard()).toBeNull()
    expect(localStorage.getItem('doomsday_card')).toBeNull()
  })

  it.each([
    null,
    'x',
    { card, savedAt: 1 },
    { card: { ...card, type: 'admin' }, savedAt: 'x' },
    { card: { ...card, attendees: [] }, savedAt: 'x' },
    { card: { ...card, attendees: [{ full_name: 'A' }] }, savedAt: 'x' },
    { card: { ...card, account: 5 }, savedAt: 'x' },
  ])('isi rusak %j ditolak', (v) => {
    expect(isStoredCard(v)).toBe(false)
  })

  it('kartu tanpa username (sebelum cek kartu ada) dipulihkan dengan username kosong', () => {
    const { account: _account, ...older } = card
    localStorage.setItem(CARD_KEY, JSON.stringify({ card: older, savedAt: 'x' }))
    expect(readCard()?.card).toEqual({ ...card, account: '' })
  })

  it('isi localStorage bukan JSON diabaikan', () => {
    localStorage.setItem(CARD_KEY, '{bukan json')
    expect(readCard()).toBeNull()
  })
})
