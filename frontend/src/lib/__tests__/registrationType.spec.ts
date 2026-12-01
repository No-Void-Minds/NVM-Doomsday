import { describe, expect, it } from 'vitest'

import { typeLabel } from '@/lib/registrationType'

describe('typeLabel', () => {
  it('solo tampil Regular, vip tampil VIP', () => {
    expect(typeLabel('solo')).toBe('Regular')
    expect(typeLabel('vip')).toBe('VIP')
  })
})
