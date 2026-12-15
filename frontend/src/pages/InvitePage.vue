<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef } from 'vue'

import BaseAccordion from '@/components/BaseAccordion.vue'
import { buildFaq } from '@/content/faq'
import PillButton from '@/components/invite/PillButton.vue'
import EventSpecSheet from '@/components/invite/EventSpecSheet.vue'
import InviteOpening from '@/components/invite/InviteOpening.vue'
import InviteStateNote from '@/components/invite/InviteStateNote.vue'
import { useInviteStatus } from '@/composables/useInviteStatus'
import { inviteStateText } from '@/lib/inviteStatus'
import { formatDeadlineWIB } from '@/lib/datetime'
import { useEvent } from '@/composables/useEvent'
import { useRecipient } from '@/composables/useRecipient'
import RegistrationForm from '@/components/invite/RegistrationForm.vue'
import { api } from '@/api/client'
import type { RegistrationResult } from '@/api/types'
import type { RegistrationDraft } from '@/components/invite/RegistrationForm.vue'
import type { FieldErrors } from '@/lib/validation'
import { newIdempotencyKey } from '@/lib/uuid'
import AccessCard from '@/components/invite/AccessCard.vue'
import RundownSheet from '@/components/invite/RundownSheet.vue'

const OPENED_KEY = 'doomsday_opened'

const recipient = useRecipient()
const { state: eventState, reload, refresh } = useEvent()
// Status undangan dari kode batch di link. Dimuat sekali saat halaman dibuka dan dicek ulang saat amplop diketuk.
const { status: inviteStatus, load: loadInviteStatus } = useInviteStatus()
loadInviteStatus()
const faq = computed(() =>
  buildFaq(eventState.value.kind === 'ready' ? eventState.value.event : null),
)
// Hanya path yang punya kolom di formulir yang ditempel ke kolom. Sisanya ditampilkan di atas tombol kirim.
const FORM_FIELD = /^(attendees\[\d+\]\.(full_name|email|account_name|size)|consent|attendees)$/

const submitting = ref(false)
const serverErrors = ref<FieldErrors>({})
const formError = ref<string | null>(null)
const CARD_KEY = 'doomsday_card'

interface StoredCard {
  result: RegistrationResult
  savedAt: string
}

// Isi localStorage bisa rusak atau diubah orang, jadi bentuknya diperiksa sebelum dipakai.
function isStoredCard(v: unknown): v is StoredCard {
  if (typeof v !== 'object' || v === null) {
    return false
  }
  const { result, savedAt } = v as Record<string, unknown>
  if (typeof savedAt !== 'string' || typeof result !== 'object' || result === null) {
    return false
  }
  const r = result as Record<string, unknown>
  return (
    typeof r.code === 'string' &&
    (r.type === 'solo' || r.type === 'vip') &&
    // 'waitlisted' masih diterima untuk kartu lama yang tersimpan sebelum daftar tunggu dihapus.
    (r.status === 'confirmed' || r.status === 'waitlisted') &&
    Array.isArray(r.attendees) &&
    r.attendees.every((name) => typeof name === 'string')
  )
}

// localStorage bisa diblokir di mode privat atau browser bawaan aplikasi. Kalau gagal, kartu tetap tampil
// di sesi ini, hanya tidak muncul lagi saat link dibuka ulang.
function readCard(): StoredCard | null {
  try {
    const raw = localStorage.getItem(CARD_KEY)
    if (raw === null) {
      return null
    }
    const parsed: unknown = JSON.parse(raw)
    return isStoredCard(parsed) ? parsed : null
  } catch {
    return null
  }
}

function storeCard(r: RegistrationResult) {
  try {
    const card: StoredCard = { result: r, savedAt: new Date().toISOString() }
    localStorage.setItem(CARD_KEY, JSON.stringify(card))
  } catch {
    // Lihat readCard.
  }
}

const storedCard = readCard()
const result = ref<RegistrationResult | null>(storedCard?.result ?? null)
const restoredAt = ref<string | null>(storedCard?.savedAt ?? null)

// Satu perangkat bisa dipakai mendaftarkan teman. Kartu lama tetap tersimpan sampai pendaftaran baru berhasil.
async function registerAnother() {
  result.value = null
  restoredAt.value = null
  lookupOnly.value = false
  await openForm()
}

// Formulir baru muncul setelah tombol Konfirmasi Kehadiran diklik, supaya halaman pertama fokus ke undangannya.
const showForm = ref(false)
const form = useTemplateRef<InstanceType<typeof RegistrationForm>>('form')

async function openForm() {
  showForm.value = true
  await nextTick()
  form.value?.focus()
}

// Keadaan undangan di halaman: data acara yang diperbarui (misalnya ditutup saat tab kembali terlihat) menang
// atas status yang dimuat di awal. Selama status dimuat, tombol Konfirmasi Kehadiran tetap tampil, karena
// server tetap memeriksa saat nama akun dicek.
const pageState = computed(() =>
  eventState.value.kind === 'ready' && !eventState.value.event.is_open
    ? inviteStateText({ state: 'closed', opens_at: null, closes_at: null })
    : inviteStateText(inviteStatus.value),
)

// Batas berlaku undangan yang sedang dibuka, di atas tombol Konfirmasi Kehadiran. Tidak tampil kalau halaman
// tertutup (pageState) atau status belum dimuat.
const validUntil = computed(() =>
  pageState.value === null && inviteStatus.value?.state === 'open'
    ? formatDeadlineWIB(inviteStatus.value.closes_at)
    : null,
)

// Lihat kartu dari undangan yang sudah tutup: langsung ke nama akun dan email, tanpa cek nama akun yang akan
// menolak karena batch-nya tutup.
const lookupOnly = ref(false)

async function openLookup() {
  lookupOnly.value = true
  if (!opened.value) {
    opened.value = true
    rememberOpened()
  }
  await openForm()
}

// Video hero tidak dirender sama sekali saat gerak dikurangi, jadi tidak ikut diunduh.
const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
const accessCard = useTemplateRef<InstanceType<typeof AccessCard>>('accessCard')

// Key yang sama dipakai ulang selama isi formulir tidak berubah. Kalau kiriman pertama sebenarnya sudah
// sampai tapi jawabannya hilang karena sinyal putus, kiriman ulang mendapat pendaftaran yang sama dari server.
let attempt: { fingerprint: string; key: string } | null = null

// Setelah mendaftar dan setelah kartu lama ditemukan lewat nama akun dan email: tampil, disimpan di
// perangkat ini, dan fokus pindah ke judul kartu.
async function showCard(r: RegistrationResult) {
  result.value = r
  restoredAt.value = null
  storeCard(r)
  await nextTick()
  accessCard.value?.focus()
}

async function onRegister(draft: RegistrationDraft) {
  const fingerprint = JSON.stringify(draft)
  if (attempt === null || attempt.fingerprint !== fingerprint) {
    attempt = { fingerprint, key: newIdempotencyKey() }
  }

  submitting.value = true
  formError.value = null
  serverErrors.value = {}
  const res = await api.register({ ...draft, idempotency_key: attempt.key })
  submitting.value = false

  if (res.ok) {
    attempt = null
    refresh()
    await showCard(res.data)
    return
  }

  const { code, message, fields } = res.error
  if (code === 'registration_closed') {
    // Formulir disembunyikan dan catatan berganti jadi "Pendaftaran sudah ditutup." setelah data diperbarui.
    refresh()
    return
  }

  const known: FieldErrors = {}
  const other: string[] = []
  for (const f of fields) {
    if (FORM_FIELD.test(f.field)) {
      known[f.field] = f.message
    } else {
      other.push(f.message)
    }
  }
  serverErrors.value = known
  formError.value =
    other.length > 0 ? other.join(' ') : Object.keys(known).length > 0 ? null : message
}
// sessionStorage bisa diblokir di mode privat atau browser bawaan aplikasi. Kalau gagal, amplop tetap jalan
// dan hanya muncul lagi saat halaman dimuat ulang.
function readOpened(): boolean {
  try {
    return sessionStorage.getItem(OPENED_KEY) === '1'
  } catch {
    return false
  }
}

function rememberOpened() {
  try {
    sessionStorage.setItem(OPENED_KEY, '1')
  } catch {
    // Lihat readOpened.
  }
}

// Pengunjung yang sudah punya kartu tidak perlu membuka amplop lagi.
const opened = ref(readOpened() || storedCard !== null)
const heading = useTemplateRef<HTMLHeadingElement>('heading')

async function onOpen() {
  opened.value = true
  rememberOpened()
  await nextTick()
  // Pengguna keyboard dan pembaca layar langsung berada di awal isi undangan, bukan di awal halaman.
  heading.value?.focus()
}
// Pendaftar sering membuka link, pindah ke aplikasi lain, lalu kembali. Sisa kursi diambil ulang
// diam-diam saat tab kembali terlihat, supaya angkanya tidak basi.
function onVisibilityChange() {
  if (document.visibilityState === 'visible') {
    refresh()
  }
}

onMounted(() => document.addEventListener('visibilitychange', onVisibilityChange))
onBeforeUnmount(() => document.removeEventListener('visibilitychange', onVisibilityChange))
</script>

<template>
  <InviteOpening
    v-if="!opened"
    :recipient="recipient"
    :show-at="eventState.kind === 'ready' ? eventState.event.show_at : null"
    :status="inviteStatus"
    :recheck="loadInviteStatus"
    @open="onOpen"
    @lookup="openLookup"
  />

  <main v-else class="min-h-dvh bg-linear-to-b from-invite-night from-40% to-invite-forest pb-16">
    <!-- Pengecualian aturan animasi berulang: ini visual utama acara, gerakannya pelan tanpa kedip,
         tanpa suara, dan diganti gambar diam saat gerak dikurangi. -->
    <div class="hero-fade relative h-[58vh] overflow-hidden lg:max-h-[420px]" aria-hidden="true">
      <video
        v-if="!reducedMotion"
        autoplay
        muted
        loop
        playsinline
        preload="metadata"
        poster="/doomsday/invite/hero-poster.jpg"
        tabindex="-1"
        class="block size-full object-cover object-top lg:object-[50%_30%]"
      >
        <source src="/doomsday/invite/hero.webm" type="video/webm" />
        <source src="/doomsday/invite/hero.mp4" type="video/mp4" />
      </video>
      <img
        v-else
        src="/doomsday/invite/hero-poster.jpg"
        alt=""
        class="block size-full object-cover object-top lg:object-[50%_30%]"
      />
    </div>

    <!-- Menumpuk 64px di bagian hero yang sudah hampir transparan: tidak ada celah subpiksel di bawah hero,
         dan judul di atas video tetap di atas 4.5:1 terhadap frame paling terang (diukur dengan Playwright). -->
    <div class="relative mx-auto -mt-16 flex w-full max-w-[35rem] flex-col gap-10 px-6">
      <template v-if="result">
        <AccessCard
          ref="accessCard"
          :result="result"
          :show-at="eventState.kind === 'ready' ? eventState.event.show_at : null"
          :show-until="eventState.kind === 'ready' ? eventState.event.show_until : null"
          :saved-at="restoredAt"
        />
        <button
          type="button"
          class="min-h-11 self-center px-2 underline underline-offset-4 hover:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
          @click="registerAnother"
        >
          Daftarkan orang lain
        </button>
      </template>

      <template v-else>
        <div class="flex flex-col items-center text-center">
          <h1 ref="heading" tabindex="-1" lang="en" class="caps-lg text-[1.75rem] font-medium">
            You're <em>Invited</em>
          </h1>
          <!-- Maksimal 3 baris di 320px, jadi boleh kapital. Satu-satunya sorotan hijau di blok ini. -->
          <p class="caps mt-3 max-w-[45ch] text-sm">
            Kamu diundang nonton bersama No Void Minds di pemutaran
            <strong class="text-accent"><em>AVENGERS: DOOMSDAY</em></strong
            >.
          </p>
        </div>

        <div v-if="eventState.kind === 'loading'" aria-busy="true">
          <span class="sr-only">Memuat detail acara...</span>
          <div class="h-[34rem] bg-letter-paper/10" />
        </div>

        <div
          v-else-if="eventState.kind === 'error'"
          role="alert"
          class="flex flex-col items-start gap-4 rounded-3xl border border-fg/40 px-5 py-6"
        >
          <h2 class="text-xl font-normal">Detail acara gagal dimuat.</h2>
          <p class="text-invite-hint">{{ eventState.error.message }}</p>
          <PillButton @click="reload">Coba lagi</PillButton>
        </div>

        <template v-else>
          <EventSpecSheet :event="eventState.event" />
          <RundownSheet />

          <!-- Logo hanya hiasan: namanya sudah ditulis di teks. Tidak ada link. -->
          <div class="flex flex-col items-center gap-2 text-center" data-testid="ekara">
            <img
              src="/doomsday/invite/ekara-logo.svg"
              alt=""
              aria-hidden="true"
              width="45"
              height="40"
              class="h-10 w-auto"
            />
            <p class="caps text-sm">Refreshment by Ekara Coffee</p>
          </div>

          <div
            v-if="!showForm || (pageState && !lookupOnly)"
            class="flex flex-col items-center gap-4"
          >
            <InviteStateNote v-if="pageState" :text="pageState" @lookup="openLookup" />
            <template v-else>
              <p v-if="validUntil" class="text-center text-sm">
                Undangan ini berlaku sampai {{ validUntil }}.
              </p>
              <PillButton @click="openForm">Konfirmasi Kehadiran</PillButton>
            </template>
          </div>
          <div v-else id="formulir" class="form-in">
            <RegistrationForm
              ref="form"
              :event="eventState.event"
              :lookup-only="lookupOnly"
              :submitting="submitting"
              :server-errors="serverErrors"
              :form-error="formError"
              @submit="onRegister"
              @found="showCard"
            />
          </div>
        </template>

        <section aria-labelledby="faq-title" class="flex flex-col gap-4">
          <h2 id="faq-title" lang="en" class="text-xl font-normal">Most Asked Questions</h2>
          <BaseAccordion :items="faq" />
        </section>
      </template>
    </div>
  </main>
</template>

<style scoped>
/* Judul ini hanya target fokus program setelah Accept (tabindex -1), bukan kontrol. WCAG 2.4.7 berlaku untuk
   komponen yang bisa dioperasikan, jadi garis fokusnya dihilangkan: di sebagian HP garis itu muncul sebagai
   kotak di sekeliling "You're Invited". Tombol dan link tetap memakai :focus-visible dari main.css. */
h1[tabindex='-1']:focus {
  outline: none;
}

/* Formulir muncul pelan setelah Konfirmasi Kehadiran diklik. Gerak dikurangi memendekkannya lewat main.css. */
.form-in {
  animation: form-in 250ms ease-out;
}

@keyframes form-in {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
}
</style>
