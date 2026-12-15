<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, shallowRef, watch } from 'vue'

import { api } from '@/api/client'
import type { CheckinResult, CheckinSummary } from '@/api/types'
import BaseButton from '@/components/BaseButton.vue'
import BaseField from '@/components/BaseField.vue'
import BasePanel from '@/components/BasePanel.vue'
import { formatCheckinWIB, formatTimeWIB } from '@/lib/datetime'
import { typeLabel } from '@/lib/registrationType'

// Dipakai panitia di HP saat acara, sering dengan sinyal lemah: setiap kegagalan jaringan punya tombol Coba lagi,
// dan tombol yang sedang mengirim dikunci supaya tidak terkirim dua kali.
const emit = defineEmits<{ unauthorized: [message: string] }>()

type Search =
  | { kind: 'idle' }
  | { kind: 'loading' }
  | { kind: 'ready'; results: CheckinResult[] }
  | { kind: 'error'; message: string }

// Per registrasi: sedang mengirim, pesan gagal (dengan aksi untuk Coba lagi), atau catatan sudah check-in.
interface ItemState {
  busy: boolean
  error: { message: string; retry: 'in' | 'undo' } | null
  already: boolean
}

const query = ref('')
const search = shallowRef<Search>({ kind: 'idle' })
const summary = ref<CheckinSummary | null>(null)
const summaryError = ref<string | null>(null)
const items = ref<Record<string, ItemState>>({})

// Jawaban lama yang datang terlambat (sinyal naik turun) tidak boleh menimpa hasil ketikan terbaru.
let seq = 0
async function runSearch() {
  const q = query.value.trim()
  const mine = ++seq
  search.value = q === '' ? { kind: 'idle' } : { kind: 'loading' }
  const res = await api.adminCheckinSearch(q)
  if (mine !== seq) return
  if (res.ok) {
    summary.value = res.data.summary
    summaryError.value = null
    search.value = q === '' ? { kind: 'idle' } : { kind: 'ready', results: res.data.results }
    items.value = {}
  } else if (res.error.code === 'unauthorized') {
    emit('unauthorized', res.error.message)
  } else if (q === '') {
    summaryError.value = res.error.message
  } else {
    search.value = { kind: 'error', message: res.error.message }
  }
}

let timer: ReturnType<typeof setTimeout> | undefined
watch(query, () => {
  clearTimeout(timer)
  timer = setTimeout(runSearch, 300)
})
onMounted(runSearch)
onBeforeUnmount(() => clearTimeout(timer))

// Lewat items.value[id] lagi, supaya yang diubah proxy reaktif, bukan objek mentah hasil assignment.
function stateOf(id: string): ItemState {
  items.value[id] ??= { busy: false, error: null, already: false }
  return items.value[id]
}

function setCheckedIn(id: string, at: string | null) {
  if (search.value.kind !== 'ready') return
  search.value = {
    kind: 'ready',
    results: search.value.results.map((r) => (r.id === id ? { ...r, checked_in_at: at } : r)),
  }
}

async function checkIn(r: CheckinResult) {
  const s = stateOf(r.id)
  if (s.busy) return
  s.busy = true
  s.error = null
  const res = await api.adminCheckIn(r.id)
  s.busy = false
  if (res.ok) {
    s.already = res.data.already
    summary.value = res.data.summary
    setCheckedIn(r.id, res.data.checked_in_at)
  } else if (res.error.code === 'unauthorized') {
    emit('unauthorized', res.error.message)
  } else {
    s.error = { message: res.error.message, retry: 'in' }
  }
}

async function undo(r: CheckinResult, confirmFirst = true) {
  const s = stateOf(r.id)
  if (s.busy) return
  if (
    confirmFirst &&
    !window.confirm(`Batalkan check-in ${r.code} (${r.attendees[0]?.full_name})?`)
  ) {
    return
  }
  s.busy = true
  s.error = null
  const res = await api.adminUndoCheckIn(r.id)
  s.busy = false
  if (res.ok) {
    s.already = false
    setCheckedIn(r.id, null)
    // Ringkasan dihitung ulang server.
    const fresh = await api.adminCheckinSearch('')
    if (fresh.ok) summary.value = fresh.data.summary
  } else if (res.error.code === 'unauthorized') {
    emit('unauthorized', res.error.message)
  } else {
    s.error = { message: res.error.message, retry: 'undo' }
  }
}

function retry(r: CheckinResult) {
  if (items.value[r.id]?.error?.retry === 'undo') {
    void undo(r, false)
  } else {
    void checkIn(r)
  }
}

const typeText = (r: CheckinResult) =>
  r.type === 'vip' && r.attendees.length > 1
    ? `${typeLabel(r.type)} +${r.attendees.length - 1}`
    : typeLabel(r.type)
</script>

<template>
  <BasePanel>
    <div role="status" class="font-heading text-xl font-bold">
      <p v-if="summary">Hadir {{ summary.checked_in }} dari {{ summary.total }} peserta</p>
    </div>
    <div v-if="summaryError" role="alert" class="mt-2 flex flex-wrap items-center gap-x-3">
      <p class="text-sm text-error">Ringkasan gagal dimuat. {{ summaryError }}</p>
      <BaseButton variant="text" @click="runSearch">Coba lagi</BaseButton>
    </div>
    <!-- Tombol unduh dari halaman admin, supaya memakai fungsi unduh yang sama dengan tab Rekap. -->
    <slot name="actions" />

    <div class="mt-5">
      <BaseField
        v-model="query"
        label="Cari kode atau nama"
        hint="Kode boleh tanpa NVM-DD-, misalnya AZ7KGA. Nama boleh sebagian, pendaftar maupun tamu."
        autocomplete="off"
        :maxlength="100"
      />
    </div>

    <div class="mt-5">
      <p v-if="search.kind === 'idle'" class="text-fg-muted">
        Ketik kode registrasi atau nama untuk mencari pendaftar.
      </p>
      <p v-else-if="search.kind === 'loading'" aria-busy="true" class="text-fg-muted">Mencari...</p>
      <div v-else-if="search.kind === 'error'" role="alert" class="flex flex-col items-start gap-3">
        <p class="text-error">Pencarian gagal. {{ search.message }}</p>
        <BaseButton variant="outline" @click="runSearch">Coba lagi</BaseButton>
      </div>
      <p v-else-if="search.results.length === 0" role="status" class="text-fg-muted">
        Tidak ada pendaftar yang cocok.
      </p>

      <ul v-else class="flex flex-col gap-4" aria-label="Hasil pencarian">
        <li
          v-for="r in search.results"
          :key="r.id"
          :data-registration="r.code"
          class="rounded-paper border border-line/40 p-4"
        >
          <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
            <p class="font-mono text-lg font-semibold wrap-anywhere">{{ r.code }}</p>
            <p class="text-sm text-fg-muted">{{ typeText(r) }}</p>
          </div>

          <ul class="mt-3 flex flex-col gap-1">
            <li
              v-for="(a, i) in r.attendees"
              :key="i"
              class="wrap-anywhere"
              :class="i === 0 ? 'font-semibold' : 'pl-4 text-sm'"
            >
              <span v-if="i > 0" class="sr-only">Tamu: </span>{{ a.full_name
              }}<span v-if="a.size" class="font-normal text-fg-muted">, size {{ a.size }}</span>
            </li>
          </ul>

          <div class="mt-3 text-sm">
            <p v-if="r.status === 'cancelled'" class="font-semibold text-error">Registrasi batal</p>
            <template v-else-if="r.checked_in_at">
              <p class="font-semibold text-ok">Sudah check-in</p>
              <p class="text-fg-muted">{{ formatCheckinWIB(r.checked_in_at) }}</p>
            </template>
            <p v-else class="text-fg-muted">Belum check-in</p>
          </div>

          <div v-if="r.status !== 'cancelled'" class="mt-3 flex flex-col items-start gap-2">
            <BaseButton
              v-if="!r.checked_in_at"
              block
              :loading="items[r.id]?.busy"
              @click="checkIn(r)"
            >
              {{ items[r.id]?.busy ? 'Mengirim...' : 'Check-in' }}
              <span class="sr-only"> {{ r.code }}</span>
            </BaseButton>
            <template v-else>
              <p v-if="items[r.id]?.already" role="status" class="text-sm">
                Sudah check-in pukul {{ formatTimeWIB(r.checked_in_at) }}
              </p>
              <BaseButton variant="text" :loading="items[r.id]?.busy" @click="undo(r)">
                Batalkan check-in<span class="sr-only"> {{ r.code }}</span>
              </BaseButton>
            </template>
            <div
              v-if="items[r.id]?.error"
              role="alert"
              class="flex flex-wrap items-center gap-x-3 text-sm"
            >
              <p class="text-error">{{ items[r.id]?.error?.message }}</p>
              <BaseButton variant="text" :disabled="items[r.id]?.busy" @click="retry(r)">
                Coba lagi
              </BaseButton>
            </div>
          </div>
        </li>
      </ul>
    </div>
  </BasePanel>
</template>
