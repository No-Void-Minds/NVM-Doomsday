<script setup lang="ts">
import { useId, useTemplateRef } from 'vue'

import { OPEN_SIZES } from '@/api/types'
import SizeChart from '@/components/invite/SizeChart.vue'

// Pilihan size yang sama untuk pendaftar utama dan tiap tamu.
defineProps<{ hint?: string; error?: string }>()
const model = defineModel<string>({ required: true })

const name = useId()
const hintId = useId()
const errorId = useId()
const inputs = useTemplateRef<HTMLInputElement[]>('inputs')

defineExpose({ focus: () => inputs.value?.[0]?.focus() })
</script>

<template>
  <!-- Radio bawaan browser, supaya tombol panah langsung berpindah pilihan tanpa kode tambahan. -->
  <fieldset
    class="min-w-0"
    :aria-describedby="[hint && hintId, error && errorId].filter(Boolean).join(' ') || undefined"
  >
    <!-- Legend dan tombol Size chart berdampingan lewat float. Tombol di luar legend supaya tidak ikut
         menjadi nama grup radio, dan baris radio mulai di bawah keduanya (clear) supaya area ketuknya
         tidak bertumpuk. -->
    <legend class="float-left flex min-h-11 items-center text-sm font-medium">
      <span>Size Badan<span aria-hidden="true">*</span></span>
    </legend>
    <div class="float-right">
      <SizeChart />
    </div>
    <p v-if="hint" :id="hintId" class="clear-both pb-2 text-[13px] text-invite-hint">
      {{ hint }}
    </p>
    <div class="clear-both flex flex-wrap gap-2 pt-1">
      <label
        v-for="s in OPEN_SIZES"
        :key="s"
        class="relative flex min-h-11 min-w-14 cursor-pointer items-center justify-center rounded-full border px-4 transition-colors has-checked:bg-fg has-checked:text-void has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-fg"
        :class="error ? 'border-error' : 'border-fg/70'"
      >
        <input ref="inputs" v-model="model" type="radio" :name="name" :value="s" class="sr-only" />
        {{ s }}
      </label>
    </div>
    <p v-if="error" :id="errorId" class="mt-3 text-sm text-error">
      {{ error }}
    </p>
  </fieldset>
</template>
