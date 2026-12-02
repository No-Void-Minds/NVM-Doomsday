<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'

import { createAutoplay, type Autoplay } from '@/lib/carousel'
import { usePrefersReducedMotion } from '@/lib/motion'

const alts = [
  'Tiga model memakai kaos koleksi Doomsday di set markas berasap hijau',
  'Detail kaos Long Live Latveria dengan kalung dog tag',
  'Model perempuan memakai kaos Doomsday dan rok hitam',
  'Model laki-laki memakai kaos Doctor Doom dan celana kargo',
  'Poster Marvel Studios Doomsday T-Shirt Collection',
  'Empat model berpose bersama memakai kaos koleksi Doomsday',
  'Tiga model, salah satunya memakai kaos Latveria Is Mine',
  'Poster Latest Drop Doomsday T-Shirt Vol 3 dengan enam desain kaos',
  'Dua model memakai kaos koleksi Doomsday',
]
const photos = alts.map((alt, i) => {
  const base = `/media/photoshoot/photoshoot-${String(i + 1).padStart(2, '0')}`
  return { alt, src: `${base}.webp`, srcset: `${base}-640.webp 640w, ${base}.webp 1080w` }
})
// Sama dengan lebar kolom di App.vue: 35rem dikurangi gutter 2rem.
const SIZES = '(min-width: 560px) 528px, calc(100vw - 2rem)'

const reduced = usePrefersReducedMotion().value
const active = ref(0)
const paused = ref(false)
// Dibacakan pembaca layar hanya saat pengunjung sendiri yang memindah foto, bukan saat autoplay,
// supaya tidak berbicara terus tiap 5 detik.
const announce = ref('')
const say = () => (announce.value = `Foto ${auto.index() + 1} dari ${photos.length}`)
function go(step: 'prev' | 'next' | number) {
  if (step === 'prev') {
    auto.prev()
  } else if (step === 'next') {
    auto.next()
  } else {
    auto.goTo(step)
  }
  say()
}
const root = useTemplateRef<HTMLElement>('root')
const track = useTemplateRef<HTMLElement>('track')

function scrollToIndex(i: number) {
  const el = track.value
  el?.scrollTo({ left: i * el.clientWidth, behavior: reduced ? 'instant' : 'smooth' })
}

// Dibuat di setup supaya tombol bulatan sudah bisa dipakai sebelum onMounted.
const auto: Autoplay = createAutoplay({
  count: photos.length,
  interval: 5000,
  enabled: !reduced,
  onChange: (i) => {
    active.value = i
    scrollToIndex(i)
  },
})

// Indeks dari posisi geser, dihitung setelah scroll berhenti sebentar supaya tidak melawan jari.
let settle: ReturnType<typeof setTimeout> | undefined
function onScroll() {
  clearTimeout(settle)
  settle = setTimeout(() => {
    const el = track.value
    if (!el || el.clientWidth === 0) {
      return
    }
    const i = Math.round(el.scrollLeft / el.clientWidth)
    if (i !== auto.index()) {
      auto.sync(i)
      active.value = i
      say()
    }
  }, 120)
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
    e.preventDefault()
    go(e.key === 'ArrowRight' ? 'next' : 'prev')
  }
}

// Hanya fokus keyboard yang menahan autoplay. Klik bulatan dengan mouse tidak membuat fokus terlihat,
// jadi autoplay tetap jalan setelahnya.
function onFocusIn(e: FocusEvent) {
  if ((e.target as HTMLElement).matches(':focus-visible')) {
    auto.hold('focus')
  }
}
function onFocusOut(e: FocusEvent) {
  if (!root.value?.contains(e.relatedTarget as Node | null)) {
    auto.release('focus')
  }
}

function togglePause() {
  paused.value = !paused.value
  auto.setPaused(paused.value)
}

const onVisibility = () => (document.hidden ? auto.hold('hidden') : auto.release('hidden'))
let observer: IntersectionObserver | null = null

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibility)
  if (typeof IntersectionObserver !== 'undefined' && root.value) {
    observer = new IntersectionObserver(([entry]) =>
      entry?.isIntersecting ? auto.release('offscreen') : auto.hold('offscreen'),
    )
    observer.observe(root.value)
  }
})

onBeforeUnmount(() => {
  auto.stop()
  clearTimeout(settle)
  observer?.disconnect()
  document.removeEventListener('visibilitychange', onVisibility)
})
</script>

<template>
  <section
    ref="root"
    aria-roledescription="carousel"
    aria-label="Foto photoshoot koleksi Doomsday"
    @keydown="onKey"
    @mouseenter="auto.hold('hover')"
    @mouseleave="auto.release('hover')"
    @focusin="onFocusIn"
    @focusout="onFocusOut"
    @touchstart.passive="auto.hold('touch')"
    @touchend="auto.release('touch')"
    @touchcancel="auto.release('touch')"
  >
    <!-- Geser dengan jari dan trackpad lewat scroll-snap bawaan browser. tabindex supaya area geser bisa
         difokus dan panah kiri kanan bekerja dari keyboard. -->
    <div
      ref="track"
      tabindex="0"
      class="carousel-track flex snap-x snap-mandatory overflow-x-auto overscroll-x-contain rounded-xl focus-visible:outline-offset-4"
      @scroll.passive="onScroll"
      @wheel.passive="auto.restart()"
    >
      <div
        v-for="(p, i) in photos"
        :key="p.src"
        role="group"
        aria-roledescription="slide"
        :aria-label="`Foto ${i + 1} dari ${photos.length}`"
        class="w-full shrink-0 snap-center snap-always"
      >
        <img
          :src="p.src"
          :srcset="p.srcset"
          :sizes="SIZES"
          :alt="p.alt"
          width="1080"
          height="1350"
          :loading="i === 0 ? 'eager' : 'lazy'"
          decoding="async"
          class="aspect-[4/5] w-full object-cover"
        />
      </div>
    </div>

    <p class="sr-only" aria-live="polite">{{ announce }}</p>

    <!-- Selebar kolom termasuk gutter, supaya mulai 440px sembilan bulatan 44px dan tombol jeda (440px) muat.
         Di bawah 440px bulatan hanya penanda posisi, navigasinya lewat tombol sebelumnya dan berikutnya. -->
    <div class="-mx-4 mt-2 flex items-center">
      <button
        type="button"
        aria-label="Foto sebelumnya"
        class="flex size-11 shrink-0 items-center justify-center text-fg hover:text-muted min-[440px]:hidden"
        @click="go('prev')"
      >
        <svg class="size-4" viewBox="0 0 16 16" fill="none" aria-hidden="true">
          <path
            d="M10 3 5 8l5 5"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
      </button>

      <div aria-hidden="true" class="flex flex-1 justify-center gap-2 min-[440px]:hidden">
        <span
          v-for="(p, i) in photos"
          :key="p.src"
          class="size-2 rounded-full border border-fg transition-colors"
          :class="active === i ? 'bg-fg' : 'bg-transparent'"
        />
      </div>

      <div class="hidden flex-1 justify-center min-[440px]:flex">
        <button
          v-for="(p, i) in photos"
          :key="p.src"
          type="button"
          :aria-label="`Foto ${i + 1} dari ${photos.length}`"
          :aria-current="active === i ? 'true' : undefined"
          class="flex size-11 items-center justify-center"
          @click="go(i)"
        >
          <span
            aria-hidden="true"
            class="size-2 rounded-full border border-fg transition-colors"
            :class="active === i ? 'bg-fg' : 'bg-transparent'"
          />
        </button>
      </div>

      <button
        type="button"
        aria-label="Foto berikutnya"
        class="flex size-11 shrink-0 items-center justify-center text-fg hover:text-muted min-[440px]:hidden"
        @click="go('next')"
      >
        <svg class="size-4" viewBox="0 0 16 16" fill="none" aria-hidden="true">
          <path
            d="m6 3 5 5-5 5"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
      </button>
      <!-- WCAG 2.2.2: gerak otomatis lebih dari 5 detik wajib bisa dihentikan pengguna. -->
      <button
        v-if="!reduced"
        type="button"
        :aria-label="paused ? 'Putar slide' : 'Jeda slide'"
        :aria-pressed="paused"
        class="flex size-11 shrink-0 items-center justify-center text-fg hover:text-muted"
        @click="togglePause"
      >
        <svg v-if="paused" class="size-4" viewBox="0 0 16 16" aria-hidden="true">
          <path d="M4.5 2.5v11l9-5.5-9-5.5Z" fill="currentColor" />
        </svg>
        <svg v-else class="size-4" viewBox="0 0 16 16" aria-hidden="true">
          <path d="M4 2.5h2.5v11H4zM9.5 2.5H12v11H9.5z" fill="currentColor" />
        </svg>
      </button>
    </div>
  </section>
</template>

<style scoped>
/* Bilah gulir disembunyikan: posisi foto sudah ditunjukkan bulatan di bawahnya. */
.carousel-track {
  scrollbar-width: none;
}

.carousel-track::-webkit-scrollbar {
  display: none;
}
</style>
