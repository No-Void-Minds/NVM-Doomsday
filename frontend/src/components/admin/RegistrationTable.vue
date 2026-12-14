<script setup lang="ts">
import { onMounted, shallowRef } from 'vue'

import { api } from '@/api/client'
import type { AdminRegistration } from '@/api/types'
import { typeLabel } from '@/lib/registrationType'

// Kode registrasi hanya terlihat di sini dan di file export: admin memberikannya ke pendaftar lewat WhatsApp.
type State =
  | { kind: 'loading' }
  | { kind: 'ready'; rows: AdminRegistration[] }
  | { kind: 'error'; message: string }

const state = shallowRef<State>({ kind: 'loading' })

async function load() {
  state.value = { kind: 'loading' }
  const res = await api.adminRegistrations()
  state.value = res.ok
    ? { kind: 'ready', rows: res.data.registrations }
    : { kind: 'error', message: res.error.message }
}

onMounted(load)

// Sama dengan label status di file export. Daftar tunggu hanya untuk registrasi lama.
const STATUS: Record<AdminRegistration['status'], string> = {
  confirmed: 'Terkonfirmasi',
  waitlisted: 'Daftar tunggu',
  cancelled: 'Batal',
}
defineExpose({ reload: load })

// 6281234567890 jadi +62 812-3456-7890, supaya mudah dibaca dan disalin ke WhatsApp.
function phoneLabel(p: string): string {
  return p ? `+62 ${p.slice(2, 5)}-${p.slice(5, 9)}-${p.slice(9)}` : '-'
}
</script>

<template>
  <div class="mt-6">
    <p v-if="state.kind === 'loading'" aria-busy="true" class="text-fg-muted">
      Memuat daftar registrasi...
    </p>
    <p v-else-if="state.kind === 'error'" role="alert" class="text-error">
      Daftar registrasi gagal dimuat. {{ state.message }}
    </p>
    <div v-else-if="state.rows.length > 0" class="overflow-x-auto">
      <table class="w-full text-left text-sm">
        <caption class="mb-2 text-left font-heading text-lg font-bold">
          Registrasi ({{
            state.rows.length
          }})
        </caption>
        <thead>
          <tr class="border-b border-line/40 text-fg-muted">
            <th scope="col" class="py-2 pr-3 font-normal">Kode</th>
            <th scope="col" class="py-2 pr-3 font-normal">Nama</th>
            <th scope="col" class="py-2 pr-3 font-normal">No HP</th>
            <th scope="col" class="py-2 pr-3 font-normal">Username TikTok</th>
            <th scope="col" class="py-2 pr-3 font-normal">Email</th>
            <th scope="col" class="py-2 pr-3 font-normal">Tipe</th>
            <th scope="col" class="py-2 font-normal">Status</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in state.rows" :key="r.code" class="border-b border-line/40 align-top">
            <th scope="row" class="py-2 pr-3 font-mono font-normal whitespace-nowrap">
              {{ r.code }}
            </th>
            <td class="py-2 pr-3">{{ r.full_name }}</td>
            <td class="py-2 pr-3 font-mono whitespace-nowrap">{{ phoneLabel(r.phone) }}</td>
            <td class="py-2 pr-3 break-all">{{ r.tiktok_username || '-' }}</td>
            <td class="py-2 pr-3 break-all">{{ r.email }}</td>
            <td class="py-2 pr-3 whitespace-nowrap">
              {{ typeLabel(r.type) }}<template v-if="r.guests > 0"> +{{ r.guests }}</template>
            </td>
            <td class="py-2 whitespace-nowrap">
              {{ STATUS[r.status] }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
