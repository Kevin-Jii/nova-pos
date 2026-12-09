<script setup lang="ts">
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { DsButton, DsDataTable, DsPagination, DsStatusTag } from '@/design-system/components'
import type { DsTableColumn } from '@/design-system/components'
import { AlertTriangle, LoaderCircle, ReceiptText, RefreshCw } from '@lucide/vue'
import { computed, onMounted, ref, watch } from 'vue'
import { desktop } from '../api/desktop'
import OrderRefundDialog from './cashier/OrderRefundDialog.vue'
import { usePermission } from '../composables/usePermission'
import { money } from '../lib/money'
import {
  buildOrderHistoryRange,
  DEFAULT_BUSINESS_DAY_CUTOFF,
  DEFAULT_STORE_TIMEZONE,
  orderAcceptanceLabel,
  orderEventLabel,
  orderSourceLabel,
  orderStatusLabel,
  orderStatusTone,
  orderTypeLabel,
  paymentChannelLabel,
  paymentStatusLabel,
  paymentStatusTone,
  orderRefundStatusLabel,
  orderRefundStatusTone,
  refundChannelLabel,
  refundChannelTone,
  refundStatusLabel,
  refundStatusTone,
  type OrderHistoryPreset,
  type StoreCalendar,
} from '../lib/orderHistory'
import type { OrderDetailDTO, OrderPageDTO, OrderSummaryDTO } from '../types/desktop'

const props = defineProps<{
  storeName?: string
  storeReady?: boolean
  isPlatform?: boolean
}>()

const pageSize = 10
const preset = ref<OrderHistoryPreset>('today')
const dateFrom = ref('')
const dateTo = ref('')
const orderNo = ref('')
const statusFilter = ref('')
const sourceFilter = ref('')
const calendar = ref<StoreCalendar>({ timezone: DEFAULT_STORE_TIMEZONE, cutoff: DEFAULT_BUSINESS_DAY_CUTOFF })
const page = ref<OrderPageDTO>({ items: [], page: 1, pageSize, total: 0 })
const detail = ref<OrderDetailDTO | null>(null)
const refundOpen = ref(false)
const loading = ref(false)
const detailLoading = ref(false)
const error = ref('')
const detailError = ref('')
let listToken = 0
let detailToken = 0
const { can } = usePermission()

const columns: DsTableColumn[] = [
  { key: 'orderNo', label: '订单' },
  { key: 'status', label: '状态' },
  { key: 'source', label: '来源' },
  { key: 'totalAmount', label: '金额', align: 'right' },
]

const range = computed(() => buildOrderHistoryRange({
  preset: preset.value,
  from: dateFrom.value,
  to: dateTo.value,
  calendar: calendar.value,
}))
const canQuery = computed(() => Boolean(props.storeReady) && !props.isPlatform && !range.value.pending && !range.value.error)

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '订单没有加载出来，请稍后重试。'
}
/** 格式化日期时间为展示文本。 */
function formatTime(value?: string) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) || date.getFullYear() <= 1 ? '—' : date.toLocaleString('zh-CN', { hour12: false })
}
/** 高亮当前查看的订单行。 */
function rowClass(row: OrderSummaryDTO) {
  return row.id === detail.value?.id ? 'cursor-pointer bg-primary-subtle' : 'cursor-pointer'
}
/** 读取门店营业日设置；没有权限时沿用默认时区和切换时间。 */
async function loadCalendar() {
  if (!props.storeReady || props.isPlatform || !can('store.read')) {
    calendar.value = { timezone: DEFAULT_STORE_TIMEZONE, cutoff: DEFAULT_BUSINESS_DAY_CUTOFF }
    return
  }
  try {
    const settings = await desktop.getStoreSettings()
    calendar.value = {
      timezone: settings.timezone || DEFAULT_STORE_TIMEZONE,
      cutoff: settings.businessDayCutoff || DEFAULT_BUSINESS_DAY_CUTOFF,
    }
  } catch {
    calendar.value = { timezone: DEFAULT_STORE_TIMEZONE, cutoff: DEFAULT_BUSINESS_DAY_CUTOFF }
  }
}
/** 分页加载历史订单。 */
async function load(nextPage = 1) {
  const token = ++listToken
  if (!props.storeReady || props.isPlatform) {
    page.value = { items: [], page: 1, pageSize, total: 0 }
    detail.value = null
    return
  }
  if (range.value.pending) {
    error.value = ''
    page.value = { items: [], page: 1, pageSize, total: 0 }
    detail.value = null
    return
  }
  if (range.value.error) {
    error.value = range.value.error
    page.value = { items: [], page: 1, pageSize, total: 0 }
    detail.value = null
    return
  }
  loading.value = true
  error.value = ''
  try {
    const result = await desktop.listOrders({
      orderNo: orderNo.value.trim(),
      businessDay: range.value.businessDay,
      createdFrom: range.value.createdFrom,
      createdTo: range.value.createdTo,
      status: statusFilter.value,
      source: sourceFilter.value,
      page: nextPage,
      pageSize,
    })
    if (token !== listToken) return
    page.value = {
      ...result,
      items: result.items ?? [],
      page: result.page || nextPage,
      pageSize: result.pageSize || pageSize,
    }
    const current = detail.value?.id
    const stillVisible = current && page.value.items.some((item) => item.id === current)
    if (stillVisible) return
    detail.value = null
    if (page.value.items[0]) await openDetail(page.value.items[0].id)
  } catch (cause) {
    if (token !== listToken) return
    error.value = messageOf(cause)
  } finally {
    if (token === listToken) loading.value = false
  }
}
/** 打开订单详情，支付、退款、退菜和时间线都来自同一次详情查询。 */
async function openDetail(orderID: string) {
  const token = ++detailToken
  detailLoading.value = true
  detailError.value = ''
  try {
    const next = await desktop.getOrder(orderID)
    if (token !== detailToken) return
    detail.value = {
      ...next,
      items: next.items ?? [],
      payment: {
        status: next.payment?.status || '',
        paidAmount: next.payment?.paidAmount ?? 0,
        refundedAmount: next.payment?.refundedAmount ?? 0,
        payments: next.payment?.payments ?? [],
      },
      refund: {
        completedAmount: next.refund?.completedAmount ?? 0,
        reservedAmount: next.refund?.reservedAmount ?? 0,
        refundableAmount: next.refund?.refundableAmount ?? 0,
        refunds: next.refund?.refunds ?? [],
      },
      events: next.events ?? [],
      returns: next.returns ?? [],
    }
  } catch (cause) {
    if (token !== detailToken) return
    detailError.value = messageOf(cause)
  } finally {
    if (token === detailToken) detailLoading.value = false
  }
}
/** 切换日期预设后重新查询。 */
function choosePreset(next: OrderHistoryPreset) {
  preset.value = next
  void load(1)
}
/** 订单号回车后按当前筛选查询。 */
function search() {
  void load(1)
}

watch(() => [props.storeReady, props.isPlatform] as const, () => {
  void loadCalendar().then(() => load(1))
})
watch([statusFilter, sourceFilter], () => { void load(1) })
onMounted(() => { void loadCalendar().then(() => load(1)) })
</script>

<template>
  <section class="flex h-full min-h-0 flex-col gap-5 overflow-hidden bg-background p-6 text-fg">
    <div class="flex flex-wrap items-end gap-3">
      <div class="grid gap-2">
        <Label>日期</Label>
        <div class="flex flex-wrap gap-1">
          <DsButton :variant="preset === 'today' ? 'primary' : 'secondary'" :disabled="loading" @click="choosePreset('today')">今日</DsButton>
          <DsButton :variant="preset === 'week' ? 'primary' : 'secondary'" :disabled="loading" @click="choosePreset('week')">本周</DsButton>
          <DsButton :variant="preset === 'custom' ? 'primary' : 'secondary'" :disabled="loading" @click="choosePreset('custom')">自定义</DsButton>
        </div>
      </div>
      <template v-if="preset === 'custom'">
        <div class="grid gap-2">
          <Label for="history-from">开始日期</Label>
          <Input id="history-from" v-model="dateFrom" type="date" class="w-[160px]" :disabled="loading" @change="search" />
        </div>
        <div class="grid gap-2">
          <Label for="history-to">结束日期</Label>
          <Input id="history-to" v-model="dateTo" type="date" class="w-[160px]" :disabled="loading" @change="search" />
        </div>
      </template>
      <div class="grid gap-2">
        <Label for="history-order-no">订单号</Label>
        <Input id="history-order-no" v-model="orderNo" class="w-[180px]" placeholder="按订单号查找" :disabled="loading || !storeReady" @keydown.enter="search" />
      </div>
      <div class="grid gap-2">
        <Label>状态</Label>
        <Select :model-value="statusFilter || 'all'" :disabled="loading || !storeReady" @update:model-value="(value) => { statusFilter = value === 'all' ? '' : String(value ?? '') }">
          <SelectTrigger class="w-[140px]"><SelectValue placeholder="全部状态" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部状态</SelectItem>
            <SelectItem value="draft">草稿</SelectItem>
            <SelectItem value="confirmed">已确认</SelectItem>
            <SelectItem value="preparing">制作中</SelectItem>
            <SelectItem value="ready">已出餐</SelectItem>
            <SelectItem value="completed">已完成</SelectItem>
            <SelectItem value="canceled">已取消</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="grid gap-2">
        <Label>来源</Label>
        <Select :model-value="sourceFilter || 'all'" :disabled="loading || !storeReady" @update:model-value="(value) => { sourceFilter = value === 'all' ? '' : String(value ?? '') }">
          <SelectTrigger class="w-[140px]"><SelectValue placeholder="全部来源" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部来源</SelectItem>
            <SelectItem value="pos">收银</SelectItem>
            <SelectItem value="waiter">服务员</SelectItem>
            <SelectItem value="qr_order">扫码点餐</SelectItem>
            <SelectItem value="delivery">外卖</SelectItem>
            <SelectItem value="open_api">开放接口</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <DsButton variant="secondary" :disabled="loading || !canQuery" @click="search">
        <RefreshCw :size="16" :class="{ 'animate-spin motion-reduce:animate-none': loading }" />刷新
      </DsButton>
    </div>
    <p v-if="storeReady && !isPlatform" class="m-0 text-xs text-fg-muted">{{ storeName ? `${storeName} · ` : '' }}{{ range.label }}</p>

    <Alert v-if="isPlatform"><AlertTriangle :size="16" /><AlertDescription>平台账号不能查看门店历史订单。请使用门店账号。</AlertDescription></Alert>
    <Alert v-else-if="!storeReady"><AlertTriangle :size="16" /><AlertDescription>请先选择门店后再查看历史订单。</AlertDescription></Alert>
    <Alert v-else-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>

    <div v-if="!isPlatform && storeReady" class="grid min-h-0 flex-1 items-stretch gap-4 xl:grid-cols-[minmax(0,1.05fr)_minmax(360px,0.95fr)]">
      <DsDataTable
        fill
        :columns="columns"
        :rows="page.items"
        :loading="loading"
        loading-title="正在载入订单…"
        :row-class="rowClass"
        show-pagination
        :empty-title="error ? '订单没有加载出来' : range.pending ? '请选择日期' : '没有符合条件的订单'"
        empty-description=""
        @row-click="(row) => openDetail(row.id)"
      >
        <template #empty>
          <div class="flex items-center justify-center gap-2 text-sm text-fg-muted">
            <ReceiptText :size="18" />
            <span>{{ error ? '请稍后重试。' : range.pending ? '选择开始和结束日期后再查询。' : '换个日期或筛选条件再查一次。' }}</span>
          </div>
        </template>
        <template #cell-orderNo="{ row }">
          <strong>{{ row.orderNo }}</strong>
          <p class="m-0 mt-0.5 text-xs text-fg-muted">
            {{ formatTime(row.createdAt) }}<template v-if="row.tableCode"> · {{ row.tableCode }}</template><template v-if="row.businessDay"> · {{ row.businessDay }}</template>
          </p>
        </template>
        <template #cell-status="{ row }">
          <div class="flex flex-wrap gap-1">
            <DsStatusTag :tone="orderStatusTone(row.status)">{{ orderStatusLabel(row.status) }}</DsStatusTag>
            <DsStatusTag v-if="orderAcceptanceLabel(row.acceptanceStatus)" tone="warning">{{ orderAcceptanceLabel(row.acceptanceStatus) }}</DsStatusTag>
            <DsStatusTag v-if="row.held" tone="warning">挂单</DsStatusTag>
          </div>
        </template>
        <template #cell-source="{ row }">
          <DsStatusTag tone="neutral">{{ orderSourceLabel(row.source) }}</DsStatusTag>
        </template>
        <template #cell-totalAmount="{ row }">
          <div class="flex flex-wrap items-center justify-end gap-2">
            <span class="tabular-nums">{{ money(row.totalAmount) }}</span>
            <DsStatusTag :tone="paymentStatusTone(row.paymentStatus)">{{ paymentStatusLabel(row.paymentStatus) }}</DsStatusTag>
            <DsStatusTag v-if="row.refundStatus && row.refundStatus !== 'completed'" :tone="orderRefundStatusTone(row.refundStatus)">{{ orderRefundStatusLabel(row.refundStatus) }}</DsStatusTag>
          </div>
        </template>
        <template #pagination>
          <DsPagination
            :page="page.page"
            :page-size="page.pageSize || pageSize"
            :total="page.total"
            :disabled="loading"
            item-label="笔订单"
            @update:page="load"
          />
        </template>
      </DsDataTable>

      <div class="min-h-0 overflow-y-auto rounded-ds-lg border border-border bg-surface shadow-card">
        <div v-if="detailLoading && !detail" class="flex items-center justify-center gap-2 px-4 py-16 text-sm text-fg-muted">
          <LoaderCircle class="animate-spin motion-reduce:animate-none" :size="16" />正在载入订单详情…
        </div>
        <Alert v-else-if="detailError && !detail" variant="destructive" class="m-4"><AlertTriangle :size="16" /><AlertDescription>{{ detailError }}</AlertDescription></Alert>
        <div v-else-if="!detail" class="flex flex-col items-center justify-center gap-2 px-4 py-16 text-center text-sm text-fg-muted">
          <ReceiptText :size="22" />
          <span>选择一张订单查看支付、退款、退菜和时间线</span>
        </div>
        <template v-else>
          <header class="border-b border-border px-4 py-4">
            <div class="flex flex-wrap items-start justify-between gap-3">
              <div>
                <h2 class="m-0 text-lg font-semibold text-fg">{{ detail.orderNo }}</h2>
                <p class="m-0 mt-1 text-sm text-fg-secondary">
                  {{ formatTime(detail.createdAt) }}
                  <template v-if="detail.businessDay"> · 营业日 {{ detail.businessDay }}</template>
                  <template v-if="orderTypeLabel(detail.orderType || '')"> · {{ orderTypeLabel(detail.orderType || '') }}</template>
                  <template v-if="detail.tableCode"> · {{ detail.tableCode }}</template>
                  <template v-if="detail.guestCount"> · {{ detail.guestCount }} 人</template>
                </p>
              </div>
              <div class="flex items-center gap-3">
                <p class="m-0 text-lg font-semibold tabular-nums text-fg">{{ money(detail.totalAmount) }}</p>
                <DsButton v-if="can('refund.cash.create') || can('refund.approve')" variant="secondary" @click="refundOpen = true">退款</DsButton>
              </div>
            </div>
            <div class="mt-3 flex flex-wrap gap-1">
              <DsStatusTag :tone="orderStatusTone(detail.status)">{{ orderStatusLabel(detail.status) }}</DsStatusTag>
              <DsStatusTag v-if="orderAcceptanceLabel(detail.acceptanceStatus)" tone="warning">{{ orderAcceptanceLabel(detail.acceptanceStatus) }}</DsStatusTag>
              <DsStatusTag tone="neutral">{{ orderSourceLabel(detail.source || 'pos') }}</DsStatusTag>
              <DsStatusTag v-if="detail.payment?.status" :tone="paymentStatusTone(detail.payment.status)">{{ paymentStatusLabel(detail.payment.status) }}</DsStatusTag>
              <DsStatusTag v-if="detail.held" tone="warning">挂单</DsStatusTag>
            </div>
            <p v-if="detail.rejectReason" class="m-0 mt-3 text-sm text-danger">拒单原因 {{ detail.rejectReason }}</p>
            <p v-if="detail.note" class="m-0 mt-3 text-sm text-fg-secondary">备注 {{ detail.note }}</p>
          </header>
          <Alert v-if="detailError" variant="destructive" class="m-4"><AlertTriangle :size="16" /><AlertDescription>{{ detailError }}</AlertDescription></Alert>
          <section class="border-b border-border px-4 py-3">
            <h3 class="m-0 text-sm font-semibold text-fg">商品</h3>
            <ul v-if="detail.items.length" class="m-0 mt-2 list-none p-0">
              <li v-for="item in detail.items" :key="item.id" class="flex items-start justify-between gap-3 py-1.5 text-sm">
                <span>
                  <template v-if="item.batchNo">第 {{ item.batchNo }} 批 · </template>{{ item.productName }}<template v-if="item.skuName"> · {{ item.skuName }}</template> × {{ item.quantity }}
                  <span v-if="item.selectionSummary || item.note" class="mt-0.5 block text-xs text-fg-muted">{{ item.selectionSummary || item.note }}</span>
                </span>
                <span class="shrink-0 tabular-nums">{{ money(item.amount) }}</span>
              </li>
            </ul>
            <p v-else class="m-0 mt-2 text-sm text-fg-muted">没有待结账商品。</p>
          </section>
          <section class="border-b border-border px-4 py-3">
            <h3 class="m-0 text-sm font-semibold text-fg">退菜记录</h3>
            <p class="m-0 mt-1 text-xs text-fg-muted">退菜只记录菜品退回，不会记成支付退款。</p>
            <ul v-if="detail.returns?.length" class="m-0 mt-2 list-none p-0">
              <li v-for="item in detail.returns" :key="item.id" class="py-1.5 text-sm">
                <div class="flex items-start justify-between gap-3">
                  <span>{{ item.productName }} × {{ item.quantity }}</span>
                  <span class="shrink-0 tabular-nums">{{ money(item.returnAmount) }}</span>
                </div>
                <p class="m-0 mt-0.5 text-xs text-fg-muted">{{ item.reason }} · {{ formatTime(item.returnedAt) }}</p>
              </li>
            </ul>
            <p v-else class="m-0 mt-2 text-sm text-fg-muted">没有退菜记录。</p>
          </section>
          <section class="border-b border-border px-4 py-3">
            <h3 class="m-0 text-sm font-semibold text-fg">支付</h3>
            <p class="m-0 mt-1 text-xs text-fg-secondary">已收 {{ money(detail.payment?.paidAmount) }} · 已退 {{ money(detail.payment?.refundedAmount) }}</p>
            <ul v-if="detail.payment?.payments?.length" class="m-0 mt-2 list-none p-0">
              <li v-for="payment in detail.payment.payments" :key="payment.id" class="py-1.5 text-sm">
                <div class="flex items-start justify-between gap-3">
                  <span>{{ paymentChannelLabel(payment.channel) }} · {{ formatTime(payment.paidAt) }}</span>
                  <span class="shrink-0 tabular-nums">{{ money(payment.amount) }}</span>
                </div>
                <p class="m-0 mt-0.5 text-xs text-fg-muted">实收 {{ money(payment.receivedAmount) }} · 找零 {{ money(payment.changeAmount) }}</p>
              </li>
            </ul>
            <p v-else class="m-0 mt-2 text-sm text-fg-muted">没有收款记录。</p>
          </section>
          <section class="border-b border-border px-4 py-3">
            <h3 class="m-0 text-sm font-semibold text-fg">退款</h3>
            <p class="m-0 mt-1 text-xs text-fg-secondary">已完成 {{ money(detail.refund?.completedAmount) }} · 占用 {{ money(detail.refund?.reservedAmount) }} · 可退 {{ money(detail.refund?.refundableAmount) }}</p>
            <ul v-if="detail.refund?.refunds?.length" class="m-0 mt-2 list-none p-0">
              <li v-for="refund in detail.refund.refunds" :key="refund.id" class="py-1.5 text-sm">
                <div class="flex items-start justify-between gap-3">
                  <span class="flex flex-wrap items-center gap-2">
                    {{ refund.refundNo || '退款' }}
                    <DsStatusTag :tone="refundStatusTone(refund.status)">{{ refundStatusLabel(refund.status) }}</DsStatusTag>
                    <DsStatusTag v-if="refund.channelStatus" :tone="refundChannelTone(refund.channelStatus)">{{ refundChannelLabel(refund.channelStatus) }}</DsStatusTag>
                  </span>
                  <span class="shrink-0 tabular-nums">{{ money(refund.requestedAmount) }}</span>
                </div>
                <p class="m-0 mt-0.5 text-xs text-fg-muted">{{ refund.reason }} · {{ formatTime(refund.requestedAt) }}</p>
              </li>
            </ul>
            <p v-else class="m-0 mt-2 text-sm text-fg-muted">没有退款记录。</p>
          </section>
          <section class="px-4 py-3">
            <h3 class="m-0 text-sm font-semibold text-fg">时间线</h3>
            <ol v-if="detail.events?.length" class="m-0 mt-2 list-none p-0">
              <li v-for="event in detail.events" :key="event.id" class="border-l border-border py-1.5 pl-3 text-sm">
                <p class="m-0">{{ orderEventLabel(event.eventType) }}<template v-if="event.toStatus"> · <template v-if="event.fromStatus">{{ orderStatusLabel(event.fromStatus) }} → </template>{{ orderStatusLabel(event.toStatus) }}</template></p>
                <p class="m-0 mt-0.5 text-xs text-fg-muted">{{ formatTime(event.createdAt) }}</p>
              </li>
            </ol>
            <p v-else class="m-0 mt-2 text-sm text-fg-muted">没有订单事件。</p>
          </section>
        </template>
      </div>
    </div>
    <OrderRefundDialog v-model="refundOpen" :order-id="detail?.id ?? ''" @changed="detail && openDetail(detail.id)" />
  </section>
</template>
