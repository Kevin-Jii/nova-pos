<script setup lang="ts">
import { computed } from 'vue'
import { useLoading } from '@/composables/useLoading'
import TypewriterLoader from './TypewriterLoader.vue'

const props = withDefaults(defineProps<{
  /** 额外的显示开关，例如收银台 store 自己的 loading。 */
  active?: boolean
  label?: string
  /** global 固定在页面顶部；inline 跟在当前内容里。 */
  placement?: 'global' | 'inline'
}>(), {
  active: false,
  label: '',
  placement: 'global',
})

const loading = useLoading()
const shown = computed(() => props.placement === 'inline' || props.active || loading.visible.value)
const text = computed(() => {
  if (props.label) return props.label
  return props.placement === 'global' ? loading.message.value : ''
})
const blocking = computed(() => props.placement === 'global' && loading.blocking.value)
const color = computed(() => loading.color.value)
const colorDark = computed(() => loading.colorDark.value)
const statusText = computed(() => text.value || '正在加载')
</script>

<template>
  <Teleport to="body" :disabled="placement === 'inline'">
    <div
      v-if="shown"
      role="status"
      aria-live="polite"
      :aria-label="statusText"
      :class="placement === 'inline'
        ? 'relative flex min-h-12 items-center justify-center gap-2.5 text-sm text-fg-secondary'
        : ['fixed inset-0 z-[200]', blocking ? 'pointer-events-auto' : 'pointer-events-none']"
    >
      <div v-if="blocking" class="absolute inset-0 bg-[color-mix(in_srgb,var(--background)_72%,transparent)]" />
      <div
        class="overflow-hidden bg-[color-mix(in_srgb,var(--primary)_16%,transparent)]"
        :class="placement === 'inline' ? 'relative h-[3px] w-[72px] shrink-0 rounded-full' : 'absolute inset-x-0 top-0 h-[3px]'"
        aria-hidden="true"
      >
        <div class="absolute inset-y-0 left-0 w-[35%] animate-[loading-slide_1.2s_ease-in-out_infinite] bg-primary shadow-[0_0_18px_color-mix(in_srgb,var(--primary)_50%,transparent)] motion-reduce:w-full motion-reduce:animate-none motion-reduce:opacity-85 motion-reduce:shadow-none" />
      </div>
      <div
        v-if="blocking"
        class="absolute inset-0 z-[1] flex flex-col items-center justify-center gap-4 px-4"
      >
        <TypewriterLoader :color="color" :color-dark="colorDark" />
        <p
          v-if="text"
          class="m-0 whitespace-nowrap rounded-ds-md border border-solid border-border bg-surface px-3 py-1.5 text-sm text-fg shadow-card"
        >
          {{ text }}
        </p>
      </div>
      <p
        v-else-if="text"
        :class="placement === 'inline'
          ? 'm-0 text-sm text-fg-secondary'
          : 'absolute left-1/2 top-3 m-0 -translate-x-1/2 whitespace-nowrap rounded-ds-md border border-solid border-border bg-surface px-3 py-1.5 text-sm text-fg shadow-card'"
      >
        {{ text }}
      </p>
    </div>
  </Teleport>
</template>
