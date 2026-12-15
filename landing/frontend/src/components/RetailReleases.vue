<script setup lang="ts">
import { computed, ref } from 'vue'

import AnimImage from '@/components/AnimImage.vue'
import ProductCard from '@/components/ProductCard.vue'
import type { Product } from '@/lib/catalog'
import { usePrefersReducedMotion } from '@/lib/motion'

const props = defineProps<{ products: Product[] }>()

// 40 detik untuk 7 kartu dulu. Durasi ikut jumlah kartu, supaya kecepatan per kartu tetap sama.
const SECONDS_PER_CARD = 40 / 7
const marqueeStyle = computed(() => ({
  animationDuration: `${(props.products.length * SECONDS_PER_CARD).toFixed(1)}s`,
}))
// Hanya 4 kartu pertama dimuat langsung, sisanya ditunda sampai mendekati layar.
const EAGER = 4

const reduced = usePrefersReducedMotion()
const expanded = ref(false)
// Di layar sentuh tidak ada hover, jadi marquee berhenti selama jari menempel.
const touching = ref(false)
</script>

<template>
  <!-- id produk: tujuan /go/{slug} saat link belum ada (fallbackPath di backend). -->
  <section id="produk" aria-labelledby="retail-title" class="scroll-mt-6">
    <h2 id="retail-title" class="mb-8 flex justify-center px-4">
      <AnimImage
        name="heading-retail-release"
        alt="Our Retail Release"
        :width="500"
        :height="60"
        class="w-[200px] lg:w-[250px]"
      />
    </h2>

    <div id="retail-list">
      <Transition
        mode="out-in"
        enter-active-class="transition-opacity duration-200"
        leave-active-class="transition-opacity duration-150"
        enter-from-class="opacity-0"
        leave-to-class="opacity-0"
      >
        <ul
          v-if="expanded"
          key="grid"
          data-view="grid"
          class="mx-auto flex max-w-[35rem] flex-wrap justify-center gap-4 px-4 min-[900px]:max-w-[52.5rem]"
        >
          <!-- Flex, bukan grid, supaya kartu terakhir yang ganjil otomatis berada di tengah. -->
          <li
            v-for="(p, i) in products"
            :key="p.slug"
            class="w-[calc(50%-0.5rem)] min-[900px]:w-[calc(33.333%-0.667rem)]"
          >
            <ProductCard :product="p" :priority="i < EAGER" />
          </li>
        </ul>

        <!-- Gerak dikurangi: tidak ada gerak otomatis sama sekali, pengunjung menggeser sendiri. -->
        <ul
          v-else-if="reduced"
          key="row"
          data-view="row"
          class="flex snap-x snap-mandatory gap-3 overflow-x-auto border-y border-edge bg-panel px-4 py-4"
        >
          <li v-for="(p, i) in products" :key="p.slug" class="w-40 shrink-0 snap-start">
            <ProductCard :product="p" flat :priority="i < EAGER" />
          </li>
        </ul>

        <!-- WCAG 2.2.2: gerak lebih dari 5 detik harus bisa dihentikan. Marquee berhenti saat disentuh,
             di-hover, atau ada fokus keyboard di dalamnya, dan View all menggantinya dengan grid diam. -->
        <div
          v-else
          key="marquee"
          data-view="marquee"
          class="marquee overflow-hidden border-y border-edge bg-panel py-4"
          :data-paused="touching || undefined"
          @touchstart.passive="touching = true"
          @touchend="touching = false"
          @touchcancel="touching = false"
        >
          <div class="marquee-track flex w-max" :style="marqueeStyle">
            <ul class="flex min-w-screen justify-around gap-3 px-1.5">
              <li v-for="(p, i) in products" :key="p.slug" class="w-40 shrink-0 lg:w-48">
                <ProductCard :product="p" flat :priority="i < EAGER" />
              </li>
            </ul>
            <!-- Salinan hanya untuk sambungan visual: disembunyikan dari pembaca layar dan tidak bisa difokus. -->
            <ul aria-hidden="true" inert class="flex min-w-screen justify-around gap-3 px-1.5">
              <li v-for="p in products" :key="p.slug" class="w-40 shrink-0 lg:w-48">
                <ProductCard :product="p" flat />
              </li>
            </ul>
          </div>
        </div>
      </Transition>
    </div>

    <div class="mt-8 flex justify-center px-4">
      <button
        type="button"
        aria-controls="retail-list"
        :aria-expanded="expanded"
        class="min-h-11 rounded-full border border-edge px-7 text-sm font-medium tracking-wide transition-colors hover:bg-panel active:bg-retail"
        @click="expanded = !expanded"
      >
        {{ expanded ? 'Show less' : 'View all' }}
      </button>
    </div>
  </section>
</template>

<style scoped>
.marquee-track {
  animation: marquee 40s linear infinite;
}

.marquee:hover .marquee-track,
.marquee:focus-within .marquee-track,
.marquee[data-paused] .marquee-track {
  animation-play-state: paused;
}
</style>
