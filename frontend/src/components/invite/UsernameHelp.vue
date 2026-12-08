<script setup lang="ts">
import { useTemplateRef } from 'vue'

const dialog = useTemplateRef<HTMLDialogElement>('dialog')
const opener = useTemplateRef<HTMLButtonElement>('opener')

// Data undangan dominan @username, jadi cara itu utama dan kedua gambarnya tampil sekaligus. Nama profil hanya
// cadangan di <details> yang tertutup.
const usernameShots = [
  {
    src: '/doomsday/invite/contoh-username-tiktok-hp.webp',
    width: 1080,
    height: 350,
    alt: 'Profil TikTok di aplikasi: @novoidmindspixar di bawah nama NVM Pixar ditandai kotak merah',
    caption: 'Tulisan setelah @ di bawah nama profil.',
  },
  {
    src: '/doomsday/invite/contoh-username-tiktok.webp',
    width: 1854,
    height: 540,
    alt: 'Profil TikTok di browser: tiktok.com/@novoidmindspixar di kolom alamat ditandai kotak merah',
    caption: 'Atau lihat di link profil tiktok.com/@username.',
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
    Di mana lihat nama akun TikTok?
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
        Cara melihat nama akun TikTok
      </h2>

      <section class="mt-5">
        <h3 class="font-medium">Cara 1: @username</h3>
        <!-- Link ke gambar ukuran penuh supaya bisa dibuka dan di-zoom di HP. -->
        <figure v-for="shot in usernameShots" :key="shot.src" class="mt-3">
          <a
            :href="shot.src"
            target="_blank"
            rel="noopener"
            aria-label="Buka gambar contoh ukuran penuh"
            class="block rounded-lg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest"
          >
            <img
              :src="shot.src"
              :alt="shot.alt"
              :width="shot.width"
              :height="shot.height"
              class="h-auto w-full rounded-lg"
            />
          </a>
          <figcaption class="mt-1 text-sm">{{ shot.caption }}</figcaption>
        </figure>
        <p class="mt-3 text-sm">
          Tanda @ boleh ditulis atau tidak. Link profil juga boleh langsung ditempel.
        </p>
      </section>

      <details class="group mt-5">
        <summary
          class="flex min-h-11 cursor-pointer list-none items-center gap-2 text-sm underline underline-offset-4 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest [&::-webkit-details-marker]:hidden"
        >
          <svg
            class="size-4 shrink-0 transition-transform group-open:rotate-90"
            viewBox="0 0 16 16"
            fill="none"
            aria-hidden="true"
          >
            <path
              d="M6 3.5 10.5 8 6 12.5"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
          Tidak ketemu? Coba pakai nama profil
        </summary>
        <!-- Gambar HP dan layar lebar dipilih browser lewat <picture> mulai lebar 640px. -->
        <a
          href="/doomsday/invite/contoh-nama-tiktok.webp"
          target="_blank"
          rel="noopener"
          aria-label="Buka gambar contoh ukuran penuh"
          class="mt-2 block rounded-lg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest"
        >
          <picture>
            <source
              media="(min-width: 640px)"
              srcset="/doomsday/invite/contoh-nama-tiktok.webp"
              width="700"
              height="278"
            />
            <img
              src="/doomsday/invite/contoh-nama-tiktok-hp.webp"
              alt="Contoh profil TikTok, nama tampilan NVM Pixar dilingkari"
              width="540"
              height="369"
              class="h-auto w-full rounded-lg"
            />
          </picture>
        </a>
        <p class="mt-2 text-sm">
          Nama besar di profil kamu. Bisa disalin dari Edit profil &gt; Nama. Simbol, emoji, dan
          spasi boleh tidak ditulis.
        </p>
      </details>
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
