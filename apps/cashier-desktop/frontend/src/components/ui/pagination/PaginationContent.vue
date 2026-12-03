<script setup lang="ts">
import type { PaginationListProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'
import { PaginationList } from 'radix-vue'
import { computed } from 'vue'

const props = defineProps<PaginationListProps & { class?: HTMLAttributes['class'] }>()

/** 去掉 class 后再转发给 radix-vue PaginationList。 */
const delegatedProps = computed(() => {
  const { class: _, ...delegated } = props
  return delegated
})
</script>

<template>
  <PaginationList
    v-slot="slotProps"
    v-bind="delegatedProps"
    :class="cn('flex flex-row items-center gap-1', props.class)"
  >
    <slot v-bind="slotProps" />
  </PaginationList>
</template>
