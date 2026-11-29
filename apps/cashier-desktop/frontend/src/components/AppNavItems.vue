<script setup lang="ts">
import { Button } from '@/components/ui/button'
import AppNavIcon from './AppNavIcon.vue'
import { isDirectoryMenu, isPageMenu, menuViewOf, type AppView } from '../composables/useMenu'
import type { AuthMenuNode } from '../types/desktop'

const props = defineProps<{
  items: AuthMenuNode[]
  activeView: AppView
  variant: 'sidebar' | 'toolbar'
}>()
const emit = defineEmits<{ (event: 'navigate', view: AppView): void }>()

/** 根据当前路由计算导航项的样式类名。 */
function navClass(view: string) {
  const active = props.activeView === view
  if (props.variant === 'sidebar') {
    return ['h-10 justify-start gap-2', active && 'bg-primary-subtle text-primary']
  }
  return [active && 'bg-primary-subtle text-primary']
}
</script>

<template>
  <template v-for="item in items" :key="item.code">
    <div v-if="isDirectoryMenu(item)" :class="variant === 'sidebar' ? 'flex flex-col gap-0.5' : 'contents'">
      <p v-if="variant === 'sidebar'" class="m-0 px-2 pb-1 pt-2 text-[11px] font-medium text-fg-muted">{{ item.name }}</p>
      <AppNavItems
        v-if="item.children?.length"
        :items="item.children"
        :active-view="activeView"
        :variant="variant"
        @navigate="emit('navigate', $event)"
      />
    </div>
    <Button
      v-else-if="isPageMenu(item)"
      v-menu="menuViewOf(item)"
      variant="ghost"
      :size="variant === 'toolbar' ? 'sm' : 'default'"
      :class="navClass(menuViewOf(item))"
      @click="emit('navigate', menuViewOf(item))"
    >
      <AppNavIcon :name="item.icon" :size="variant === 'toolbar' ? 16 : 18" />
      <span>{{ item.name }}</span>
    </Button>
  </template>
</template>
