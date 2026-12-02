import { describe, expect, it } from 'vitest'

import { formatExchangeWIB, formatSlashDateWIB } from '@/lib/datetime'

describe('formatSlashDateWIB', () => {
  it('tanggal WIB dengan tahun penuh dan pendek', () => {
    expect(formatSlashDateWIB('2026-12-16T12:00:00Z')).toBe('16/12/2026')
    expect(formatSlashDateWIB('2026-12-16T12:00:00Z', true)).toBe('16/12/26')
  })

  // 17.30 UTC sudah lewat tengah malam di WIB, jadi tanggal di surat ikut maju.
  it('memakai WIB, bukan zona perangkat', () => {
    expect(formatSlashDateWIB('2026-12-16T17:30:00Z')).toBe('17/12/2026')
  })

  it('null untuk jadwal kosong atau rusak', () => {
    expect(formatSlashDateWIB(null)).toBeNull()
    expect(formatSlashDateWIB('bukan tanggal', true)).toBeNull()
  })
})

describe('formatExchangeWIB', () => {
  // 12.00 UTC = 19.00 WIB.
  const start = '2026-12-16T12:00:00Z'

  it('mulai dan selesai di hari yang sama', () => {
    expect(formatExchangeWIB(start, '2026-12-16T13:00:00Z')).toBe(
      '16 Desember 2026, 19.00 - 20.00 WIB',
    )
  })

  it('beda hari menurut WIB, walau di UTC masih hari yang sama', () => {
    expect(formatExchangeWIB(start, '2026-12-17T03:00:00Z')).toBe(
      '16 Desember 2026 19.00 - 17 Desember 2026 10.00 WIB',
    )
    expect(formatExchangeWIB('2026-12-16T15:00:00Z', '2026-12-16T18:00:00Z')).toBe(
      '16 Desember 2026 22.00 - 17 Desember 2026 01.00 WIB',
    )
  })

  it('hanya mulai', () => {
    expect(formatExchangeWIB(start, null)).toBe('16 Desember 2026, 19.00 WIB')
  })

  it('kosong jadi null, termasuk selesai tanpa mulai', () => {
    expect(formatExchangeWIB(null, null)).toBeNull()
    expect(formatExchangeWIB(null, '2026-12-16T13:00:00Z')).toBeNull()
  })
})
