<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'

import { api } from '@/api/client'
import type { RundownItem } from '@/api/types'
import BaseSkeleton from '@/components/BaseSkeleton.vue'

// Rundown diubah admin dan diambil dari /api/event-rundown, yang hanya berisi baris rundown. Gagal dimuat atau
// kosong: bagian ini tidak tampil, karena halaman undangan tetap lengkap tanpanya.
type State = { kind: 'loading' } | { kind: 'ready'; items: RundownItem[] } | { kind: 'error' }

const state = shallowRef<State>({ kind: 'loading' })
const items = computed(() => (state.value.kind === 'ready' ? state.value.items : []))

onMounted(async () => {
  const res = await api.getRundown()
  state.value = res.ok ? { kind: 'ready', items: res.data.items } : { kind: 'error' }
})
</script>

<template>
  <section
    v-if="state.kind === 'loading' || items.length > 0"
    aria-labelledby="rundown-title"
    :aria-busy="state.kind === 'loading'"
    class="flex flex-col gap-4"
  >
    <h2 id="rundown-title" lang="en" class="caps-lg text-center text-xl font-normal">Rundown</h2>
    <div v-if="state.kind === 'loading'" class="flex flex-col gap-3">
      <span class="sr-only">Memuat rundown...</span>
      <BaseSkeleton class="h-6 w-full" />
      <BaseSkeleton class="h-6 w-full" />
    </div>
    <!-- Garis waktu langsung di latar gelap, beda dari kartu acara. Garis #a4a4a4 dan titik #e8ebef di atas
         3:1, teks abu 4.55:1, di ujung gradasi yang paling hijau. Isi dari admin dirender sebagai teks biasa. -->
    <ol v-else class="relative ml-1.5 flex flex-col gap-6 border-l border-invite-hint py-1">
      <li
        v-for="(row, i) in items"
        :key="i"
        class="relative grid gap-1 pl-6 sm:grid-cols-[17.5rem_minmax(0,1fr)] sm:gap-4"
      >
        <span
          aria-hidden="true"
          class="absolute top-1.5 -left-[5px] size-[9px] rounded-full bg-fg"
        />
        <p class="caps text-sm text-balance text-invite-hint">{{ row.time_label }}</p>
        <!-- Baris highlight jadi sorotan hijau. Di ujung gradasi #194137 hanya 3.28:1, jadi wajib 24px tebal. -->
        <p
          class="caps-lg font-bold break-words"
          :class="row.highlight ? 'text-2xl leading-tight text-accent' : 'text-fg'"
        >
          {{ row.title }}
        </p>
      </li>
    </ol>
  </section>
</template>
