<script setup lang="ts">
import { computed } from 'vue'
import type { ButtonVariants } from '@/components/ui/button'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger'
    size?: 'default' | 'emphasis'
    type?: 'button' | 'submit' | 'reset'
    disabled?: boolean
    block?: boolean
  }>(),
  {
    variant: 'primary',
    size: 'default',
    type: 'button',
    disabled: false,
    block: false,
  },
)

/** 把设计系统按钮变体映射到 shadcn-vue Button 的变体。 */
function mapVariant(variant: 'primary' | 'secondary' | 'ghost' | 'danger'): NonNullable<ButtonVariants['variant']> {
  if (variant === 'danger') return 'destructive'
  if (variant === 'secondary') return 'outline'
  if (variant === 'ghost') return 'ghost'
  return 'default'
}

/** 把设计系统按钮尺寸映射到 shadcn-vue Button 的尺寸。 */
function mapSize(size: 'default' | 'emphasis'): NonNullable<ButtonVariants['size']> {
  return size === 'emphasis' ? 'lg' : 'default'
}

const mappedVariant = computed(() => mapVariant(props.variant))
const mappedSize = computed(() => mapSize(props.size))
</script>

<template>
  <Button
    :type="type"
    :disabled="disabled"
    :variant="mappedVariant"
    :size="mappedSize"
    :class="cn(block && 'w-full')"
  >
    <slot />
  </Button>
</template>
