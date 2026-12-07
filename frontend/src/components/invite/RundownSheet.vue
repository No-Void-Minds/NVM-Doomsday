<script setup lang="ts">
import { computed } from 'vue'

import type { EventInfo } from '@/api/types'
import { RUNDOWN } from '@/content/rundown'
import { formatTimeWIB } from '@/lib/datetime'

const props = defineProps<{ event: EventInfo }>()

// Hanya jadwal acara. Jadwal konfirmasi tidak ditampilkan, supaya pengunjung tidak melihat batch lain.
// Fashion Showcase ikut tampil kalau jam acara sudah diisi, karena acaranya di malam yang sama.
const rows = computed(() => {
  const exchange = formatTimeWIB(props.event.exchange_at)
  const show = formatTimeWIB(props.event.show_at)
  return [
    exchange && { key: 'exchange', time: exchange, ...RUNDOWN.exchange },
    show && { key: 'fashion', ...RUNDOWN.fashion },
    show && { key: 'show', time: show, ...RUNDOWN.show },
  ].filter((r) => !!r)
})
</script>

<template>
  <section v-if="rows.length > 0" aria-labelledby="rundown-title" class="flex flex-col gap-4">
    <h2 id="rundown-title" lang="en" class="caps-lg text-center text-xl font-normal">Rundown</h2>
    <!-- Garis waktu langsung di latar gelap, beda dari kartu acara. Garis #a4a4a4 dan titik #e8ebef di atas
         3:1, teks abu 4.55:1, di ujung gradasi yang paling hijau. -->
    <ol class="relative ml-1.5 flex flex-col gap-6 border-l border-invite-hint py-1">
      <li
        v-for="row in rows"
        :key="row.key"
        class="relative grid gap-1 pl-6 sm:grid-cols-[17.5rem_minmax(0,1fr)] sm:gap-4"
      >
        <span
          aria-hidden="true"
          class="absolute top-1.5 -left-[5px] size-[9px] rounded-full bg-fg"
        />
        <p class="caps text-sm text-balance text-invite-hint">{{ row.time }}</p>
        <!-- Acara utama jadi sorotan hijau. Di ujung gradasi #194137 hanya 3.28:1, jadi wajib 24px tebal. -->
        <p
          class="caps-lg font-bold"
          :class="row.key === 'show' ? 'text-2xl leading-tight text-accent' : 'text-fg'"
        >
          {{ row.title }}
        </p>
        <!-- Kalimat lengkap, jadi tetap huruf biasa. Kolom kedua di layar lebar, di bawah judul. -->
        <p class="text-sm text-invite-hint sm:col-start-2">{{ row.description }}</p>
      </li>
    </ol>
  </section>
</template>
