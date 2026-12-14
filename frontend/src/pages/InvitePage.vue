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
import type { RegistrationDraft } from '@/components/invite/RegistrationForm.vue'
import type { FieldErrors } from '@/lib/validation'
import { newIdempotencyKey } from '@/lib/uuid'
import AccessCard from '@/components/invite/AccessCard.vue'
import CardCheck from '@/components/invite/CardCheck.vue'
import { readCard, storeCard, type AccessCardData } from '@/lib/accessCard'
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
const FORM_FIELD =
  /^(attendees\[\d+\]\.(full_name|email|account_name|phone|size)|consent|attendees)$/

const submitting = ref(false)
const serverErrors = ref<FieldErrors>({})
const formError = ref<string | null>(null)
const storedCard = readCard()
const card = ref<AccessCardData | null>(storedCard?.card ?? null)
// Terisi bila kartu dipulihkan dari perangkat, bukan hasil pendaftaran barusan.
const restoredAt = ref<string | null>(storedCard?.savedAt ?? null)
// Kode asli dari cek kartu. Hanya di memori, tidak pernah ditulis ke localStorage.
const releasedCode = ref<string | null>(null)
const checking = ref(false)
const checkNote = ref<string | null>(null)

// Satu perangkat bisa dipakai mendaftarkan teman. Kartu lama tetap tersimpan sampai pendaftaran baru berhasil.
async function registerAnother() {
  card.value = null
  restoredAt.value = null
  releasedCode.value = null
  checkNote.value = null
  await openForm()
}

// Cek ulang kartu yang tampil, untuk melihat apakah admin sudah membuka kodenya. Otomatis sekali saat kartu
// dipulihkan (diam bila gagal), dan lewat tombol Cek lagi (hasilnya diumumkan).
async function recheck(manual: boolean) {
  const c = card.value
  if (!c?.account || checking.value) return
  checking.value = true
  checkNote.value = null
  const res = await api.checkCard(c.email, c.account)
  checking.value = false
  if (res.ok) {
    releasedCode.value = res.data.code ?? null
    card.value = { ...c, type: res.data.type, attendees: res.data.attendees }
    if (manual && !releasedCode.value) {
      checkNote.value = 'Kode belum dibuka admin. Hubungi admin lewat WhatsApp untuk memintanya.'
    }
  } else if (manual) {
    checkNote.value = res.error.message
  }
}

async function onCardFound(found: AccessCardData, foundCode: string | null) {
  card.value = storeCard(found).card
  restoredAt.value = null
  releasedCode.value = foundCode
  checkNote.value = null
  await nextTick()
  accessCard.value?.focus()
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

// Video hero tidak dirender sama sekali saat gerak dikurangi, jadi tidak ikut diunduh.
const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
const accessCard = useTemplateRef<InstanceType<typeof AccessCard>>('accessCard')

// Key yang sama dipakai ulang selama isi formulir tidak berubah. Kalau kiriman pertama sebenarnya sudah
// sampai tapi jawabannya hilang karena sinyal putus, kiriman ulang mendapat pendaftaran yang sama dari server.
let attempt: { fingerprint: string; key: string } | null = null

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
    const primary = draft.attendees[0]!
    // Tipe dari server, nama dan size dari formulir yang dikirim. Tamu hanya ikut kalau server menerimanya
    // sebagai VIP, dan formulir Regular memang tidak mengirim tamu.
    card.value = storeCard({
      type: res.data.type,
      name: primary.full_name,
      email: primary.email ?? '',
      account: primary.account_name ?? '',
      attendees: draft.attendees.map((a) => ({ full_name: a.full_name, size: a.size ?? '' })),
    }).card
    restoredAt.value = null
    releasedCode.value = null
    checkNote.value = null
    await nextTick()
    accessCard.value?.focus()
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

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibilityChange)
  if (storedCard) void recheck(false)
})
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
      <template v-if="card">
        <AccessCard
          ref="accessCard"
          :card="card"
          :show-at="eventState.kind === 'ready' ? eventState.event.show_at : null"
          :show-until="eventState.kind === 'ready' ? eventState.event.show_until : null"
          :saved-at="restoredAt"
          :code="releasedCode"
          :checking="checking"
          :check-note="checkNote"
          @recheck="recheck(true)"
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

          <div v-if="!showForm || pageState" class="flex flex-col items-center gap-4">
            <InviteStateNote v-if="pageState" :text="pageState" />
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
              :submitting="submitting"
              :server-errors="serverErrors"
              :form-error="formError"
              @submit="onRegister"
            />
          </div>
        </template>

        <CardCheck @found="onCardFound" />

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
