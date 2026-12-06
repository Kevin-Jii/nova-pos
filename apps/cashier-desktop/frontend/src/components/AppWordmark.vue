<script setup lang="ts">
withDefaults(defineProps<{
  height?: number
  label?: string
}>(), {
  height: 28,
})
</script>

<template>
  <svg
    class="app-wordmark"
    :height="height"
    :width="height * 2.25"
    viewBox="0 0 144 64"
    fill="currentColor"
    xmlns="http://www.w3.org/2000/svg"
    :role="label ? 'img' : undefined"
    :aria-label="label || undefined"
    :aria-hidden="label ? undefined : 'true'"
    focusable="false"
  >
    <!-- NOVA 字标：几何无衬线，A 去横笔成 Λ，尖顶悬一颗四角星。 -->
    <path d="M0 52 V12 H7 V52 Z M23 52 V12 H30 V52 Z M7 12 H14.5 L23 38 V52 H15.5 L7 26 Z" />
    <circle cx="53" cy="32" r="16" fill="none" stroke="currentColor" stroke-width="7" />
    <path d="M76 12 H83 L91 38 L99 12 H106 L95 52 H87 Z" />
    <path d="M112 52 L123.5 16 H130.5 L142 52 H134.5 L127 30 L119.5 52 Z" />
    <path d="M127 3.5 C127.7 7.8 129.2 9.3 133.5 10 C129.2 10.7 127.7 12.2 127 16.5 C126.3 12.2 124.8 10.7 120.5 10 C124.8 9.3 126.3 7.8 127 3.5 Z" />
  </svg>
</template>
