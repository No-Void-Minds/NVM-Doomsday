<script setup lang="ts">
// Tombol pil bergaris putih dari desain undangan. Isi putih tipis membuatnya terbaca di atas hero maupun latar hijau.
withDefaults(
  defineProps<{
    type?: 'button' | 'submit'
    loading?: boolean
    disabled?: boolean
    // thin: tanpa isi, untuk aksi kedua seperti "+ Tambah Tamu".
    variant?: 'solid' | 'thin'
  }>(),
  { type: 'button', loading: false, disabled: false, variant: 'solid' },
)
</script>

<template>
  <button
    :type="type"
    :disabled="disabled || loading"
    :aria-busy="loading || undefined"
    class="inline-flex min-h-11 min-w-[120px] items-center justify-center gap-2 rounded-full border border-fg px-6 text-base font-medium text-fg transition-[background-color,transform] duration-150 hover:bg-fg/25 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-fg active:translate-y-px disabled:cursor-not-allowed disabled:opacity-60"
    :class="
      variant === 'solid' ? 'bg-fg/15 shadow-[0_0_18px_rgb(232_235_239/0.12)]' : 'bg-transparent'
    "
  >
    <svg
      v-if="loading"
      class="size-4 shrink-0 animate-spin"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-opacity="0.3" stroke-width="3" />
      <path
        d="M21 12a9 9 0 0 0-9-9"
        stroke="currentColor"
        stroke-width="3"
        stroke-linecap="round"
      />
    </svg>
    <slot />
  </button>
</template>
