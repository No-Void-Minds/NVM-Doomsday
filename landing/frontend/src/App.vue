<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

import AnimImage from '@/components/AnimImage.vue'
import HeroVideo from '@/components/HeroVideo.vue'
import PhotoCarousel from '@/components/PhotoCarousel.vue'
import ProductCard from '@/components/ProductCard.vue'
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

const limited = computed(
  () => catalog.value?.products.filter((p) => p.category === 'limited') ?? [],
)
const retail = computed(() => catalog.value?.products.filter((p) => p.category === 'retail') ?? [])
</script>

<template>
  <main>
    <h1 class="sr-only">No Void Minds x Avengers: Doomsday</h1>

    <HeroVideo />

    <div
      class="relative z-10 mx-auto -mt-28 flex max-w-[35rem] flex-col gap-5 px-6 text-[0.95rem] text-muted sm:-mt-40"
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
      <p>
        The world is changing. The stakes have never been higher. And when everything comes down to
        one final stand, legends will rise.
      </p>
      <p>
        Step into the world of <strong class="font-bold text-fg">AVENGERS: DOOMSDAY</strong>, an
        officially licensed collection inspired by one of Marvel's most anticipated chapters.
      </p>
      <p>
        Made for those who stand with Earth's Mightiest Heroes, and for those who know that every
        legend has a story worth keeping.
      </p>
      <p class="font-bold text-fg">THE FUTURE IS IN YOUR HANDS.</p>
    </div>

    <!-- Rundown tepat setelah teks pembuka, sebelum produk. Kerangka seukuran panel selama katalog dimuat,
         supaya produk di bawahnya tidak melompat. -->
    <div class="mx-auto mt-12 max-w-[35rem] px-4">
      <RundownPanel v-if="catalog" :items="catalog.rundown" />
      <div
        v-else-if="loading"
        aria-hidden="true"
        class="h-[24rem] animate-[pulse-soft_1.6s_ease-in-out_infinite] rounded-[1.25rem] bg-skeleton"
      />
    </div>

    <section id="produk" aria-labelledby="limited-title" class="mt-16 scroll-mt-6 px-4">
      <h2 id="limited-title" class="mb-8 flex justify-center">
        <AnimImage
          name="heading-limited-release"
          alt="Our Limited Release"
          :width="500"
          :height="60"
          class="w-[200px] lg:w-[250px]"
        />
      </h2>

      <!-- Kerangka seukuran kartu supaya halaman tidak melompat saat katalog datang. -->
      <ul
        v-if="loading"
        aria-busy="true"
        aria-label="Loading products"
        class="mx-auto grid max-w-[35rem] grid-cols-2 gap-4 min-[900px]:max-w-[52.5rem] min-[900px]:grid-cols-3"
      >
        <li
          v-for="i in 6"
          :key="i"
          class="aspect-[4/5] animate-[pulse-soft_1.6s_ease-in-out_infinite] rounded-[1.25rem] bg-skeleton"
        />
      </ul>

      <div v-else-if="failed" role="alert" class="mx-auto max-w-[35rem] py-10 text-center">
        <p class="text-fg">We couldn't load the collection.</p>
        <button
          type="button"
          class="mt-5 min-h-11 rounded-full border border-edge px-7 text-sm font-medium tracking-wide hover:bg-panel active:bg-retail"
          @click="load"
        >
          Try again
        </button>
      </div>

      <ul
        v-else
        class="mx-auto grid max-w-[35rem] grid-cols-2 gap-4 min-[900px]:max-w-[52.5rem] min-[900px]:grid-cols-3"
      >
        <li v-for="(p, i) in limited" :key="p.slug">
          <ProductCard :product="p" :priority="i < 2" />
        </li>
      </ul>
    </section>

    <!-- Selebar kolom teks, juga di desktop: foto 4:5 selebar grid produk terlalu tinggi untuk layar. -->
    <div class="mx-auto mt-10 max-w-[35rem] px-4">
      <PhotoCarousel />
    </div>

    <template v-if="catalog">
      <div class="mt-16">
        <RetailReleases :products="retail" />
      </div>
    </template>
  </main>

  <footer class="flex justify-center px-4 pt-20 pb-12">
    <AnimImage name="logo-nvm" alt="No Void Minds" :width="360" :height="143" class="w-20" />
  </footer>
</template>
