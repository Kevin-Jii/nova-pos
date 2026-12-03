<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { isVNode, type VNode } from 'vue'
import { AlertTriangle, CircleCheck, CircleX, Info, X } from '@lucide/vue'
import { DsButton } from '@/design-system/components/Button'
import { cn } from '@/lib/utils'
import type { MessageType } from './types'

const props = defineProps<{
  /** 消息文字，可以是字符串或 VNode。 */
  message: string | VNode
  /** 主题。 */
  type: MessageType
  /** 自定义图标类名，传入后覆盖主题图标。 */
  iconClass: string
  /** 是否将字符串 message 作为 HTML 片段渲染。 */
  useHtml: boolean
  /** 自定义类名。 */
  customClass: string
  /** 是否显示关闭按钮。 */
  showClose: boolean
  /** 文字是否居中。 */
  center: boolean
  /** 距离窗口顶部的像素偏移。 */
  top: number
  /** 是否处于可见状态，用于进入/离开动画。 */
  visible: boolean
}>()

const emit = defineEmits<{
  close: []
  'update:height': [height: number]
}>()

const rootRef = ref<HTMLElement | null>(null)
let resizeObserver: ResizeObserver | null = null

const toneClass = computed(() => {
  if (props.type === 'success') return 'text-success'
  if (props.type === 'warning') return 'text-warning'
  if (props.type === 'error') return 'text-danger'
  return 'text-info'
})

const iconComponent = computed(() => {
  if (props.type === 'success') return CircleCheck
  if (props.type === 'warning') return AlertTriangle
  if (props.type === 'error') return CircleX
  return Info
})

const liveRole = computed(() => (props.type === 'error' ? 'alert' : 'status'))
const livePoliteness = computed(() => (props.type === 'error' ? 'assertive' : 'polite'))

const isVNodeMessage = computed(() => isVNode(props.message))
const stringMessage = computed(() => (typeof props.message === 'string' ? props.message : ''))
const useHtml = computed(() => props.useHtml && typeof props.message === 'string')
const vnodeWrapper = computed(() => {
  if (!isVNode(props.message)) return null
  const node = props.message
  return { render: () => node }
})

/** 把当前条目的真实高度回传给队列，便于重新堆叠。 */
function reportHeight() {
  const height = rootRef.value?.getBoundingClientRect().height ?? 0
  if (height > 0) emit('update:height', Math.round(height))
}

onMounted(() => {
  reportHeight()
  if (typeof ResizeObserver === 'function' && rootRef.value) {
    resizeObserver = new ResizeObserver(() => reportHeight())
    resizeObserver.observe(rootRef.value)
  }
})

onUnmounted(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
})

watch(() => props.message, () => {
  requestAnimationFrame(reportHeight)
})
</script>

<template>
  <div
    ref="rootRef"
    class="ds-message-item pointer-events-auto absolute left-1/2 flex w-max min-w-[280px] max-w-[420px] items-start gap-2.5 rounded-ds-md border border-border bg-surface px-3.5 py-3 shadow-dropdown"
    :class="cn(customClass)"
    :style="{ top: `${top}px` }"
    :data-visible="visible ? 'true' : 'false'"
    :data-type="type"
    :role="liveRole"
    :aria-live="livePoliteness"
    aria-atomic="true"
  >
    <i
      v-if="iconClass"
      :class="iconClass"
      class="mt-0.5 inline-flex size-5 shrink-0 items-center justify-center"
      aria-hidden="true"
    />
    <component
      :is="iconComponent"
      v-else
      class="mt-0.5 size-5 shrink-0"
      :class="toneClass"
      aria-hidden="true"
    />

    <div
      class="min-w-0 flex-1 text-body text-fg"
      :class="center ? 'text-center' : 'text-left'"
    >
      <span v-if="useHtml" class="ds-message-html break-words" v-html="stringMessage" />
      <component :is="vnodeWrapper" v-else-if="isVNodeMessage" />
      <span v-else class="break-words whitespace-pre-wrap">{{ stringMessage }}</span>
    </div>

    <DsButton
      v-if="showClose"
      variant="ghost"
      type="button"
      class="!h-7 !w-7 !min-w-0 shrink-0 !p-0 text-fg-muted hover:text-fg"
      aria-label="关闭"
      @click="emit('close')"
    >
      <X class="size-4" />
    </DsButton>
  </div>
</template>

<style scoped>
.ds-message-item {
  transform: translate(-50%, -8px);
  opacity: 0;
  transition: opacity 0.2s ease, transform 0.2s ease, top 0.2s ease;
}

.ds-message-item[data-visible='true'] {
  transform: translate(-50%, 0);
  opacity: 1;
}

.ds-message-item[data-visible='false'] {
  transform: translate(-50%, -8px);
  opacity: 0;
}

.ds-message-html :deep(a) {
  color: var(--info);
  text-decoration: underline;
}

@media (prefers-reduced-motion: reduce) {
  .ds-message-item {
    transform: translate(-50%, 0);
    transition: opacity 0.15s ease;
  }

  .ds-message-item[data-visible='true'],
  .ds-message-item[data-visible='false'] {
    transform: translate(-50%, 0);
  }
}
</style>
