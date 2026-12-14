<script setup lang="ts">
import { computed, useId, useTemplateRef } from 'vue'

// Pengganti kartu akses sejak pendaftaran dibuka untuk umum: kode registrasi tidak ditampilkan, pendaftar
// memintanya ke admin lewat WhatsApp.
const props = defineProps<{ name: string; email: string }>()

const ADMIN_WA = '628132277707'

const titleId = useId()
const heading = useTemplateRef<HTMLHeadingElement>('heading')
// Dipanggil halaman setelah pendaftaran berhasil, supaya pembaca layar langsung membacakannya.
defineExpose({ focus: () => heading.value?.focus() })

const waUrl = computed(
  () =>
    `https://wa.me/${ADMIN_WA}?text=${encodeURIComponent(
      `Halo admin NVM, saya sudah daftar Doomsday Watch Party atas nama ${props.name} (${props.email}). Mohon nomor registrasinya.`,
    )}`,
)
</script>

<template>
  <section
    :aria-labelledby="titleId"
    class="flex flex-col items-center gap-4 rounded-3xl border border-fg/40 px-5 py-8 text-center"
  >
    <h2 :id="titleId" ref="heading" tabindex="-1" class="text-[1.75rem] font-medium">
      Pendaftaran berhasil
    </h2>
    <p class="max-w-[40ch]">
      Untuk mendapatkan nomor registrasi, hubungi admin NVM lewat WhatsApp.
    </p>
    <a
      :href="waUrl"
      target="_blank"
      rel="noopener noreferrer"
      class="inline-flex min-h-11 items-center justify-center rounded-full border border-fg bg-fg/15 px-6 text-base font-medium text-fg shadow-[0_0_18px_rgb(232_235_239/0.12)] transition-colors hover:bg-fg/25 focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-fg"
    >
      Chat admin via WhatsApp
    </a>
    <p class="text-sm text-invite-hint">
      WhatsApp admin: <span class="whitespace-nowrap text-fg">+62 813-2277-707</span>
    </p>
  </section>
</template>

<style scoped>
/* Target fokus program saja (tabindex -1), sama seperti judul halaman undangan. */
h2[tabindex='-1']:focus {
  outline: none;
}
</style>
