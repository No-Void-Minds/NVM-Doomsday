<script setup lang="ts">
import { toBlob } from 'html-to-image'
import { computed, onBeforeUnmount, ref, useId, useTemplateRef } from 'vue'

import type { RegistrationResult } from '@/api/types'
import LetterHeader from '@/components/invite/LetterHeader.vue'
import PillButton from '@/components/invite/PillButton.vue'
import { copyText } from '@/lib/clipboard'
import { formatDateWIB, formatTimeWIB } from '@/lib/datetime'
import { typeLabel } from '@/lib/registrationType'

const props = defineProps<{
  result: RegistrationResult
  showAt: string | null
  // Terisi bila kartu dipulihkan dari perangkat, bukan hasil pendaftaran barusan.
  savedAt?: string | null
}>()

const titleId = useId()
const heading = useTemplateRef<HTMLHeadingElement>('heading')
const capture = useTemplateRef<HTMLDivElement>('capture')

// Dipanggil halaman setelah pendaftaran berhasil, supaya halaman bergulir ke kartu dan pembaca layar membacakannya.
defineExpose({ focus: () => heading.value?.focus() })

const confirmed = computed(() => props.result.status === 'confirmed')

const schedule = computed(() => {
  const date = formatDateWIB(props.showAt)
  const time = formatTimeWIB(props.showAt)
  return date && time ? `${date}, ${time}` : null
})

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
  const fileName = `nvm-doomsday-${props.result.code}.png`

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

const copyStatus = ref<'idle' | 'copied' | 'failed'>('idle')
let copyTimer: number | undefined

async function copyCode() {
  copyStatus.value = (await copyText(props.result.code)) ? 'copied' : 'failed'
  window.clearTimeout(copyTimer)
  if (copyStatus.value === 'copied') {
    copyTimer = window.setTimeout(() => (copyStatus.value = 'idle'), 2500)
  }
}
</script>

<template>
  <section :aria-labelledby="titleId" class="flex flex-col gap-8">
    <div>
      <h1 :id="titleId" ref="heading" tabindex="-1" lang="en" class="text-[1.75rem] font-medium">
        YOUR ACCESS CODE
      </h1>
      <p class="mt-3 text-pretty text-fg">Simpan kartu ini, tunjukkan kodenya saat hari H</p>
      <p v-if="!confirmed" class="mt-2 text-sm text-invite-hint">
        Kamu di daftar tunggu, nomor urut {{ result.waitlist_position }} saat mendaftar. Admin akan
        menghubungi lewat email kalau ada kursi kosong.
      </p>
      <p v-if="savedAt" class="mt-2 text-sm text-invite-hint">
        Kartu ini tersimpan di perangkat ini sejak {{ formatDateWIB(savedAt) }}. Kalau statusnya
        berubah, admin mengabari lewat email.
      </p>
    </div>

    <!-- Wadah ini yang digambar jadi PNG. Padding memberi ruang segel yang keluar dari tepi kartu. -->
    <div ref="capture" class="mx-auto w-full max-w-sm px-5 pt-2 pb-8">
      <!-- Alamat dan size sengaja tidak ada di kartu, karena kartu ini sering dibagikan ke grup. -->
      <article class="relative bg-letter-paper px-4 pt-5 pb-6 text-ink shadow-paper">
        <LetterHeader :show-at="showAt" subtitle="KODE REGISTRASI" compact />

        <p lang="en" class="mt-6 text-sm">Your Registration Code</p>
        <p
          class="font-heading text-[1.75rem] leading-tight font-bold tracking-wide break-all text-mission"
        >
          {{ result.code }}
        </p>

        <dl class="mt-4 flex flex-col gap-2 text-sm">
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 border-y border-invite-forest py-2.5"
          >
            <dt class="font-bold text-invite-forest">Tipe</dt>
            <dd class="text-card-value">{{ typeLabel(result.type) }}</dd>
          </div>
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 border-y border-invite-forest py-2.5"
          >
            <dt class="font-bold text-invite-forest">Peserta</dt>
            <dd class="text-card-value">
              <ul>
                <li v-for="(name, i) in result.attendees" :key="i" class="break-words">
                  {{ name }}
                </li>
              </ul>
            </dd>
          </div>
          <div
            class="grid grid-cols-[6rem_minmax(0,1fr)] gap-3 border-y border-invite-forest py-2.5"
          >
            <dt class="font-bold text-invite-forest">Acara</dt>
            <dd lang="en" class="text-card-value">Doomsday Watch Party</dd>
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
          <!-- Cap berbingkai ganda, sedikit miring seperti dicap tangan. -->
          <p
            lang="en"
            class="ml-auto -rotate-[5deg] border-4 border-double px-2 py-0.5 text-xl tracking-wide"
            :class="
              confirmed ? 'border-classified text-classified' : 'border-waitlisted text-waitlisted'
            "
          >
            {{ confirmed ? 'CONFIRMED' : `WAITLISTED #${result.waitlist_position}` }}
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
      <!-- Di HP sempit kedua label tidak muat berdampingan tanpa terpecah dua baris, jadi ditumpuk. -->
      <div class="flex flex-col gap-3 min-[420px]:flex-row">
        <PillButton class="flex-1" @click="copyCode">
          {{ copyStatus === 'copied' ? 'Kode Tersalin' : 'Salin Kode' }}
        </PillButton>
        <PillButton class="flex-1" :loading="saving" @click="saveCard">
          {{ saving ? 'Membuat gambar...' : 'Simpan Kartu Akses' }}
        </PillButton>
      </div>

      <!-- Wadah status selalu ada supaya pembaca layar mengumumkan perubahannya. -->
      <div role="status" class="text-sm">
        <p v-if="copyStatus === 'failed'" class="text-error">
          Kode tidak bisa disalin otomatis. Tulis atau screenshot kode di atas.
        </p>
        <p v-if="saveError" class="text-error">{{ saveError }}</p>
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
