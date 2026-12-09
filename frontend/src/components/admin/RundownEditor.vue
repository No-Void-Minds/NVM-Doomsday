<script setup lang="ts">
import { computed, onMounted, ref, useId } from 'vue'

import { api } from '@/api/client'
import type { ApiError, RundownItem } from '@/api/types'
import BaseButton from '@/components/BaseButton.vue'
import BaseField from '@/components/BaseField.vue'
import BasePanel from '@/components/BasePanel.vue'
import { RUNDOWN_MAX_ITEMS, rundownProblems, type FieldErrors } from '@/lib/validation'

const emit = defineEmits<{ unauthorized: [message: string] }>()

const titleId = useId()
const radioName = useId()

// key hanya untuk v-for supaya fokus tidak loncat saat baris dipindah; server menyimpan urutan dari posisi.
interface Row extends RundownItem {
  key: number
}
let nextKey = 0
const toRow = (it: RundownItem): Row => ({ ...it, key: nextKey++ })

const rows = ref<Row[]>([])
const loaded = ref(false)
const loadError = ref<string | null>(null)
const errors = ref<FieldErrors>({})
const formError = ref<string | null>(null)
const saved = ref(false)
const busy = ref(false)

// Radio memakai key baris; -1 berarti tanpa highlight.
const highlightKey = computed({
  get: () => rows.value.find((r) => r.highlight)?.key ?? -1,
  set: (key: number) => rows.value.forEach((r) => (r.highlight = r.key === key)),
})

function handleError(error: ApiError): string | null {
  if (error.code === 'unauthorized') {
    emit('unauthorized', error.message)
    return null
  }
  return error.message
}

async function load() {
  loadError.value = null
  const res = await api.adminRundown()
  if (!res.ok) {
    loadError.value = handleError(res.error)
    return
  }
  rows.value = res.data.items.map(toRow)
  loaded.value = true
}

function touched() {
  saved.value = false
  errors.value = {}
  formError.value = null
}

function add() {
  rows.value.push(toRow({ time_label: '', title: '', highlight: false }))
  touched()
}

function move(i: number, by: -1 | 1) {
  const list = rows.value
  const [row] = list.splice(i, 1)
  list.splice(i + by, 0, row!)
  touched()
}

function remove(i: number) {
  const row = rows.value[i]!
  if (!window.confirm(`Hapus baris "${row.title || 'tanpa judul'}" dari rundown?`)) {
    return
  }
  rows.value.splice(i, 1)
  touched()
}

async function save() {
  touched()
  const items = rows.value.map(({ time_label, title, highlight }) => ({
    time_label: time_label.trim(),
    title: title.trim(),
    highlight,
  }))
  const problems = rundownProblems(items)
  if (Object.keys(problems).length > 0) {
    errors.value = problems
    formError.value = problems.items ?? 'Ada isian rundown yang perlu dicek.'
    return
  }
  busy.value = true
  const res = await api.adminRundownSave(items)
  busy.value = false
  if (!res.ok) {
    formError.value = handleError(res.error)
    errors.value = Object.fromEntries(res.error.fields.map((f) => [f.field, f.message]))
    return
  }
  rows.value = res.data.items.map(toRow)
  saved.value = true
}

onMounted(load)
</script>

<template>
  <BasePanel :aria-labelledby="titleId">
    <h2 :id="titleId" class="text-2xl">Rundown</h2>
    <p class="mt-2 text-fg-muted">
      Tampil di halaman undangan sesuai urutan di sini. Baris highlight tampil lebih besar dan
      hijau. Perubahan baru berlaku setelah Simpan rundown, dan halaman undangan bisa butuh sampai
      satu menit untuk ikut berubah.
    </p>

    <div v-if="!loaded" role="status" class="mt-6">
      <p v-if="loadError" class="text-sm text-error">{{ loadError }}</p>
      <p v-else class="text-fg-muted">Memuat rundown...</p>
      <BaseButton v-if="loadError" variant="text" class="mt-2" @click="load">Coba lagi</BaseButton>
    </div>

    <form v-else class="mt-6 flex flex-col gap-6" novalidate @submit.prevent="save">
      <p v-if="rows.length === 0" class="text-fg-muted">
        Rundown kosong, jadi bagiannya tidak tampil di halaman undangan.
      </p>

      <fieldset class="flex flex-col gap-6">
        <legend class="sr-only">Baris rundown</legend>
        <div
          v-for="(row, i) in rows"
          :key="row.key"
          class="flex flex-col gap-4 border-t border-line/40 pt-6"
          data-rundown-row
        >
          <p class="font-heading text-lg font-bold">Baris {{ i + 1 }}</p>
          <BaseField
            v-model="row.time_label"
            :label="`Waktu baris ${i + 1}`"
            hint="Contoh: 15.00 - 18.00 WIB"
            :maxlength="40"
            autocomplete="off"
            :error="errors[`items[${i}].time_label`]"
            @update:model-value="touched"
          />
          <BaseField
            v-model="row.title"
            :label="`Judul baris ${i + 1}`"
            :maxlength="120"
            autocomplete="off"
            :error="errors[`items[${i}].title`]"
            @update:model-value="touched"
          />
          <label class="flex min-h-11 cursor-pointer items-center gap-3">
            <input
              v-model="highlightKey"
              type="radio"
              :name="radioName"
              :value="row.key"
              class="size-6 shrink-0 accent-fg"
              @change="touched"
            />
            Jadikan highlight
          </label>
          <div class="flex flex-wrap gap-2">
            <BaseButton variant="outline" :disabled="i === 0" @click="move(i, -1)">
              Naik <span class="sr-only">baris {{ i + 1 }}</span>
            </BaseButton>
            <BaseButton variant="outline" :disabled="i === rows.length - 1" @click="move(i, 1)">
              Turun <span class="sr-only">baris {{ i + 1 }}</span>
            </BaseButton>
            <BaseButton variant="text" @click="remove(i)">
              Hapus <span class="sr-only">baris {{ i + 1 }}</span>
            </BaseButton>
          </div>
        </div>
        <label v-if="rows.length > 0" class="flex min-h-11 cursor-pointer items-center gap-3">
          <input
            v-model="highlightKey"
            type="radio"
            :name="radioName"
            :value="-1"
            class="size-6 shrink-0 accent-fg"
            @change="touched"
          />
          Tanpa highlight
        </label>
      </fieldset>

      <div class="flex flex-col gap-1">
        <BaseButton
          variant="outline"
          class="sm:self-start"
          :disabled="rows.length >= RUNDOWN_MAX_ITEMS"
          @click="add"
        >
          Tambah baris
        </BaseButton>
        <p class="text-sm text-fg-muted">Paling banyak {{ RUNDOWN_MAX_ITEMS }} baris.</p>
      </div>

      <div role="status">
        <p v-if="formError" class="text-sm text-error">{{ formError }}</p>
        <p v-else-if="saved" class="text-sm text-ok">Rundown tersimpan.</p>
      </div>
      <BaseButton type="submit" class="sm:self-start" :loading="busy">Simpan rundown</BaseButton>
    </form>
  </BasePanel>
</template>
