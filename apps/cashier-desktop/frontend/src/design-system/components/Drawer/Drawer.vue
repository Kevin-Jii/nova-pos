<script setup lang="ts">
import { computed, useSlots, type CSSProperties } from 'vue'
import { LoaderCircle, X } from '@lucide/vue'
import { DialogContent, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'radix-vue'
import { cn } from '@/lib/utils'
import DsButton from '../Button/Button.vue'
import type { DsDrawerEmits, DsDrawerProps } from './types'

const props = withDefaults(defineProps<DsDrawerProps>(), {
  title: '',
  side: 'right',
  width: '32rem',
  cancelText: '取消',
  confirmText: '确定',
  confirmVariant: 'primary',
  confirmDisabled: false,
  confirmLoading: false,
  hideFooter: false,
  showCancel: true,
  showConfirm: true,
  showClose: true,
  closeOnEsc: true,
  closeOnOverlay: true,
})

const emit = defineEmits<DsDrawerEmits>()
const slots = useSlots()

/** 头部 40×40 图标按钮的共用样式，与 DsDialog 保持一致。 */
const headerIconButtonClass = [
  '!h-10 !w-10 shrink-0 !rounded-lg !bg-white/20 !p-0 !text-white',
  'hover:!bg-white/30 hover:!text-white',
  'active:!scale-95 motion-reduce:active:!scale-100',
  '[&_svg]:!size-5 [&_svg]:!text-white',
].join(' ')

/** 是否渲染页脚：hideFooter 时隐藏，取消/确认都隐藏且无插槽时也隐藏。 */
const showFooter = computed(() => {
  if (props.hideFooter) return false
  return Boolean(
    slots['footer-left']
    || slots['footer-right']
    || slots.footer
    || props.showCancel
    || props.showConfirm,
  )
})

/** 是否使用旧版 footer 插槽作为右侧操作区。 */
const useLegacyFooter = computed(() => Boolean(slots.footer) && !slots['footer-right'])

/** 把宽度规范成 CSS 值。 */
function normalizeSize(value: string | number): string {
  return typeof value === 'number' ? `${value}px` : value
}

/** 抽屉宽度样式，最大不超过视口宽度。 */
const contentStyle = computed((): CSSProperties => {
  const width = normalizeSize(props.width)
  return { width, maxWidth: '100vw' }
})

/** 同步开关。关闭时沿用 DsDialog 行为发出 cancel，并补发 close。 */
function onOpenChange(open: boolean) {
  if (!open && props.confirmLoading) return
  emit('update:modelValue', open)
  if (!open) {
    emit('cancel')
    emit('close')
  }
}

/** 关闭抽屉（关闭按钮）。 */
function onClose() {
  if (props.confirmLoading) return
  onOpenChange(false)
}

/** 点击取消：触发 cancel 并关闭。 */
function onCancel() {
  if (props.confirmLoading) return
  onOpenChange(false)
}

/** 点击确认：不自动关闭；加载或禁用时忽略，避免重复提交。 */
function onConfirm(event?: Event) {
  if (props.confirmLoading || props.confirmDisabled) {
    event?.preventDefault()
    return
  }
  emit('confirm')
}

/** ESC 关闭的可配置拦截；加载中不允许关闭。 */
function onEscapeKeyDown(event: KeyboardEvent) {
  if (!props.closeOnEsc || props.confirmLoading) event.preventDefault()
}

/** 点击遮罩关闭的可配置拦截；加载中不允许关闭。 */
function onPointerDownOutside(event: Event) {
  if (!props.closeOnOverlay || props.confirmLoading) event.preventDefault()
}

/** 拦截遮罩交互，避免关闭配置被焦点外移绕过。 */
function onInteractOutside(event: Event) {
  if (!props.closeOnOverlay || props.confirmLoading) event.preventDefault()
}
</script>

<template>
  <DialogRoot :open="modelValue" @update:open="onOpenChange">
    <DialogPortal>
      <DialogOverlay
        class="fixed inset-0 z-50 bg-black/60 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0"
      />
      <DialogContent
        :aria-describedby="undefined"
        :style="contentStyle"
        :class="cn(
          'fixed inset-y-0 z-50 flex h-dvh max-h-dvh flex-col gap-0 overflow-hidden bg-surface p-0 font-sans text-fg shadow-dropdown outline-none duration-300',
          'motion-reduce:animate-none motion-reduce:transition-none',
          side === 'right'
            ? 'right-0 border-l border-solid border-border data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:slide-out-to-right data-[state=open]:slide-in-from-right'
            : 'left-0 border-r border-solid border-border data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:slide-out-to-left data-[state=open]:slide-in-from-left',
        )"
        @escape-key-down="onEscapeKeyDown"
        @pointer-down-outside="onPointerDownOutside"
        @interact-outside="onInteractOutside"
      >
        <header
          class="flex h-[72px] min-h-[72px] max-h-[72px] shrink-0 items-center overflow-hidden px-6 text-white"
          style="background: linear-gradient(110deg, #155EEF 0%, var(--nova-brand-600, #2563EB) 55%, var(--nova-brand-400, #60A5FA) 100%)"
        >
          <div
            v-if="icon || $slots['header-icon']"
            class="mr-3 flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-white/20"
          >
            <slot name="header-icon">
              <component :is="icon" class="size-5 shrink-0 text-white" />
            </slot>
          </div>
          <DialogTitle class="min-w-0 flex-1 truncate text-left text-xl font-semibold leading-tight tracking-tight text-white">
            <slot name="header-title">
              <slot name="title">{{ title }}</slot>
            </slot>
          </DialogTitle>
          <div class="ml-3 flex h-10 shrink-0 items-center gap-2">
            <DsButton
              v-if="showClose"
              type="button"
              variant="ghost"
              aria-label="关闭"
              :class="headerIconButtonClass"
              @click="onClose"
            >
              <X />
            </DsButton>
          </div>
        </header>

        <div class="min-h-0 flex-1 overflow-y-auto bg-white px-8 py-6 text-body text-fg">
          <slot />
        </div>

        <footer
          v-if="showFooter"
          class="flex shrink-0 items-center justify-between gap-3 border-t border-solid border-[#E5E7EB] px-6 py-3"
        >
          <div
            v-if="$slots['footer-left']"
            class="flex min-w-0 max-w-[17rem] shrink items-center overflow-hidden"
          >
            <div class="flex min-w-0 max-w-full items-center gap-2 overflow-hidden">
              <slot name="footer-left" />
            </div>
          </div>
          <div class="ml-auto flex shrink-0 items-center justify-end gap-2">
            <slot name="footer-right">
              <slot v-if="useLegacyFooter" name="footer" />
              <template v-else>
                <DsButton
                  v-if="showCancel"
                  type="button"
                  variant="secondary"
                  :disabled="confirmLoading"
                  @click="onCancel"
                >
                  {{ cancelText }}
                </DsButton>
                <DsButton
                  v-if="showConfirm"
                  type="button"
                  :variant="confirmVariant"
                  :disabled="confirmDisabled || confirmLoading"
                  @click="onConfirm"
                >
                  <LoaderCircle
                    v-if="confirmLoading"
                    class="animate-spin motion-reduce:animate-none"
                  />
                  {{ confirmText }}
                </DsButton>
              </template>
            </slot>
          </div>
        </footer>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
