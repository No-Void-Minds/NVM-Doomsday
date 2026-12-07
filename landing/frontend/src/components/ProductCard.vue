<script setup lang="ts">
import type { Product } from '@/lib/catalog'

// flat: tanpa bingkai dan latar sendiri, untuk kartu di dalam pita marquee yang sudah berlatar.
// priority: kartu yang terlihat di layar pertama, gambarnya tidak ditunda.
defineProps<{ product: Product; flat?: boolean; priority?: boolean }>()
</script>

<template>
  <!-- Kartu dengan link seluruhnya bisa diketuk. Nama aksesibelnya teks kartu ditambah "di Shopee" atau "di TikTok Shop" (sr-only),
       bukan aria-label, supaya teks yang terlihat tetap bagian dari nama untuk pengguna kontrol suara. -->
  <component
    :is="product.has_link ? 'a' : 'div'"
    :href="product.has_link ? `/go/${product.slug}` : undefined"
    :target="product.has_link ? '_blank' : undefined"
    :rel="product.has_link ? 'noopener' : undefined"
    :data-category="product.category"
    class="relative flex h-full flex-col overflow-hidden rounded-[1.25rem] text-center"
    :class="[
      !flat && 'border border-edge',
      !flat && 'bg-linear-to-b',
      !flat &&
        (product.category === 'limited'
          ? 'from-limited-top to-limited'
          : 'from-retail-top to-retail'),
      product.has_link &&
        'transition-transform duration-150 hover:brightness-110 active:scale-[0.97] focus-visible:outline-offset-4',
    ]"
  >
    <!-- Area gambar tetap persegi selebar kartu. Padding 9% tiap sisi membuat produk tampil 82% lebar area,
         di tengah. Jarak bawah gambar ke nama sama dengan jarak atas, jadi padding atas teks (4px) pindah ke bawah
         supaya tinggi kartu tetap. -->
    <img
      :src="product.image"
      alt=""
      width="625"
      height="625"
      :loading="priority ? 'eager' : 'lazy'"
      decoding="async"
      class="aspect-square w-full p-[9%] object-contain"
    />
    <span class="flex flex-1 flex-col items-center justify-start px-3 pb-5 leading-tight">
      <span v-if="product.label" class="text-sm font-bold tracking-wide">{{ product.label }}</span>
      <span class="text-sm" :class="product.category === 'retail' && 'font-bold'">{{
        product.name
      }}</span>
      <span v-if="product.variant" class="text-sm text-muted">{{ product.variant }}</span>
      <span v-if="product.has_link" class="sr-only">{{
        product.platform === 'tiktok' ? 'di TikTok Shop' : 'di Shopee'
      }}</span>
      <span v-if="!product.has_link" class="mt-1.5 text-xs tracking-wide text-muted uppercase"
        >Coming soon</span
      >
    </span>
    <svg
      v-if="product.has_link"
      aria-hidden="true"
      viewBox="0 0 16 16"
      class="absolute top-3 right-3 size-4 text-fg"
      fill="none"
      stroke="currentColor"
      stroke-width="1.6"
      stroke-linecap="round"
      stroke-linejoin="round"
    >
      <path d="M6 3h7v7M13 3 4 12" />
    </svg>
  </component>
</template>
