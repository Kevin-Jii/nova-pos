<script setup lang="ts">
defineProps<{ label: string; value: string; detail: string; tone?: string }>()
</script>
<template>
  <div class="rounded-ds-lg border border-border bg-surface p-4 shadow-card">
    <div class="mb-2 text-xs font-medium uppercase tracking-wider text-fg-muted">{{ label }}</div>
    <div class="text-2xl font-bold text-fg">{{ value }}</div>
    <div :class="['mt-1 text-xs', tone || 'text-success']">{{ detail }}</div>
  </div>
</template>
