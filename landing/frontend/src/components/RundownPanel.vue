<script setup lang="ts">
import type { RundownItem } from '@/lib/catalog'

defineProps<{ items: RundownItem[] }>()
</script>

<template>
  <section
    aria-labelledby="rundown-title"
    class="rounded-[2rem] border border-edge bg-panel px-6 pt-5 pb-8"
  >
    <h2 id="rundown-title" class="text-center text-lg font-medium tracking-wide">RUNDOWN</h2>
    <ol v-if="items.length" class="mt-6 flex flex-col">
      <li
        v-for="(item, i) in items"
        :key="i"
        class="grid grid-cols-[5.5rem_minmax(0,1fr)] gap-4 border-t border-edge/60 py-3.5 first:border-t-0"
      >
        <span class="font-medium tabular-nums">{{ item.time }}</span>
        <span class="break-words text-muted">{{ item.title }}</span>
      </li>
    </ol>
    <!-- Belum ada jadwal: panel dibuat pendek, jangan menyisakan kotak kosong setinggi daftar. -->
    <p v-else class="py-14 text-center text-2xl font-bold tracking-[0.2em] text-muted">SOON</p>
  </section>
</template>
