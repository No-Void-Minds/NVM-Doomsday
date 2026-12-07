<script setup lang="ts">
import { computed, nextTick, reactive, ref, useId, useTemplateRef, watch } from 'vue'

import { api } from '@/api/client'
import {
  SIZES,
  type AttendeeInput,
  type EventInfo,
  type RegistrationResult,
  type RegistrationType,
} from '@/api/types'
import InviteField from '@/components/invite/InviteField.vue'
import LockedAccount from '@/components/invite/LockedAccount.vue'
import PillButton from '@/components/invite/PillButton.vue'
import SizeChart from '@/components/invite/SizeChart.vue'
import UsernameHelp from '@/components/invite/UsernameHelp.vue'
import { formatDeadlineWIB } from '@/lib/datetime'
import {
  cleanAttendee,
  emailProblem,
  validateAccount,
  validateRegistration,
  type FieldErrors,
} from '@/lib/validation'

export interface RegistrationDraft {
  attendees: AttendeeInput[]
  consent: boolean
  website: string
}

const props = withDefaults(
  defineProps<{
    event: EventInfo
    submitting?: boolean
    // Error dari server yang punya kolom, misalnya email yang sudah terdaftar.
    serverErrors?: FieldErrors
    // Error dari server tanpa kolom, misalnya sinyal putus atau terlalu banyak percobaan.
    formError?: string | null
    // Hanya lihat kartu: nama akun dan email di satu langkah, tanpa cek nama akun yang menolak batch tutup.
    lookupOnly?: boolean
  }>(),
  { submitting: false, serverErrors: () => ({}), formError: null, lookupOnly: false },
)
// found: kartu yang sudah ada ditemukan lewat nama akun dan email, ditampilkan seperti setelah mendaftar.
const emit = defineEmits<{
  submit: [draft: RegistrationDraft]
  found: [result: RegistrationResult]
}>()

interface PersonDraft {
  key: number
  full_name: string
  email: string
  account_name: string
}

let nextKey = 0
function emptyPerson(): PersonDraft {
  return { key: nextKey++, full_name: '', email: '', account_name: '' }
}

const titleId = useId()
const sizeErrorId = useId()
const sizeHintId = useId()

// Langkah pertama: nama akun. Hasil cek hanya menentukan tampilan formulir, karena server memutuskan
// ulang VIP atau Regular saat formulir dikirim.
const type = ref<RegistrationType | null>(null)
const accountInput = ref('')
const accountError = ref<string | null>(null)
const checking = ref(false)
const accountField = useTemplateRef<InstanceType<typeof InviteField>>('accountField')

// Lihat kartu saya: hanya ditawarkan saat nama akun sudah terdaftar.
const taken = ref(false)
const lookupOpen = ref(props.lookupOnly)
const lookupEmail = ref('')
const lookupError = ref<string | null>(null)
const lookingUp = ref(false)
const lookupField = useTemplateRef<InstanceType<typeof InviteField>>('lookupField')

const primary = reactive(emptyPerson())
// Size hanya milik pendaftar utama, untuk appreciation product yang dibagikan saat tukar tiket.
const size = ref('')
// Batas konfirmasi batch nama ini, dari cek nama akun. Ditampilkan di atas Data Kamu.
const deadline = ref<string | null>(null)
const guests = ref<PersonDraft[]>([])
const consent = ref(false)
// Honeypot: kolom tersembunyi yang hanya diisi bot pengisi formulir otomatis.
const website = ref('')
const errors = ref<FieldErrors>({})

const maxGuests = computed(() => props.event.max_guests_vip)
const canAddGuest = computed(() => guests.value.length < maxGuests.value)
// Sama dengan GuestLimitText di backend: "sampai" hanya kalau tamunya lebih dari satu.
const guestLimit = computed(() =>
  maxGuests.value === 1
    ? 'Kamu boleh membawa 1 tamu.'
    : `Kamu boleh membawa sampai ${maxGuests.value} tamu.`,
)

defineExpose({ focus: () => accountField.value?.focus() })

async function checkAccount() {
  const msg = validateAccount(accountInput.value)
  if (msg) {
    accountError.value = msg
    accountField.value?.focus()
    return
  }

  const name = accountInput.value.trim()
  checking.value = true
  accountError.value = null
  const res = await api.checkAccount(name)
  checking.value = false

  if (!res.ok) {
    const field = res.error.fields.find((f) => f.field === 'account_name')
    accountError.value = field?.message ?? res.error.message
    taken.value = res.error.code === 'account_taken'
    // Kolom masih disabled sampai Vue memperbarui DOM, dan browser mengabaikan fokus ke kolom yang disabled.
    await nextTick()
    accountField.value?.focus()
    return
  }

  primary.account_name = name
  // Nama di daftar Regular mendapat formulir Regular (tipe 'solo' di API), daftar VIP mendapat formulir VIP.
  type.value = res.data.tier === 'vip' ? 'vip' : 'solo'
  deadline.value = formatDeadlineWIB(res.data.closes_at)
  errors.value = {}
  await nextTick()
  focusables.get('attendees[0].full_name')?.focus()
}

// Kembali ke langkah nama akun. Data yang sudah diketik tetap disimpan, termasuk tamu.
async function changeAccount(message: string | null = null, isTaken = false) {
  type.value = null
  lookupOpen.value = false
  taken.value = isTaken
  accountError.value = message
  errors.value = {}
  await nextTick()
  accountField.value?.focus()
}

function onAccountInput() {
  accountError.value = null
  taken.value = false
}

async function openLookup() {
  lookupOpen.value = true
  lookupError.value = null
  await nextTick()
  lookupField.value?.focus()
}

async function findCard() {
  if (props.lookupOnly) {
    const msg = validateAccount(accountInput.value)
    if (msg) {
      accountError.value = msg
      accountField.value?.focus()
      return
    }
  }
  const email = lookupEmail.value.trim().toLowerCase()
  const problem = emailProblem(email)
  if (problem) {
    lookupError.value = problem
    await nextTick()
    lookupField.value?.focusError()
    return
  }

  lookingUp.value = true
  lookupError.value = null
  const res = await api.lookupRegistration(accountInput.value.trim(), email)
  lookingUp.value = false

  if (res.ok) {
    emit('found', res.data)
    return
  }
  // 404 dan 429 punya pesan sendiri dari server. Error per kolom (misalnya format) diambil dari kolomnya.
  const accountProblem = res.error.fields.find((f) => f.field === 'account_name')
  if (props.lookupOnly && accountProblem) {
    accountError.value = accountProblem.message
    await nextTick()
    accountField.value?.focus()
    return
  }
  const field = res.error.fields.find((f) => f.field === 'email' || f.field === 'account_name')
  lookupError.value = field?.message ?? res.error.message
  // Kolom masih disabled sampai Vue memperbarui DOM.
  await nextTick()
  lookupField.value?.focusError()
}

const addGuestButton = useTemplateRef<InstanceType<typeof PillButton>>('addGuest')

async function addGuest() {
  if (!canAddGuest.value) {
    return
  }
  guests.value.push(emptyPerson())
  clearError('attendees')
  await nextTick()
  focusables.get(`attendees[${guests.value.length}].full_name`)?.focus()
}

async function removeGuest(key: number) {
  guests.value = guests.value.filter((g) => g.key !== key)
  // Kesalahan tamu disimpan per indeks, jadi setelah ada yang dihapus indeksnya bergeser. Dibersihkan semua
  // supaya pesan tidak menempel di baris yang salah; pemeriksaan berikutnya dibuat ulang saat kirim.
  errors.value = Object.fromEntries(
    Object.entries(errors.value).filter(
      ([path]) => !path.startsWith('attendees[') || path.startsWith('attendees[0]'),
    ),
  )
  await nextTick()
  // Setelah satu tamu dihapus tombol tambah selalu ada lagi, jadi fokus pindah ke sana, bukan ke awal halaman.
  ;(addGuestButton.value?.$el as HTMLElement | undefined)?.focus()
}

const people = computed<PersonDraft[]>(() =>
  type.value === 'vip' ? [primary, ...guests.value] : [primary],
)

// Nama akun pendaftar sudah dikunci di langkah pertama, jadi hanya tamu yang mengisinya di sini.
const personFields = [
  { name: 'full_name', label: 'Nama Lengkap', autocomplete: 'name', max: 100 },
  { name: 'email', label: 'E-mail', autocomplete: 'email', max: 254 },
] as const
const guestFields = [
  ...personFields,
  { name: 'account_name', label: 'Nama Akun', autocomplete: 'off', max: 50 },
] as const

function clearError(path: string) {
  if (path in errors.value) {
    const next = { ...errors.value }
    delete next[path]
    errors.value = next
  }
}

// Kolom didaftarkan berurutan seperti tampilannya, supaya fokus bisa dipindah ke kolom salah pertama.
const focusables = new Map<string, { focus: () => void }>()
function register(path: string, el: unknown) {
  if (el && typeof (el as { focus?: unknown }).focus === 'function') {
    focusables.set(path, el as { focus: () => void })
  } else {
    focusables.delete(path)
  }
}

const consentInput = useTemplateRef<HTMLInputElement>('consentInput')
const firstSize = useTemplateRef<HTMLInputElement[]>('sizeInput')

const errorCount = computed(() => Object.keys(errors.value).length)

async function focusFirstError() {
  await nextTick()
  const order = [
    ...personFields.map((f) => `attendees[0].${f.name}`),
    'attendees[0].size',
    ...guests.value.flatMap((_, i) => guestFields.map((f) => `attendees[${i + 1}].${f.name}`)),
    'consent',
  ]
  const first = order.find((path) => path in errors.value)
  if (first === 'consent') {
    consentInput.value?.focus()
  } else if (first === 'attendees[0].size') {
    firstSize.value?.[0]?.focus()
  } else if (first) {
    focusables.get(first)?.focus()
  }
}

watch(
  () => props.serverErrors,
  (serverErrors) => {
    // Di antara cek dan kirim, nama ini keburu dipakai orang lain atau dinonaktifkan admin. Kolomnya ada di
    // langkah pertama. Nama dicek ulang ke server, supaya pesannya, dan tombol Lihat kartu saya untuk nama
    // yang sudah terdaftar, mengikuti keadaan terbaru tanpa menebak dari teks pesan.
    if (serverErrors['attendees[0].account_name']) {
      changeAccount().then(checkAccount)
      return
    }
    // Admin memindah nama ini ke daftar Regular di antara cek dan kirim, jadi tamu ditolak server.
    // Batas tamu sudah dijaga di formulir, sehingga pesan di kolom attendees saat VIP berarti hal ini.
    if (serverErrors.attendees && type.value === 'vip' && guests.value.length <= maxGuests.value) {
      changeAccount(serverErrors.attendees)
      return
    }
    if (Object.keys(serverErrors).length > 0) {
      errors.value = { ...serverErrors }
      focusFirstError()
    }
  },
)

function onSubmit() {
  const attendees: AttendeeInput[] = people.value.map(({ full_name, email, account_name }, i) =>
    i === 0
      ? { full_name, email, account_name, size: size.value }
      : { full_name, email, account_name },
  )
  errors.value = validateRegistration({ attendees, consent: consent.value })

  if (errorCount.value > 0) {
    focusFirstError()
    return
  }

  emit('submit', {
    attendees: attendees.map(cleanAttendee),
    consent: consent.value,
    website: website.value,
  })
}
</script>

<template>
  <section :aria-labelledby="titleId" class="flex flex-col gap-5">
    <div class="text-center">
      <h2 :id="titleId" class="text-[1.75rem] font-medium">
        {{ lookupOnly ? 'Lihat Kartu Saya' : 'Konfirmasi Kehadiran' }}
      </h2>
    </div>
    <p v-if="lookupOnly" class="text-fg">
      Isi nama akun dan email yang kamu pakai waktu mendaftar.
    </p>
    <p v-else class="text-fg">
      Mulai dari nama akunmu. Formulir berikutnya menyesuaikan dengan nama akun itu
    </p>

    <form
      v-if="type === null && !lookupOpen"
      class="flex flex-col gap-5"
      novalidate
      @submit.prevent="checkAccount"
    >
      <div class="flex flex-col gap-1">
        <InviteField
          ref="accountField"
          v-model="accountInput"
          label="Nama Akun"
          hint="Pakai username TikTok kamu, persis seperti di profil. Tanda @ di depan boleh ditulis atau tidak."
          autocomplete="off"
          :maxlength="50"
          placeholder="@username"
          :error="accountError ?? undefined"
          :disabled="checking"
          @update:model-value="onAccountInput"
        />
        <UsernameHelp />
        <!-- Nama akun sudah terdaftar: pemiliknya bisa membuka kartunya lagi, misalnya dari HP lain. -->
        <button
          v-if="taken"
          type="button"
          class="min-h-11 self-start text-sm font-medium text-fg underline underline-offset-4 hover:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
          @click="openLookup"
        >
          Lihat kartu saya
        </button>
      </div>
      <PillButton type="submit" class="self-end" :loading="checking">
        {{ checking ? 'Memeriksa...' : 'Lanjutkan Isi Data' }}
      </PillButton>
    </form>

    <form
      v-else-if="type === null"
      class="flex flex-col gap-5"
      novalidate
      @submit.prevent="findCard"
    >
      <InviteField
        v-if="lookupOnly"
        ref="accountField"
        v-model="accountInput"
        label="Nama Akun"
        hint="Pakai username TikTok kamu, persis seperti di profil."
        autocomplete="off"
        :maxlength="50"
        placeholder="@username"
        :error="accountError ?? undefined"
        :disabled="lookingUp"
        @update:model-value="accountError = null"
      />
      <LockedAccount v-else :name="accountInput.trim()" @change="changeAccount()" />
      <InviteField
        ref="lookupField"
        v-model="lookupEmail"
        label="E-mail"
        type="email"
        inputmode="email"
        autocomplete="email"
        :maxlength="254"
        hint="Isi email yang kamu pakai waktu mendaftar."
        :error="lookupError ?? undefined"
        :disabled="lookingUp"
        @update:model-value="lookupError = null"
      />
      <PillButton type="submit" class="self-end" :loading="lookingUp">
        {{ lookingUp ? 'Mencari...' : 'Tampilkan Kartu' }}
      </PillButton>
    </form>

    <form v-else novalidate @submit.prevent="onSubmit">
      <!-- Satu fieldset disabled mengunci semua kolom dan tombol sekaligus selama pengiriman. -->
      <fieldset :disabled="submitting" class="flex min-w-0 flex-col gap-6">
        <LockedAccount :name="primary.account_name" @change="changeAccount()" />

        <p v-if="type === 'vip'" class="rounded-3xl border border-fg/40 px-5 py-3 text-sm">
          Nama akun ini ada di daftar VIP. {{ guestLimit }}
        </p>

        <p v-if="deadline" class="text-sm">Konfirmasi sebelum {{ deadline }}.</p>

        <!-- Di atas Data Kamu supaya terbaca sebelum mengisi. Redup tapi 4.55:1 di ujung gradasi. -->
        <p v-if="type === 'solo'" class="text-[13px] text-invite-hint">
          *Undangan berlaku untuk 1 orang (1 kursi)
        </p>

        <fieldset class="flex min-w-0 flex-col gap-5">
          <legend class="mb-5 text-xl">Data Kamu</legend>
          <InviteField
            v-for="f in personFields"
            :key="f.name"
            :ref="(el) => register(`attendees[0].${f.name}`, el)"
            v-model="primary[f.name]"
            :label="f.label"
            :type="f.name === 'email' ? 'email' : 'text'"
            :inputmode="f.name === 'email' ? 'email' : undefined"
            :autocomplete="f.autocomplete"
            :maxlength="f.max"
            :placeholder="f.name === 'email' ? 'nama@email.com' : f.label"
            :error="errors[`attendees[0].${f.name}`]"
            required
            @update:model-value="clearError(`attendees[0].${f.name}`)"
          />
          <!-- Radio bawaan browser, supaya tombol panah langsung berpindah pilihan tanpa kode tambahan. -->
          <fieldset
            class="min-w-0"
            :aria-describedby="
              [sizeHintId, errors['attendees[0].size'] && sizeErrorId].filter(Boolean).join(' ')
            "
          >
            <!-- Legend dan tombol Size chart berdampingan lewat float. Tombol di luar legend supaya tidak ikut
                 menjadi nama grup radio, dan baris radio mulai di bawah keduanya (clear) supaya area ketuknya
                 tidak bertumpuk. Hanya pendaftar utama yang memilih size. -->
            <legend class="float-left flex min-h-11 items-center text-sm font-medium">
              <span>Size Badan<span aria-hidden="true">*</span></span>
            </legend>
            <div class="float-right">
              <SizeChart />
            </div>
            <p :id="sizeHintId" class="clear-both pb-2 text-[13px] text-invite-hint">
              Untuk appreciation product yang akan kamu dapatkan saat penukaran tiket.
            </p>
            <div class="flex flex-wrap gap-2 pt-1">
              <label
                v-for="s in SIZES"
                :key="s"
                class="relative flex min-h-11 min-w-14 cursor-pointer items-center justify-center rounded-full border px-4 transition-colors has-checked:bg-fg has-checked:text-void has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-fg"
                :class="errors['attendees[0].size'] ? 'border-error' : 'border-fg/70'"
              >
                <input
                  ref="sizeInput"
                  v-model="size"
                  type="radio"
                  name="size"
                  :value="s"
                  class="sr-only"
                  @change="clearError('attendees[0].size')"
                />
                {{ s }}
              </label>
            </div>
            <p v-if="errors['attendees[0].size']" :id="sizeErrorId" class="mt-3 text-sm text-error">
              {{ errors['attendees[0].size'] }}
            </p>
          </fieldset>
        </fieldset>

        <section v-if="type === 'vip'" class="flex flex-col gap-4" aria-labelledby="guests-title">
          <h3 id="guests-title" class="text-xl font-normal">
            Tamu ({{ guests.length }} dari {{ maxGuests }})
          </h3>
          <p class="text-[13px] text-invite-hint">
            {{ guestLimit }} Tamu cukup mengisi nama, email, dan nama akun.
          </p>
          <p v-if="errors.attendees" class="text-sm text-error">{{ errors.attendees }}</p>

          <fieldset
            v-for="(guest, gi) in guests"
            :key="guest.key"
            class="flex min-w-0 flex-col gap-4 rounded-3xl border border-fg/40 px-4 pt-3 pb-5 sm:px-5"
          >
            <legend class="sr-only">Tamu {{ gi + 1 }}</legend>
            <div class="flex items-center justify-between gap-3">
              <p class="text-lg" aria-hidden="true">Tamu {{ gi + 1 }}</p>
              <button
                type="button"
                class="min-h-11 rounded-full px-3 text-sm underline underline-offset-4 hover:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
                @click="removeGuest(guest.key)"
              >
                Hapus<span class="sr-only"> Tamu {{ gi + 1 }}</span>
              </button>
            </div>
            <InviteField
              v-for="f in guestFields"
              :key="f.name"
              :ref="(el) => register(`attendees[${gi + 1}].${f.name}`, el)"
              v-model="guest[f.name]"
              :label="f.label"
              :type="f.name === 'email' ? 'email' : 'text'"
              :inputmode="f.name === 'email' ? 'email' : undefined"
              autocomplete="off"
              :maxlength="f.max"
              :placeholder="f.name === 'email' ? 'nama@email.com' : f.label"
              :error="errors[`attendees[${gi + 1}].${f.name}`]"
              required
              @update:model-value="clearError(`attendees[${gi + 1}].${f.name}`)"
            />
          </fieldset>

          <PillButton
            v-if="canAddGuest"
            ref="addGuest"
            variant="thin"
            class="self-start"
            @click="addGuest"
          >
            <svg class="size-4" viewBox="0 0 16 16" fill="none" aria-hidden="true">
              <path
                d="M8 3v10M3 8h10"
                stroke="currentColor"
                stroke-width="1.75"
                stroke-linecap="round"
              />
            </svg>
            Tambah Tamu
          </PillButton>
          <p v-else class="text-[13px] text-invite-hint">Sudah maksimal {{ maxGuests }} tamu.</p>
        </section>

        <div class="flex flex-col gap-2">
          <p class="text-[13px] text-invite-hint">Semua kolom wajib diisi.</p>
          <label class="flex min-h-11 cursor-pointer items-start gap-3 py-2">
            <input
              ref="consentInput"
              v-model="consent"
              type="checkbox"
              class="mt-0.5 size-6 shrink-0 accent-fg"
              :aria-invalid="errors.consent ? true : undefined"
              :aria-describedby="errors.consent ? 'consent-error' : undefined"
              @change="clearError('consent')"
            />
            <span>
              Data ini hanya dipakai untuk acara nonton bareng ini.<span aria-hidden="true">*</span>
            </span>
          </label>
          <p v-if="errors.consent" id="consent-error" class="text-sm text-error">
            {{ errors.consent }}
          </p>
        </div>

        <!-- Honeypot: tidak terlihat dan tidak bisa dicapai keyboard. Manusia tidak pernah mengisinya. -->
        <div class="absolute -left-[9999px] size-px overflow-hidden" aria-hidden="true">
          <label>
            Jangan diisi
            <input v-model="website" type="text" name="website" tabindex="-1" autocomplete="off" />
          </label>
        </div>

        <div class="flex flex-col gap-3">
          <p v-if="errorCount > 0" role="alert" class="text-sm text-error">
            Ada {{ errorCount }} isian yang perlu dicek.
          </p>
          <p v-if="formError" role="alert" class="text-sm text-error">{{ formError }}</p>
          <PillButton type="submit" class="self-end" :loading="submitting">
            {{ submitting ? 'Mengirim...' : 'Kirim Konfirmasi' }}
          </PillButton>
        </div>
      </fieldset>
    </form>
  </section>
</template>
