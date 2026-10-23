<script setup lang="ts">
defineProps<{ label: string; value: string; detail: string; tone?: string }>()
</script>
<template><div class="rounded-xl border border-slate-700/80 bg-slate-800/60 p-4"><div class="mb-2 text-xs font-medium uppercase tracking-wider text-slate-400">{{ label }}</div><div class="text-2xl font-bold text-white">{{ value }}</div><div :class="['mt-1 text-xs', tone || 'text-emerald-400']">{{ detail }}</div></div></template>
