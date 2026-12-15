<script setup lang="ts">
import { onMounted, ref } from 'vue'

import AnimImage from '@/components/AnimImage.vue'
import HeroVideo from '@/components/HeroVideo.vue'
import PhotoCarousel from '@/components/PhotoCarousel.vue'
import RetailReleases from '@/components/RetailReleases.vue'
import RundownPanel from '@/components/RundownPanel.vue'
import { fetchCatalog, type Catalog } from '@/lib/catalog'

const catalog = ref<Catalog | null>(null)
const failed = ref(false)
const loading = ref(true)

async function load() {
  loading.value = true
  failed.value = false
  try {
    catalog.value = await fetchCatalog()
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <main>
    <h1 class="sr-only">No Void Minds x Avengers: Doomsday</h1>

    <HeroVideo />

    <div
      class="relative z-10 mx-auto -mt-28 flex max-w-[35rem] flex-col items-center gap-5 px-6 text-center text-[0.95rem] text-muted sm:-mt-40"
    >
      <!-- Logo resmi berlisensi: tampil apa adanya, tanpa animasi, filter, atau bayangan. Keterbacaan di atas
           video diurus pudar transparan di bawah hero (mask), bukan efek di logonya. -->
      <img
        src="/media/avengers-doomsday-logo.png"
        alt="Avengers: Doomsday"
        width="935"
        height="526"
        fetchpriority="high"
        class="mb-2 h-auto w-[62%]"
      />
      <!-- Paragraf di bawah lebih dari 3 baris, jadi tetap huruf biasa. Lebar 45ch supaya barisnya pendek. -->
      <p class="max-w-[45ch]">
        The world is changing. The stakes have never been higher. And when everything comes down to
        one final stand, legends will rise.
      </p>
      <p class="max-w-[45ch]">
        Step into the world of <strong class="font-bold text-fg">AVENGERS: DOOMSDAY</strong>, an
        officially licensed collection inspired by one of Marvel's most anticipated chapters.
      </p>
      <p class="max-w-[45ch]">
        Made for those who stand with Earth's Mightiest Heroes, and for those who know that every
        legend has a story worth keeping.
      </p>
      <p
        class="caps-lg mt-6 max-w-[16ch] text-[1.75rem] leading-tight font-bold text-accent sm:text-[2.25rem]"
      >
        THE FUTURE IS IN YOUR HANDS.
      </p>
    </div>

    <!-- Selebar kolom teks, juga di desktop: foto 4:5 selebar layar terlalu tinggi. -->
    <div class="mx-auto mt-16 max-w-[35rem] px-4">
      <PhotoCarousel />
    </div>

    <template v-if="catalog">
      <div class="mx-auto mt-12 max-w-[35rem] px-4">
        <RundownPanel :items="catalog.rundown" />
      </div>

      <div class="mt-16">
        <RetailReleases :products="catalog.products" />
      </div>
    </template>
    <p v-else-if="loading" aria-busy="true" class="mt-16 text-center text-sm text-muted">
      Loading collection...
    </p>
    <div v-else-if="failed" role="alert" class="mx-auto mt-16 max-w-[35rem] px-4 text-center">
      <p class="text-fg">We couldn't load the collection.</p>
      <button
        type="button"
        class="mt-5 min-h-11 rounded-full border border-edge px-7 text-sm font-medium tracking-wide hover:bg-panel active:bg-retail"
        @click="load"
      >
        Try again
      </button>
    </div>
  </main>

  <footer class="flex justify-center px-4 pt-20 pb-12">
    <AnimImage name="logo-nvm" alt="No Void Minds" :width="360" :height="143" class="w-20" />
  </footer>
</template>
