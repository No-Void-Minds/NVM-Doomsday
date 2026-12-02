<script setup lang="ts">
defineProps<{ name: string }>()
defineEmits<{ change: [] }>()
</script>

<template>
  <div class="flex flex-col gap-2">
    <p class="text-sm font-medium text-fg">Nama Akun</p>
    <!-- Tampak seperti kolom terkunci dengan tombol di dalamnya. Secara HTML tombolnya tetap terpisah. -->
    <div
      class="flex min-h-12 min-w-0 items-center justify-between gap-3 rounded-full border border-fg/70 bg-fg/10 py-0.5 pr-1 pl-5"
    >
      <span class="min-w-0 truncate">{{ name }}</span>
      <button
        type="button"
        class="min-h-11 shrink-0 rounded-full px-4 text-sm font-bold text-fg underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
        @click="$emit('change')"
      >
        Ganti Nama Akun
      </button>
    </div>
    <p class="text-[13px] text-invite-hint">
      Pakai username TikTok kamu, persis seperti di profil. Tanda @ di depan boleh ditulis atau
      tidak.
    </p>
  </div>
</template>
