<script setup lang="ts">
import { Inbox } from '@lucide/vue'
import {
  Table,
  TableBody,
  TableCell,
  TableEmpty,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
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
    <Table class="border-collapse text-body">
      <TableHeader class="bg-surface-secondary">
        <TableRow class="border-border hover:bg-transparent">
          <TableHead
            v-for="column in columns"
            :key="column.key"
            :style="column.width ? { width: column.width } : undefined"
            :class="cn(
              'h-auto px-4 py-2.5 text-xs font-semibold tracking-wide whitespace-nowrap text-fg-muted',
              alignClass(column.align),
              column.class,
            )"
          >
            {{ column.label }}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody v-if="rows.length">
        <TableRow
          v-for="(row, index) in rows"
          :key="(row.id as string | number | undefined) ?? index"
          class="border-border hover:bg-surface-secondary"
        >
          <TableCell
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
          </TableCell>
        </TableRow>
      </TableBody>
      <TableBody v-else>
        <TableEmpty
          :colspan="columns.length"
          class="px-6 py-6 text-center hover:bg-transparent"
        >
          <slot name="empty">
            <div class="flex flex-col items-center justify-center gap-2">
              <Inbox :size="28" class="text-fg-placeholder" />
              <p class="text-body font-medium text-fg">{{ emptyTitle }}</p>
              <p class="text-sm text-fg-muted">{{ emptyDescription }}</p>
            </div>
          </slot>
        </TableEmpty>
      </TableBody>
    </Table>
  </div>
</template>
