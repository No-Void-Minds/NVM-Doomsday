import { ref } from 'vue'
import { useRoute } from 'vue-router'

import { api } from '@/api/client'
import type { InviteState, InviteStatus } from '@/api/types'

const STATES: InviteState[] = ['open', 'not_open', 'expired', 'closed']
const OPEN: InviteStatus = { state: 'open', opens_at: null, closes_at: null }

// Status undangan dari kode batch di link (?b=). null selama memuat. Gagal dimuat atau jawaban aneh dianggap
// terbuka: formulir tetap diperiksa server, jadi gangguan jaringan tidak menutup undangan.
export function useInviteStatus() {
  const route = useRoute()
  const status = ref<InviteStatus | null>(null)

  async function load(): Promise<InviteStatus> {
    const b = route.query.b
    const res = await api.inviteStatus(typeof b === 'string' ? b : null)
    status.value = res.ok && STATES.includes(res.data?.state) ? res.data : OPEN
    return status.value
  }

  return { status, load }
}
