<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { desktop } from '@/api/desktop'
import { money } from '@/lib/money'
import { orderSourceLabel, orderStatusLabel, orderStatusTone, paymentStatusLabel, scanProgressLabel } from '@/lib/orderHistory'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import type { OrderDetailDTO, OrderSummaryDTO } from '@/types/desktop'

const params = new URLSearchParams(location.search)
const sessionId = params.get('sessionId') ?? ''
const tableId = params.get('tableId') ?? ''
const tableLabel = params.get('table') ?? ''
const openedAt = params.get('openedAt') ?? ''

/** 今天的日期（本地时区）：窗口按营业日只显示这桌今天的订单。 */
const today = (() => {
  const date = new Date()
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
})()

const orders = ref<OrderSummaryDTO[]>([])
const detail = ref<OrderDetailDTO | null>(null)
const permissions = ref<string[]>([])
const loading = ref(false)
const busy = ref(false)
const localError = ref('')
const notice = ref('')
const pendingAction = ref<{ status: string; label: string } | null>(null)
const rejectReason = ref('')
const rejecting = ref(false)

const can = (permission: string) => permissions.value.includes(permission)
const waitingAccept = computed(() => detail.value?.acceptanceStatus === 'pending')

/** 用餐时长：从开台时间起算，每 30 秒刷新一次显示。 */
const nowTick = ref(Date.now())
let tickTimer: ReturnType<typeof setInterval> | undefined
const durationText = computed(() => {
  if (!openedAt) return ''
  const start = new Date(openedAt).getTime()
  if (Number.isNaN(start)) return ''
  const minutes = Math.floor((nowTick.value - start) / 60000)
  if (minutes < 1) return '刚刚开台'
  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  return hours > 0 ? `已用餐 ${hours} 小时 ${rest} 分钟` : `已用餐 ${rest} 分钟`
})

const actions = computed(() => {
  const status = detail.value?.status ?? ''
  const list: Array<{ status: string; label: string; tone: 'primary' | 'danger' }> = []
  if (waitingAccept.value) return list
  const allow = (next: string, label: string, permitted: boolean, tone: 'primary' | 'danger' = 'primary') => {
    if (permitted) list.push({ status: next, label, tone })
  }
  const serveLabel = detail.value?.source === 'qr_order' ? '上菜' : '出餐'
  if (status === 'draft') {
    allow('confirmed', '确认订单', can('order.confirm'))
    allow('canceled', '取消订单', can('order.cancel'), 'danger')
  } else if (status === 'confirmed') {
    allow('preparing', '开始制作', can('order.confirm'))
    allow('canceled', '取消订单', can('order.cancel'), 'danger')
  } else if (status === 'preparing') {
    allow('ready', serveLabel, can('order.confirm'))
    allow('canceled', '取消订单', can('order.cancel'), 'danger')
  } else if (status === 'ready') {
    // 未结清不能手动完成：结清后系统会自动完成，这里只给已结清的订单留兜底入口。
    const settled = (detail.value?.payment?.paidAmount ?? 0) >= (detail.value?.totalAmount ?? 0)
    if (settled) allow('completed', '完成订单', can('order.complete'))
    allow('canceled', '取消订单', can('order.cancel'), 'danger')
  }
  return list
})

/** 把 ISO 时间格式化为本地时间文本（与历史订单页同口径）。 */
function formatTime(value?: string) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) || date.getFullYear() <= 1 ? '—' : date.toLocaleString('zh-CN', { hour12: false })
}

function messageOf(cause: unknown) {
  if (cause instanceof Error && cause.message) return cause.message
  return '操作失败，请稍后重试。'
}

async function loadDetail(orderId: string) {
  const next = await desktop.getOrder(orderId)
  detail.value = { ...next, items: next.items ?? [] }
  pendingAction.value = null
}

async function loadOrders(keepSelection = true) {
  if (!tableId && !sessionId) {
    localError.value = '缺少桌台参数，无法加载本桌订单。'
    return
  }
  loading.value = true
  try {
    // 有桌台 ID 时按营业日查这桌今天的全部订单（含已结清、已自动关台轮次的订单）；旧入口没有桌台 ID 时退回按会话查。
    const page = tableId
      ? await desktop.listOrders({ tableId, businessDay: today, page: 1, pageSize: 50 })
      : await desktop.listOrders({ sessionId, page: 1, pageSize: 20 })
    orders.value = page.items ?? []
    const current = keepSelection ? orders.value.find((item) => item.id === detail.value?.id) : undefined
    const target = current ?? orders.value.find((item) => ['draft', 'confirmed', 'preparing', 'ready'].includes(item.status)) ?? orders.value[0]
    if (target) await loadDetail(target.id)
    else detail.value = null
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}

async function select(orderId: string) {
  if (busy.value || detail.value?.id === orderId) return
  localError.value = ''
  notice.value = ''
  try {
    await loadDetail(orderId)
  } catch (cause) {
    localError.value = messageOf(cause)
  }
}

/** 点操作按钮先弹二次确认框，确认后才真正流转状态。 */
function requestAction(action: { status: string; label: string }) {
  if (busy.value) return
  pendingAction.value = action
}

function progressOf(order: { status: string; acceptanceStatus?: string; source?: string }) {
  return scanProgressLabel(order.status, order.acceptanceStatus, order.source) || orderStatusLabel(order.status)
}

async function decide(decision: 'accept' | 'reject') {
  if (!detail.value || busy.value) return
  const reason = rejectReason.value.trim()
  if (decision === 'reject' && !reason) {
    localError.value = '请填写拒单原因'
    return
  }
  busy.value = true
  localError.value = ''
  notice.value = ''
  try {
    await desktop.decideOrderAcceptance(detail.value.id, decision, reason)
    rejectReason.value = ''
    rejecting.value = false
    notice.value = decision === 'accept' ? '订单已接单。' : '订单已拒单。'
    await loadOrders()
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

async function confirmAction() {
  const action = pendingAction.value
  if (!action || !detail.value || busy.value) return
  busy.value = true
  localError.value = ''
  notice.value = ''
  try {
    const next = await desktop.transitionOrder(detail.value.id, action.status)
    detail.value = { ...next, items: next.items ?? [] }
    pendingAction.value = null
    notice.value = `订单已${orderStatusLabel(action.status)}。`
    await loadOrders()
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

onUnmounted(() => {
  if (tickTimer) clearInterval(tickTimer)
})

onMounted(async () => {
  tickTimer = setInterval(() => { nowTick.value = Date.now() }, 30000)
  try {
    const data = await desktop.loadCashierData()
    permissions.value = data.permissions ?? []
  } catch {
    permissions.value = []
  }
  await loadOrders(false)
})
</script>

<template>
  <section class="flex h-screen min-h-0 w-full flex-col overflow-hidden bg-surface text-fg">
    <header class="flex shrink-0 items-center justify-between gap-3 border-b border-border px-5 py-3.5">
      <div class="min-w-0">
        <h1 class="m-0 truncate text-base font-semibold">本桌订单<template v-if="tableLabel"> · {{ tableLabel }}</template></h1>
        <p class="m-0 mt-0.5 text-xs text-fg-muted">今日共 {{ orders.length }} 张订单<template v-if="durationText"> · {{ durationText }}</template>。这里显示这桌今天的全部订单（含已结清、已关台轮次的）；进行中的订单可在这里推进状态，订单全部结清或取消后桌台自动关台。</p>
      </div>
      <DsButton variant="secondary" :disabled="loading || busy" @click="loadOrders()">刷新</DsButton>
    </header>
    <p v-if="localError" class="m-0 shrink-0 border-b border-danger/20 bg-danger-subtle px-5 py-2 text-sm text-danger">{{ localError }}</p>
    <p v-if="notice" class="m-0 shrink-0 border-b border-success/20 bg-success-subtle px-5 py-2 text-sm text-success">{{ notice }}</p>
    <div class="flex min-h-0 flex-1">
      <aside class="flex w-96 min-w-0 shrink-0 flex-col gap-2 overflow-y-auto overflow-x-hidden border-r border-border px-3 py-3">
        <p v-if="loading && !orders.length" class="m-0 px-1 text-sm text-fg-muted">正在加载…</p>
        <p v-else-if="!orders.length" class="m-0 px-1 text-sm text-fg-muted">这桌今天还没有订单。</p>
        <button
          v-for="order in orders"
          :key="order.id"
          type="button"
          class="w-full min-w-0 rounded-ds-md border border-solid px-3 py-2.5 text-left"
          :class="order.id === detail?.id ? 'border-primary bg-primary-subtle/60' : 'border-border bg-surface hover:border-primary/40'"
          @click="select(order.id)"
        >
<<<<<<< HEAD
          <span class="flex w-full items-center justify-between gap-2">
            <strong class="min-w-0 truncate text-sm">{{ order.orderNo }}<template v-if="order.held"> · 挂单</template></strong>
            <DsStatusTag class="shrink-0" :tone="orderStatusTone(order.status)">{{ orderStatusLabel(order.status) }}</DsStatusTag>
=======
          <span class="flex items-center justify-between gap-2">
            <strong class="text-sm">{{ order.orderNo }}<template v-if="order.held"> · 挂单</template></strong>
            <DsStatusTag :tone="order.acceptanceStatus === 'pending' ? 'warning' : orderStatusTone(order.status)">{{ progressOf(order) }}</DsStatusTag>
>>>>>>> a4ccfee4ac5d3f6154e97220d087ae534e4f9b89
          </span>
          <span class="mt-1 block text-xs text-fg-muted">{{ formatTime(order.createdAt) }} · {{ paymentStatusLabel(order.paymentStatus) }}</span>
          <span class="mt-0.5 block text-xs text-fg-secondary">应付 {{ money(order.totalAmount) }} · 已付 {{ money(order.paidAmount) }}</span>
        </button>
      </aside>
      <main class="flex min-w-0 flex-1 flex-col">
        <div class="min-h-0 min-w-0 flex-1 overflow-y-auto overflow-x-hidden px-5 py-4">
        <p v-if="!detail" class="m-0 text-sm text-fg-muted">从左侧选择一张订单查看菜品。</p>
        <template v-else>
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="min-w-0">
              <h2 class="m-0 truncate text-base font-semibold">{{ detail.orderNo }}</h2>
              <p class="m-0 mt-0.5 text-xs text-fg-muted">
                {{ detail.createdAt ? formatTime(detail.createdAt) : '' }}<template v-if="detail.guestCount"> · {{ detail.guestCount }} 人</template><template v-if="detail.note"> · 备注：{{ detail.note }}</template>
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-1">
              <DsStatusTag :tone="waitingAccept ? 'warning' : orderStatusTone(detail.status)">{{ progressOf(detail) }}</DsStatusTag>
              <DsStatusTag v-if="detail.source" tone="neutral">{{ orderSourceLabel(detail.source) }}</DsStatusTag>
            </div>
          </div>
          <p v-if="detail.held" class="mt-3 rounded-ds-md bg-warning-subtle px-3 py-2 text-sm text-warning">这张是挂单，状态流转前请先回主收银窗口取单。</p>
          <p v-if="waitingAccept" class="mt-3 rounded-ds-md bg-warning-subtle px-3 py-2 text-sm text-warning">这张扫码订单还在等待接单。接单后才能开始制作，顾客仍可以先支付。</p>
          <p v-if="detail.rejectReason" class="mt-3 text-sm text-danger">拒单原因：{{ detail.rejectReason }}</p>
          <h3 class="mb-2 mt-5 text-xs font-semibold uppercase tracking-wide text-fg-muted">菜品明细</h3>
          <p v-if="!detail.items.length" class="m-0 text-sm text-fg-muted">这张订单还没有菜品。</p>
          <div v-for="item in detail.items" :key="item.id" class="flex items-start justify-between gap-3 border-b border-border py-2 last:border-b-0">
<<<<<<< HEAD
            <div class="min-w-0 flex-1">
              <strong class="block truncate text-sm">{{ item.productName }}</strong>
=======
            <div class="min-w-0">
              <strong class="block text-sm"><template v-if="item.batchNo">第 {{ item.batchNo }} 批 · </template>{{ item.productName }}</strong>
>>>>>>> a4ccfee4ac5d3f6154e97220d087ae534e4f9b89
              <span class="text-xs text-fg-muted">{{ item.skuName }}<template v-if="item.selectionSummary"> · {{ item.selectionSummary }}</template><template v-if="item.note"> · {{ item.note }}</template></span>
            </div>
            <b class="shrink-0 text-xs text-fg-secondary">× {{ item.quantity }}</b>
            <strong class="shrink-0 text-sm tabular-nums">{{ money(item.amount) }}</strong>
          </div>
          <div class="mt-4 grid gap-1 text-sm text-fg-secondary">
            <div class="flex justify-between"><span>应付</span><strong class="tabular-nums text-fg">{{ money(detail.totalAmount) }}</strong></div>
            <div class="flex justify-between"><span>已付</span><span class="tabular-nums">{{ money(detail.payment?.paidAmount ?? 0) }}</span></div>
          </div>
          <p v-if="detail.status === 'ready' && (detail.payment?.paidAmount ?? 0) < detail.totalAmount" class="mt-3 rounded-ds-md bg-warning-subtle px-3 py-2 text-sm text-warning">订单未结清，不能完成；结清后系统将自动完成订单。</p>
          <p v-if="detail && !actions.length && !['completed', 'canceled'].includes(detail.status)" class="mt-5 text-sm text-fg-muted">当前账号没有可用的状态操作权限。</p>
        </template>
        </div>
        <footer v-if="detail && (actions.length || waitingAccept)" class="flex shrink-0 flex-wrap items-center justify-end gap-2 border-t border-border px-5 py-3">
          <template v-if="waitingAccept">
            <input v-if="rejecting" v-model="rejectReason" maxlength="500" class="min-w-48 flex-1 rounded-ds-md border border-border bg-surface px-3 py-2 text-sm" placeholder="请填写拒单原因" />
            <DsButton v-if="!rejecting" variant="danger" :disabled="busy || !can('order.cancel')" @click="rejecting = true">拒单</DsButton>
            <DsButton v-else variant="danger" :disabled="busy" @click="decide('reject')">确认拒单</DsButton>
            <DsButton :disabled="busy || !can('order.confirm')" @click="decide('accept')">接单</DsButton>
          </template>
          <DsButton v-for="action in actions" :key="action.status" :variant="action.tone === 'danger' ? 'danger' : 'primary'" :disabled="busy" @click="requestAction(action)">{{ action.label }}</DsButton>
        </footer>
      </main>
    </div>
    <DsDialog
      :model-value="Boolean(pendingAction)"
      title="确认操作"
      :show-confirm="false"
      :show-cancel="false"
      width="26rem"
      @update:model-value="(open) => { if (!open) pendingAction = null }"
    >
      <div class="ds-root grid gap-4 text-sm text-fg">
        <p class="m-0">确认对订单 <strong>{{ detail?.orderNo }}</strong> 执行「{{ pendingAction?.label }}」？当前状态为{{ detail ? orderStatusLabel(detail.status) : '' }}，操作后不能撤回。</p>
        <div class="flex justify-end gap-2">
          <DsButton variant="secondary" :disabled="busy" @click="pendingAction = null">再想想</DsButton>
          <DsButton :variant="pendingAction?.status === 'canceled' ? 'danger' : 'primary'" :disabled="busy" @click="confirmAction">确认{{ pendingAction?.label }}</DsButton>
        </div>
      </div>
    </DsDialog>
  </section>
</template>
