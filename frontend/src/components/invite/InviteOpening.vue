<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

import BaseStamp from '@/components/BaseStamp.vue'

defineProps<{ recipient: string | null }>()
const emit = defineEmits<{ open: [] }>()

// Tutup terbuka (300 ms), kertas naik (400 ms), lalu semuanya memudar (250 ms).
const OPEN_DURATION_MS = 950

// Tanpa tombol terpisah, pengunjung perlu diberi tahu bahwa suratnya bisa diketuk. Dua kali saja,
// supaya tidak mengganggu yang sedang membaca.
const HINT_DELAY_MS = 1500
const HINT_DURATION_MS = 900
const HINT_GAP_MS = 2500
const HINT_RUNS = 2

const opening = ref(false)
const hinting = ref(false)
let hintTimers: number[] = []
let openTimer: number | undefined

function reducedMotion(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function runHint(left: number) {
  hinting.value = true
  hintTimers.push(
    window.setTimeout(() => {
      hinting.value = false
      if (left > 1) {
        hintTimers.push(window.setTimeout(() => runHint(left - 1), HINT_GAP_MS))
      }
    }, HINT_DURATION_MS),
  )
}

// Begitu pengunjung berinteraksi, petunjuk berhenti dan tidak pernah jalan lagi.
function stopHint() {
  hintTimers.forEach((t) => window.clearTimeout(t))
  hintTimers = []
  hinting.value = false
  window.removeEventListener('pointerdown', stopHint)
  window.removeEventListener('keydown', stopHint)
  window.removeEventListener('scroll', stopHint)
}

onMounted(() => {
  if (reducedMotion()) {
    return
  }
  window.addEventListener('pointerdown', stopHint)
  window.addEventListener('keydown', stopHint)
  window.addEventListener('scroll', stopHint, { passive: true })
  hintTimers.push(window.setTimeout(() => runHint(HINT_RUNS), HINT_DELAY_MS))
})

onBeforeUnmount(() => {
  stopHint()
  window.clearTimeout(openTimer)
})

function open() {
  if (opening.value) {
    return
  }
  stopHint()
  if (reducedMotion()) {
    emit('open')
    return
  }
  opening.value = true
  openTimer = window.setTimeout(() => emit('open'), OPEN_DURATION_MS)
}
</script>

<template>
  <main class="flex min-h-dvh flex-col justify-center px-4 py-10">
    <div class="mx-auto flex w-full max-w-md flex-col gap-8">
      <div>
        <h1 class="text-display">
          {{
            recipient ? `Ada surat panggilan untuk ${recipient}.` : 'Ada surat panggilan untukmu.'
          }}
        </h1>
        <p class="mt-4 text-fg-muted">
          Undangan nonton bareng Avengers: Doomsday. Terbuka untuk affiliator dan siapa saja yang
          menerima link ini.
        </p>
      </div>

      <div class="flex flex-col gap-4">
        <button
          type="button"
          class="group block w-full cursor-pointer rounded-paper transition-transform duration-150 active:scale-[0.98] focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-fg"
          @click="open"
          @focus="stopHint"
        >
          <span class="sr-only">Buka surat panggilan</span>
          <span
            class="block transition-[opacity,translate] duration-250 ease-in"
            :class="[
              opening ? 'opacity-0 delay-700' : 'group-hover:-translate-y-1',
              hinting && 'hint-lift',
            ]"
            aria-hidden="true"
          >
            <span class="block relative aspect-[3/2] w-full -rotate-2">
              <span class="block absolute inset-0 rounded-paper bg-paper shadow-paper" />

              <!-- Celah Void: kegelapan dari dalam surat yang terlihat di bibir amplop saat tutupnya terangkat. -->
              <span class="block absolute inset-x-4 top-0 h-[2px] bg-void/80" />

              <span class="block absolute inset-x-0 top-0 h-[55%] [perspective:800px]">
                <span
                  class="block h-full origin-top transition-transform duration-300 ease-out [filter:drop-shadow(0_1px_0_rgb(26_28_32/0.25))]"
                  :class="[
                    opening
                      ? '[transform:rotateX(180deg)]'
                      : 'group-hover:[transform:rotateX(20deg)]',
                    hinting && 'hint-flap',
                  ]"
                >
                  <span
                    class="block h-full bg-paper-shade [clip-path:polygon(0_0,100%_0,50%_100%)]"
                  />
                </span>
              </span>

              <span class="absolute inset-x-5 bottom-5 flex items-end justify-between gap-4">
                <span>
                  <span class="block font-mono text-xs uppercase tracking-[0.08em] text-ink-faded"
                    >Dari</span
                  >
                  <!-- Logo NVM putih dibalik jadi hitam di atas kertas, cara yang sama dengan tema Shopify mode terang. -->
                  <img src="/brand/nvm-logo.png" alt="" class="mt-1 h-6 w-auto invert" />
                </span>
                <BaseStamp>Panggilan</BaseStamp>
              </span>

              <!-- Kertas surat baru terlihat setelah tutupnya terbuka, lalu naik keluar dari amplop. -->
              <span
                class="block absolute inset-x-8 top-3 z-10 h-[70%] rounded-paper bg-paper p-4 text-left text-ink shadow-paper transition-[opacity,translate] delay-300 duration-400 ease-out"
                :class="opening ? '-translate-y-1/2 opacity-100' : 'opacity-0'"
              >
                <span class="block font-mono text-xs uppercase tracking-[0.08em] text-ink-faded">
                  Surat panggilan
                </span>
                <span
                  v-if="recipient"
                  class="block mt-2 break-words font-heading text-lg font-bold"
                >
                  {{ recipient }}
                </span>
              </span>
            </span>
          </span>
        </button>
        <p class="text-center text-fg-muted">Ketuk suratnya untuk membuka.</p>
      </div>
    </div>
  </main>
</template>

<style scoped>
/* Hanya transform dan opacity, supaya tetap ringan di HP. Gerak dikurangi tidak pernah sampai ke sini,
   karena petunjuk tidak dijadwalkan sama sekali. */
.hint-lift {
  animation: hint-lift 900ms ease-in-out;
}

.hint-flap {
  animation: hint-flap 900ms ease-in-out;
}

@keyframes hint-lift {
  40%,
  60% {
    translate: 0 -4px;
  }
}

@keyframes hint-flap {
  40%,
  60% {
    transform: rotateX(20deg);
  }
}
</style>
