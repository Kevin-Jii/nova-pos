<script setup lang="ts">
import { computed } from 'vue'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger'
    size?: 'default' | 'emphasis'
    type?: 'button' | 'submit' | 'reset'
    disabled?: boolean
    block?: boolean
  }>(),
  {
    variant: 'primary',
    size: 'default',
    type: 'button',
    disabled: false,
    block: false,
  },
)

const classes = computed(() =>
  cn(
    'inline-flex items-center justify-center gap-2 font-semibold font-sans select-none',
    'transition-colors duration-150 ease-out',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 focus-visible:ring-offset-2 focus-visible:ring-offset-background',
    'disabled:pointer-events-none disabled:opacity-40',
    props.block && 'w-full',
    props.size === 'emphasis'
      ? 'h-12 px-6 text-base rounded-ds-lg shadow-card'
      : 'h-10 px-4 text-sm rounded-ds-md',
    props.variant === 'primary' &&
      'bg-primary text-white hover:bg-primary-hover active:bg-primary-active',
    props.variant === 'secondary' &&
      'bg-surface text-fg border border-border-strong hover:bg-surface-secondary active:bg-surface-secondary',
    props.variant === 'ghost' &&
      'bg-transparent text-fg-secondary hover:bg-surface-secondary hover:text-fg active:bg-surface-secondary',
    props.variant === 'danger' &&
      'bg-danger text-white hover:bg-[#B91C1C] active:bg-[#991B1B]',
  ),
)
</script>

<template>
  <button :type="type" :disabled="disabled" :class="classes">
    <slot />
  </button>
</template>
