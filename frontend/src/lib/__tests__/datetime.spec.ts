import { describe, expect, it } from 'vitest'

import {
  formatExchangeWIB,
  formatDateSpanWIB,
  formatScheduleWIB,
  formatTimeRangeWIB,
  formatSlashDateWIB,
  formatDeadlineWIB,
  fromWIBInputs,
  toWIBInputs,
} from '@/lib/datetime'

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

describe('formatDeadlineWIB', () => {
  it('hari, tanggal, dan jam WIB, sama dengan backend', () => {
    expect(formatDeadlineWIB('2026-12-14T16:59:00Z')).toBe(
      'Senin, 14 Desember 2026 pukul 23.59 WIB',
    )
    // Lewat tengah malam WIB, hari ikut berganti.
    expect(formatDeadlineWIB('2026-12-31T17:05:00Z')).toBe('Jumat, 1 Januari 2027 pukul 00.05 WIB')
    expect(formatDeadlineWIB(null)).toBeNull()
  })
})

describe('isian jadwal batch dalam WIB', () => {
  it('ISO ke tanggal dan jam WIB, lalu kembali ke ISO yang sama', () => {
    const inputs = toWIBInputs('2026-12-10T02:00:00Z')
    expect(inputs).toEqual({ date: '2026-12-10', time: '09:00' })
    expect(new Date(fromWIBInputs(inputs.date, inputs.time)!).toISOString()).toBe(
      '2026-12-10T02:00:00.000Z',
    )
  })

  it('kosong tetap kosong', () => {
    expect(toWIBInputs(null)).toEqual({ date: '', time: '' })
    expect(fromWIBInputs('2026-12-10', '')).toBeNull()
    expect(fromWIBInputs('', '09:00')).toBeNull()
  })
})

describe('jadwal acara dan rundown', () => {
  // 11.00 UTC = 18.00 WIB, 16.00 UTC = 23.00 WIB.
  const start = '2026-12-16T11:00:00Z'
  const until = '2026-12-16T16:00:00Z'

  it('rentang jam, hanya mulai, dan kosong', () => {
    expect(formatTimeRangeWIB(start, until)).toBe('18.00 - 23.00 WIB')
    expect(formatTimeRangeWIB(start, null)).toBe('18.00 WIB')
    expect(formatTimeRangeWIB(null, until)).toBeNull()
  })

  it('tanggal dengan rentang jam', () => {
    expect(formatScheduleWIB(start, until)).toBe('Rabu, 16 Desember 2026, 18.00 - 23.00 WIB')
    expect(formatScheduleWIB(null, null)).toBeNull()
  })

  it('rentang tanggal batch', () => {
    // 7 Desember 00.00 WIB sampai 8 Desember 23.59 WIB.
    expect(formatDateSpanWIB('2026-12-06T17:00:00Z', '2026-12-08T16:59:00Z')).toBe(
      'Senin - Selasa, 7 - 8 Desember 2026',
    )
    expect(formatDateSpanWIB('2026-12-07T02:00:00Z', '2026-12-07T10:00:00Z')).toBe(
      'Senin, 7 Desember 2026',
    )
    expect(formatDateSpanWIB('2026-11-30T02:00:00Z', '2026-12-01T10:00:00Z')).toBe(
      'Senin, 30 November 2026 - Selasa, 1 Desember 2026',
    )
  })
})
