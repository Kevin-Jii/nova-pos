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
    <path fill-rule="evenodd" d="M228 126 L164.6 162.6 L128 226 L91.4 162.6 L28 126 L91.4 89.4 L128 26 L164.6 89.4 Z M110 102 H146 A6 6 0 0 1 152 108 V144 A6 6 0 0 1 146 150 H110 A6 6 0 0 1 104 144 V108 A6 6 0 0 1 110 102 Z"/>
  </svg>
</template>
