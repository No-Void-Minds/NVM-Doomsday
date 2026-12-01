<script setup lang="ts">
import { computed } from 'vue'

import type { EventInfo } from '@/api/types'
import { formatDateWIB, formatTimeWIB } from '@/lib/datetime'

const props = defineProps<{ event: EventInfo }>()

// "Jumat, 18 Desember 2026, 17.00 WIB". Null kalau jadwal belum diisi admin.
function dateTime(iso: string | null): string | null {
  const date = formatDateWIB(iso)
  const time = formatTimeWIB(iso)
  return date && time ? `${date}, ${time}` : null
}

// Null berarti belum diisi admin dan ditampilkan sebagai "SOON".
const rows = computed(() => [
  { label: 'Bioskop', value: props.event.cinema_name },
  { label: 'Alamat', value: props.event.address, map: props.event.map_url },
  { label: 'Studio', value: props.event.studio },
  { label: 'Tanggal', value: formatDateWIB(props.event.show_at) },
  { label: 'Jam Kumpul', value: formatTimeWIB(props.event.gather_at) },
  { label: 'Jam Tayang', value: formatTimeWIB(props.event.show_at) },
  { label: 'Jadwal Tukar Kartu', value: dateTime(props.event.exchange_at) },
  { label: 'Kapasitas Kursi', value: `${props.event.capacity} Kursi` },
])
</script>

<template>
  <article
    class="mx-auto w-full max-w-[24.5rem] bg-letter-paper px-5 pt-6 pb-8 text-invite-forest shadow-paper sm:px-7"
  >
    <h2>
      <span class="block text-xl font-normal">Watch Party:</span>
      <img
        src="/doomsday/invite/avengers-doomsday-logo.png"
        alt="Avengers: Doomsday"
        width="935"
        height="526"
        class="mx-auto mt-4 w-[78%]"
      />
    </h2>

    <!-- Tiap baris bergaris atas dan bawah dengan jarak kecil, jadi pemisahnya terlihat ganda seperti desain. -->
    <dl class="mt-8 flex flex-col gap-2.5">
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
