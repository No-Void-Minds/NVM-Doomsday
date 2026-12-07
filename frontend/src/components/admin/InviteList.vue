<script setup lang="ts">
import { computed, onMounted, ref, shallowRef, useId, useTemplateRef, watch } from 'vue'

import { api } from '@/api/client'
import type { ApiError, InviteAccount, InviteAddResult, InviteBatch, InviteTier } from '@/api/types'
import BaseButton from '@/components/BaseButton.vue'
import BaseField from '@/components/BaseField.vue'
import BasePanel from '@/components/BasePanel.vue'
import BaseSkeleton from '@/components/BaseSkeleton.vue'
import { normalizeAccount } from '@/lib/validation'

// Satu kotak per daftar undangan. Halaman admin memakainya dua kali: Regular lalu VIP.
// batches: dimuat halaman admin, sama untuk kedua kotak dan bagian Batch undangan.
const props = defineProps<{ tier: InviteTier; description: string; batches: InviteBatch[] }>()
// moved: nama pindah ke daftar lain, jadi kotak satunya perlu dimuat ulang.
// changed: jumlah nama per batch berubah, jadi bagian Batch undangan perlu dimuat ulang.
const emit = defineEmits<{ unauthorized: [message: string]; moved: []; changed: [] }>()

// Batch untuk nama baru. Bawaannya batch terakhir yang dibuat (urutan dari server: waktu dibuat).
const batchId = ref('')
const batchSelectId = useId()
watch(
  () => props.batches,
  (batches, old) => {
    // Batch baru dibuat: pilihan ikut pindah ke batch itu. Daftar dimuat ulang tanpa batch baru (misalnya
    // jumlah nama berubah): pilihan admin dibiarkan.
    const last = batches.at(-1)?.id ?? ''
    if (last !== old?.at(-1)?.id || !batches.some((b) => b.id === batchId.value)) {
      batchId.value = last
    }
  },
  { immediate: true },
)

// Sama dengan invite.MaxBatch di backend.
const MAX_BATCH = 500

const label = computed(() => (props.tier === 'vip' ? 'VIP' : 'Regular'))
const otherTier = computed<InviteTier>(() => (props.tier === 'vip' ? 'regular' : 'vip'))
const otherLabel = computed(() => (otherTier.value === 'vip' ? 'VIP' : 'Regular'))

type ListState =
  | { kind: 'loading' }
  | { kind: 'ready'; accounts: InviteAccount[] }
  | { kind: 'error'; message: string }

const list = shallowRef<ListState>({ kind: 'loading' })
const actionError = ref<string | null>(null)
const titleId = useId()

// Sesi admin bisa habis di tengah jalan. Halaman admin yang memutuskan kembali ke form masuk.
function handleError(error: ApiError): string | null {
  if (error.code === 'unauthorized') {
    emit('unauthorized', error.message)
    return null
  }
  return error.fields[0]?.message ?? error.message
}

// Muat ulang setelah tambah atau ubah status dilakukan diam-diam, supaya daftar tidak berkedip.
async function load(silent = false) {
  if (!silent) {
    list.value = { kind: 'loading' }
  }
  const res = await api.adminInviteList()
  if (res.ok) {
    list.value = {
      kind: 'ready',
      accounts: res.data.accounts.filter((a) => a.tier === props.tier),
    }
    return
  }
  const message = handleError(res.error)
  if (message !== null) {
    if (silent && list.value.kind === 'ready') {
      actionError.value = message
    } else {
      list.value = { kind: 'error', message }
    }
  }
}

onMounted(() => load())
defineExpose({ reload: () => load(true) })

const accounts = computed(() => (list.value.kind === 'ready' ? list.value.accounts : []))
const activeCount = computed(() => accounts.value.filter((a) => a.is_active).length)

const query = ref('')
const filtered = computed(() => {
  const q = normalizeAccount(query.value)
  return q === ''
    ? accounts.value
    : accounts.value.filter((a) => normalizeAccount(a.account_name).includes(q))
})

const namesText = ref('')
const addError = ref<string | null>(null)
const adding = ref(false)
const report = shallowRef<InviteAddResult | null>(null)
const textareaId = useId()
const textarea = useTemplateRef<HTMLTextAreaElement>('textarea')

// Salinan beberapa kolom dari Excel dipisah tab. Hanya kolom pertama yang dipakai sebagai nama akun.
function parseNames(text: string): string[] {
  return text
    .split(/\r?\n/)
    .map((line) => line.split('\t')[0] ?? '')
    .filter((line) => line.trim() !== '')
}

async function add() {
  const names = parseNames(namesText.value)
  if (names.length === 0) {
    addError.value = 'Isi minimal satu nama akun.'
    textarea.value?.focus()
    return
  }
  if (names.length > MAX_BATCH) {
    addError.value = `Maksimal ${MAX_BATCH} nama sekali tambah. Bagi jadi beberapa kali.`
    textarea.value?.focus()
    return
  }

  if (batchId.value === '') {
    addError.value = 'Buat batch dulu di bagian Batch undangan, lalu pilih batch-nya.'
    return
  }

  adding.value = true
  addError.value = null
  actionError.value = null
  const res = await api.adminInviteAdd(props.tier, batchId.value, names)
  adding.value = false

  if (!res.ok) {
    addError.value = handleError(res.error)
    return
  }
  report.value = res.data
  // Hanya nama yang ditolak yang tersisa, supaya admin tinggal membetulkannya lalu menekan tombol lagi.
  namesText.value = res.data.rejected.map((r) => r.account_name).join('\n')
  await load(true)
  emit('changed')
}

const busyId = ref<string | null>(null)

async function run(
  account: InviteAccount,
  request: () => Promise<{ ok: boolean; error?: ApiError }>,
) {
  busyId.value = account.id
  actionError.value = null
  const res = await request()
  busyId.value = null
  if (!res.ok) {
    actionError.value = res.error ? handleError(res.error) : null
    return false
  }
  return true
}

async function toggle(account: InviteAccount) {
  if (await run(account, () => api.adminInviteSetActive(account.id, !account.is_active))) {
    await load(true)
  }
}

// Ditolak server kalau nama sedang dipakai registrasi aktif. Pesannya tampil di bawah daftar.
async function move(account: InviteAccount) {
  if (await run(account, () => api.adminInviteMove(account.id, otherTier.value))) {
    await load(true)
    emit('moved')
  }
}

// Pindah batch dibuka per baris: pilih batch tujuan, lalu simpan. Ditolak server kalau nama sedang dipakai.
const movingId = ref<string | null>(null)
const moveTarget = ref('')

function startMoveBatch(account: InviteAccount) {
  movingId.value = account.id
  moveTarget.value = account.batch_id
  actionError.value = null
}

async function moveBatch(account: InviteAccount) {
  if (moveTarget.value === account.batch_id) {
    movingId.value = null
    return
  }
  if (await run(account, () => api.adminInviteMoveBatch(account.id, moveTarget.value))) {
    movingId.value = null
    await load(true)
    emit('changed')
  }
}

function statusText(a: InviteAccount): string {
  if (!a.is_active) {
    return a.registration_code ? `Nonaktif, tetap dipakai ${a.registration_code}` : 'Nonaktif'
  }
  return a.registration_code ? `Dipakai ${a.registration_code}` : 'Belum dipakai'
}
</script>

<template>
  <BasePanel :aria-labelledby="titleId">
    <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
      <h2 :id="titleId" class="text-2xl">Daftar {{ label }}</h2>
      <p v-if="list.kind === 'ready'" class="font-mono text-sm tabular-nums text-fg-muted">
        {{ activeCount }} aktif dari {{ accounts.length }} nama
      </p>
    </div>
    <p class="mt-2 text-fg-muted">{{ description }}</p>

    <form class="mt-6 flex flex-col gap-3" novalidate @submit.prevent="add">
      <label :for="textareaId" class="text-sm font-medium text-fg">Nama akun {{ label }}</label>
      <textarea
        :id="textareaId"
        ref="textarea"
        v-model="namesText"
        rows="5"
        :disabled="adding"
        :aria-invalid="addError ? true : undefined"
        :aria-describedby="`${textareaId}-hint${addError ? ` ${textareaId}-error` : ''}`"
        class="w-full min-w-0 rounded-paper border bg-void px-4 py-3 font-mono text-fg transition-colors placeholder:text-fg-muted focus:border-paper disabled:cursor-not-allowed disabled:opacity-60"
        :class="addError ? 'border-error' : 'border-line'"
        @input="addError = null"
      />
      <p :id="`${textareaId}-hint`" class="text-sm text-fg-muted">
        Satu nama per baris, maksimal {{ MAX_BATCH }} sekali tambah. Bisa ditempel langsung dari
        satu kolom Excel.
      </p>
      <p v-if="addError" :id="`${textareaId}-error`" class="text-sm text-error">{{ addError }}</p>
      <label :for="batchSelectId" class="text-sm font-medium text-fg">Batch untuk nama baru</label>
      <select
        :id="batchSelectId"
        v-model="batchId"
        :disabled="adding || batches.length === 0"
        class="min-h-11 w-full min-w-0 rounded-paper border border-line bg-void px-4 text-fg focus:border-paper sm:w-auto"
      >
        <option v-if="batches.length === 0" value="">Belum ada batch</option>
        <option v-for="b in batches" :key="b.id" :value="b.id">{{ b.name }}</option>
      </select>
      <BaseButton type="submit" :loading="adding" class="sm:self-start">
        {{ adding ? 'Menambahkan...' : `Tambah ke daftar ${label}` }}
      </BaseButton>
    </form>

    <div role="status">
      <div v-if="report" class="mt-4 rounded-paper border border-line/60 p-4 text-sm">
        <p v-if="report.added.length > 0">Ditambah: {{ report.added.length }} nama.</p>
        <p v-if="report.reactivated.length > 0">
          Diaktifkan lagi: {{ report.reactivated.length }} nama.
        </p>
        <p v-if="report.existing.length > 0" class="text-fg-muted">
          Sudah ada di daftar: {{ report.existing.length }} nama.
        </p>
        <template v-if="report.rejected.length > 0">
          <p class="mt-2 text-error">
            Ditolak: {{ report.rejected.length }} nama. Perbaiki di kotak di atas, lalu tambah lagi.
          </p>
          <ul class="mt-1 flex flex-col gap-1">
            <li v-for="(r, i) in report.rejected" :key="i" class="break-all">
              <span class="font-mono">{{ r.account_name }}</span>
              <span class="text-fg-muted">: {{ r.message }}</span>
            </li>
          </ul>
        </template>
      </div>
    </div>

    <div class="mt-8 border-t border-line/40 pt-6">
      <div v-if="list.kind === 'loading'" aria-busy="true" class="flex flex-col gap-3">
        <span class="sr-only">Memuat daftar {{ label }}...</span>
        <BaseSkeleton class="h-12 w-full" />
        <BaseSkeleton class="h-6 w-full" />
        <BaseSkeleton class="h-6 w-full" />
      </div>

      <div v-else-if="list.kind === 'error'" role="alert">
        <p class="font-heading text-xl font-bold">Daftar {{ label }} gagal dimuat.</p>
        <p class="mt-2 text-fg-muted">{{ list.message }}</p>
        <BaseButton variant="outline" class="mt-6" block @click="load()">Coba lagi</BaseButton>
      </div>

      <p v-else-if="accounts.length === 0" class="text-fg-muted">
        Belum ada nama di daftar {{ label }}.
      </p>

      <template v-else>
        <BaseField
          v-model="query"
          :label="`Cari nama akun ${label}`"
          autocomplete="off"
          :maxlength="50"
        />
        <p v-if="filtered.length === 0" class="mt-4 text-fg-muted">
          Tidak ada nama yang cocok dengan pencarian.
        </p>
        <ul v-else class="mt-4 border-t border-line/40">
          <li
            v-for="a in filtered"
            :key="a.id"
            class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 border-b border-line/40 py-2"
          >
            <div class="min-w-0">
              <p class="break-all font-mono" :class="a.is_active ? 'text-fg' : 'text-fg-muted'">
                {{ a.account_name }}
              </p>
              <p class="text-sm text-fg-muted">
                {{ statusText(a) }}. Batch:
                <span class="break-all text-fg">{{ a.batch_name }}</span>
              </p>
            </div>
            <div class="flex flex-wrap gap-x-2">
              <BaseButton
                variant="text"
                :loading="busyId === a.id"
                :disabled="busyId !== null && busyId !== a.id"
                @click="move(a)"
              >
                Pindah ke {{ otherLabel }}
                <span class="sr-only">{{ a.account_name }}</span>
              </BaseButton>
              <BaseButton variant="text" :disabled="busyId !== null" @click="startMoveBatch(a)">
                Pindah batch
                <span class="sr-only">{{ a.account_name }}</span>
              </BaseButton>
              <BaseButton variant="text" :disabled="busyId !== null" @click="toggle(a)">
                {{ a.is_active ? 'Nonaktifkan' : 'Aktifkan lagi' }}
                <span class="sr-only">{{ a.account_name }}</span>
              </BaseButton>
            </div>
            <form
              v-if="movingId === a.id"
              class="flex w-full flex-wrap items-end gap-2 pb-2"
              @submit.prevent="moveBatch(a)"
            >
              <label class="flex min-w-0 flex-col gap-1 text-sm">
                <span class="wrap-anywhere">Batch baru untuk {{ a.account_name }}</span>
                <select
                  v-model="moveTarget"
                  class="min-h-11 min-w-0 rounded-paper border border-line bg-void px-4 text-fg focus:border-paper"
                >
                  <option v-for="b in batches" :key="b.id" :value="b.id">{{ b.name }}</option>
                </select>
              </label>
              <BaseButton type="submit" variant="outline" :loading="busyId === a.id">
                Simpan batch <span class="sr-only">{{ a.account_name }}</span>
              </BaseButton>
              <BaseButton variant="text" @click="movingId = null">Batal</BaseButton>
            </form>
          </li>
        </ul>
      </template>

      <div role="status">
        <p v-if="actionError" class="mt-4 text-sm text-error">{{ actionError }}</p>
      </div>
    </div>
  </BasePanel>
</template>
