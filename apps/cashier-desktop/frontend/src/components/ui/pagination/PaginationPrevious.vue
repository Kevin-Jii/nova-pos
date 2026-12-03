<script setup lang="ts">
import type { PaginationPrevProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { ChevronLeft } from '@lucide/vue'
import { PaginationPrev } from 'radix-vue'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<PaginationPrevProps & { class?: HTMLAttributes['class'] }>(),
  {
    asChild: true,
  },
)

/** 去掉 class 后再转发给 radix-vue PaginationPrev。 */
const delegatedProps = computed(() => {
  const { class: _, ...delegated } = props
  return delegated
})
</script>

<template>
  <PaginationPrev v-bind="delegatedProps" aria-label="上一页">
    <slot>
      <Button :class="cn('h-8 w-8 p-0', props.class)" variant="outline">
        <ChevronLeft class="h-4 w-4" />
        <span class="sr-only">上一页</span>
      </Button>
    </slot>
  </PaginationPrev>
</template>
