<script setup lang="ts">
import { computed, ref, useSlots, watch, type CSSProperties } from 'vue'
import { LoaderCircle, Maximize2, Minimize2, X } from '@lucide/vue'
import {
  Dialog,
  DialogContent,
  DialogTitle,
} from '@/components/ui/dialog'
import { cn } from '@/lib/utils'
import DsButton from '../Button/Button.vue'
import type { DsDialogEmits, DsDialogProps } from './types'

const props = withDefaults(defineProps<DsDialogProps>(), {
  title: '',
  confirmText: '确定',
  cancelText: '取消',
  confirmVariant: 'primary',
  confirmDisabled: false,
  confirmLoading: false,
  hideFooter: false,
  showCancel: true,
  showConfirm: true,
  showFullscreen: false,
  showClose: true,
  closeOnEsc: true,
  closeOnOverlay: true,
  width: '28rem',
  maxHeight: '85vh',
})

const emit = defineEmits<DsDialogEmits>()
const slots = useSlots()

/** 头部 40×40 图标按钮的共用样式，避免撑高 Header。 */
const headerIconButtonClass = [
  '!h-10 !w-10 shrink-0 !rounded-lg !bg-white/20 !p-0 !text-white',
  'hover:!bg-white/30 hover:!text-white',
  'active:!scale-95 motion-reduce:active:!scale-100',
  '[&_svg]:!size-5 [&_svg]:!text-white',
].join(' ')

/** 非受控时的内部全屏状态。 */
const innerFullscreen = ref(false)

/** 当前是否处于全屏。优先使用受控的 fullscreen。 */
const isFullscreen = computed(() => props.fullscreen ?? innerFullscreen.value)

/** 是否渲染页脚：兼容 hideFooter，并在没有任何操作时隐藏。 */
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

/** 把宽度或高度规范成 CSS 值。 */
function normalizeSize(value: string | number): string {
  return typeof value === 'number' ? `${value}px` : value
}

/** 非全屏时应用宽度与最大高度。 */
const contentStyle = computed((): CSSProperties => {
  if (isFullscreen.value) {
    return { width: '100%', maxWidth: '100%', height: '100%', maxHeight: '100%' }
  }
  const style: CSSProperties = {}
  if (props.width != null && props.width !== '') {
    const width = normalizeSize(props.width)
    style.width = width
    style.maxWidth = width
  }
  if (props.maxHeight != null && props.maxHeight !== '') {
    style.maxHeight = normalizeSize(props.maxHeight)
  }
  return style
})

/** 同步开关。关闭时沿用旧行为发出 cancel，并补发 close。 */
function onOpenChange(open: boolean) {
  if (!open && props.confirmLoading) return
  emit('update:modelValue', open)
  if (!open) {
    emit('cancel')
    emit('close')
    resetInternalFullscreen()
  }
}

/** 关闭对话框（关闭按钮）。 */
function onClose() {
  if (props.confirmLoading) return
  onOpenChange(false)
}

/** 点击取消：触发 cancel 并关闭（与旧实现一致）。 */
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
  if (props.form) return
  emit('confirm')
}

/** 切换或恢复全屏，并通知外部。 */
function toggleFullscreen() {
  const next = !isFullscreen.value
  if (props.fullscreen === undefined) innerFullscreen.value = next
  emit('update:fullscreen', next)
  emit('fullscreen-change', next)
}

/** 仅重置内部全屏状态，避免干扰受控用法。 */
function resetInternalFullscreen() {
  if (props.fullscreen !== undefined || !innerFullscreen.value) return
  innerFullscreen.value = false
  emit('update:fullscreen', false)
  emit('fullscreen-change', false)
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

watch(
  () => props.modelValue,
  (open) => {
    if (!open) resetInternalFullscreen()
  },
)
</script>

<template>
  <Dialog :open="modelValue" @update:open="onOpenChange">
    <DialogContent
      hide-close
      :aria-describedby="undefined"
      :style="contentStyle"
      :class="cn(
        'flex flex-col gap-0 overflow-hidden border-border bg-surface p-0 font-sans text-fg shadow-dropdown',
        '!rounded-ds-xl sm:!rounded-ds-xl',
        'motion-reduce:animate-none motion-reduce:transition-none',
        isFullscreen && 'left-0 top-0 h-full w-full max-h-none translate-x-0 translate-y-0 !rounded-none sm:!rounded-none',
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
            v-if="showFullscreen"
            type="button"
            variant="ghost"
            :aria-label="isFullscreen ? '退出全屏' : '全屏'"
            :aria-pressed="isFullscreen"
            :class="headerIconButtonClass"
            @click="toggleFullscreen"
          >
            <Minimize2 v-if="isFullscreen" />
            <Maximize2 v-else />
          </DsButton>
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
        class="flex min-h-[80px] shrink-0 items-center justify-between gap-3 border-t border-[#E5E7EB] px-6 py-4"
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
                :type="form ? 'submit' : 'button'"
                :form="form"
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
  </Dialog>
</template>
