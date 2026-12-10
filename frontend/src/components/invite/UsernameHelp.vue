<!-- Tidak dipakai sejak 10 Des 2026, disimpan kalau bantuan nama akun dibutuhkan lagi. -->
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

  <!-- showModal mengunci fokus dan Escape menutup, fokus kembali ke tombol pembuka lewat event close. Dialog
       sendiri adalah panel kertas: kepala (judul dan X) dan kaki (Tutup) tetap terlihat, hanya isi tengah yang
       digulir, jadi tidak ada bagian yang keluar dari panel di layar pendek. Tinggi dan lebar memperhitungkan
       safe-area HP. open:flex, bukan flex, supaya dialog tertutup tetap tersembunyi. -->
  <dialog
    ref="dialog"
    aria-labelledby="username-help-title"
    class="username-dialog m-auto max-h-[calc(100dvh-2rem-env(safe-area-inset-top)-env(safe-area-inset-bottom))] w-[min(calc(100vw-2rem-env(safe-area-inset-left)-env(safe-area-inset-right)),32rem)] max-w-none flex-col overflow-hidden bg-letter-paper p-0 text-invite-forest shadow-paper backdrop:bg-void/80 open:flex"
    @close="opener?.focus()"
  >
    <div class="relative shrink-0 px-5 pt-6 pb-3 sm:px-7">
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
    </div>

    <div class="min-h-0 flex-1 overflow-x-hidden overflow-y-auto px-5 pb-4 sm:px-7">
      <section class="mt-2">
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

      <details class="group mt-4">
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
        <!-- Satu gambar HP untuk semua lebar, dipotong ke baris nama yang dilingkari dan @username di bawahnya.
             Link membuka gambar utuh. -->
        <a
          href="/doomsday/invite/contoh-nama-tiktok-hp.webp"
          target="_blank"
          rel="noopener"
          aria-label="Buka gambar contoh ukuran penuh"
          class="mt-2 block aspect-[540/110] overflow-hidden rounded-lg focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest"
        >
          <img
            src="/doomsday/invite/contoh-nama-tiktok-hp.webp"
            alt="Contoh profil TikTok, nama tampilan NVM Pixar dilingkari"
            width="540"
            height="369"
            class="size-full object-cover object-top-left"
          />
        </a>
        <p class="mt-2 text-sm">
          Nama besar di profil. Simbol, emoji, dan spasi boleh tidak ditulis.
        </p>
      </details>
    </div>

    <div class="flex shrink-0 justify-center border-t border-current/15 py-1">
      <button
        type="button"
        class="min-h-11 px-6 text-base font-medium underline underline-offset-4 hover:text-card-value focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest"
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
