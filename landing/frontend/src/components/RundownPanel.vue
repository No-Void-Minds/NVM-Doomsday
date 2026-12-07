<script setup lang="ts">
import AnimImage from '@/components/AnimImage.vue'
import type { RundownItem } from '@/lib/catalog'

defineProps<{ items: RundownItem[] }>()
</script>

<template>
  <section
    aria-labelledby="rundown-title"
    class="rounded-[1.25rem] border border-edge bg-linear-to-b from-retail-top to-retail px-6 pt-5 pb-6"
  >
    <h2 id="rundown-title" class="flex justify-center">
      <AnimImage
        name="heading-rundown"
        alt="Rundown"
        :width="500"
        :height="60"
        class="w-[200px] lg:w-[250px]"
      />
    </h2>
    <!-- Antar acara dipisah ruang kosong, bukan garis. Acara terakhir (acara utama) jadi satu-satunya sorotan hijau. -->
    <ol v-if="items.length" class="mx-auto mt-6 flex max-w-[45ch] flex-col gap-8 text-center">
      <li v-for="(item, i) in items" :key="i" class="flex flex-col items-center gap-2">
        <span class="caps text-sm font-medium text-balance break-words text-muted tabular-nums">{{
          item.time
        }}</span>
        <!-- Hijau di panel ini hanya lolos kontras untuk teks besar: 24px tebal di HP, jangan diperkecil. -->
        <span
          class="font-bold break-words"
          :class="
            i === items.length - 1
              ? 'caps-lg text-2xl leading-tight text-accent sm:text-[1.75rem]'
              : 'caps text-base text-fg'
          "
          >{{ item.title }}</span
        >
        <!-- Kalimat lengkap, jadi tetap huruf biasa. -->
        <span v-if="item.description" class="text-sm break-words text-muted">{{
          item.description
        }}</span>
      </li>
    </ol>
    <!-- Belum ada jadwal: panel dibuat pendek, jangan menyisakan kotak kosong setinggi daftar. -->
    <p v-else class="py-14 text-center text-2xl font-bold tracking-[0.2em] text-muted">SOON</p>
  </section>
</template>
