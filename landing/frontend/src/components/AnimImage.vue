<script setup lang="ts">
import { ref } from 'vue'

import { usePrefersReducedMotion } from '@/lib/motion'
import { useReveal } from '@/lib/reveal'

const props = defineProps<{
  name: string
  alt: string
  width: number
  height: number
  // Logo hero: diputar langsung saat halaman dimuat, tanpa menunggu terlihat.
  eager?: boolean
}>()

const el = ref<HTMLElement | null>(null)
const { src, shown } = useReveal(el, props.name, {
  eager: props.eager,
  reducedMotion: usePrefersReducedMotion().value,
})
</script>

<template>
  <img
    ref="el"
    :src="src"
    :alt="alt"
    :width="width"
    :height="height"
    :fetchpriority="eager ? 'high' : undefined"
    :data-anim="name"
    class="h-auto transition-opacity duration-300"
    :class="shown ? 'opacity-100' : 'opacity-0'"
  />
</template>
