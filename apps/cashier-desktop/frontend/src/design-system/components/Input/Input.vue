<script setup lang="ts">
import { computed, useAttrs } from 'vue'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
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

/** 把输入值同步为字符串并回传给外部。 */
function onUpdate(value: string | number) {
  emit('update:modelValue', String(value))
}
</script>

<template>
  <div :class="cn('flex flex-col gap-1.5 font-sans', attrs.class as string | undefined)">
    <Label
      v-if="label"
      :for="inputId"
      class="text-fg-secondary"
    >{{ label }}</Label>
    <Input
      :id="inputId"
      :type="type"
      :model-value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      :aria-invalid="error ? true : undefined"
      :aria-describedby="errorId"
      :class="error ? 'border-danger focus:border-danger focus:ring-danger-subtle focus-visible:border-danger focus-visible:ring-danger-subtle' : undefined"
      v-bind="inputAttrs"
      @update:model-value="onUpdate"
    />
    <span
      v-if="error"
      :id="errorId"
      class="text-sm text-danger"
    >{{ error }}</span>
  </div>
</template>
