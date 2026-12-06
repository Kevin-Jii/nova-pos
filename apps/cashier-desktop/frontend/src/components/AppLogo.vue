<script setup lang="ts">
withDefaults(defineProps<{
  size?: number
  label?: string
}>(), {
  size: 21,
})
</script>

<template>
  <svg
    class="app-logo"
    :width="size"
    :height="size"
    viewBox="0 0 256 256"
    fill="currentColor"
    xmlns="http://www.w3.org/2000/svg"
    :role="label ? 'img' : undefined"
    :aria-label="label || undefined"
    :aria-hidden="label ? undefined : 'true'"
    focusable="false"
  >
    <!-- 星 Λ 标志：去横笔的三角 Λ 之上悬一颗四角星（Nova 之星）。 -->
    <path d="M36 224 L106 84 H150 L220 224 H186 L128 128 L70 224 Z" />
    <path d="M128 20 C131.5 41 139 49 160 52 C139 55 131.5 63 128 86 C124.5 63 117 55 96 52 C117 49 124.5 41 128 20 Z" />
  </svg>
</template>
