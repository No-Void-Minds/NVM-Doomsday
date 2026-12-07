<script setup lang="ts">
import { reactive, ref, useId, watch } from 'vue'

import { api } from '@/api/client'
import type { ApiError, BatchInput, BatchState, InviteBatch } from '@/api/types'
import BaseButton from '@/components/BaseButton.vue'
import BaseField from '@/components/BaseField.vue'
import BasePanel from '@/components/BasePanel.vue'
import { copyText } from '@/lib/clipboard'
import { fromWIBInputs, toWIBInputs } from '@/lib/datetime'

// Halaman admin memuat batch sekali dan membagikannya ke kotak daftar undangan, jadi daftar batch datang dari
// props, dan setelah simpan halaman yang memuat ulang (changed).
const props = defineProps<{ batches: InviteBatch[] }>()
const emit = defineEmits<{ unauthorized: [message: string]; changed: [] }>()

const titleId = useId()

const stateLabel: Record<BatchState, string> = {
  not_open: 'Belum buka',
  open: 'Terbuka',
  closed: 'Ditutup',
}

interface Draft {
  name: string
  opensDate: string
  opensTime: string
  closesDate: string
  closesTime: string
}

function toDraft(b?: InviteBatch): Draft {
  const opens = toWIBInputs(b?.opens_at ?? null)
  const closes = toWIBInputs(b?.closes_at ?? null)
  return {
    name: b?.name ?? '',
    opensDate: opens.date,
    opensTime: opens.time,
    closesDate: closes.date,
    closesTime: closes.time,
  }
}

function toInput(d: Draft): BatchInput {
  return {
    name: d.name,
    opens_at: fromWIBInputs(d.opensDate, d.opensTime),
    closes_at: fromWIBInputs(d.closesDate, d.closesTime),
  }
}

// Isian per batch diisi ulang setiap daftar dimuat, supaya yang tampil selalu sama dengan server.
const drafts = reactive<Record<string, Draft>>({})
const errors = reactive<Record<string, string | null>>({})
const saved = reactive<Record<string, boolean>>({})
watch(
  () => props.batches,
  (batches) => {
    for (const b of batches) {
      drafts[b.id] = toDraft(b)
    }
  },
  { immediate: true },
)

const busy = ref<string | null>(null)

// Link undangan per batch. Origin diambil dari alamat halaman admin sendiri, yang sama dengan situs publik.
function inviteLink(b: InviteBatch): string {
  return `${window.location.origin}/?b=${b.link_code}`
}

// Hanya satu pesan salin yang tampil, di batch yang terakhir disalin.
const copied = ref<{ id: string; ok: boolean } | null>(null)

async function copyLink(b: InviteBatch) {
  copied.value = { id: b.id, ok: await copyText(inviteLink(b)) }
}

function handleError(error: ApiError): string | null {
  if (error.code === 'unauthorized') {
    emit('unauthorized', error.message)
    return null
  }
  return error.fields[0]?.message ?? error.message
}

async function save(id: string) {
  const draft = drafts[id]
  if (!draft) {
    return
  }
  busy.value = id
  errors[id] = null
  saved[id] = false
  const res = await api.adminBatchUpdate(id, toInput(draft))
  busy.value = null
  if (!res.ok) {
    errors[id] = handleError(res.error)
    return
  }
  saved[id] = true
  emit('changed')
}

const newBatch = ref<Draft>(toDraft())
const createError = ref<string | null>(null)

async function create() {
  busy.value = 'new'
  createError.value = null
  const res = await api.adminBatchCreate(toInput(newBatch.value))
  busy.value = null
  if (!res.ok) {
    createError.value = handleError(res.error)
    return
  }
  newBatch.value = toDraft()
  emit('changed')
}
</script>

<template>
  <BasePanel :aria-labelledby="titleId">
    <h2 :id="titleId" class="text-2xl">Batch undangan</h2>
    <p class="mt-2 text-fg-muted">
      Setiap nama di daftar undangan masuk satu batch. Nama hanya bisa mendaftar selama batch-nya
      terbuka. Semua jam dalam WIB, dan jam tutup berlaku sampai akhir menitnya (23.59 berarti
      sampai 23.59.59). Batch tanpa jadwal dianggap belum buka.
    </p>

    <p v-if="batches.length === 0" class="mt-6 text-fg-muted">Belum ada batch.</p>

    <ul v-else class="mt-6 flex flex-col gap-6">
      <li
        v-for="b in batches"
        :key="b.id"
        class="border-t border-line/40 pt-6"
        :data-batch="b.name"
      >
        <form
          v-if="drafts[b.id]"
          class="flex flex-col gap-4"
          novalidate
          @submit.prevent="save(b.id)"
        >
          <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
            <p class="font-heading text-lg font-bold break-all">{{ b.name }}</p>
            <p class="text-sm text-fg-muted">
              {{ stateLabel[b.state] }}. {{ b.active_names }} nama aktif,
              {{ b.active_registrations }} registrasi
            </p>
          </div>
          <div class="flex flex-col gap-1">
            <p class="text-sm font-medium text-fg">Link undangan</p>
            <p class="font-mono text-sm wrap-anywhere text-fg-muted">{{ inviteLink(b) }}</p>
            <div class="flex flex-wrap items-center gap-x-4">
              <BaseButton variant="text" @click="copyLink(b)">
                Salin link <span class="sr-only">batch {{ b.name }}</span>
              </BaseButton>
              <p role="status" class="text-sm">
                <span v-if="copied?.id === b.id && copied.ok" class="text-ok">Link disalin.</span>
                <span v-else-if="copied?.id === b.id" class="text-error">
                  Gagal menyalin. Salin link di atas secara manual.
                </span>
              </p>
            </div>
          </div>
          <BaseField
            v-model="drafts[b.id]!.name"
            :label="`Nama batch ${b.name}`"
            :maxlength="50"
            autocomplete="off"
          />
          <div class="grid gap-4 sm:grid-cols-2">
            <BaseField
              v-model="drafts[b.id]!.opensDate"
              type="date"
              :label="`Tanggal buka (WIB) ${b.name}`"
            />
            <BaseField
              v-model="drafts[b.id]!.opensTime"
              type="time"
              :label="`Jam buka (WIB) ${b.name}`"
            />
            <BaseField
              v-model="drafts[b.id]!.closesDate"
              type="date"
              :label="`Tanggal tutup (WIB) ${b.name}`"
            />
            <BaseField
              v-model="drafts[b.id]!.closesTime"
              type="time"
              :label="`Jam tutup (WIB) ${b.name}`"
            />
          </div>
          <div role="status">
            <p v-if="errors[b.id]" class="text-sm text-error">{{ errors[b.id] }}</p>
            <p v-else-if="saved[b.id]" class="text-sm text-ok">Jadwal tersimpan.</p>
          </div>
          <BaseButton
            type="submit"
            variant="outline"
            class="sm:self-start"
            :loading="busy === b.id"
            :disabled="busy !== null && busy !== b.id"
          >
            Simpan <span class="sr-only">batch {{ b.name }}</span>
          </BaseButton>
        </form>
      </li>
    </ul>

    <form
      class="mt-8 flex flex-col gap-4 border-t border-line/40 pt-6"
      novalidate
      @submit.prevent="create"
    >
      <h3 class="font-heading text-lg font-bold">Tambah batch</h3>
      <BaseField
        v-model="newBatch.name"
        label="Nama batch baru"
        :maxlength="50"
        autocomplete="off"
      />
      <div class="grid gap-4 sm:grid-cols-2">
        <BaseField v-model="newBatch.opensDate" type="date" label="Tanggal buka (WIB)" />
        <BaseField v-model="newBatch.opensTime" type="time" label="Jam buka (WIB)" />
        <BaseField v-model="newBatch.closesDate" type="date" label="Tanggal tutup (WIB)" />
        <BaseField v-model="newBatch.closesTime" type="time" label="Jam tutup (WIB)" />
      </div>
      <p class="text-sm text-fg-muted">Jadwal boleh dikosongkan dulu dan diisi nanti.</p>
      <div role="status">
        <p v-if="createError" class="text-sm text-error">{{ createError }}</p>
      </div>
      <BaseButton type="submit" class="sm:self-start" :loading="busy === 'new'">
        Tambah batch
      </BaseButton>
    </form>
  </BasePanel>
</template>
