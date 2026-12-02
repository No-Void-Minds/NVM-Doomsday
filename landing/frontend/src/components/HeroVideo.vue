<script setup lang="ts">
import { usePrefersReducedMotion } from '@/lib/motion'

const reduced = usePrefersReducedMotion()
</script>

<template>
  <div class="relative mx-auto w-full max-w-[60rem] overflow-hidden">
    <!-- Video hanya hiasan di belakang judul tersembunyi, jadi disembunyikan dari pembaca layar dan tab.
         Pengecualian yang disengaja dari WCAG 2.2.2 (tanpa tombol jeda): tidak ada informasi di dalamnya,
         dan pengguna yang meminta gerak dikurangi hanya melihat gambar diam. -->
    <img
      v-if="reduced"
      src="/media/hero-poster.jpg"
      alt=""
      width="1080"
      height="1350"
      class="aspect-[4/5] w-full object-cover object-top lg:aspect-[16/10]"
    />
    <video
      v-else
      autoplay
      muted
      loop
      playsinline
      preload="auto"
      poster="/media/hero-poster.jpg"
      aria-hidden="true"
      tabindex="-1"
      class="aspect-[4/5] w-full object-cover object-top lg:aspect-[16/10]"
    >
      <source src="/media/hero.webm" type="video/webm" />
      <source src="/media/hero.mp4" type="video/mp4" />
    </video>
    <!-- Bagian bawah memudar ke warna latar supaya teks pembuka menyambung tanpa garis. -->
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-x-0 bottom-0 h-2/5 bg-linear-to-b from-void/0 to-void"
    />
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-y-0 left-0 hidden w-24 bg-linear-to-r from-void to-void/0 lg:block"
    />
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-y-0 right-0 hidden w-24 bg-linear-to-l from-void to-void/0 lg:block"
    />
  </div>
</template>
