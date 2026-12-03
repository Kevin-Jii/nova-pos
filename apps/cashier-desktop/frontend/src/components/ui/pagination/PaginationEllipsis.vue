<script setup lang="ts">
import type { PaginationEllipsisProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'
import { MoreHorizontal } from '@lucide/vue'
import { PaginationEllipsis } from 'radix-vue'
import { computed } from 'vue'

const props = defineProps<PaginationEllipsisProps & { class?: HTMLAttributes['class'] }>()

/** 去掉 class 后再转发给 radix-vue PaginationEllipsis。 */
const delegatedProps = computed(() => {
  const { class: _, ...delegated } = props
  return delegated
})
</script>

<template>
  <PaginationEllipsis
    v-bind="delegatedProps"
    :class="cn('flex h-8 w-8 items-center justify-center text-fg-muted', props.class)"
  >
    <slot>
      <MoreHorizontal class="h-4 w-4" />
      <span class="sr-only">更多页码</span>
    </slot>
  </PaginationEllipsis>
</template>
