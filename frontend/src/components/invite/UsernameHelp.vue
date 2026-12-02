<script setup lang="ts">
import { useTemplateRef } from 'vue'

const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const opener = useTemplateRef<HTMLButtonElement>('opener')

const examples = [
  {
    title: 'Di aplikasi TikTok',
    src: '/doomsday/invite/contoh-username-tiktok-hp.webp',
    width: 1080,
    height: 350,
    alt: 'Contoh profil TikTok NVM Pixar di aplikasi HP. Username @novoidmindspixar di bawah nama profil ditandai kotak merah.',
    text: 'Buka profilmu. Username ada di bawah nama, diawali tanda @.',
  },
  {
    title: 'Di browser',
    src: '/doomsday/invite/contoh-username-tiktok.webp',
    width: 1854,
    height: 540,
    alt: 'Contoh profil TikTok NVM Pixar di browser. Username novoidmindspixar ditandai kotak merah di samping nama profil dan di alamat browser.',
    text: 'Username ada di samping nama profil, atau di alamat browser setelah tanda @.',
  },
]
</script>

<template>
  <button
    ref="opener"
    type="button"
    class="flex min-h-11 items-center self-start text-sm underline underline-offset-4 hover:text-invite-hint focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
    @click="dialog?.showModal()"
  >
    Di mana lihat username?
  </button>

  <!-- Pola sama dengan dialog Size chart: showModal mengunci fokus dan Escape menutup, fokus kembali ke tombol
       pembuka lewat event close. Isi yang lebih tinggi dari layar digulir di dalam dialog. -->
  <dialog
    ref="dialog"
    aria-labelledby="username-help-title"
    class="username-dialog m-auto max-h-[calc(100dvh-2rem)] w-[min(calc(100vw-2rem),32rem)] max-w-none overflow-x-hidden overflow-y-auto bg-transparent p-0 backdrop:bg-void/80"
    @close="opener?.focus()"
  >
    <div class="relative bg-letter-paper px-5 pt-6 pb-5 text-invite-forest shadow-paper sm:px-7">
      <button
        type="button"
        aria-label="Tutup"
        class="absolute top-1 right-1 flex size-11 items-center justify-center hover:text-card-value focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-invite-forest"
        @click="dialog?.close()"
      >
        <svg class="size-5" viewBox="0 0 20 20" fill="none" aria-hidden="true">
          <path
            d="M5 5l10 10M15 5 5 15"
            stroke="currentColor"
            stroke-width="1.75"
            stroke-linecap="round"
          />
        </svg>
      </button>

      <h2 id="username-help-title" class="pr-10 text-2xl font-medium">
        Cara melihat username TikTok
      </h2>

      <section v-for="(ex, i) in examples" :key="ex.src" class="mt-5">
        <h3 class="font-medium">{{ i + 1 }}. {{ ex.title }}</h3>
        <!-- Link ke file gambarnya supaya bisa dibuka ukuran penuh dan di-zoom di HP. -->
        <a
          :href="ex.src"
          target="_blank"
          rel="noopener"
          aria-label="Buka gambar contoh ukuran penuh"
          class="mt-2 block rounded-lg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest"
        >
          <img
            :src="ex.src"
            :alt="ex.alt"
            :width="ex.width"
            :height="ex.height"
            class="h-auto w-full rounded-lg"
          />
        </a>
        <p class="mt-2 text-sm">{{ ex.text }}</p>
      </section>

      <p class="mt-5 text-sm">Contoh: <span class="font-medium">novoidmindspixar</span></p>
    </div>
    <div class="flex justify-center py-5">
      <button
        type="button"
        class="min-h-11 px-6 text-base font-medium text-fg underline underline-offset-4 hover:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
        @click="dialog?.close()"
      >
        Tutup
      </button>
    </div>
  </dialog>
</template>

<style scoped>
/* Muncul sedikit membesar. Gerak dikurangi memendekkan durasinya lewat aturan global di main.css. */
.username-dialog[open] {
  animation: username-dialog-in 200ms ease-out;
}

@keyframes username-dialog-in {
  from {
    opacity: 0;
    scale: 0.96;
  }
}
</style>
