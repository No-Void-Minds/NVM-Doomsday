<script setup lang="ts">
import { nextTick, ref, useId, useTemplateRef } from 'vue'

import { api } from '@/api/client'
import InviteField from '@/components/invite/InviteField.vue'
import PillButton from '@/components/invite/PillButton.vue'
import type { AccessCardData } from '@/lib/accessCard'
import { cleanAccount, emailProblem, validateUsername } from '@/lib/validation'

// Pendaftar yang kehilangan kartunya (ganti HP, hapus data browser) memulihkannya dengan email dan username TikTok
// yang sama dengan saat daftar. Kode ikut tampil hanya kalau admin sudah membukanya.
const emit = defineEmits<{ found: [card: AccessCardData, code: string | null] }>()

const formId = useId()
const open = ref(false)
const email = ref('')
const account = ref('')
const errors = ref<{ email?: string; account?: string }>({})
const failure = ref<string | null>(null)
const submitting = ref(false)
const emailField = useTemplateRef<InstanceType<typeof InviteField>>('emailField')
const accountField = useTemplateRef<InstanceType<typeof InviteField>>('accountField')

async function toggle() {
  open.value = !open.value
  if (open.value) {
    await nextTick()
    emailField.value?.focus()
  }
}

async function onSubmit() {
  const mail = email.value.trim().toLowerCase()
  const user = cleanAccount(account.value)
  errors.value = {
    email: emailProblem(mail) ?? undefined,
    account: validateUsername(user) ?? undefined,
  }
  failure.value = null
  if (errors.value.email) return emailField.value?.focus()
  if (errors.value.account) return accountField.value?.focus()

  submitting.value = true
  const res = await api.checkCard(mail, user)
  submitting.value = false
  if (!res.ok) {
    // 404 memakai satu pesan umum dari server, tanpa menyebut email atau username yang salah.
    failure.value = res.error.message
    return
  }
  const { type, attendees, code } = res.data
  emit(
    'found',
    { type, name: attendees[0]?.full_name ?? '', email: mail, account: user, attendees },
    code ?? null,
  )
}
</script>

<template>
  <div class="flex flex-col items-center gap-4">
    <button
      type="button"
      class="min-h-11 px-2 text-center underline underline-offset-4 hover:text-fg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
      :aria-expanded="open"
      :aria-controls="formId"
      @click="toggle"
    >
      Sudah pernah daftar? Cek kartu akses kamu di sini
    </button>
    <form
      v-show="open"
      :id="formId"
      novalidate
      aria-label="Cek kartu akses"
      class="flex w-full flex-col gap-5"
      @submit.prevent="onSubmit"
    >
      <fieldset :disabled="submitting" class="flex min-w-0 flex-col gap-5">
        <InviteField
          ref="emailField"
          v-model="email"
          label="Email"
          type="email"
          inputmode="email"
          autocomplete="email"
          :maxlength="254"
          placeholder="nama@email.com"
          :error="errors.email"
          required
        />
        <InviteField
          ref="accountField"
          v-model="account"
          label="Username TikTok"
          autocomplete="off"
          :maxlength="200"
          placeholder="@username"
          hint="Sama dengan saat daftar."
          :error="errors.account"
          required
        />
        <div role="alert" class="text-sm text-error">
          <p v-if="failure">{{ failure }}</p>
        </div>
        <PillButton type="submit" :loading="submitting" class="self-center">
          {{ submitting ? 'Mengecek...' : 'Cek kartu' }}
        </PillButton>
      </fieldset>
    </form>
  </div>
</template>
