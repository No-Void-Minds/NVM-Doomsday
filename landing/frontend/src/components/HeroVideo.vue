<script setup lang="ts">
import { usePrefersReducedMotion } from '@/lib/motion'

const reduced = usePrefersReducedMotion()
</script>

<template>
  <!-- hero-fade (main.css): bawah, dan di desktop juga sisi kiri kanan, memudar ke transparan lewat mask. -->
  <div class="hero-fade relative mx-auto w-full max-w-[60rem] overflow-hidden">
    <!-- Video hanya hiasan di belakang judul tersembunyi, jadi disembunyikan dari pembaca layar dan tab.
         Pengecualian yang disengaja dari WCAG 2.2.2 (tanpa tombol jeda): tidak ada informasi di dalamnya,
         dan pengguna yang meminta gerak dikurangi hanya melihat gambar diam. -->
    <img
      v-if="reduced"
      src="/media/hero-poster.jpg"
      alt=""
      width="1080"
      height="1350"
      class="block aspect-[4/5] w-full object-cover object-top lg:aspect-[16/10]"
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
      class="block aspect-[4/5] w-full object-cover object-top lg:aspect-[16/10]"
    >
      <source src="/media/hero.webm" type="video/webm" />
      <source src="/media/hero.mp4" type="video/mp4" />
    </video>
  </div>
</template>
