<script setup lang="ts">
import { computed } from 'vue'

import type { EventInfo } from '@/api/types'
import { formatDateWIB, formatExchangeWIB, formatTimeRangeWIB } from '@/lib/datetime'

const props = defineProps<{ event: EventInfo }>()

// Null berarti belum diisi admin dan ditampilkan sebagai "SOON". Studio tetap ada di data dan CLI, tapi tidak
// ditampilkan di kartu.
const rows = computed(() => [
  { label: 'Lokasi', value: props.event.cinema_name },
  { label: 'Alamat', value: props.event.address, map: props.event.map_url },
  { label: 'Tanggal', value: formatDateWIB(props.event.show_at) },
  { label: 'Waktu', value: formatTimeRangeWIB(props.event.show_at, props.event.show_until) },
  {
    label: 'Jadwal Tukar Tiket',
    value: formatExchangeWIB(props.event.exchange_at, props.event.exchange_until),
  },
])
</script>

<template>
  <!-- overflow-hidden memotong isi di sudut melengkung. Garis baris diberi jarak dari tepi (mx), jadi tidak
       menabrak lengkungan. -->
  <article
    class="mx-auto w-full max-w-[24.5rem] overflow-hidden rounded-card bg-letter-paper px-5 pt-6 pb-8 text-invite-forest shadow-paper sm:rounded-card-lg sm:px-7"
  >
    <h2>
      <img
        src="/doomsday/invite/avengers-doomsday-logo.png"
        alt="Avengers: Doomsday"
        width="935"
        height="526"
        class="mx-auto w-[78%]"
      />
      <!-- Teks paling mencolok di kartu: kapital, DIN 700, lebih besar dari label baris. -->
      <span
        lang="en"
        class="mt-4 block text-center text-xl leading-tight font-bold tracking-wide uppercase sm:text-[1.375rem]"
      >
        Watch Party &amp; Fashion Showcase
      </span>
    </h2>

    <!-- Tiap baris bergaris atas dan bawah dengan jarak kecil, jadi pemisahnya terlihat ganda seperti desain. -->
    <dl class="mx-1 mt-7 flex flex-col gap-2.5">
      <div
        v-for="row in rows"
        :key="row.label"
        class="grid grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)] gap-4 border-y border-invite-forest py-3.5"
      >
        <dt class="font-medium">{{ row.label }}</dt>
        <dd class="min-w-0 break-words">
          <span v-if="row.value" class="text-card-value">{{ row.value }}</span>
          <span v-else lang="en" class="text-card-soon">SOON</span>
          <!-- Link peta hanya kalau admin mengisinya. Area ketuk dibuat 44px walau teksnya kecil. -->
          <a
            v-if="row.map"
            :href="row.map"
            target="_blank"
            rel="noopener noreferrer"
            class="-my-2 flex min-h-11 items-center text-sm text-invite-forest underline underline-offset-4 focus-visible:outline-ink active:text-card-value"
          >
            Lihat di Google Maps
            <span class="sr-only">(membuka tab baru)</span>
          </a>
        </dd>
      </div>
    </dl>
  </article>
</template>
