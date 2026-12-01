<script setup lang="ts">
import { ref, useId } from 'vue'

import type { AccordionItem } from './accordion'

const props = withDefaults(
  defineProps<{ items: AccordionItem[]; initiallyOpen?: number | null }>(),
  {
    initiallyOpen: null,
  },
)

const baseId = useId()
const open = ref(new Set<number>(props.initiallyOpen === null ? [] : [props.initiallyOpen]))
const buttons: (HTMLButtonElement | null)[] = []

function toggle(i: number) {
  const next = new Set(open.value)
  if (next.has(i)) {
    next.delete(i)
  } else {
    next.add(i)
  }
  open.value = next
}

// Escape menutup jawaban yang sedang dibaca dan mengembalikan fokus ke pertanyaannya,
// supaya pengguna keyboard tidak kehilangan posisi.
function close(i: number) {
  if (!open.value.has(i)) {
    return
  }
  const next = new Set(open.value)
  next.delete(i)
  open.value = next
  buttons[i]?.focus()
}
</script>

<template>
  <!-- Setiap pertanyaan bergaris atas dan bawah dengan jarak kecil, seperti desain undangan. -->
  <ul class="flex flex-col gap-5">
    <li v-for="(item, i) in items" :key="item.question" class="border-y border-fg/80">
      <h3>
        <button
          :id="`${baseId}-q${i}`"
          :ref="(el) => (buttons[i] = el as HTMLButtonElement | null)"
          type="button"
          class="flex min-h-12 w-full items-center justify-between gap-4 py-2.5 text-left font-heading text-base font-normal text-fg italic transition-colors hover:text-fg-muted active:text-fg-muted"
          :aria-expanded="open.has(i)"
          :aria-controls="`${baseId}-a${i}`"
          @click="toggle(i)"
          @keydown.esc="close(i)"
        >
          <span>{{ item.question }}</span>
          <svg
            class="size-5 shrink-0 transition-transform duration-200"
            :class="open.has(i) && 'rotate-180'"
            viewBox="0 0 20 20"
            fill="none"
            aria-hidden="true"
          >
            <path
              d="M5 7.5 10 12.5 15 7.5"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </button>
      </h3>
      <div
        v-show="open.has(i)"
        :id="`${baseId}-a${i}`"
        role="region"
        :aria-labelledby="`${baseId}-q${i}`"
        class="pb-4 text-invite-hint"
        @keydown.esc="close(i)"
      >
        <p>{{ item.answer }}</p>
      </div>
    </li>
  </ul>
</template>
