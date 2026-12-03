<script setup lang="ts">
import type { PaginationFirstProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { ChevronsLeft } from '@lucide/vue'
import { PaginationFirst } from 'radix-vue'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<PaginationFirstProps & { class?: HTMLAttributes['class'] }>(),
  {
    asChild: true,
  },
)

/** 去掉 class 后再转发给 radix-vue PaginationFirst。 */
const delegatedProps = computed(() => {
  const { class: _, ...delegated } = props
  return delegated
})
</script>

<template>
  <PaginationFirst v-bind="delegatedProps" aria-label="第一页">
    <slot>
      <Button :class="cn('h-8 w-8 p-0', props.class)" variant="outline">
        <ChevronsLeft class="h-4 w-4" />
        <span class="sr-only">第一页</span>
      </Button>
    </slot>
  </PaginationFirst>
</template>
