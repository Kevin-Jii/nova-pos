<script setup lang="ts">
import { computed } from 'vue'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    tone?: 'success' | 'warning' | 'danger' | 'info' | 'neutral'
  }>(),
  { tone: 'neutral' },
)

const classes = computed(() =>
  cn(
    'inline-flex items-center gap-1 h-6 px-2 font-sans text-xs font-medium rounded-ds-sm whitespace-nowrap',
    props.tone === 'success' && 'bg-success-subtle text-success',
    props.tone === 'warning' && 'bg-warning-subtle text-warning',
    props.tone === 'danger' && 'bg-danger-subtle text-danger',
    props.tone === 'info' && 'bg-info-subtle text-info',
    props.tone === 'neutral' && 'bg-surface-secondary text-fg-secondary',
  ),
)
</script>

<template>
  <span :class="classes">
    <slot />
  </span>
</template>
