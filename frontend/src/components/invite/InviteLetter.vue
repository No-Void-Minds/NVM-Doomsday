<script setup lang="ts">
import { computed, useId, useTemplateRef } from 'vue'

import LetterHeader from '@/components/invite/LetterHeader.vue'
import { formatDeadlineWIB, formatEnglishWIB, formatSlashDateWIB } from '@/lib/datetime'

const props = withDefaults(
  defineProps<{
    recipient: string | null
    showAt: string | null
    // hidden: salinan di dalam amplop, judul belum muncul. animate: per huruf. static: gerak dikurangi.
    titleMode: 'hidden' | 'animate' | 'static'
    // Cap CONFIDENTIAL dicap terakhir. Bawaan hidden untuk salinan di dalam amplop.
    stampMode?: 'hidden' | 'animate' | 'static'
    // Batas berlaku undangan yang sedang dibuka (closes_at saat open). Null: barisnya tidak tampil.
    validUntil?: string | null
    // Salinan kecil di dalam amplop: ringkas, cap di atas, supaya tidak tertutup kantong depan.
    mini?: boolean
  }>(),
  { stampMode: 'hidden', validUntil: null, mini: false },
)

const TITLE = 'AVENGERS: DOOMSDAY'
// Jeda antar huruf dan durasi per huruf, dipercepat dari Figma (295 ms dan 590 ms) supaya total sekitar 1 detik.
const LETTER_STAGGER_MS = 40

const validEn = computed(() => formatEnglishWIB(props.validUntil))
const validId = computed(() => formatDeadlineWIB(props.validUntil))
const fullDate = computed(() => formatSlashDateWIB(props.showAt) ?? 'TBA')
const salutation = computed(() =>
  props.recipient ? `Dear Agent ${props.recipient}...` : 'Dear Special Agent(s)...',
)

const titleId = useId()
// Fokus ke awal surat, bukan ke judul di tengahnya, supaya pembaca layar mulai dari kop dan salam.
const root = useTemplateRef<HTMLElement>('root')
defineExpose({ focus: () => root.value?.focus() })
</script>

<template>
  <article
    ref="root"
    lang="en"
    tabindex="-1"
    :aria-labelledby="titleId"
    class="w-full bg-letter-paper px-5 pt-6 pb-8 text-left text-ink shadow-paper sm:px-8 sm:pt-8"
    :class="{ mini }"
  >
    <LetterHeader :show-at="showAt" :subtitle="`INVITATION - ${fullDate}`" />

    <div class="mt-8 flex flex-col gap-3 text-[15px] leading-snug sm:text-base">
      <p class="font-bold">{{ salutation }}</p>
      <div class="mini-hide">
        <p>
          Agent, we've received intel on an incoming threat. All available personnel are being
          summoned for a special screening.
        </p>
        <p lang="id" class="translation">
          Agen, kami menerima informasi tentang ancaman yang mendekat. Seluruh personel yang
          tersedia dipanggil untuk pemutaran khusus.
        </p>
      </div>
      <div>
        <p>Your mission is simple: show up, take your position, and witness the event.</p>
        <p lang="id" class="translation">
          Misimu sederhana: datang, ambil posisimu, dan saksikan acaranya.
        </p>
      </div>

      <h1
        :id="titleId"
        class="mt-1 text-2xl font-medium tracking-wide text-mission sm:text-[1.75rem]"
      >
        <span class="sr-only">{{ TITLE }}</span>
        <!-- Huruf dibungkus satu per satu untuk animasi, jadi pembaca layar membaca teks utuh di atas. -->
        <span aria-hidden="true">
          <span
            v-for="(ch, i) in TITLE"
            :key="i"
            class="inline-block whitespace-pre"
            :class="{
              'opacity-0': titleMode === 'hidden',
              'letter-drop': titleMode === 'animate',
            }"
            :style="titleMode === 'animate' ? { animationDelay: `${i * LETTER_STAGGER_MS}ms` } : {}"
            >{{ ch }}</span
          >
        </span>
      </h1>

      <!-- Surat mini: cap di bawah judul, di dalam alur tata letak (tidak menimpa teks), di tengah supaya
           berada di atas ujung V kantong depan, area surat yang paling tinggi terlihat. -->
      <p
        v-if="mini"
        class="mt-2 -rotate-[8deg] self-center border-[5px] border-double border-classified px-3 py-1 text-[32px] leading-tight tracking-wide text-classified"
        :class="{ 'opacity-0': stampMode === 'hidden', 'stamp-in': stampMode === 'animate' }"
      >
        CONFIDENTIAL
      </p>

      <div class="mini-hide flex flex-wrap items-end justify-between gap-x-4 gap-y-3">
        <div>
          <p>
            Your presence is <strong><em>required</em></strong>
          </p>
          <p lang="id" class="translation">Kehadiranmu sangat dibutuhkan.</p>
          <template v-if="validEn && validId">
            <p class="valid mt-2">This invitation is valid until {{ validEn }}.</p>
            <p lang="id" class="translation">Undangan ini berlaku sampai {{ validId }}.</p>
          </template>
        </div>
        <!-- Cap berbingkai ganda, sedikit miring seperti dicap tangan. Di surat mini cap ada di bawah judul. -->
        <p
          v-if="!mini"
          class="ml-auto -rotate-[4deg] border-4 border-double border-classified px-2 py-0.5 text-lg tracking-wide text-classified"
          :class="{ 'opacity-0': stampMode === 'hidden', 'stamp-in': stampMode === 'animate' }"
        >
          CONFIDENTIAL
        </p>
      </div>
    </div>
  </article>
</template>

<style scoped>
/* Terjemahan tepat di bawah paragraf Inggris: miring, sedikit lebih kecil, dan redup lewat warna (6,09:1 di
   kertas), bukan opacity, supaya kontrasnya pasti. */
.translation {
  margin-top: 0.25rem;
  font-size: 0.875em;
  font-style: italic;
  color: var(--color-letter-translation);
}

/* Surat mini hanya ringkasan di dalam amplop: salam, misi, dan judul. Paragraf pertama, "Your presence is
   required", terjemahan, dan masa berlaku dikeluarkan dari tata letak (display none), supaya cap muat di atas
   kantong. Surat lengkap di dialog tetap utuh. */
.mini .mini-hide,
.mini .translation,
.mini .valid {
  display: none;
}

/* Article ini hanya target fokus program (tabindex -1), bukan kontrol. WCAG 2.4.7 berlaku untuk komponen
   yang bisa dioperasikan, jadi garis fokusnya dihilangkan supaya tidak muncul kotak di sekeliling surat. */
article:focus {
  outline: none;
}

/* Dari Figma: tiap huruf mulai pudar dan kabur 5px di atas, lalu jatuh ke tempatnya. */
.letter-drop {
  animation: letter-drop 400ms ease-out both;
}

/* Cap jatuh dari atas kertas: besar dan transparan, lalu mendarat tajam. */
.stamp-in {
  animation: stamp-in 180ms ease-in both;
}

@keyframes stamp-in {
  from {
    opacity: 0;
    scale: 1.6;
  }
}

@keyframes letter-drop {
  from {
    opacity: 0;
    filter: blur(4px);
    transform: translateY(-5px);
  }
}
</style>
