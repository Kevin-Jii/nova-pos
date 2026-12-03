<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { DsButton } from '@/design-system/components/Button'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    /** 当前页码，从 1 开始，可用 v-model:page。 */
    page?: number
    /** 每页条数，可用 v-model:pageSize。 */
    pageSize?: number
    /** 总记录数（不是总页数）。 */
    total?: number
    /** 当前页两侧展示的页码数量。 */
    siblingCount?: number
    /** 是否始终展示首页、末页和省略号。 */
    showEdges?: boolean
    /** 禁用全部翻页与页容量选择。 */
    disabled?: boolean
    /** 传入后显示每页条数选择器，例如 [10, 20, 50]。 */
    pageSizeOptions?: number[]
    /** 摘要文案中的数量单位，例如「位员工」，显示为「共 12 位员工」。 */
    itemLabel?: string
    /** 是否显示左侧总数与页码摘要。 */
    showTotal?: boolean
    /** 只有一页时隐藏整个分页器。 */
    hideWhenSinglePage?: boolean
    /** 总数为 0 时隐藏整个分页器。 */
    hideWhenEmpty?: boolean
    class?: HTMLAttributes['class']
  }>(),
  {
    page: 1,
    pageSize: 10,
    total: 0,
    siblingCount: 1,
    showEdges: true,
    disabled: false,
    showTotal: true,
    hideWhenSinglePage: false,
    hideWhenEmpty: false,
  },
)

const emit = defineEmits<{
  'update:page': [page: number]
  'update:pageSize': [pageSize: number]
}>()

/** 根据总数和每页条数计算总页数，至少为 1 页。 */
const pageCount = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize) || 1))

/** 是否渲染分页器。 */
const visible = computed(() => {
  if (props.hideWhenEmpty && props.total <= 0) return false
  if (props.hideWhenSinglePage && pageCount.value <= 1) return false
  return true
})

/** 左侧摘要文案。 */
const summaryText = computed(() => {
  const unit = props.itemLabel ? ` ${props.itemLabel}` : ' 条'
  return `共 ${props.total}${unit} · 第 ${props.page}/${pageCount.value} 页`
})

/** 把页码变化同步给外部。 */
function onPageChange(value: number) {
  if (value === props.page) return
  emit('update:page', value)
}

/** 切换每页条数，并回到第一页以免超出总页数。 */
function onPageSizeChange(value: string | number) {
  const next = Number(value)
  if (!Number.isFinite(next) || next <= 0 || next === props.pageSize) return
  emit('update:pageSize', next)
  if (props.page !== 1) emit('update:page', 1)
}
</script>

<template>
  <div
    v-if="visible"
    :class="cn(
      'flex w-full flex-wrap items-center justify-between gap-3 text-sm text-fg-muted',
      props.class,
    )"
  >
    <div class="min-w-0">
      <slot name="summary" :page="page" :page-size="pageSize" :total="total" :page-count="pageCount">
        <span v-if="showTotal">{{ summaryText }}</span>
      </slot>
    </div>
    <div class="ml-auto flex flex-wrap items-center gap-2">
      <div v-if="pageSizeOptions && pageSizeOptions.length" class="flex items-center gap-2">
        <span class="whitespace-nowrap">每页</span>
        <Select
          :model-value="String(pageSize)"
          :disabled="disabled"
          @update:model-value="onPageSizeChange"
        >
          <SelectTrigger class="h-8 w-[88px]" aria-label="每页条数">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="option in pageSizeOptions" :key="option" :value="String(option)">
              {{ option }} 条
            </SelectItem>
          </SelectContent>
        </Select>
      </div>
      <Pagination
        :page="page"
        :items-per-page="pageSize"
        :total="total"
        :sibling-count="siblingCount"
        :show-edges="showEdges"
        :disabled="disabled"
        class="w-auto justify-end"
        @update:page="onPageChange"
      >
        <PaginationContent v-slot="{ items }">
          <PaginationPrevious as-child>
            <DsButton variant="secondary" class="h-8 w-8 p-0" aria-label="上一页">
              <ChevronLeft :size="16" />
            </DsButton>
          </PaginationPrevious>
          <template v-for="(item, index) in items" :key="index">
            <PaginationItem
              v-if="item.type === 'page'"
              :value="item.value"
              :is-active="item.value === page"
            >
              {{ item.value }}
            </PaginationItem>
            <PaginationEllipsis v-else />
          </template>
          <PaginationNext as-child>
            <DsButton variant="secondary" class="h-8 w-8 p-0" aria-label="下一页">
              <ChevronRight :size="16" />
            </DsButton>
          </PaginationNext>
        </PaginationContent>
      </Pagination>
    </div>
  </div>
</template>
