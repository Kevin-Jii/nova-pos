<script setup lang="ts" generic="T">
import { computed, useSlots } from 'vue'
import { Inbox, LoaderCircle } from '@lucide/vue'
import {
  Table,
  TableBody,
  TableCell,
  TableEmpty,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { DsPagination } from '../Pagination'
import { cn } from '@/lib/utils'

export type DsTableAlign = 'left' | 'center' | 'right'

export interface DsTableColumn {
  key: string
  label: string
  align?: DsTableAlign
  class?: string
  width?: string
}

const props = withDefaults(
  defineProps<{
    columns: DsTableColumn[]
    /** 表格数据，优先于 data。 */
    rows?: T[]
    /** rows 的别名，便于按常见表格 API 传入。 */
    data?: T[]
    emptyTitle?: string
    emptyDescription?: string
    /** 是否展示加载状态；无数据时在表体内显示加载提示。 */
    loading?: boolean
    /** 无数据加载时的提示文案。 */
    loadingTitle?: string
    /** 行主键字段，缺省使用 id，没有则回退到行序号。 */
    rowKey?: string
    /** 附加到每一行的 class，也可传入函数。 */
    rowClass?: string | ((row: T, index: number) => string | undefined)
    /** 当前页码；与 pageSize、total 一起传入时，默认在分页插槽中渲染 DsPagination。 */
    page?: number
    /** 每页条数。 */
    pageSize?: number
    /** 总记录数。 */
    total?: number
    /** 传给默认 DsPagination 的数量单位，例如「位员工」。 */
    itemLabel?: string
    /** 传给默认 DsPagination 的每页条数选项；不传则不显示选择器。 */
    pageSizeOptions?: number[]
    /** 禁用默认分页器。 */
    paginationDisabled?: boolean
    /** 只有一页时隐藏默认分页器。 */
    hideWhenSinglePage?: boolean
    /** 总数为 0 时隐藏默认分页器。 */
    hideWhenEmpty?: boolean
    /** 外观：default 为卡片表格，plain 用于对话框等紧凑场景。 */
    variant?: 'default' | 'plain'
    /** 是否填充父容器高度：根节点纵向弹性布局，表体区域在内部滚动。 */
    fill?: boolean
    /** 是否显示底部分页区；不传则在有分页插槽或分页参数时自动显示。 */
    showPagination?: boolean
  }>(),
  {
    rows: undefined,
    data: undefined,
    emptyTitle: '暂无数据',
    emptyDescription: '还没有任何记录。',
    loading: false,
    loadingTitle: '正在载入…',
    rowKey: 'id',
    page: undefined,
    pageSize: undefined,
    total: undefined,
    paginationDisabled: false,
    hideWhenSinglePage: false,
    hideWhenEmpty: false,
    variant: 'default',
    fill: false,
  },
)

const emit = defineEmits<{
  'row-click': [row: T]
  'update:page': [page: number]
  'update:pageSize': [pageSize: number]
}>()

const slots = useSlots()

/** 实际用于渲染的行数据，rows 优先于 data。 */
const tableRows = computed(() => props.rows ?? props.data ?? [])

/** 是否传入了完整的分页参数，可用于渲染默认分页器。 */
const hasPaginationProps = computed(() => (
  props.page !== undefined && props.pageSize !== undefined && props.total !== undefined
))

/** 是否展示底部分页区域。 */
const showPaginationFooter = computed(() => {
  if (props.showPagination === false) return false
  const auto = Boolean(slots.pagination) || hasPaginationProps.value
  if (props.showPagination === true) return auto
  if (!auto) return false
  if (!slots.pagination && hasPaginationProps.value) {
    if (props.hideWhenEmpty && (props.total ?? 0) <= 0) return false
    if (props.hideWhenSinglePage) {
      const count = Math.max(1, Math.ceil((props.total ?? 0) / (props.pageSize || 1)) || 1)
      if (count <= 1) return false
    }
  }
  return true
})

/** 返回表格单元格的对齐样式类名。 */
function alignClass(align?: DsTableAlign) {
  if (align === 'center') return 'text-center'
  if (align === 'right') return 'text-right'
  return 'text-left'
}

/** 读取行上指定字段的值。 */
function cellValue(row: T, key: string) {
  return (row as Record<string, unknown>)[key]
}

/** 把单元格值格式化为展示文本。 */
function cellText(row: T, key: string) {
  const value = cellValue(row, key)
  if (value === null || value === undefined || value === '') return '—'
  return String(value)
}

/** 返回行的稳定 key。 */
function resolveRowKey(row: T, index: number) {
  const value = cellValue(row, props.rowKey)
  if (value === null || value === undefined || value === '') return index
  return value as string | number
}

/** 合并行的附加 class。 */
function resolveRowClass(row: T, index: number) {
  if (typeof props.rowClass === 'function') return props.rowClass(row, index)
  return props.rowClass
}

/** 在行被点击时通知外部。 */
function onRowClick(row: T) {
  emit('row-click', row)
}
</script>

<template>
  <div
    :class="cn(
      'overflow-hidden bg-surface border border-border font-sans',
      variant === 'plain' ? 'rounded-ds-md' : 'rounded-ds-lg shadow-card',
      fill && 'flex min-h-0 flex-col',
    )"
  >
    <header v-if="$slots.header" class="border-b border-border px-4 py-3">
      <slot name="header" />
    </header>
    <div :class="fill ? 'min-h-0 flex-1 overflow-auto' : 'overflow-x-auto'">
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
        <TableBody v-if="tableRows.length">
          <TableRow
            v-for="(row, index) in tableRows"
            :key="resolveRowKey(row, index)"
            :class="cn('border-border hover:bg-surface-secondary', resolveRowClass(row, index))"
            @click="onRowClick(row)"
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
                :value="cellValue(row, column.key)"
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
            <slot v-if="loading" name="loading">
              <div class="flex items-center justify-center gap-2 text-sm text-fg-muted">
                <LoaderCircle class="animate-spin motion-reduce:animate-none" />
                <span>{{ loadingTitle }}</span>
              </div>
            </slot>
            <slot v-else name="empty">
              <div class="flex flex-col items-center justify-center gap-2">
                <Inbox :size="28" class="text-fg-placeholder" />
                <p class="text-body font-medium text-fg">{{ emptyTitle }}</p>
                <p v-if="emptyDescription" class="text-sm text-fg-muted">{{ emptyDescription }}</p>
              </div>
            </slot>
          </TableEmpty>
        </TableBody>
      </Table>
    </div>
    <footer
      v-if="showPaginationFooter"
      class="border-t border-border px-4 py-3"
    >
      <slot
        name="pagination"
        :page="page"
        :page-size="pageSize"
        :total="total"
      >
        <DsPagination
          v-if="hasPaginationProps"
          :page="page"
          :page-size="pageSize"
          :total="total"
          :disabled="loading || paginationDisabled"
          :item-label="itemLabel"
          :page-size-options="pageSizeOptions"
          :hide-when-single-page="hideWhenSinglePage"
          :hide-when-empty="hideWhenEmpty"
          @update:page="emit('update:page', $event)"
          @update:page-size="emit('update:pageSize', $event)"
        />
      </slot>
    </footer>
  </div>
</template>
