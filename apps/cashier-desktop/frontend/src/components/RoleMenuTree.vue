<script setup lang="ts">
import { ChevronDown, ChevronRight } from '@lucide/vue'
import { ref } from 'vue'

defineOptions({ name: 'RoleMenuTree' })
import type { AdminMenuDTO } from '../types/desktop'

export type RoleMenuTreeNode = AdminMenuDTO & { children: RoleMenuTreeNode[] }

const props = defineProps<{
  nodes: RoleMenuTreeNode[]
  isChecked: (id: string) => boolean
  isIndeterminate: (node: RoleMenuTreeNode) => boolean
  disabled?: boolean
}>()

const emit = defineEmits<{
  (event: 'toggle', node: RoleMenuTreeNode, ev: Event): void
}>()

const typeLabel: Record<string, string> = { directory: '目录', page: '菜单', action: '按钮' }
const collapsed = ref(new Set<string>())

/** 判断节点是否包含子节点。 */
function hasChildren(node: RoleMenuTreeNode) {
  return Boolean(node.children?.length)
}
/** 判断节点是否处于折叠状态。 */
function isCollapsed(id: string) {
  return collapsed.value.has(id)
}
/** 切换节点的展开或折叠。 */
function toggleCollapse(id: string) {
  const next = new Set(collapsed.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  collapsed.value = next
}
</script>

<template>
  <ul class="m-0 flex list-none flex-col gap-1 p-0">
    <li v-for="node in nodes" :key="node.id">
      <div class="flex items-center gap-1">
        <button
          v-if="hasChildren(node)"
          type="button"
          class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded-ds-sm border-0 bg-transparent p-0 text-fg-muted hover:bg-surface-secondary hover:text-fg"
          :aria-expanded="!isCollapsed(node.id)"
          :title="isCollapsed(node.id) ? '展开' : '折叠'"
          @click="toggleCollapse(node.id)"
        >
          <ChevronRight v-if="isCollapsed(node.id)" :size="14" />
          <ChevronDown v-else :size="14" />
        </button>
        <span v-else class="inline-block h-5 w-5 shrink-0" />
        <label class="flex min-w-0 items-center gap-2 text-sm">
          <input
            type="checkbox"
            class="h-4 w-4 accent-primary"
            :checked="isChecked(node.id)"
            :indeterminate.prop="isIndeterminate(node)"
            :disabled="disabled"
            @change="emit('toggle', node, $event)"
          >
          <span class="min-w-0">
            {{ node.name }}
            <small class="text-fg-muted">{{ typeLabel[node.type] || node.type }}{{ node.route ? ` · ${node.route}` : '' }}</small>
          </span>
        </label>
      </div>
      <div v-if="hasChildren(node) && !isCollapsed(node.id)" class="pl-5 pt-1">
        <RoleMenuTree
          :nodes="node.children"
          :is-checked="isChecked"
          :is-indeterminate="isIndeterminate"
          :disabled="disabled"
          @toggle="(child, event) => emit('toggle', child, event)"
        />
      </div>
    </li>
  </ul>
</template>
