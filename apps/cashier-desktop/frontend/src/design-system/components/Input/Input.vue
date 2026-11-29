<script setup lang="ts">
import { computed, useAttrs } from 'vue'
import { cn } from '@/lib/utils'

defineOptions({ inheritAttrs: false })

const props = withDefaults(
  defineProps<{
    id?: string
    label?: string
    placeholder?: string
    error?: string
    disabled?: boolean
    modelValue?: string | number
    type?: string
  }>(),
  {
    type: 'text',
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const attrs = useAttrs()

const inputId = computed(() => props.id || (attrs.id as string | undefined))
const errorId = computed(() => (props.error && inputId.value ? `${inputId.value}-error` : undefined))

const inputAttrs = computed(() => {
  const rest = { ...attrs }
  delete rest.class
  delete rest.id
  return rest
})

const inputClass = computed(() =>
  cn(
    'box-border m-0 w-full h-10 appearance-none px-3 font-sans text-body text-fg bg-surface rounded-ds-md shadow-none [outline:none]',
    'border border-solid border-border transition-colors duration-150',
    'placeholder:text-fg-placeholder',
    'hover:border-border-strong',
    'focus:[outline:none] focus:border-primary focus:ring-2 focus:ring-brand-100 focus:ring-offset-0',
    '[&:-webkit-autofill]:shadow-[inset_0_0_0_1000px_var(--surface)] [&:-webkit-autofill]:[-webkit-text-fill-color:var(--text-primary)]',
    'disabled:bg-surface-secondary disabled:text-fg-muted disabled:cursor-not-allowed disabled:hover:border-border',
    props.error && 'border-danger focus:border-danger focus:ring-danger-subtle',
  ),
)

/** 处理输入框内容变化并同步到外部。 */
function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLInputElement).value)
}
</script>

<template>
  <label :class="cn('flex flex-col gap-1.5 font-sans', attrs.class as string | undefined)">
    <span
      v-if="label"
      class="text-sm font-medium text-fg-secondary"
    >{{ label }}</span>
    <input
      :id="inputId"
      :type="type"
      :value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      :class="inputClass"
      :aria-invalid="error ? true : undefined"
      :aria-describedby="errorId"
      v-bind="inputAttrs"
      @input="onInput"
    />
    <span
      v-if="error"
      :id="errorId"
      class="text-sm text-danger"
    >{{ error }}</span>
  </label>
</template>
