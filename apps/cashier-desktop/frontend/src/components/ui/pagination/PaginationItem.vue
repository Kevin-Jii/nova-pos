<script setup lang="ts">
import type { PaginationListItemProps } from 'radix-vue'
import type { HTMLAttributes } from 'vue'
import type { ButtonVariants } from '@/components/ui/button'
import { buttonVariants } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { PaginationListItem } from 'radix-vue'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<PaginationListItemProps & {
    class?: HTMLAttributes['class']
    /** 是否为当前页，用于切换描边/幽灵按钮样式。 */
    isActive?: boolean
    size?: ButtonVariants['size']
  }>(),
  {
    size: 'icon',
  },
)

/** 去掉样式相关字段后再转发给 radix-vue PaginationListItem。 */
const delegatedProps = computed(() => {
  const { class: _, isActive: __, size: ___, ...delegated } = props
  return delegated
})
</script>

<template>
  <PaginationListItem
    v-bind="delegatedProps"
    :aria-label="`第 ${props.value} 页`"
    :class="cn(
      buttonVariants({
        variant: isActive ? 'outline' : 'ghost',
        size,
      }),
      'h-8 w-8 rounded-ds-md p-0 text-sm font-medium',
      isActive && 'border-border-strong bg-surface text-fg',
      props.class,
    )"
  >
    <slot />
  </PaginationListItem>
</template>
