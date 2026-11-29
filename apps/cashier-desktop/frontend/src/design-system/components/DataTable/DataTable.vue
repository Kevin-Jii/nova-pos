<script setup lang="ts">
import { Inbox } from '@lucide/vue'
import { cn } from '@/lib/utils'

export type DsTableAlign = 'left' | 'center' | 'right'

export interface DsTableColumn {
  key: string
  label: string
  align?: DsTableAlign
  class?: string
  width?: string
}

withDefaults(
  defineProps<{
    columns: DsTableColumn[]
    rows?: Record<string, unknown>[]
    emptyTitle?: string
    emptyDescription?: string
  }>(),
  {
    rows: () => [],
    emptyTitle: '暂无数据',
    emptyDescription: '还没有任何记录。',
  },
)

/** 返回表格单元格的对齐样式类名。 */
function alignClass(align?: DsTableAlign) {
  if (align === 'center') return 'text-center'
  if (align === 'right') return 'text-right'
  return 'text-left'
}

/** 把单元格值格式化为展示文本。 */
function cellText(row: Record<string, unknown>, key: string) {
  const value = row[key]
  if (value === null || value === undefined || value === '') return '—'
  return String(value)
}
</script>

<template>
  <div class="overflow-hidden bg-surface border border-border rounded-ds-lg shadow-card font-sans">
    <div class="overflow-x-auto">
      <table class="w-full border-collapse text-body">
        <thead>
          <tr class="bg-surface-secondary border-b border-border">
            <th
              v-for="column in columns"
              :key="column.key"
              :style="column.width ? { width: column.width } : undefined"
              :class="cn('px-4 py-2.5 text-xs font-semibold text-fg-muted tracking-wide whitespace-nowrap', alignClass(column.align), column.class)"
              scope="col"
            >
              {{ column.label }}
            </th>
          </tr>
        </thead>
        <tbody v-if="rows.length">
          <tr
            v-for="(row, index) in rows"
            :key="(row.id as string | number | undefined) ?? index"
            class="border-b border-border last:border-b-0 hover:bg-surface-secondary"
          >
            <td
              v-for="column in columns"
              :key="column.key"
              :class="cn('px-4 py-3 text-fg align-middle', alignClass(column.align), column.class)"
            >
              <slot
                :name="`cell-${column.key}`"
                :row="row"
                :column="column"
                :value="row[column.key]"
              >
                {{ cellText(row, column.key) }}
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div
      v-if="!rows.length"
      class="flex flex-col items-center justify-center gap-2 px-6 py-16 text-center"
    >
      <slot name="empty">
        <Inbox :size="28" class="text-fg-placeholder" />
        <p class="text-body font-medium text-fg">{{ emptyTitle }}</p>
        <p class="text-sm text-fg-muted">{{ emptyDescription }}</p>
      </slot>
    </div>
  </div>
</template>
