<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'

import type { InviteStatus } from '@/api/types'
import InviteLetter from '@/components/invite/InviteLetter.vue'
import InviteStateNote from '@/components/invite/InviteStateNote.vue'
import { inviteStateText } from '@/lib/inviteStatus'

const props = defineProps<{
  recipient: string | null
  showAt: string | null
  // Status undangan dari kode batch di link. null selama memuat.
  status: InviteStatus | null
  // Status diambil ulang saat amplop diketuk, karena jam tutup bisa lewat selama halaman terbuka.
  recheck: () => Promise<InviteStatus>
}>()
// lookup: pengunjung undangan yang sudah tutup ingin melihat kartu yang sudah ada.
const emit = defineEmits<{ open: []; lookup: [] }>()

// Undangan yang tidak terbuka: amplop tetap tersegel, dengan cap dan teks keadaannya.
const sealed = computed(() => inviteStateText(props.status))
// Masa berlaku di surat hanya untuk undangan yang sedang terbuka.
const validUntil = computed(() => (props.status?.state === 'open' ? props.status.closes_at : null))
const note = useTemplateRef<InstanceType<typeof InviteStateNote>>('note')

// closed: amplop tertutup. unseal: segel terangkat. flap: tutup berputar terbuka. rise: surat naik.
// done: surat menyembul di posisi akhir, judul dan cap dianimasikan, lalu tombol muncul.
type Phase = 'closed' | 'unseal' | 'flap' | 'rise' | 'done'

const UNSEAL_MS = 200
const FLAP_MS = 350
const RISE_MS = 500
// Huruf terakhir judul mulai setelah 17 x 40 ms dan berjalan 400 ms. Cap baru dicap setelahnya.
const TITLE_MS = 17 * 40 + 400
const STAMP_MS = 180
// Total sampai Accept bisa ditekan: 200 + 350 + 500 + 1080 + 180 = 2310 ms.

// Tanpa tombol terpisah, pengunjung perlu diberi tahu bahwa amplopnya bisa diketuk. Dua kali saja,
// lalu berhenti, supaya tidak mengganggu.
const HINT_DELAY_MS = 1500
const HINT_DURATION_MS = 1100
const HINT_GAP_MS = 2500
const HINT_RUNS = 2

// Surat kecil dirender dengan lebar desain 600px lalu diperkecil ke 84% lebar amplop (8% tiap sisi), supaya
// proporsinya sama dengan referensi 04 di lebar layar berapa pun. Tingginya sekitar 1,2 kali tinggi amplop.
const LETTER_DESIGN_WIDTH = 600
const MINI_WIDTH = 0.84
// Mulai 4% di bawah tepi atas amplop, naik 61%, sehingga di posisi akhir 57% surat menyembul di atas amplop
// seperti referensi 04. Bagian bawahnya tetap di bawah ujung V (56,4%), jadi tidak terlihat menembus kantong.
const MINI_TOP = 0.04
const MINI_RISE = 0.61
// Isi surat di lebar 600px hanya sekitar 0,7 kali tinggi amplop. Kertasnya diperpanjang sampai 1,2 kali, supaya di
// posisi akhir tepi bawahnya (4% + 120% - 61% = 63%) tetap di bawah ujung V dan kertas terlihat masuk ke kantong.
const MINI_MIN_HEIGHT = 1.2

const phase = ref<Phase>('closed')
const animated = ref(true)
const hinting = ref(false)
// stamp: cap sedang dicap. landed: cap sudah mendarat, surat bergetar, tombol aktif.
const stamp = ref<'hidden' | 'animate' | 'static'>('hidden')
const landed = ref(false)
let hintTimers: number[] = []
// Goyang baru dijadwalkan setelah status terbukti open, dan tidak pernah dijadwalkan lagi setelah berhenti.
let hintDone = false
const openTimers: number[] = []

const envelope = useTemplateRef<HTMLElement>('envelope')
const readButton = useTemplateRef<HTMLButtonElement>('readButton')
const dialog = useTemplateRef<HTMLDialogElement>('dialog')

// Lebar amplop diikuti terus, karena surat kecil tetap tampil setelah dibuka dan layar HP bisa diputar.
const envelopeWidth = ref(0)
let resizeObserver: ResizeObserver | undefined

const flapOpen = computed(() => !['closed', 'unseal'].includes(phase.value))
// Tutup turun ke belakang surat hanya setelah selesai berputar, supaya tidak terlihat menembus kantong.
const flapBehind = computed(() => flapOpen.value && phase.value !== 'flap')
const rising = computed(() => flapBehind.value)

// Segel dibongkar dulu (terangkat, membesar, miring), lalu ikut tutup sampai ke ujung atasnya.
// Dari pusat 52% ke -54% tinggi amplop = 106%, atau 309,4% tinggi segel (segel setinggi 34,26% amplop).
const sealStyle = computed(() => {
  if (phase.value === 'closed') {
    return {}
  }
  const lift = flapOpen.value ? '-309.4%' : '-4px'
  return { transform: `translateY(${lift}) rotate(-8deg) scale(1.06)` }
})

const miniStyle = computed(() => {
  const width = envelopeWidth.value
  const height = (width * 470) / 697
  const scale = (width * MINI_WIDTH) / LETTER_DESIGN_WIDTH
  // Surat keluar sambil berayun dari miring ke tegak.
  const rise = rising.value ? -height * MINI_RISE : 0
  const tilt = rising.value ? 0 : -3
  return {
    width: `${LETTER_DESIGN_WIDTH}px`,
    minHeight: `${(height * MINI_MIN_HEIGHT) / scale}px`,
    top: `${height * MINI_TOP}px`,
    transform: `translateX(-50%) translateY(${rise}px) rotate(${tilt}deg) scale(${scale})`,
  }
})

function reducedMotion(): boolean {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function runHint(left: number) {
  hinting.value = true
  hintTimers.push(
    window.setTimeout(() => {
      hinting.value = false
      if (left > 1) {
        hintTimers.push(window.setTimeout(() => runHint(left - 1), HINT_GAP_MS))
      }
    }, HINT_DURATION_MS),
  )
}

// Begitu pengunjung berinteraksi, goyang berhenti dan tidak pernah jalan lagi.
function stopHint() {
  hintDone = true
  hintTimers.forEach((t) => window.clearTimeout(t))
  hintTimers = []
  hinting.value = false
  window.removeEventListener('pointerdown', stopHint)
  window.removeEventListener('keydown', stopHint)
  window.removeEventListener('scroll', stopHint)
}

onMounted(() => {
  if (envelope.value) {
    resizeObserver = new ResizeObserver(([entry]) => {
      envelopeWidth.value = entry?.contentRect.width ?? 0
    })
    resizeObserver.observe(envelope.value)
  }
  if (reducedMotion()) {
    hintDone = true
    return
  }
  window.addEventListener('pointerdown', stopHint)
  window.addEventListener('keydown', stopHint)
  window.addEventListener('scroll', stopHint, { passive: true })
})

// Selama memuat dan saat undangan tidak terbuka, amplop tidak bisa diketuk, jadi tidak perlu digoyang.
watch(
  () => props.status?.state,
  (state) => {
    if (state === 'open' && !hintDone && hintTimers.length === 0) {
      hintTimers.push(window.setTimeout(() => runHint(HINT_RUNS), HINT_DELAY_MS))
    } else if (state !== 'open' && state !== undefined) {
      stopHint()
    }
  },
)

onBeforeUnmount(() => {
  stopHint()
  resizeObserver?.disconnect()
  openTimers.forEach((t) => window.clearTimeout(t))
})

function after(ms: number, fn: () => void) {
  openTimers.push(window.setTimeout(fn, ms))
}

async function finish() {
  phase.value = 'done'
  if (animated.value) {
    // Cap dicap terakhir, setelah judul selesai. Tombol baru aktif saat cap mendarat.
    after(TITLE_MS, () => (stamp.value = 'animate'))
    after(TITLE_MS + STAMP_MS, land)
  } else {
    stamp.value = 'static'
    land()
  }
}

async function land() {
  landed.value = true
  await nextTick()
  // Surat kecil tidak nyaman dibaca, jadi pengguna keyboard dan pembaca layar mulai dari tombol surat lengkap.
  readButton.value?.focus()
}

// Ketukan kedua selama animasi atau selama cek ulang diabaikan dengan flag, bukan disabled, supaya fokus
// tidak hilang.
let rechecking = false

async function open() {
  if (phase.value !== 'closed' || rechecking) {
    return
  }
  stopHint()
  rechecking = true
  const status = await props.recheck()
  rechecking = false
  if (status.state !== 'open') {
    // Tombol amplop hilang bersama fokusnya, jadi fokus pindah ke teks keadaan yang baru.
    await nextTick()
    note.value?.focus()
    return
  }
  if (reducedMotion()) {
    animated.value = false
    finish()
    return
  }
  phase.value = 'unseal'
  after(UNSEAL_MS, () => (phase.value = 'flap'))
  after(UNSEAL_MS + FLAP_MS, () => (phase.value = 'rise'))
  after(UNSEAL_MS + FLAP_MS + RISE_MS, finish)
}

// Fokus dikembalikan ke tombol yang membuka dialog, baik ditutup lewat Escape maupun tombol Close.
let opener: HTMLElement | null = null

function readLetter(event: MouseEvent) {
  opener = event.currentTarget as HTMLElement
  dialog.value?.showModal()
}

function onDialogClose() {
  opener?.focus()
  opener = null
}

function accept() {
  opener = null
  dialog.value?.close()
  emit('open')
}
</script>

<template>
  <main
    class="min-h-dvh overflow-x-clip bg-linear-to-b from-invite-night from-40% to-invite-forest text-fg"
  >
    <div class="flex min-h-dvh flex-col items-center justify-center px-6 py-10">
      <div
        lang="en"
        class="mb-4 text-center transition-opacity duration-300"
        :class="phase !== 'closed' && 'opacity-0'"
      >
        <h1 class="text-[18px] leading-snug font-normal sm:text-[20px]">
          There's a <em>Letter</em> for you
        </h1>
        <p v-if="recipient" class="mt-1 text-sm">For {{ recipient }}</p>
      </div>

      <!-- Lebar amplop dari desain: 360px di HP, 420px di layar lebar, tetap menyisakan 24px tiap sisi. -->
      <div class="relative w-[min(calc(100vw-48px),360px)] sm:w-[min(calc(100vw-48px),420px)]">
        <!-- Tombol transparan menutupi amplop. Visual sengaja di luar tombol, karena elemen blok di dalam
             <button> tidak sah. Hover dan tekan dibaca dari tombol lewat peer. -->
        <!-- Undangan tidak terbuka: tanpa tombol sama sekali, jadi amplop tidak bisa diketuk atau difokus. -->
        <template v-if="sealed" />
        <button
          v-else-if="phase !== 'done'"
          type="button"
          class="peer absolute inset-0 z-10 cursor-pointer focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-fg"
          @click="open"
          @focus="stopHint"
        >
          <span class="sr-only">Buka surat panggilan</span>
        </button>
        <!-- Surat kecil yang menyembul juga bisa diketuk. Keluar dari urutan Tab, karena tombol teks
             "Read full letter" di bawah amplop sudah melakukan hal yang sama. -->
        <button
          v-else
          type="button"
          lang="en"
          tabindex="-1"
          class="absolute top-[-57%] right-[8%] bottom-[43.6%] left-[8%] z-10 cursor-pointer"
          :inert="!landed"
          @click="readLetter"
        >
          <span class="sr-only">Read full letter</span>
        </button>

        <div
          class="transition-[translate,scale] duration-200 [filter:drop-shadow(0_10px_16px_rgb(0_0_0/0.45))]"
          :class="[
            phase === 'closed' && !sealed && 'peer-hover:-translate-y-1 peer-active:scale-[0.98]',
            hinting && 'hint-wobble',
          ]"
          aria-hidden="true"
        >
          <div ref="envelope" class="relative aspect-[697/470] w-full [perspective:900px]">
            <!-- Badan belakang: bentuknya persis badan envelope-front.png (diukur dalam piksel 697x470), jadi tidak ada
                 pinggir yang mengintip seperti amplop kedua. Bayangan dalam di tepi atas memberi kesan bagian dalam gelap. -->
            <div
              class="absolute inset-0 bg-envelope-inside shadow-[inset_0_14px_18px_-10px_var(--color-envelope-shadow)] [clip-path:polygon(1.72%_0%,98.13%_1.06%,98.13%_96.6%,1.29%_95.74%)]"
            />

            <!-- Di file, ujung tutup menghadap ke atas (terbuka). Alasnya di y 256 dari 276, jadi tutup digeser naik
                 54,47% supaya alasnya menempel di tepi atas badan, dan diputar pada garis alas itu (92,75%).
                 Tertutup berarti diputar 180 derajat ke bawah. Alasnya miring 5px (y 256 di kiri, 261 di kanan), dan
                 pembalikan mencerminkan kemiringan itu sehingga ujung kanan naik melewati tepi badan. rotateZ 0,85 derajat
                 dan geser 1,81% (5px) mengembalikannya ke garis yang sama. Bayangan tipis di bawah alas dipotong, karena
                 setelah dibalik ia tampil di atas tepi badan. -->
            <img
              src="/doomsday/letter/envelope-flap.png"
              alt=""
              class="absolute top-[-54.47%] left-[0.43%] h-[58.72%] w-[99.86%] max-w-none origin-[50%_92.75%] transition-transform duration-350 ease-in-out [clip-path:polygon(0_0,100%_0,100%_94.6%,0_92.72%)] [backface-visibility:visible]"
              :class="[
                flapOpen
                  ? '[transform:translateY(0)_rotateZ(0deg)_rotateX(0deg)]'
                  : '[transform:translateY(1.81%)_rotateZ(0.85deg)_rotateX(180deg)]',
                flapBehind ? 'z-[5]' : 'z-30',
              ]"
            />

            <img
              src="/doomsday/letter/seal.png"
              alt=""
              class="absolute top-[36.24%] left-[38.13%] w-[23.1%] origin-[54%_46%] transition-transform"
              :class="[
                flapBehind ? 'z-[6]' : 'z-40',
                phase === 'unseal' ? 'duration-200 ease-out' : 'duration-350 ease-in-out',
              ]"
              :style="sealStyle"
            />

            <!-- Pemotong statis: persis di sisi dan bawah badan, tapi membiarkan surat keluar ke atas. -->
            <div
              v-if="phase !== 'closed'"
              class="absolute inset-0 z-10 [clip-path:polygon(1.72%_-400%,98.13%_-400%,98.13%_96.6%,1.29%_95.74%)]"
              :class="phase === 'unseal' && 'invisible'"
              inert
            >
              <div
                class="absolute left-1/2 origin-top bg-letter-paper transition-transform [&_article]:shadow-none duration-500 ease-[cubic-bezier(0.34,1.4,0.64,1)]"
                :style="miniStyle"
              >
                <div :class="landed && animated && 'letter-shake'">
                  <InviteLetter
                    :recipient="recipient"
                    :show-at="showAt"
                    :title-mode="phase !== 'done' ? 'hidden' : animated ? 'animate' : 'static'"
                    :stamp-mode="stamp"
                    :valid-until="validUntil"
                    mini
                  />
                </div>
              </div>
            </div>

            <img
              src="/doomsday/letter/envelope-front.png"
              alt=""
              class="absolute top-0 left-0 z-20 w-full"
            />
            <img
              src="/doomsday/letter/nvm-envelope.png"
              alt=""
              class="absolute bottom-[12%] left-[5%] z-[25] w-[15%]"
            />
            <img
              src="/doomsday/letter/shield.png"
              alt=""
              class="absolute right-[4%] bottom-[10%] z-[25] w-[14%]"
            />
          </div>
        </div>

        <!-- Cap di atas amplop tersegel, gaya cap CONFIDENTIAL di surat. Teksnya juga dibacakan lewat kalimat
             di bawah amplop, jadi capnya disembunyikan dari pembaca layar. classified di atas letter-paper: 8,4:1. -->
        <div
          v-if="sealed"
          class="pointer-events-none absolute inset-0 z-50 flex items-center justify-center"
          aria-hidden="true"
        >
          <p
            class="sealed-stamp -rotate-12 border-4 border-double border-classified bg-letter-paper/95 px-3 py-1 text-2xl font-bold tracking-[0.2em] text-classified shadow-[0_4px_12px_rgb(0_0_0/0.35)] sm:text-3xl"
          >
            {{ sealed.stamp }}
          </p>
        </div>
      </div>

      <!-- Petunjuk dan tombol berbagi satu sel grid, supaya amplop tidak bergeser saat tombol muncul. -->
      <div class="mt-3 grid min-h-11 justify-items-center">
        <InviteStateNote
          v-if="sealed"
          ref="note"
          class="[grid-area:1/1]"
          :text="sealed"
          @lookup="emit('lookup')"
        />
        <!-- Selama status dimuat petunjuknya belum tampil, supaya tidak berganti teks begitu status datang. -->
        <p
          v-else
          lang="en"
          class="[grid-area:1/1] text-[13px] text-invite-hint transition-opacity duration-300"
          :class="(phase !== 'closed' || status === null) && 'opacity-0'"
        >
          Tap to open
        </p>
        <div
          lang="en"
          class="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 transition-opacity duration-300 [grid-area:1/1]"
          :class="landed ? 'opacity-100' : 'opacity-0'"
          :inert="!landed"
        >
          <button
            ref="readButton"
            type="button"
            class="min-h-11 px-2 text-base font-medium text-fg underline underline-offset-4 hover:text-fg-muted active:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
            @click="readLetter"
          >
            Read full letter
          </button>
          <button
            type="button"
            class="min-h-11 min-w-[120px] rounded-full border border-fg px-8 text-base font-medium text-fg shadow-[0_0_24px_rgb(232_235_239/0.15)] hover:bg-fg/10 active:scale-[0.98] focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-fg"
            @click="emit('open')"
          >
            Accept
          </button>
        </div>
      </div>
    </div>

    <!-- Surat terbaca. <dialog> dengan showModal: Escape menutup dan fokus terkunci di dalamnya.
         Judul dan cap langsung tampil, animasinya hanya sekali di surat kecil. -->
    <dialog
      ref="dialog"
      lang="en"
      aria-label="Full letter"
      class="letter-dialog m-auto max-h-[calc(100dvh-2rem)] w-[min(calc(100vw-2rem),35rem)] max-w-none overflow-x-hidden overflow-y-auto bg-transparent p-0 text-ink backdrop:bg-void/80"
      @close="onDialogClose"
    >
      <div class="relative">
        <InviteLetter
          :recipient="recipient"
          :show-at="showAt"
          title-mode="static"
          stamp-mode="static"
          :valid-until="validUntil"
        />
        <button
          type="button"
          aria-label="Close"
          class="absolute top-0 right-0 flex size-11 items-center justify-center text-ink hover:text-ink-faded focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ink"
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
      </div>
      <div class="flex flex-wrap items-center justify-center gap-x-4 gap-y-2 py-6">
        <button
          type="button"
          class="min-h-11 px-4 text-base font-medium text-fg underline underline-offset-4 hover:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
          @click="dialog?.close()"
        >
          Close
        </button>
        <button
          type="button"
          class="min-h-11 min-w-[120px] rounded-full border border-fg px-8 text-base font-medium text-fg hover:bg-fg/10 active:scale-[0.98] focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-fg"
          @click="accept"
        >
          Accept
        </button>
      </div>
    </dialog>
  </main>
</template>

<style scoped>
/* Dari animasi Figma, tapi hanya dua kali. Figma mengulang tiap 30 detik dan berkedip saat mengulang. */
.hint-wobble {
  animation: hint-wobble 1100ms ease-in-out;
}

@keyframes hint-wobble {
  50% {
    rotate: -4.6deg;
  }
}

/* Cap EXPIRED, SEALED, atau CLOSED dihantamkan sekali, seperti cap CONFIDENTIAL di surat: besar dan transparan,
   lalu mendarat tajam. Gerak dikurangi memendekkannya jadi langsung tampil lewat main.css. */
.sealed-stamp {
  animation: sealed-stamp-in 220ms ease-in both;
  animation-delay: 150ms;
}

@keyframes sealed-stamp-in {
  from {
    opacity: 0;
    scale: 1.8;
  }
}

/* Getaran kecil saat cap mendarat. */
.letter-shake {
  animation: letter-shake 150ms linear;
}

@keyframes letter-shake {
  20%,
  60% {
    translate: -2px 0;
  }
  40%,
  80% {
    translate: 2px 0;
  }
}

/* Dialog muncul sedikit membesar. Gerak dikurangi memendekkan durasinya lewat aturan global di main.css. */
.letter-dialog[open] {
  animation: letter-dialog-in 200ms ease-out;
}

@keyframes letter-dialog-in {
  from {
    opacity: 0;
    scale: 0.96;
  }
}
</style>
