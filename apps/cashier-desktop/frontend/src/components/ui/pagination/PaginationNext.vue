<script setup lang="ts">
import type { PaginationNextProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { ChevronRight } from '@lucide/vue'
import { PaginationNext } from 'radix-vue'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<PaginationNextProps & { class?: HTMLAttributes['class'] }>(),
  {
    asChild: true,
  },
)

/** 去掉 class 后再转发给 radix-vue PaginationNext。 */
const delegatedProps = computed(() => {
  const { class: _, ...delegated } = props
  return delegated
})
</script>

<template>
  <PaginationNext v-bind="delegatedProps" aria-label="下一页">
    <slot>
      <Button :class="cn('h-8 w-8 p-0', props.class)" variant="outline">
        <ChevronRight class="h-4 w-4" />
        <span class="sr-only">下一页</span>
      </Button>
    </slot>
  </PaginationNext>
</template>
