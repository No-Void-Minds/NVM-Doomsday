<script setup lang="ts">
import { onMounted, ref, useId } from 'vue'

import { api } from '@/api/client'
import BaseButton from '@/components/BaseButton.vue'
import BaseField from '@/components/BaseField.vue'
import BasePanel from '@/components/BasePanel.vue'
import { eventNoteProblem } from '@/lib/validation'

const emit = defineEmits<{ unauthorized: [message: string] }>()

const titleId = useId()
const note = ref('')
const error = ref<string | null>(null)
const saved = ref(false)
const busy = ref(false)

// Nilai awal dari endpoint publik /api/event, yang sudah berisi event_note.
onMounted(async () => {
  const res = await api.getEvent()
  if (res.ok) {
    note.value = res.data.event_note ?? ''
  }
})

async function save() {
  saved.value = false
  error.value = eventNoteProblem(note.value)
  if (error.value) {
    return
  }
  busy.value = true
  const res = await api.adminEventNoteSave(note.value)
  busy.value = false
  if (!res.ok) {
    if (res.error.code === 'unauthorized') {
      emit('unauthorized', res.error.message)
      return
    }
    error.value = res.error.fields[0]?.message ?? res.error.message
    return
  }
  note.value = res.data.event_note ?? ''
  saved.value = true
}
</script>

<template>
  <BasePanel :aria-labelledby="titleId">
    <h2 :id="titleId" class="text-2xl">Catatan acara</h2>
    <form class="mt-4 flex flex-col gap-4" novalidate @submit.prevent="save">
      <BaseField
        v-model="note"
        label="Bonus"
        hint="Tampil di kartu acara sebagai baris Bonus. Kosongkan untuk menyembunyikan barisnya."
        :maxlength="160"
        autocomplete="off"
        :error="error ?? undefined"
        @update:model-value="saved = false"
      />
      <p role="status" class="text-sm">
        <span v-if="saved" class="text-ok">Catatan tersimpan.</span>
      </p>
      <BaseButton type="submit" variant="outline" class="sm:self-start" :loading="busy">
        Simpan catatan
      </BaseButton>
    </form>
  </BasePanel>
</template>
