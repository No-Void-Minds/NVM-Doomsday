<script setup lang="ts">
import { computed } from 'vue'

import { formatSlashDateWIB } from '@/lib/datetime'

const props = defineProps<{
  showAt: string | null
  // Baris kecil di bawah TOP SECRET. Surat: "INVITATION - 16/12/2026". Kartu akses: "KODE REGISTRASI".
  subtitle: string
  // Kartu akses lebih sempit dari surat, jadi huruf kop diperkecil supaya tetap satu baris.
  compact?: boolean
}>()

const shortDate = computed(() => formatSlashDateWIB(props.showAt, true) ?? 'TBA')
</script>

<template>
  <!-- Kop surat S.H.I.E.L.D. x NVM, dipakai surat undangan dan kartu akses supaya keduanya satu bahasa. -->
  <header lang="en" class="flex items-stretch gap-3">
    <!-- Lebar logo dibatasi 28px supaya PNG kecilnya tetap tajam. -->
    <div class="flex w-7 shrink-0 flex-col items-center gap-0.5 pt-1">
      <img src="/doomsday/letter/shield-letter.png" alt="S.H.I.E.L.D." class="w-7" />
      <span class="text-[11px] leading-none" aria-hidden="true">x</span>
      <img src="/doomsday/letter/nvm-letter.png" alt="No Void Minds" class="w-7" />
    </div>

    <div class="flex min-w-0 flex-1 flex-wrap border-l-2 border-ink">
      <!-- Tanpa min-w-0: kolom ini tidak boleh lebih sempit dari TOP SECRET, jadi kolom tanggal yang pindah baris. -->
      <div class="flex-1 px-3">
        <p class="text-[11px] leading-tight">SECURITY CLASSIFICATION</p>
        <!-- Spasi huruf menyempit di layar kecil supaya tetap satu baris, sebelum kop terpaksa dipecah. -->
        <p
          class="border-b-2 border-ink pb-0.5 leading-tight font-bold whitespace-nowrap text-classified"
          :class="
            compact
              ? 'text-lg tracking-[0.1em]'
              : 'text-[1.375rem] tracking-[0.08em] sm:text-[1.75rem] sm:tracking-[0.18em]'
          "
        >
          TOP SECRET
        </p>
        <p class="mt-1 text-[11px] leading-tight whitespace-nowrap">{{ subtitle }}</p>
      </div>
      <div class="border-l-2 border-ink px-3">
        <p class="text-[11px] leading-tight whitespace-nowrap">RE: EVENTS OF</p>
        <p
          class="border-b-2 border-ink pb-0.5 leading-tight whitespace-nowrap"
          :class="
            compact
              ? 'text-base tracking-[0.1em]'
              : 'text-xl tracking-[0.08em] sm:text-2xl sm:tracking-[0.18em]'
          "
        >
          {{ shortDate }}
        </p>
      </div>
    </div>
  </header>
</template>
