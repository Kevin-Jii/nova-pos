<script setup lang="ts">
import type { PaginationRootEmits, PaginationRootProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'
import { PaginationRoot, useForwardPropsEmits } from 'radix-vue'
import { computed } from 'vue'

const props = defineProps<PaginationRootProps & { class?: HTMLAttributes['class'] }>()
const emits = defineEmits<PaginationRootEmits>()

/** 去掉 class 后再转发给 radix-vue PaginationRoot。 */
const delegatedProps = computed(() => {
  const { class: _, ...delegated } = props
  return delegated
})

const forwarded = useForwardPropsEmits(delegatedProps, emits)
</script>

<template>
  <PaginationRoot
    v-slot="slotProps"
    v-bind="forwarded"
    :class="cn('flex w-full items-center justify-center', props.class)"
  >
    <slot v-bind="slotProps" />
  </PaginationRoot>
</template>
