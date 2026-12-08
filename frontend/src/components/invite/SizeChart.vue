<script setup lang="ts">
import { useTemplateRef } from 'vue'

const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const opener = useTemplateRef<HTMLButtonElement>('opener')

const rows = [
  { size: 'S', chest: 48, length: 65, sleeve: 21, height: 'di bawah 160' },
  { size: 'M', chest: 51, length: 68, sleeve: 22, height: '160 - 170' },
  { size: 'L', chest: 54, length: 71, sleeve: 23, height: '170 - 180' },
  { size: 'XL', chest: 57, length: 74, sleeve: 24, height: '180 - 190' },
  { size: 'XXL', chest: 60, length: 77, sleeve: 25, height: 'di atas 190' },
]
</script>

<template>
  <button
    ref="opener"
    type="button"
    class="flex min-h-11 items-center gap-1.5 px-1 text-sm underline underline-offset-4 hover:text-invite-hint focus-visible:outline-2 focus-visible:outline-fg"
    @click="dialog?.showModal()"
  >
    <svg class="size-4" viewBox="0 0 16 16" fill="none" aria-hidden="true">
      <path
        d="M1.5 10.5 10.5 1.5l4 4-9 9-4-4ZM4 8l1.5 1.5M6 6l2 2M8 4l1.5 1.5"
        stroke="currentColor"
        stroke-width="1.25"
        stroke-linejoin="round"
      />
    </svg>
    Size chart
  </button>

  <!-- Pola sama dengan dialog nama akun (UsernameHelp): showModal mengunci fokus dan Escape menutup, fokus kembali
       ke tombol pembuka lewat event close. Dialog sendiri adalah panel kertas: kepala dan Tutup tetap terlihat,
       hanya isi tengah yang digulir. Tinggi dan lebar memperhitungkan safe-area HP. open:flex, bukan flex, supaya
       dialog tertutup tetap tersembunyi. -->
  <dialog
    ref="dialog"
    aria-labelledby="size-chart-title"
    class="size-dialog m-auto max-h-[calc(100dvh-2rem-env(safe-area-inset-top)-env(safe-area-inset-bottom))] w-[min(calc(100vw-2rem-env(safe-area-inset-left)-env(safe-area-inset-right)),32rem)] max-w-none flex-col overflow-hidden bg-letter-paper p-0 text-invite-forest shadow-paper backdrop:bg-void/80 open:flex"
    @close="opener?.focus()"
  >
    <div class="relative shrink-0 px-5 pt-6 pb-3 sm:px-7">
      <button
        type="button"
        aria-label="Tutup"
        class="absolute top-1 right-1 flex size-11 items-center justify-center hover:text-card-value focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-invite-forest"
        @click="dialog?.close()"
      >
        <svg class="size-5" viewBox="0 0 20 20" fill="none" aria-hidden="true">
          <path
            d="M5 5l10 10M15 5 5 15"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
          />
        </svg>
      </button>

      <p class="text-sm text-card-value italic">
        <span lang="en" class="block">Size Guide</span>
        <span class="block">Panduan Ukuran</span>
      </p>
      <h2 id="size-chart-title" lang="en" class="mt-2 text-2xl font-medium">Regular T-Shirt</h2>
    </div>

    <div class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto px-5 pb-4 sm:px-7">
      <p class="text-sm">Semua ukuran dalam sentimeter (toleransi 1 sampai 2 cm).</p>

      <!-- Di layar sempit tabel digeser di dalam pembungkus ini, bukan halamannya. tabindex supaya pengguna
           keyboard bisa menggulirnya. -->
      <div
        tabindex="0"
        aria-label="Tabel ukuran, bisa digeser ke samping"
        class="mt-4 overflow-x-auto focus-visible:outline-2 focus-visible:outline-invite-forest"
      >
        <table class="w-full min-w-[17rem] border-collapse text-center text-sm tabular-nums">
          <caption class="sr-only">
            Panduan ukuran Regular T-Shirt dalam sentimeter
          </caption>
          <thead class="bg-ink text-fg">
            <tr>
              <th scope="col" class="px-2 py-2 font-medium">Ukuran</th>
              <th scope="col" class="px-2 py-2 font-medium">Lebar Badan</th>
              <th scope="col" class="px-2 py-2 font-medium">Panjang Badan</th>
              <th scope="col" class="px-2 py-2 font-medium">Panjang Lengan</th>
              <th scope="col" class="px-2 py-2 font-medium">Rekomendasi Tinggi</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in rows" :key="r.size" class="even:bg-invite-forest/10">
              <th scope="row" class="px-2 py-2 font-medium">{{ r.size }}</th>
              <td class="px-2 py-2">{{ r.chest }}</td>
              <td class="px-2 py-2">{{ r.length }}</td>
              <td class="px-2 py-2">{{ r.sleeve }}</td>
              <td class="px-2 py-2">{{ r.height }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <p class="mt-3 text-xs text-card-value italic">
        Rekomendasi berdasarkan tinggi badan dalam cm. Sesuaikan lagi dengan ukuran pasti di tabel.
      </p>
    </div>
    <div class="flex shrink-0 justify-center border-t border-current/15 py-1">
      <button
        type="button"
        class="min-h-11 px-6 text-base font-medium underline underline-offset-4 hover:text-card-value focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest"
        @click="dialog?.close()"
      >
        Tutup
      </button>
    </div>
  </dialog>
</template>

<style scoped>
/* Muncul sedikit membesar. Gerak dikurangi memendekkan durasinya lewat aturan global di main.css. */
.size-dialog[open] {
  animation: size-dialog-in 200ms ease-out;
}

@keyframes size-dialog-in {
  from {
    opacity: 0;
    scale: 0.96;
  }
}
</style>
