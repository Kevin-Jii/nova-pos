<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'
import { useVModel } from '@vueuse/core'

const props = defineProps<{
  defaultValue?: string | number
  modelValue?: string | number
  class?: HTMLAttributes['class']
}>()

const emits = defineEmits<{
  (e: 'update:modelValue', payload: string | number): void
}>()

const modelValue = useVModel(props, 'modelValue', emits, {
  passive: true,
  defaultValue: props.defaultValue,
})
</script>

<template>
  <input v-model="modelValue" :class="cn('box-border m-0 flex h-10 w-full appearance-none rounded-ds-md border border-solid border-border bg-surface px-3 py-2 font-sans text-sm text-fg shadow-none [outline:none] placeholder:text-fg-placeholder hover:border-border-strong focus:border-primary focus:[outline:none] focus:ring-2 focus:ring-brand-100 focus:ring-offset-0 focus-visible:border-primary focus-visible:[outline:none] focus-visible:ring-2 focus-visible:ring-brand-100 focus-visible:ring-offset-0 disabled:cursor-not-allowed disabled:bg-surface-secondary disabled:text-fg-muted disabled:opacity-100 [&:-webkit-autofill]:shadow-[inset_0_0_0_1000px_var(--surface)] [&:-webkit-autofill]:[-webkit-text-fill-color:var(--text-primary)]', props.class)">
</template>
