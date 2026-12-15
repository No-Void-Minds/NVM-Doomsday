<script lang="ts">
// Dibagi semua kartu: urutan kartu bersisi belakang, untuk jeda awal berbeda supaya tidak berganti serentak.
let backCards = 0
</script>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import type { Product } from '@/lib/catalog'
import { usePrefersReducedMotion } from '@/lib/motion'

// flat: tanpa bingkai dan latar sendiri, untuk kartu di dalam pita marquee yang sudah berlatar.
// priority: kartu yang terlihat di layar pertama, gambarnya tidak ditunda.
const props = defineProps<{ product: Product; flat?: boolean; priority?: boolean }>()

const SWAP_MS = 3000
const hasBack = computed(() => !!props.product.image_back)
// Mouse atau trackpad: sisi belakang lewat hover/fokus. Selain itu (layar sentuh): giliran otomatis.
const finePointer =
  typeof window !== 'undefined' &&
  !!window.matchMedia?.('(hover: hover) and (pointer: fine)').matches
const reduced = usePrefersReducedMotion()

const root = ref<HTMLElement>()
const flipped = ref(false)
const hovered = ref(false)
const focused = ref(false)
const back = computed(() => hasBack.value && (hovered.value || focused.value) !== flipped.value)

function onPointer(e: PointerEvent, on: boolean) {
  // Laptop layar sentuh: ketukan jari ikut memicu pointerenter, abaikan.
  if (!finePointer || e.pointerType === 'touch') return
  hovered.value = on
  // Klik saat hover membalik sisi; keluar kartu kembali ke depan.
  if (!on) flipped.value = false
}

function onFocus(e: FocusEvent) {
  if (!finePointer) return
  try {
    focused.value = (e.target as Element).matches(':focus-visible')
  } catch {
    focused.value = false
  }
}

let timer: ReturnType<typeof setTimeout> | undefined
let visible = false
const firstDelay = SWAP_MS + ((hasBack.value ? backCards++ : 0) % 6) * 500

function stop() {
  clearTimeout(timer)
  timer = undefined
}

function schedule(delay: number) {
  stop()
  timer = setTimeout(() => {
    flipped.value = !flipped.value
    schedule(SWAP_MS)
  }, delay)
}

// Giliran otomatis hanya saat kartu terlihat dan gerak tidak dikurangi.
function sync(delay: number) {
  if (visible && !reduced.value) schedule(delay)
  else stop()
}

function swap() {
  flipped.value = !flipped.value
  // Setelah ketuk, giliran berikutnya dihitung ulang supaya sisi pilihan tidak langsung berganti.
  if (timer) schedule(SWAP_MS)
}

let observer: IntersectionObserver | undefined
onMounted(() => {
  if (!hasBack.value || finePointer || typeof IntersectionObserver === 'undefined' || !root.value)
    return
  observer = new IntersectionObserver(([entry]) => {
    visible = !!entry?.isIntersecting
    sync(firstDelay)
  })
  observer.observe(root.value)
})
watch(reduced, () => sync(SWAP_MS))
onBeforeUnmount(() => {
  observer?.disconnect()
  stop()
})
</script>

<template>
  <div
    ref="root"
    class="relative flex h-full flex-col overflow-hidden rounded-[1.25rem] text-center"
    :class="[
      !flat && 'border border-edge',
      !flat && 'bg-linear-to-b from-retail-top to-retail',
      product.has_link &&
        'transition-transform duration-150 hover:brightness-110 active:scale-[0.97] has-[a:focus-visible]:outline-2 has-[a:focus-visible]:outline-offset-4 has-[a:focus-visible]:outline-fg',
    ]"
    @pointerenter="onPointer($event, true)"
    @pointerleave="onPointer($event, false)"
    @focusin="onFocus"
    @focusout="focused = false"
  >
    <!-- Link membentang ke seluruh kartu lewat after:inset-0. Nama aksesibelnya teks kartu ditambah "di Shopee" atau
         "di TikTok Shop" (sr-only), bukan aria-label, supaya teks yang terlihat tetap bagian dari nama untuk kontrol suara.
         Kartu bersisi belakang: gambar jadi tombol di atas link, jadi ketuk gambar menukar sisi dan link tetap di teksnya. -->
    <!-- Sorotan radial dari warna muted di belakang kaos, supaya kaos hitam terpisah dari latar.
         Area gambar persegi selebar kartu; padding 9% membuat produk tampil 82% lebar area, di tengah. -->
    <!-- z-10 hanya untuk kartu bersisi belakang: tombol gambar di atas link yang membentang. -->
    <div :class="hasBack && 'relative z-10'">
      <component
        :is="hasBack ? 'button' : 'div'"
        :type="hasBack ? 'button' : undefined"
        class="relative aspect-square w-full bg-[radial-gradient(circle_at_50%_48%,color-mix(in_oklab,var(--color-muted)_16%,transparent)_0%,transparent_62%)]"
        :class="hasBack && 'cursor-pointer focus-visible:outline-offset-[-4px]'"
        @click="hasBack && swap()"
      >
        <img
          :src="product.image"
          :alt="hasBack && !back ? `${product.name} tampak depan` : ''"
          width="520"
          height="520"
          :loading="priority ? 'eager' : 'lazy'"
          decoding="async"
          class="absolute inset-0 size-full p-[9%] object-contain transition-opacity duration-[400ms] motion-reduce:transition-none"
          :class="back && 'opacity-0'"
        />
        <img
          v-if="hasBack"
          :src="product.image_back"
          :alt="back ? `${product.name} tampak belakang` : ''"
          width="520"
          height="520"
          loading="lazy"
          decoding="async"
          class="absolute inset-0 size-full p-[9%] object-contain transition-opacity duration-[400ms] motion-reduce:transition-none"
          :class="!back && 'opacity-0'"
        />
      </component>
      <!-- Penanda sisi di dalam padding bawah gambar, jadi tinggi kartu sama dengan kartu tanpa sisi belakang.
           Di luar tombol supaya "Depan Belakang" tidak ikut nama tombol. Titik aktif lebih lebar (pil). -->
      <span
        v-if="hasBack"
        aria-live="off"
        data-side-dots
        class="pointer-events-none absolute inset-x-0 bottom-[3%] flex items-center justify-center gap-1.5"
      >
        <span
          v-for="(label, i) in ['Depan', 'Belakang']"
          :key="label"
          :aria-current="back === (i === 1) || undefined"
          class="h-1.5 rounded-full transition-all duration-[400ms] motion-reduce:transition-none"
          :class="back === (i === 1) ? 'w-4 bg-fg' : 'w-1.5 bg-muted/60'"
          ><span class="sr-only">{{ label }}</span></span
        >
      </span>
    </div>
    <!-- Jarak bawah gambar ke nama sama dengan jarak atas, jadi padding atas teks (4px) pindah ke bawah. -->
    <component
      :is="product.has_link ? 'a' : 'span'"
      :href="product.has_link ? `/go/${product.slug}` : undefined"
      :target="product.has_link ? '_blank' : undefined"
      :rel="product.has_link ? 'noopener' : undefined"
      class="flex flex-1 flex-col items-center justify-start px-3 pb-5 leading-tight"
      :class="product.has_link && 'after:absolute after:inset-0 focus-visible:outline-none'"
    >
      <span class="text-sm font-bold">{{ product.name }}</span>
      <span v-if="product.variant" class="text-sm text-muted">{{ product.variant }}</span>
      <span v-if="product.has_link" class="sr-only">{{
        product.platform === 'tiktok' ? 'di TikTok Shop' : 'di Shopee'
      }}</span>
    </component>
    <svg
      v-if="product.has_link"
      aria-hidden="true"
      viewBox="0 0 16 16"
      class="pointer-events-none absolute top-3 right-3 z-10 size-4 text-fg"
      fill="none"
      stroke="currentColor"
      stroke-width="1.6"
      stroke-linecap="round"
      stroke-linejoin="round"
    >
      <path d="M6 3h7v7M13 3 4 12" />
    </svg>
  </div>
</template>
