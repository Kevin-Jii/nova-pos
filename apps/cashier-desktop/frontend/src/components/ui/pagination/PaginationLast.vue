<script setup lang="ts">
import type { PaginationLastProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { ChevronsRight } from '@lucide/vue'
import { PaginationLast } from 'radix-vue'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<PaginationLastProps & { class?: HTMLAttributes['class'] }>(),
  {
    asChild: true,
  },
)

/** 去掉 class 后再转发给 radix-vue PaginationLast。 */
const delegatedProps = computed(() => {
  const { class: _, ...delegated } = props
  return delegated
})
</script>

<template>
  <PaginationLast v-bind="delegatedProps" aria-label="最后一页">
    <slot>
      <Button :class="cn('h-8 w-8 p-0', props.class)" variant="outline">
        <ChevronsRight class="h-4 w-4" />
        <span class="sr-only">最后一页</span>
      </Button>
    </slot>
  </PaginationLast>
</template>
