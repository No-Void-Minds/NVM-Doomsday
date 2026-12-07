import { describe, expect, it } from 'vitest'

import { formatEnglishWIB } from '@/lib/datetime'
import { inviteStateText } from '@/lib/inviteStatus'

describe('formatEnglishWIB', () => {
  it('nama hari, tanggal, dan jam WIB dengan titik', () => {
    expect(formatEnglishWIB('2026-12-18T12:00:00Z')).toBe('Friday, 18 December 2026, 19.00 WIB')
    expect(formatEnglishWIB('2026-12-31T16:59:00Z')).toBe('Thursday, 31 December 2026, 23.59 WIB')
    expect(formatEnglishWIB(null)).toBeNull()
  })
})

describe('inviteStateText', () => {
  const at = '2026-12-18T12:00:00Z'

  it('open dan belum dimuat tidak punya teks', () => {
    expect(inviteStateText(null)).toBeNull()
    expect(inviteStateText({ state: 'open', opens_at: at, closes_at: at })).toBeNull()
  })

  it('expired, not_open, closed dengan dan tanpa tanggal', () => {
    expect(inviteStateText({ state: 'expired', opens_at: null, closes_at: at })).toEqual({
      en: 'This invitation expired on Friday, 18 December 2026, 19.00 WIB.',
      id: 'Batas konfirmasi undangan ini sudah lewat.',
      stamp: 'EXPIRED',
      lookup: true,
    })
    expect(inviteStateText({ state: 'expired', opens_at: null, closes_at: null })?.en).toBe(
      'This invitation has expired.',
    )
    expect(inviteStateText({ state: 'not_open', opens_at: at, closes_at: null })).toEqual({
      en: 'This invitation opens on Friday, 18 December 2026, 19.00 WIB.',
      id: 'Undangan ini belum bisa dibuka.',
      stamp: 'SEALED',
      lookup: false,
    })
    expect(inviteStateText({ state: 'not_open', opens_at: null, closes_at: null })?.en).toBe(
      'This invitation is not open yet.',
    )
    expect(inviteStateText({ state: 'closed', opens_at: null, closes_at: null })).toMatchObject({
      en: 'Confirmations are closed.',
      id: 'Pendaftaran sedang ditutup.',
      stamp: 'CLOSED',
      lookup: true,
    })
  })
})
