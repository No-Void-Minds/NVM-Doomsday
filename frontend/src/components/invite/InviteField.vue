<script setup lang="ts">
import { computed, useId, useTemplateRef } from 'vue'

// Kolom berbentuk pil untuk halaman undangan. Halaman admin tetap memakai BaseField.
const props = withDefaults(
  defineProps<{
    label: string
    type?: 'text' | 'email' | 'tel'
    hint?: string
    error?: string
    required?: boolean
    disabled?: boolean
    autocomplete?: string
    inputmode?: 'text' | 'email' | 'tel'
    maxlength?: number
    placeholder?: string
    // Textarea untuk alamat. Sudutnya tetap membulat senada dengan pil.
    rows?: number
  }>(),
  { type: 'text', required: false, disabled: false },
)

const model = defineModel<string>({ required: true })

const id = useId()
const hintId = `${id}-hint`
const errorId = `${id}-error`
const describedBy = computed(
  () => [props.hint && hintId, props.error && errorId].filter(Boolean).join(' ') || undefined,
)

const input = useTemplateRef<HTMLInputElement | HTMLTextAreaElement>('input')
const errorEl = useTemplateRef<HTMLParagraphElement>('errorEl')
// focusError: untuk kegagalan dari server, supaya pembaca layar langsung membacakan pesannya.
defineExpose({ focus: () => input.value?.focus(), focusError: () => errorEl.value?.focus() })

// Garis putih 70% di latar hijau gelap sekitar 5:1, di atas batas 3:1 untuk batas kolom.
const fieldClass =
  'w-full min-w-0 border bg-void/30 px-5 text-fg transition-colors placeholder:text-fg-muted focus:border-fg disabled:cursor-not-allowed disabled:opacity-60'
</script>

<template>
  <div class="flex min-w-0 flex-col gap-2">
    <label :for="id" class="text-sm font-medium text-fg">
      {{ label }}<span v-if="required" aria-hidden="true">*</span>
    </label>
    <textarea
      v-if="rows"
      :id="id"
      ref="input"
      v-model="model"
      :rows="rows"
      :required="required"
      :disabled="disabled"
      :autocomplete="autocomplete"
      :maxlength="maxlength"
      :placeholder="placeholder"
      :aria-invalid="error ? true : undefined"
      :aria-describedby="describedBy"
      class="resize-none rounded-3xl py-3"
      :class="[fieldClass, error ? 'border-error' : 'border-fg/70']"
    />
    <input
      v-else
      :id="id"
      ref="input"
      v-model="model"
      :type="type"
      :required="required"
      :disabled="disabled"
      :autocomplete="autocomplete"
      :inputmode="inputmode"
      :maxlength="maxlength"
      :placeholder="placeholder"
      :aria-invalid="error ? true : undefined"
      :aria-describedby="describedBy"
      class="min-h-12 rounded-full"
      :class="[fieldClass, error ? 'border-error' : 'border-fg/70']"
    />
    <p v-if="hint" :id="hintId" class="text-[13px] text-invite-hint">{{ hint }}</p>
    <p
      v-if="error"
      :id="errorId"
      ref="errorEl"
      tabindex="-1"
      class="flex items-start gap-1.5 text-sm text-error focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-fg"
    >
      <svg class="mt-0.5 size-4 shrink-0" viewBox="0 0 16 16" fill="none" aria-hidden="true">
        <circle cx="8" cy="8" r="6.5" stroke="currentColor" stroke-width="1.5" />
        <path d="M8 4.5v4" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" />
        <circle cx="8" cy="11" r="0.9" fill="currentColor" />
      </svg>
      <span>{{ error }}</span>
    </p>
  </div>
</template>
