<script setup lang="ts">
import { computed } from 'vue'

import type { EventInfo } from '@/api/types'
import { formatDateWIB, formatTimeRangeWIB } from '@/lib/datetime'

const props = defineProps<{ event: EventInfo }>()

// Null berarti belum diisi admin dan ditampilkan sebagai "SOON". Studio tetap ada di data dan CLI, tapi tidak
// ditampilkan di kartu. Catatan acara bukan baris tabel, tapi footnote di bawah kartu.
const rows = computed(() => [
  { label: 'Lokasi', value: props.event.cinema_name },
  { label: 'Alamat', value: props.event.address, map: props.event.map_url },
  { label: 'Tanggal', value: formatDateWIB(props.event.show_at) },
  { label: 'Waktu', value: formatTimeRangeWIB(props.event.show_at, props.event.show_until) },
  {
    label: 'Ticket Exchange',
    value: formatTimeRangeWIB(props.event.exchange_at, props.event.exchange_until),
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
      <!-- Satu-satunya sorotan hijau di kartu. Hijau versi kertas, karena accent biasa hanya 2.57:1 di #dedede. -->
      <span
        lang="en"
        class="caps-lg mx-auto mt-4 block max-w-[45ch] text-center text-xl leading-tight font-bold text-accent-on-paper sm:text-[1.375rem]"
      >
        Watch Party &amp; Fashion Showcase
      </span>
    </h2>

    <!-- Satu garis per pemisah: tiap baris bergaris atas, baris terakhir juga bergaris bawah. -->
    <dl class="mx-1 mt-7 flex flex-col">
      <div
        v-for="row in rows"
        :key="row.label"
        class="grid grid-cols-[minmax(0,1fr)_minmax(0,1.15fr)] gap-4 border-t border-invite-forest py-3.5 last:border-b"
      >
        <!-- Tetap tabel label-nilai rata kiri: alamat dan jadwal panjang lebih mudah dibaca rata kiri. -->
        <dt class="caps text-sm leading-6 font-bold">{{ row.label }}</dt>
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
    <!-- card-value 4,59:1 di kertas #dedede, cukup untuk teks kecil. -->
    <p v-if="event.event_note" class="mx-1 mt-4 text-sm break-words text-card-value">
      *{{ event.event_note }}
    </p>
  </article>
</template>
