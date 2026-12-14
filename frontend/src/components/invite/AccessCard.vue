<script setup lang="ts">
import { toBlob } from 'html-to-image'
import { computed, onBeforeUnmount, ref, useId, useTemplateRef } from 'vue'

import LetterHeader from '@/components/invite/LetterHeader.vue'
import PillButton from '@/components/invite/PillButton.vue'
import type { AccessCardData } from '@/lib/accessCard'
import { copyText } from '@/lib/clipboard'
import { formatDateWIB, formatScheduleWIB } from '@/lib/datetime'
import { typeLabel } from '@/lib/registrationType'

const props = defineProps<{
  card: AccessCardData
  showAt: string | null
  showUntil?: string | null
  // Terisi bila kartu dipulihkan dari perangkat, bukan hasil pendaftaran barusan.
  savedAt?: string | null
  // Kode asli, hanya ada setelah admin membukanya dan cek kartu mengembalikannya. Tidak pernah disimpan.
  code?: string | null
  checking?: boolean
  // Hasil tombol Cek lagi, misalnya kode belum dibuka.
  checkNote?: string | null
}>()
const emit = defineEmits<{ recheck: [] }>()

const titleId = useId()
const heading = useTemplateRef<HTMLHeadingElement>('heading')
const capture = useTemplateRef<HTMLDivElement>('capture')

// Dipanggil halaman setelah pendaftaran berhasil, supaya halaman bergulir ke kartu dan pembaca layar membacakannya.
defineExpose({ focus: () => heading.value?.focus() })

const ADMIN_WA = '628132277707'
// Selama admin belum membuka kode, slotnya tersamar dan pendaftar memintanya lewat WhatsApp.
const MASK = '\u25CF'.repeat(6)
const waUrl = computed(
  () =>
    `https://wa.me/${ADMIN_WA}?text=${encodeURIComponent(
      `Halo admin NVM, saya sudah daftar Doomsday Watch Party atas nama ${props.card.name} (${props.card.email}). Mohon nomor registrasinya.`,
    )}`,
)

// "Rabu, 16 Desember 2026, 18.00 - 23.00 WIB". Null jadi SOON.
const schedule = computed(() => formatScheduleWIB(props.showAt, props.showUntil ?? null))

const copied = ref<boolean | null>(null)
async function copyCode() {
  if (props.code) copied.value = await copyText(props.code)
}

const saving = ref(false)
const previewUrl = ref<string | null>(null)
const saveError = ref<string | null>(null)

// URL blob memegang gambar di memori sampai dilepas.
onBeforeUnmount(() => {
  if (previewUrl.value) {
    URL.revokeObjectURL(previewUrl.value)
  }
})

async function saveCard() {
  if (!capture.value || saving.value) {
    return
  }
  saving.value = true
  saveError.value = null
  const fileName = 'nvm-doomsday-kartu-akses.png'

  try {
    // toBlob, bukan toPng lalu fetch(dataUrl): CSP connect-src 'self' di Nginx menolak fetch ke URL data:,
    // sehingga di server cara lama selalu gagal. Di dev tidak terlihat karena Vite tidak memasang CSP.
    // pixelRatio 2 supaya kode tetap tajam saat gambar diperbesar di HP. Margin dinolkan karena mx-auto
    // yang dihitung browser jadi piksel akan ikut terbawa dan mendorong kartu keluar dari bingkai.
    const blob = await toBlob(capture.value, {
      pixelRatio: 2,
      backgroundColor: '#0f1315',
      style: { margin: '0' },
    })
    if (!blob) {
      throw new Error('gambar kartu kosong')
    }
    const file = new File([blob], fileName, { type: 'image/png' })

    // Menu bagikan bawaan HP hanya tersedia di HTTPS. Di sana pendaftar bisa langsung memilih "Simpan gambar".
    if (navigator.canShare?.({ files: [file] })) {
      try {
        await navigator.share({ files: [file], title: 'Kartu akses No Void Minds Doomsday' })
        return
      } catch (err) {
        // Pendaftar menutup menu bagikan tanpa memilih apa pun. Itu bukan kegagalan.
        if (err instanceof DOMException && err.name === 'AbortError') {
          return
        }
        // Di HP, menggambar kartu bisa lebih lama dari batas aktivasi tombol, sehingga browser menolak
        // membuka menu bagikan (NotAllowedError). Gambarnya sudah jadi, jadi lanjut ke unduhan biasa.
      }
    }

    if (previewUrl.value) {
      URL.revokeObjectURL(previewUrl.value)
    }
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = fileName
    link.click()
    // Browser bawaan WhatsApp dan Instagram sering mengabaikan unduhan, jadi gambarnya juga ditampilkan
    // supaya bisa disimpan dengan tekan lama.
    previewUrl.value = url
  } catch {
    saveError.value = 'Gambar kartu gagal dibuat. Screenshot layar ini sebagai gantinya.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section :aria-labelledby="titleId" class="flex flex-col gap-8">
    <div>
      <h1 :id="titleId" ref="heading" tabindex="-1" lang="en" class="text-[1.75rem] font-medium">
        YOUR ACCESS CODE
      </h1>
      <p v-if="code" class="mt-3 text-pretty text-fg">
        Kode registrasi kamu sudah dibuka admin NVM. Simpan kartu ini.
      </p>
      <p v-else class="mt-3 text-pretty text-fg">
        Pendaftaran berhasil. Simpan kartu ini, kodenya kamu dapat dari admin NVM.
      </p>
      <p v-if="savedAt" class="mt-2 text-sm text-invite-hint">
        Kartu ini tersimpan di perangkat ini sejak {{ formatDateWIB(savedAt) }}. Kalau statusnya
        berubah, admin mengabari lewat email.
      </p>
    </div>

    <!-- Wadah ini yang digambar jadi PNG. Padding memberi ruang segel yang keluar dari tepi kartu. -->
    <div ref="capture" class="mx-auto w-full max-w-sm px-5 pt-2 pb-8">
      <article
        class="relative rounded-card bg-letter-paper px-4 pt-5 pb-6 text-ink shadow-paper sm:rounded-card-lg"
      >
        <LetterHeader :show-at="showAt" subtitle="KODE REGISTRASI" compact />

        <p lang="en" class="mt-6 text-sm">Your Registration Code</p>
        <p
          v-if="code"
          class="font-heading text-[1.75rem] leading-tight font-bold tracking-wide break-all text-mission"
          data-testid="registration-code"
        >
          {{ code }}
        </p>
        <template v-else>
          <p
            class="font-heading text-[1.75rem] leading-tight font-bold tracking-wide break-all text-mission"
          >
            <span aria-hidden="true">NVM-DD-{{ MASK }}</span>
            <span class="sr-only">Kode registrasi dirahasiakan</span>
          </p>
          <!-- ink-faded di atas letter-paper 5,1:1. -->
          <p class="text-xs text-ink-faded" aria-hidden="true">Kode dirahasiakan</p>
        </template>

        <div v-if="!code" class="mt-3 flex flex-col items-start gap-2 text-sm">
          <p>Untuk mendapatkan kode registrasi, hubungi admin NVM lewat WhatsApp.</p>
          <!-- letter-paper di atas invite-forest 8,4:1. -->
          <a
            :href="waUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex min-h-11 items-center justify-center rounded-full bg-invite-forest px-5 font-medium text-letter-paper hover:bg-mission focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-invite-forest"
          >
            Chat admin via WhatsApp
          </a>
          <p>WhatsApp admin: <span class="font-bold whitespace-nowrap">+62 813-2277-707</span></p>
        </div>

        <dl class="mt-4 flex flex-col gap-2 text-sm">
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 border-y border-invite-forest py-2.5"
          >
            <dt class="font-bold text-invite-forest">Tipe</dt>
            <dd class="text-card-value">{{ typeLabel(card.type) }}</dd>
          </div>
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 border-y border-invite-forest py-2.5"
          >
            <dt class="font-bold text-invite-forest">Peserta</dt>
            <dd class="text-card-value">
              <ul class="flex flex-col gap-1">
                <li v-for="(a, i) in card.attendees" :key="i" class="break-words">
                  {{ a.full_name }}<span v-if="a.size">, size {{ a.size }}</span>
                  <span v-if="i > 0" class="sr-only"> (tamu)</span>
                </li>
              </ul>
              <!-- Sama dengan catatan di formulir Regular. -->
              <p v-if="card.type === 'solo'" class="mt-1 text-xs text-ink-faded">
                *Undangan berlaku untuk 1 orang (1 kursi)
              </p>
            </dd>
          </div>
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 border-y border-invite-forest py-2.5"
          >
            <dt class="font-bold text-invite-forest">Acara</dt>
            <dd lang="en" class="text-card-value">Watch Party &amp; Fashion Showcase</dd>
          </div>
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 border-y border-invite-forest py-2.5"
          >
            <dt class="font-bold text-invite-forest">Jadwal</dt>
            <dd>
              <span v-if="schedule" class="text-card-value">{{ schedule }}</span>
              <span v-else lang="en" class="text-card-soon">SOON</span>
            </dd>
          </div>
        </dl>

        <div class="mt-4 flex flex-wrap items-end justify-between gap-x-4 gap-y-3">
          <p lang="en" class="text-sm">
            Your presence is <strong><em>required</em></strong>
          </p>
          <!-- Cap berbingkai ganda, sedikit miring seperti dicap tangan. Tanpa daftar tunggu, kartu yang
               tampil selalu terkonfirmasi. -->
          <p
            lang="en"
            class="ml-auto -rotate-[5deg] border-4 border-double border-classified px-2 py-0.5 text-xl tracking-wide text-classified"
          >
            CONFIRMED
          </p>
        </div>

        <!-- Segel menempel di pojok kiri bawah dan sedikit keluar dari kartu, seperti surat yang disegel. -->
        <img
          src="/doomsday/letter/seal.png"
          alt=""
          width="161"
          height="161"
          class="pointer-events-none absolute -bottom-7 -left-6 w-20"
        />
      </article>
    </div>

    <div class="mx-auto flex w-full max-w-sm flex-col gap-3">
      <PillButton :loading="saving" @click="saveCard">
        {{ saving ? 'Membuat gambar...' : 'Simpan Kartu Akses' }}
      </PillButton>
      <PillButton v-if="code" variant="thin" @click="copyCode">Salin Kode</PillButton>
      <!-- Kartu lama tanpa username tidak bisa dicek ulang, pendaftar memakai form cek kartu. -->
      <PillButton
        v-else-if="card.account"
        variant="thin"
        :loading="checking"
        @click="emit('recheck')"
      >
        {{ checking ? 'Mengecek...' : 'Cek lagi' }}
      </PillButton>

      <!-- Wadah status selalu ada supaya pembaca layar mengumumkan perubahannya. -->
      <div role="status" class="text-sm">
        <p v-if="saveError" class="text-error">{{ saveError }}</p>
        <p v-if="code && copied === true">Kode disalin.</p>
        <p v-else-if="code && copied === false" class="text-error">
          Gagal menyalin. Salin kode di kartu secara manual.
        </p>
        <p v-if="!code && checkNote">{{ checkNote }}</p>
      </div>

      <figure v-if="previewUrl" class="mt-2 flex flex-col gap-2">
        <img :src="previewUrl" alt="Gambar kartu akses yang siap disimpan" class="w-full" />
        <figcaption class="text-sm text-invite-hint">
          Kalau unduhan tidak berjalan, tekan lama gambar ini lalu pilih simpan gambar.
        </figcaption>
      </figure>
    </div>
  </section>
</template>

<style scoped>
/* Judul kartu hanya target fokus program setelah mendaftar (tabindex -1), bukan kontrol. WCAG 2.4.7 berlaku
   untuk komponen yang bisa dioperasikan, jadi garis fokusnya dihilangkan. */
h1[tabindex='-1']:focus {
  outline: none;
}
</style>
