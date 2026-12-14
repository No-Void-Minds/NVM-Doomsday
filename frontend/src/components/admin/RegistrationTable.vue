<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from 'vue'

import { api } from '@/api/client'
import type { AdminRegistration } from '@/api/types'
import BaseField from '@/components/BaseField.vue'
import CodeActions from '@/components/admin/CodeActions.vue'
import { typeLabel } from '@/lib/registrationType'

// Kode registrasi terlihat di sini dan di file export. Admin bisa mengirimnya lewat WhatsApp atau membukanya
// supaya pendaftar melihatnya sendiri lewat cek kartu akses. Server mengirim daftar terbaru di atas.
type State =
  | { kind: 'loading' }
  | { kind: 'ready'; rows: AdminRegistration[] }
  | { kind: 'error'; message: string }

const state = shallowRef<State>({ kind: 'loading' })
const query = ref('')

async function load() {
  state.value = { kind: 'loading' }
  const res = await api.adminRegistrations()
  state.value = res.ok
    ? { kind: 'ready', rows: res.data.registrations }
    : { kind: 'error', message: res.error.message }
}

onMounted(load)

function setReleased(id: string, at: string | null) {
  if (state.value.kind !== 'ready') return
  state.value = {
    kind: 'ready',
    rows: state.value.rows.map((r) => (r.id === id ? { ...r, code_released_at: at } : r)),
  }
}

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

// Email dan username dipecah jadi potongan dengan <wbr> di antaranya: baris hanya patah setelah "@" (bukan
// "@" pembuka username), sebelum "." dan setelah "_", tidak pernah di tengah kata.
function wrapParts(s: string): string[] {
  return s.split(/(?<=[^@]@)|(?=\.)|(?<=_)/)
}

// Pencarian tanpa beda huruf besar. Isian yang hanya berisi angka dan tanda No HP dicocokkan dari angkanya,
// dan awalan 0 dianggap 62, supaya "0812-3456" dan "+62 812 3456" sama-sama ketemu.
const rows = computed(() => {
  if (state.value.kind !== 'ready') return []
  const q = query.value.trim().toLowerCase()
  if (q === '') return state.value.rows
  const digits = /^[\d\s+()-]+$/.test(q) ? q.replace(/\D/g, '').replace(/^0/, '62') : ''
  return state.value.rows.filter(
    (r) =>
      [r.code, r.full_name, r.email, r.tiktok_username].some((v) => v.toLowerCase().includes(q)) ||
      (digits.length > 0 && r.phone.includes(digits)),
  )
})
</script>

<template>
  <div class="mt-6">
    <p v-if="state.kind === 'loading'" aria-busy="true" class="text-fg-muted">
      Memuat daftar registrasi...
    </p>
    <p v-else-if="state.kind === 'error'" role="alert" class="text-error">
      Daftar registrasi gagal dimuat. {{ state.message }}
    </p>
    <section v-else-if="state.rows.length > 0" aria-labelledby="registrasi-judul">
      <h2 id="registrasi-judul" class="font-heading text-lg font-bold">
        Registrasi ({{ state.rows.length }})
      </h2>
      <div class="mt-3 max-w-md">
        <BaseField
          v-model="query"
          label="Cari registrasi"
          hint="Kode, nama, email, No HP, atau username TikTok."
          autocomplete="off"
          :maxlength="100"
        />
      </div>
      <p role="status" class="mt-3 text-sm text-fg-muted">
        <template v-if="query.trim()">
          {{ rows.length === 0 ? 'Tidak ada registrasi yang cocok.' : `${rows.length} cocok.` }}
        </template>
      </p>

      <!-- Di bawah 768px tabel diganti kartu per pendaftar, supaya halaman tidak bergeser ke samping. -->
      <ul v-if="rows.length > 0" class="mt-2 flex flex-col gap-4 md:hidden">
        <li
          v-for="r in rows"
          :key="r.id"
          class="border-t border-line/40 pt-4"
          :data-registration="r.code"
        >
          <p class="font-mono font-semibold wrap-anywhere">{{ r.code }}</p>
          <dl class="mt-2 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-1 text-sm">
            <dt class="text-fg-muted">Nama</dt>
            <dd class="wrap-anywhere">{{ r.full_name }}</dd>
            <dt class="text-fg-muted">No HP</dt>
            <dd class="font-mono">{{ phoneLabel(r.phone) }}</dd>
            <dt class="text-fg-muted">TikTok</dt>
            <dd class="wrap-anywhere">{{ r.tiktok_username || '-' }}</dd>
            <dt class="text-fg-muted">Email</dt>
            <dd class="wrap-anywhere">{{ r.email }}</dd>
            <dt class="text-fg-muted">Tipe</dt>
            <dd>
              {{ typeLabel(r.type) }}<template v-if="r.guests > 0"> +{{ r.guests }}</template>
            </dd>
            <dt class="text-fg-muted">Status</dt>
            <dd>{{ STATUS[r.status] }}</dd>
          </dl>
          <div class="mt-2">
            <CodeActions :reg="r" @released="setReleased(r.id, $event)" />
          </div>
        </li>
      </ul>

      <!-- Di 768 sampai 1024 tabel bisa lebih lebar dari layar: yang bergulir wadah ini, bukan halaman. Wadah bisa
           difokus supaya pengguna keyboard bisa menggulirnya. Padding 4px memberi ruang garis fokus tombol. -->
      <div
        v-if="rows.length > 0"
        role="region"
        aria-label="Tabel registrasi"
        tabindex="0"
        class="-mx-1 mt-2 hidden overflow-x-auto px-1 pb-1 md:block"
      >
        <table class="w-full text-left text-sm">
          <caption class="sr-only">
            Daftar registrasi, terbaru di atas
          </caption>
          <thead>
            <tr class="border-b border-line/40 text-fg-muted">
              <th scope="col" class="py-2 pr-3 font-normal">Kode</th>
              <th scope="col" class="py-2 pr-3 font-normal">Nama</th>
              <th scope="col" class="py-2 pr-3 font-normal">No HP</th>
              <th scope="col" class="py-2 pr-3 font-normal">Username TikTok</th>
              <th scope="col" class="py-2 pr-3 font-normal">Email</th>
              <th scope="col" class="py-2 pr-3 font-normal">Tipe</th>
              <th scope="col" class="py-2 pr-3 font-normal">Status</th>
              <th scope="col" class="py-2 font-normal">Aksi</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="r in rows"
              :key="r.id"
              class="border-b border-line/40 align-top"
              :data-registration="r.code"
            >
              <th scope="row" class="py-2 pr-3 font-mono font-normal whitespace-nowrap">
                {{ r.code }}
              </th>
              <td class="py-2 pr-3">{{ r.full_name }}</td>
              <td class="py-2 pr-3 font-mono whitespace-nowrap">{{ phoneLabel(r.phone) }}</td>
              <td class="min-w-32 py-2 pr-3">
                <template v-if="r.tiktok_username">
                  <template v-for="(part, i) in wrapParts(r.tiktok_username)" :key="i"
                    ><wbr v-if="i > 0" />{{ part }}</template
                  >
                </template>
                <template v-else>-</template>
              </td>
              <td class="min-w-40 py-2 pr-3">
                <template v-for="(part, i) in wrapParts(r.email)" :key="i"
                  ><wbr v-if="i > 0" />{{ part }}</template
                >
              </td>
              <td class="py-2 pr-3 whitespace-nowrap">
                {{ typeLabel(r.type) }}<template v-if="r.guests > 0"> +{{ r.guests }}</template>
              </td>
              <td class="py-2 pr-3 whitespace-nowrap">{{ STATUS[r.status] }}</td>
              <td class="w-64 min-w-64 py-1">
                <CodeActions :reg="r" @released="setReleased(r.id, $event)" />
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>
