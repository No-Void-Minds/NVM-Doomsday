import type { RegistrationType } from '@/api/types'

// Di database dan API tetap 'solo' dan 'vip'. Yang dilihat orang selalu "Regular" atau "VIP".
export function typeLabel(type: RegistrationType): string {
  return type === 'vip' ? 'VIP' : 'Regular'
}
