<script setup lang="ts">
import { computed } from 'vue'
import { cn } from '@/lib/utils'
const props = withDefaults(defineProps<{ variant?: 'default'|'secondary'|'ghost'|'success'; size?: 'default'|'lg' }>(), { variant: 'default', size: 'default' })
const classes = computed(() => cn('inline-flex items-center justify-center rounded-lg font-semibold transition-colors focus:outline-none disabled:opacity-50', props.size === 'lg' ? 'h-12 px-5 text-base' : 'h-10 px-4 text-sm', props.variant === 'secondary' && 'bg-slate-700 text-slate-100 hover:bg-slate-600', props.variant === 'ghost' && 'text-slate-400 hover:bg-slate-800 hover:text-white', props.variant === 'success' && 'bg-emerald-500 text-white hover:bg-emerald-400', props.variant === 'default' && 'bg-indigo-500 text-white hover:bg-indigo-400'))
</script>
<template><button :class="classes"><slot /></button></template>
