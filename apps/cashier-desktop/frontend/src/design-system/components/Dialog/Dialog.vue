<script setup lang="ts">
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { cn } from '@/lib/utils'
import DsButton from '../Button/Button.vue'

withDefaults(
  defineProps<{
    modelValue: boolean
    title?: string
    confirmText?: string
    cancelText?: string
    confirmVariant?: 'primary' | 'secondary' | 'ghost' | 'danger'
    confirmDisabled?: boolean
    hideFooter?: boolean
  }>(),
  {
    confirmText: '确认',
    cancelText: '取消',
    confirmVariant: 'primary',
    confirmDisabled: false,
    hideFooter: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  confirm: []
  cancel: []
}>()

/** 同步对话框开关，关闭时同时发出取消事件。 */
function onOpenChange(open: boolean) {
  emit('update:modelValue', open)
  if (!open) emit('cancel')
}

/** 确认对话框，由外部决定是否关闭。 */
function confirm() {
  emit('confirm')
}
</script>

<template>
  <Dialog :open="modelValue" @update:open="onOpenChange">
    <DialogContent
      :aria-describedby="undefined"
      :class="cn(
        'max-w-md gap-0 border-border bg-surface p-0 font-sans text-fg shadow-dropdown',
        '!rounded-ds-xl sm:!rounded-ds-xl',
      )"
    >
      <DialogHeader
        v-if="title || $slots.title"
        class="space-y-0 px-6 pb-3 pr-12 pt-5 text-left"
      >
        <DialogTitle class="text-lg font-semibold tracking-tight text-fg">
          <slot name="title">{{ title }}</slot>
        </DialogTitle>
      </DialogHeader>
      <div class="px-6 py-2 text-body text-fg-secondary">
        <slot />
      </div>
      <DialogFooter
        v-if="!hideFooter"
        class="flex-row justify-end gap-2 px-6 pb-5 pt-4 sm:justify-end"
      >
        <slot name="footer">
          <DsButton variant="ghost" @click="onOpenChange(false)">{{ cancelText }}</DsButton>
          <DsButton :variant="confirmVariant" :disabled="confirmDisabled" @click="confirm">
            {{ confirmText }}
          </DsButton>
        </slot>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
