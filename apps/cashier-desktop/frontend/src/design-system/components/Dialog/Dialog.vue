<script setup lang="ts">
import { computed } from 'vue'
import { X } from '@lucide/vue'
import { cn } from '@/lib/utils'
import DsButton from '../Button/Button.vue'

const props = withDefaults(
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

const titleId = computed(() => 'ds-dialog-title')

/** 关闭对话框。 */
function close() {
  emit('update:modelValue', false)
  emit('cancel')
}

/** 确认对话框并关闭。 */
function confirm() {
  emit('confirm')
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="fixed inset-0 z-50 flex items-center justify-center p-6 font-sans"
    >
      <div
        class="absolute inset-0 bg-overlay"
        aria-hidden="true"
        @click="close"
      />
      <div
        role="dialog"
        aria-modal="true"
        :aria-labelledby="title ? titleId : undefined"
        :class="cn('relative z-10 w-full max-w-md bg-surface rounded-ds-xl shadow-dropdown border border-border')"
      >
        <div class="flex items-start justify-between gap-4 px-6 pt-5 pb-3">
          <h2
            v-if="title || $slots.title"
            :id="titleId"
            class="m-0 text-lg font-semibold text-fg tracking-tight"
          >
            <slot name="title">{{ title }}</slot>
          </h2>
          <button
            type="button"
            class="inline-flex items-center justify-center w-8 h-8 -mr-1 text-fg-muted bg-transparent border-0 rounded-ds-sm hover:bg-surface-secondary hover:text-fg"
            aria-label="关闭"
            @click="close"
          >
            <X :size="16" />
          </button>
        </div>
        <div class="px-6 py-2 text-body text-fg-secondary">
          <slot />
        </div>
        <div
          v-if="!hideFooter"
          class="flex items-center justify-end gap-2 px-6 pt-4 pb-5"
        >
          <slot name="footer">
            <DsButton variant="ghost" @click="close">{{ cancelText }}</DsButton>
            <DsButton :variant="confirmVariant" :disabled="confirmDisabled" @click="confirm">
              {{ confirmText }}
            </DsButton>
          </slot>
        </div>
      </div>
    </div>
  </Teleport>
</template>
