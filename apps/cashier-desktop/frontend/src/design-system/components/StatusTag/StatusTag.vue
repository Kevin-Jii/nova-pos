<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { computed } from 'vue'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    tone?: 'success' | 'warning' | 'danger' | 'info' | 'neutral'
    class?: HTMLAttributes['class']
  }>(),
  { tone: 'neutral' },
)

const classes = computed(() =>
  cn(
    'h-6 gap-1 border-0 px-2 py-0 font-sans text-xs font-medium whitespace-nowrap shadow-none',
    '!rounded-ds-sm hover:bg-transparent focus:ring-0 focus:ring-offset-0',
    props.tone === 'success' && 'bg-success-subtle text-success hover:bg-success-subtle',
    props.tone === 'warning' && 'bg-warning-subtle text-warning hover:bg-warning-subtle',
    props.tone === 'danger' && 'bg-danger-subtle text-danger hover:bg-danger-subtle',
    props.tone === 'info' && 'bg-info-subtle text-info hover:bg-info-subtle',
    props.tone === 'neutral' && 'bg-surface-secondary text-fg-secondary hover:bg-surface-secondary',
    props.class,
  ),
)
</script>

<template>
  <Badge variant="outline" :class="classes">
    <slot />
  </Badge>
</template>
