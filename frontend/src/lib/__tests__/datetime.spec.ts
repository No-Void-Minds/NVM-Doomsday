import { describe, expect, it } from 'vitest'

import { formatSlashDateWIB } from '@/lib/datetime'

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
