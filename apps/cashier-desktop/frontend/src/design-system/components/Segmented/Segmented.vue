<script setup lang="ts">
import type { DsSegmentedEmits, DsSegmentedOption, DsSegmentedProps } from './types'
import { cn } from '@/lib/utils'
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = withDefaults(defineProps<DsSegmentedProps>(), { size: 'md' })
const emit = defineEmits<DsSegmentedEmits>()

const rootRef = ref<HTMLElement | null>(null)
const buttonRefs = ref<HTMLElement[]>([])
const indicator = ref({ x: 0, width: 0, ready: false })
let resizeObserver: ResizeObserver | null = null

/** 记录每个选项按钮的 DOM，供滑块定位。 */
function setButtonRef(el: unknown, index: number) {
  if (el instanceof HTMLElement)
    buttonRefs.value[index] = el
}

/** 把滑块对齐到当前选中按钮的位置和宽度。 */
function syncIndicator() {
  const index = props.options.findIndex(option => option.value === props.modelValue)
  const el = index >= 0 ? buttonRefs.value[index] : undefined
  if (!el) {
    indicator.value.ready = false
    return
  }
  indicator.value = { x: el.offsetLeft, width: el.offsetWidth, ready: true }
}

/** 切换选中项。 */
function select(option: DsSegmentedOption) {
  if (option.disabled || option.value === props.modelValue)
    return
  emit('update:modelValue', option.value)
  emit('change', option.value)
}

watch(() => props.modelValue, () => nextTick(syncIndicator))
watch(() => props.options, () => nextTick(syncIndicator), { deep: true })

onMounted(() => {
  syncIndicator()
  if (rootRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => syncIndicator())
    resizeObserver.observe(rootRef.value)
  }
})

onBeforeUnmount(() => resizeObserver?.disconnect())
</script>

<template>
  <div
    ref="rootRef"
    :class="cn('relative inline-flex select-none items-center gap-1 rounded-full border border-solid border-border bg-surface-secondary p-1 font-sans', props.size === 'sm' ? 'h-10' : 'h-12')"
    role="tablist"
  >
    <span
      aria-hidden="true"
      class="pointer-events-none absolute inset-y-1 left-0 rounded-full bg-surface shadow-card transition-all duration-300 ease-[cubic-bezier(0.22,1,0.36,1)]"
      :style="{ transform: `translateX(${indicator.x}px)`, width: `${indicator.width}px`, opacity: indicator.ready ? 1 : 0 }"
    />
    <button
      v-for="(option, index) in options"
      :key="option.value"
      :ref="(el) => setButtonRef(el, index)"
      type="button"
      role="tab"
      :aria-selected="modelValue === option.value"
      :disabled="option.disabled"
      :class="cn(
        'relative z-10 inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-full border-none bg-transparent font-medium transition-colors duration-200 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-100',
        props.size === 'sm' ? 'h-8 px-3 text-[13px]' : 'h-10 px-5 text-sm',
        modelValue === option.value ? 'text-fg' : 'text-fg-muted hover:text-fg',
        option.disabled && 'cursor-not-allowed opacity-50',
      )"
      @click="select(option)"
    >
      <component :is="option.icon" v-if="option.icon" :size="16" class="shrink-0" />
      {{ option.label }}
    </button>
  </div>
</template>
