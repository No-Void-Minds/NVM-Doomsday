<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  reactive,
  ref,
  useId,
  useTemplateRef,
  watch,
} from 'vue'

import { api } from '@/api/client'
import { type AttendeeInput, type EventInfo, type RegistrationType } from '@/api/types'
import InviteField from '@/components/invite/InviteField.vue'
import PillButton from '@/components/invite/PillButton.vue'
import SizePicker from '@/components/invite/SizePicker.vue'
import { formatDeadlineWIB } from '@/lib/datetime'
import {
  cleanAccount,
  cleanAttendee,
  validateRegistration,
  validateUsername,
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
  }>(),
  { submitting: false, serverErrors: () => ({}), formError: null },
)
const emit = defineEmits<{ submit: [draft: RegistrationDraft] }>()

interface PersonDraft {
  key: number
  full_name: string
  email: string
  account_name: string
  phone: string
  // Size untuk appreciation product. Wajib untuk pendaftar utama dan tamu.
  size: string
}

let nextKey = 0
function emptyPerson(): PersonDraft {
  return { key: nextKey++, full_name: '', email: '', account_name: '', phone: '', size: '' }
}

const titleId = useId()

const primary = reactive(emptyPerson())
const guests = ref<PersonDraft[]>([])
const consent = ref(false)
// Honeypot: kolom tersembunyi yang hanya diisi bot pengisi formulir otomatis.
const website = ref('')
const errors = ref<FieldErrors>({})

// VIP atau Regular dari cek username. Hanya menentukan tampilan (blok tamu), karena server memutuskan ulang
// saat formulir dikirim. Selama belum dicek, atau username tidak cocok dengan satu nama VIP, formulir Regular.
const type = ref<RegistrationType>('solo')
// Batas konfirmasi batch dari cek username, sama seperti sebelum pendaftaran dibuka untuk umum.
const deadline = ref<string | null>(null)
let checkedKey = ''
let checkSeq = 0
let debounce: ReturnType<typeof setTimeout> | undefined

async function checkUsername() {
  clearTimeout(debounce)
  const raw = primary.account_name
  // Isian yang belum valid tidak dicek ke server. Pesannya baru tampil saat formulir dikirim.
  if (validateUsername(raw)) {
    type.value = 'solo'
    checkedKey = ''
    return
  }
  const name = cleanAccount(raw)
  if (name === checkedKey) {
    return
  }
  checkedKey = name
  const seq = ++checkSeq
  const res = await api.checkAccount(name)
  // Jawaban yang datang setelah username diketik ulang sudah basi.
  if (seq !== checkSeq) {
    return
  }
  if (res.ok) {
    type.value = res.data.tier === 'vip' ? 'vip' : 'solo'
    deadline.value = formatDeadlineWIB(res.data.closes_at)
    return
  }
  // Batch belum buka atau sudah tutup ditampilkan di kolom username, seperti saat dikirim. Error lain (sinyal,
  // batas percobaan) tidak memblokir: formulir tetap Regular dan server memeriksa ulang saat dikirim.
  type.value = 'solo'
  checkedKey = ''
  if (res.error.code === 'invite_not_open' || res.error.code === 'invite_expired') {
    errors.value = { ...errors.value, 'attendees[0].account_name': res.error.message }
  }
}

function onUsernameInput() {
  clearError('attendees[0].account_name')
  clearTimeout(debounce)
  debounce = setTimeout(checkUsername, 600)
}

onBeforeUnmount(() => clearTimeout(debounce))

const maxGuests = computed(() => props.event.max_guests_vip)
const canAddGuest = computed(() => guests.value.length < maxGuests.value)
// Sama dengan GuestLimitText di backend: "sampai" hanya kalau tamunya lebih dari satu.
const guestLimit = computed(() =>
  maxGuests.value === 1
    ? 'Kamu boleh membawa 1 tamu.'
    : `Kamu boleh membawa sampai ${maxGuests.value} tamu.`,
)

defineExpose({ focus: () => focusables.get('attendees[0].full_name')?.focus() })

const addGuestButton = useTemplateRef<InstanceType<typeof PillButton>>('addGuestEl')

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

// Urutan sama dengan tampilan, dipakai juga untuk memindah fokus ke kolom salah pertama. Tamu cukup nama lengkap.
const personFields = [
  {
    name: 'full_name',
    label: 'Nama Lengkap',
    type: 'text',
    autocomplete: 'name',
    max: 100,
    placeholder: 'Contoh: Victor Von Doom',
  },
  {
    name: 'phone',
    label: 'No HP',
    type: 'tel',
    autocomplete: 'tel',
    max: 24,
    placeholder: '0812 3456 7890',
    hint: 'Nomor WhatsApp aktif.',
  },
  {
    name: 'email',
    label: 'Email',
    type: 'email',
    autocomplete: 'email',
    max: 254,
    placeholder: 'nama@email.com',
  },
  {
    name: 'account_name',
    label: 'Username TikTok',
    type: 'text',
    autocomplete: 'off',
    // Link profil yang ditempel lebih panjang dari 50, dipotong jadi @username saat divalidasi.
    max: 200,
    placeholder: '@username',
    hint: 'Contoh: @victorvondoom',
  },
] as const
const guestFields = [{ ...personFields[0], placeholder: 'Nama Lengkap' }] as const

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

const errorCount = computed(() => Object.keys(errors.value).length)

async function focusFirstError() {
  await nextTick()
  const order = [
    ...personFields.map((f) => `attendees[0].${f.name}`),
    'attendees[0].size',
    ...guests.value.flatMap((_, i) => [
      ...guestFields.map((f) => `attendees[${i + 1}].${f.name}`),
      `attendees[${i + 1}].size`,
    ]),
    'consent',
  ]
  const first = order.find((path) => path in errors.value)
  if (first === 'consent') {
    consentInput.value?.focus()
  } else if (first) {
    focusables.get(first)?.focus()
  }
}

watch(
  () => props.serverErrors,
  (serverErrors) => {
    // Server menolak tamu: username ternyata bukan VIP (misalnya dipindah admin). Cek ulang supaya blok tamu
    // mengikuti keadaan terbaru, lalu pesannya tampil di atas formulir.
    if (serverErrors.attendees) {
      checkedKey = ''
      checkUsername()
    }
    if (Object.keys(serverErrors).length > 0) {
      errors.value = { ...serverErrors }
      focusFirstError()
    }
  },
)

function onSubmit() {
  const attendees: AttendeeInput[] = people.value.map(
    ({ full_name, email, account_name, phone, size }, i) =>
      i === 0 ? { full_name, phone, email, account_name, size } : { full_name, size },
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
      <h2 :id="titleId" class="text-[1.75rem] font-medium">Konfirmasi Kehadiran</h2>
    </div>

    <form novalidate @submit.prevent="onSubmit">
      <!-- Satu fieldset disabled mengunci semua kolom dan tombol sekaligus selama pengiriman. -->
      <fieldset :disabled="submitting" class="flex min-w-0 flex-col gap-6">
        <fieldset class="flex min-w-0 flex-col gap-5">
          <legend class="mb-5 text-xl">Data Kamu</legend>
          <InviteField
            v-for="f in personFields"
            :key="f.name"
            :ref="(el) => register(`attendees[0].${f.name}`, el)"
            v-model="primary[f.name]"
            :label="f.label"
            :type="f.type"
            :inputmode="f.type === 'text' ? undefined : f.type"
            :autocomplete="f.autocomplete"
            :maxlength="f.max"
            :placeholder="f.placeholder"
            :hint="'hint' in f ? f.hint : undefined"
            :error="errors[`attendees[0].${f.name}`]"
            required
            v-on="
              f.name === 'account_name'
                ? { 'update:modelValue': onUsernameInput, focusout: checkUsername }
                : { 'update:modelValue': () => clearError(`attendees[0].${f.name}`) }
            "
          />
          <SizePicker
            :ref="(el) => register('attendees[0].size', el)"
            v-model="primary.size"
            hint="Untuk appreciation product yang akan kamu dapatkan saat ticket exchange."
            :error="errors['attendees[0].size']"
            @update:model-value="clearError('attendees[0].size')"
          />
        </fieldset>

        <p v-if="deadline" class="text-sm">Konfirmasi sebelum {{ deadline }}.</p>
        <p v-if="type === 'vip'" class="rounded-3xl border border-fg/40 px-5 py-3 text-sm">
          Username ini ada di daftar VIP. {{ guestLimit }}
        </p>
        <!-- Redup tapi 4.55:1 di ujung gradasi. -->
        <p v-else class="text-[13px] text-invite-hint">*Undangan berlaku untuk 1 orang (1 kursi)</p>
        <p v-if="errors.attendees && type !== 'vip'" class="text-sm text-error">
          {{ errors.attendees }}
        </p>

        <section v-if="type === 'vip'" class="flex flex-col gap-4" aria-labelledby="guests-title">
          <h3 id="guests-title" class="text-xl font-normal">
            Tamu ({{ guests.length }} dari {{ maxGuests }})
          </h3>
          <p class="text-[13px] text-invite-hint">
            {{ guestLimit }} Tamu cukup mengisi nama lengkap dan size.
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
              type="text"
              autocomplete="off"
              :maxlength="f.max"
              :placeholder="f.label"
              :error="errors[`attendees[${gi + 1}].${f.name}`]"
              required
              @update:model-value="clearError(`attendees[${gi + 1}].${f.name}`)"
            />
            <SizePicker
              :ref="(el) => register(`attendees[${gi + 1}].size`, el)"
              v-model="guest.size"
              :error="errors[`attendees[${gi + 1}].size`]"
              @update:model-value="clearError(`attendees[${gi + 1}].size`)"
            />
          </fieldset>

          <PillButton
            v-if="canAddGuest"
            ref="addGuestEl"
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
