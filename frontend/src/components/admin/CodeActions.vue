<script setup lang="ts">
import { ref } from 'vue'

import { api } from '@/api/client'
import type { AdminRegistration } from '@/api/types'
import BaseButton from '@/components/BaseButton.vue'
import { copyText } from '@/lib/clipboard'

const props = defineProps<{ reg: AdminRegistration }>()
const emit = defineEmits<{ released: [at: string | null] }>()

const busy = ref(false)
const note = ref<{ ok: boolean; text: string } | null>(null)

// Membuka kode berarti siapa pun yang tahu email dan username pendaftar bisa melihatnya, jadi selalu dikonfirmasi.
async function setReleased(released: boolean) {
  const { code, full_name: name } = props.reg
  const question = released
    ? `Tampilkan kode ${code} ke ${name}? Pendaftar bisa melihatnya lewat cek kartu akses.`
    : `Sembunyikan lagi kode ${code} dari ${name}?`
  if (!window.confirm(question)) return
  busy.value = true
  const res = await api.adminSetCodeReleased(props.reg.id, released)
  busy.value = false
  if (res.ok) {
    note.value = null
    emit('released', released ? new Date().toISOString() : null)
  } else {
    note.value = { ok: false, text: res.error.message }
  }
}

async function copy() {
  note.value = (await copyText(props.reg.code))
    ? { ok: true, text: 'Kode disalin.' }
    : { ok: false, text: 'Gagal menyalin. Salin kode secara manual.' }
}
</script>

<template>
  <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
    <template v-if="reg.code_released_at">
      <span class="text-sm text-ok">Kode sudah dibuka</span>
      <BaseButton variant="text" :loading="busy" @click="setReleased(false)">
        Sembunyikan lagi<span class="sr-only"> kode {{ reg.code }}</span>
      </BaseButton>
    </template>
    <BaseButton v-else variant="outline" :loading="busy" @click="setReleased(true)">
      Tampilkan kode ke pendaftar<span class="sr-only"> {{ reg.code }}</span>
    </BaseButton>
    <BaseButton variant="text" @click="copy">
      Salin kode<span class="sr-only"> {{ reg.code }}</span>
    </BaseButton>
    <p role="status" class="w-full text-sm">
      <span v-if="note" :class="note.ok ? 'text-ok' : 'text-error'">{{ note.text }}</span>
    </p>
  </div>
</template>
