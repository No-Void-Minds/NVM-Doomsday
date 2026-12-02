import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { createAutoplay, wrap } from '@/lib/carousel'

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

function setup(enabled = true) {
  const seen: number[] = []
  const a = createAutoplay({ count: 9, interval: 5000, enabled, onChange: (i) => seen.push(i) })
  return { a, seen }
}

describe('wrap', () => {
  it('memutar indeks di kedua arah', () => {
    expect(wrap(9, 9)).toBe(0)
    expect(wrap(-1, 9)).toBe(8)
    expect(wrap(4, 9)).toBe(4)
  })
})

describe('createAutoplay', () => {
  it('maju tiap 5 detik dan kembali ke 0 setelah foto terakhir', () => {
    const { a, seen } = setup()
    vi.advanceTimersByTime(4999)
    expect(a.index()).toBe(0)
    vi.advanceTimersByTime(1)
    expect(a.index()).toBe(1)
    vi.advanceTimersByTime(5000 * 8)
    expect(seen).toEqual([1, 2, 3, 4, 5, 6, 7, 8, 0])
  })

  it('goTo, next, prev pindah langsung dan mengulang hitungan 5 detik', () => {
    const { a } = setup()
    vi.advanceTimersByTime(4000)
    a.goTo(5)
    expect(a.index()).toBe(5)
    vi.advanceTimersByTime(4000)
    expect(a.index()).toBe(5)
    vi.advanceTimersByTime(1000)
    expect(a.index()).toBe(6)
    a.prev()
    a.prev()
    expect(a.index()).toBe(4)
    a.goTo(8)
    a.next()
    expect(a.index()).toBe(0)
  })

  it('ditahan selama ada alasan, lanjut 5 detik setelah semua dilepas', () => {
    const { a } = setup()
    a.hold('hover')
    a.hold('focus')
    vi.advanceTimersByTime(20000)
    expect(a.index()).toBe(0)
    a.release('hover')
    vi.advanceTimersByTime(20000)
    expect(a.index()).toBe(0)
    a.release('focus')
    vi.advanceTimersByTime(4999)
    expect(a.index()).toBe(0)
    vi.advanceTimersByTime(1)
    expect(a.index()).toBe(1)
  })

  it('jeda dari pengguna menang atas pelepasan hold', () => {
    const { a } = setup()
    a.setPaused(true)
    a.hold('touch')
    a.release('touch')
    vi.advanceTimersByTime(30000)
    expect(a.index()).toBe(0)
    a.setPaused(false)
    vi.advanceTimersByTime(5000)
    expect(a.index()).toBe(1)
  })

  it('sync mencatat indeks tanpa onChange dan mengulang hitungan', () => {
    const { a, seen } = setup()
    vi.advanceTimersByTime(4000)
    a.sync(3)
    expect(a.index()).toBe(3)
    expect(seen).toEqual([])
    vi.advanceTimersByTime(4999)
    expect(a.index()).toBe(3)
    vi.advanceTimersByTime(1)
    expect(seen).toEqual([4])
  })

  it('restart mengulang hitungan setelah geser manual', () => {
    const { a } = setup()
    vi.advanceTimersByTime(4000)
    a.restart()
    vi.advanceTimersByTime(4000)
    expect(a.index()).toBe(0)
    vi.advanceTimersByTime(1000)
    expect(a.index()).toBe(1)
  })

  it('gerak dikurangi: tidak pernah maju sendiri, tapi navigasi manual tetap jalan', () => {
    const { a } = setup(false)
    vi.advanceTimersByTime(60000)
    expect(a.index()).toBe(0)
    a.next()
    expect(a.index()).toBe(1)
    vi.advanceTimersByTime(60000)
    expect(a.index()).toBe(1)
  })

  it('stop menghentikan timer', () => {
    const { a } = setup()
    a.stop()
    vi.advanceTimersByTime(60000)
    expect(a.index()).toBe(0)
  })
})
