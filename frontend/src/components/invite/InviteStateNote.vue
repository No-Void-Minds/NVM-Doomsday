<script setup lang="ts">
import { useTemplateRef } from 'vue'

import type { StateText } from '@/lib/inviteStatus'

// Teks keadaan undangan yang tidak terbuka, dipakai di bawah amplop dan di halaman undangan.
defineProps<{ text: StateText }>()
const emit = defineEmits<{ lookup: [] }>()

// Fokus dipindah ke sini saat amplop yang diketuk ternyata sudah tutup, supaya pembaca layar membacanya.
const root = useTemplateRef<HTMLElement>('root')
defineExpose({ focus: () => root.value?.focus() })
</script>

<template>
  <div class="flex flex-col items-center gap-1 text-center">
    <div ref="root" tabindex="-1" class="focus-visible:outline-none">
      <p lang="en" class="text-base text-fg">{{ text.en }}</p>
      <!-- invite-hint di atas invite-forest, ujung gradasi paling terang: 4,54:1. -->
      <p class="text-sm text-invite-hint">{{ text.id }}</p>
    </div>
    <button
      v-if="text.lookup"
      type="button"
      class="mt-2 min-h-11 px-2 text-sm font-medium text-fg underline underline-offset-4 hover:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
      @click="emit('lookup')"
    >
      Sudah konfirmasi? Lihat kartu saya
    </button>
  </div>
</template>
