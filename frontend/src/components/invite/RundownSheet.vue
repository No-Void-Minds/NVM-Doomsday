<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'

import { api } from '@/api/client'
import type { EventInfo, RundownBatch } from '@/api/types'
import { formatDateSpanWIB, formatScheduleWIB, formatTimeWIB } from '@/lib/datetime'

const props = defineProps<{ event: EventInfo }>()

// Gagal dimuat cukup berarti baris batch tidak tampil. Jadwal acara tetap dari /api/event.
const batches = shallowRef<RundownBatch[]>([])
onMounted(async () => {
  const res = await api.rundown()
  if (res.ok) {
    batches.value = res.data.batches
  }
})

interface Row {
  key: string
  at: string
  time: string
  title: string
  // Hanya batch: closed jadi "Selesai", open jadi "Sedang buka". Teks, bukan hanya warna.
  state?: RundownBatch['state']
}

const rows = computed<Row[]>(() => {
  const out: Row[] = batches.value.flatMap((b) => {
    const time = formatDateSpanWIB(b.opens_at, b.closes_at)
    return time
      ? [
          {
            key: `batch-${b.name}`,
            at: b.opens_at,
            time,
            title: `Konfirmasi undangan ${b.name}, sampai ${formatTimeWIB(b.closes_at)}`,
            state: b.state,
          },
        ]
      : []
  })
  const ev = props.event
  const exchange = formatScheduleWIB(ev.exchange_at, ev.exchange_until)
  if (exchange && ev.exchange_at) {
    out.push({
      key: 'exchange',
      at: ev.exchange_at,
      time: exchange,
      title: 'Tukar tiket dan ambil sample',
    })
  }
  const show = formatScheduleWIB(ev.show_at, ev.show_until)
  if (show && ev.show_at) {
    out.push({ key: 'show', at: ev.show_at, time: show, title: 'Watch Party & Fashion Showcase' })
  }
  return out.sort((a, b) => Date.parse(a.at) - Date.parse(b.at))
})
</script>

<template>
  <section
    v-if="rows.length > 0"
    aria-labelledby="rundown-title"
    class="mx-auto w-full max-w-[24.5rem] overflow-hidden rounded-card sm:max-w-none bg-letter-paper px-5 pt-6 pb-7 text-invite-forest shadow-paper sm:rounded-card-lg sm:px-7"
  >
    <h2 id="rundown-title" class="text-center text-xl font-bold tracking-wide uppercase">
      Rundown
    </h2>
    <!-- Di HP waktu di atas kegiatan. Mulai 640px kartu selebar kolom halaman, waktu di kiri dan kegiatan di
         kanan. -->
    <ol class="mx-1 mt-5 flex flex-col gap-2.5">
      <li
        v-for="row in rows"
        :key="row.key"
        :data-state="row.state"
        class="grid gap-1 border-y border-invite-forest py-3 sm:grid-cols-[11rem_minmax(0,1fr)] sm:gap-4"
      >
        <p class="text-sm font-medium" :class="row.state === 'closed' && 'text-card-soon'">
          {{ row.time }}
        </p>
        <p :class="row.state === 'closed' ? 'text-card-soon' : 'text-card-value'">
          {{ row.title }}
          <span
            v-if="row.state === 'closed'"
            class="ml-1 inline-block border border-card-soon px-1.5 text-xs font-medium tracking-wide uppercase"
            >Selesai</span
          >
          <span
            v-else-if="row.state === 'open'"
            class="ml-1 inline-block bg-invite-forest px-1.5 text-xs font-medium tracking-wide text-letter-paper uppercase"
            >Sedang buka</span
          >
        </p>
      </li>
    </ol>
  </section>
</template>
