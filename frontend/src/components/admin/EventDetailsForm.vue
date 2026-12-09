<script setup lang="ts">
import { onMounted, ref, useId } from 'vue'

import { api } from '@/api/client'
import type { ApiError, EventDetails } from '@/api/types'
import BaseButton from '@/components/BaseButton.vue'
import BaseField from '@/components/BaseField.vue'
import BasePanel from '@/components/BasePanel.vue'
import type { FieldErrors } from '@/lib/validation'

const emit = defineEmits<{ unauthorized: [message: string] }>()

const titleId = useId()
const form = ref<EventDetails>({
  cinema_name: '',
  address: '',
  map_url: '',
  date: '',
  show_at: '',
  show_until: '',
  exchange_at: '',
  exchange_until: '',
  event_note: '',
})
const loaded = ref(false)
const loadError = ref<string | null>(null)
const errors = ref<FieldErrors>({})
const formError = ref<string | null>(null)
const saved = ref(false)
const busy = ref(false)

function handleError(error: ApiError): string | null {
  if (error.code === 'unauthorized') {
    emit('unauthorized', error.message)
    return null
  }
  return error.message
}

async function load() {
  loadError.value = null
  const res = await api.adminEventDetails()
  if (res.ok) {
    form.value = res.data
    loaded.value = true
  } else {
    loadError.value = handleError(res.error)
  }
}

function touched() {
  saved.value = false
  formError.value = null
}

// Urutan jam, format, panjang, dan host Google Maps dicek server dengan aturan yang sama dengan CLI. Pesannya
// tampil di bawah isian masing-masing.
async function save() {
  touched()
  errors.value = {}
  busy.value = true
  const res = await api.adminEventDetailsSave(form.value)
  busy.value = false
  if (!res.ok) {
    formError.value = handleError(res.error)
    errors.value = Object.fromEntries(res.error.fields.map((f) => [f.field, f.message]))
    return
  }
  form.value = res.data
  saved.value = true
}

onMounted(load)
</script>

<template>
  <BasePanel :aria-labelledby="titleId">
    <h2 :id="titleId" class="text-2xl">Detail acara</h2>
    <p class="mt-2 text-fg-muted">
      Isi kartu acara di halaman undangan. Kosongkan isian untuk menampilkan SOON. Semua jam dalam
      WIB dan memakai tanggal yang sama.
    </p>

    <div v-if="!loaded" role="status" class="mt-6">
      <p v-if="loadError" class="text-sm text-error">{{ loadError }}</p>
      <p v-else class="text-fg-muted">Memuat detail acara...</p>
      <BaseButton v-if="loadError" variant="text" class="mt-2" @click="load">Coba lagi</BaseButton>
    </div>

    <form v-else class="mt-6 flex flex-col gap-4" novalidate @submit.prevent="save">
      <BaseField
        v-model="form.cinema_name"
        label="Lokasi"
        :maxlength="100"
        autocomplete="off"
        :error="errors.cinema_name"
        @update:model-value="touched"
      />
      <BaseField
        v-model="form.address"
        label="Alamat"
        :maxlength="300"
        autocomplete="off"
        :error="errors.address"
        @update:model-value="touched"
      />
      <BaseField
        v-model="form.map_url"
        type="url"
        label="Link Google Maps"
        hint="Contoh: https://maps.app.goo.gl/..."
        :maxlength="500"
        autocomplete="off"
        :error="errors.map_url"
        @update:model-value="touched"
      />
      <BaseField
        v-model="form.date"
        type="date"
        label="Tanggal"
        :error="errors.date"
        @update:model-value="touched"
      />
      <div class="grid gap-4 sm:grid-cols-2">
        <BaseField
          v-model="form.show_at"
          type="time"
          label="Waktu mulai"
          :error="errors.show_at"
          @update:model-value="touched"
        />
        <BaseField
          v-model="form.show_until"
          type="time"
          label="Waktu selesai"
          :error="errors.show_until"
          @update:model-value="touched"
        />
        <BaseField
          v-model="form.exchange_at"
          type="time"
          label="Ticket Exchange mulai"
          :error="errors.exchange_at"
          @update:model-value="touched"
        />
        <BaseField
          v-model="form.exchange_until"
          type="time"
          label="Ticket Exchange selesai"
          :error="errors.exchange_until"
          @update:model-value="touched"
        />
      </div>
      <BaseField
        v-model="form.event_note"
        label="Catatan"
        hint="Tampil kecil di bawah kartu acara dengan tanda *. Kosongkan untuk menyembunyikannya."
        :maxlength="160"
        autocomplete="off"
        :error="errors.event_note"
        @update:model-value="touched"
      />
      <div role="status">
        <p v-if="formError" class="text-sm text-error">{{ formError }}</p>
        <p v-else-if="saved" class="text-sm text-ok">Detail acara tersimpan.</p>
      </div>
      <BaseButton type="submit" class="sm:self-start" :loading="busy"
        >Simpan detail acara</BaseButton
      >
    </form>
  </BasePanel>
</template>
