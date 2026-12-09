<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { Bell } from '@lucide/vue'
import { desktop } from '@/api/desktop'
import { money } from '@/lib/money'
import { orderSourceLabel, scanProgressLabel } from '@/lib/orderHistory'
import { freshPendingKeys, playScanChime } from '@/lib/scanOrderAlert'
import { useCashierStore } from '@/stores/cashier'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import type { OrderDetailDTO, OrderSummaryDTO } from '@/types/desktop'

const cashier = useCashierStore()
const orders = ref<OrderSummaryDTO[]>([])
const detail = ref<OrderDetailDTO | null>(null)
const open = ref(false)
const busy = ref(false)
const error = ref('')
const rejectReason = ref('')
const rejecting = ref(false)
const seen = ref(new Set<string>())
const primed = ref(false)
let timer = 0

const preview = typeof location !== 'undefined' && new URLSearchParams(location.search).has('floorPreview')
const intervalMs = preview ? 1500 : 8000

const batches = computed(() => {
  const groups = new Map<number, OrderDetailDTO['items']>()
  for (const item of detail.value?.items ?? []) {
    const batch = item.batchNo || 1
    const list = groups.get(batch) ?? []
    list.push(item)
    groups.set(batch, list)
  }
  return [...groups.entries()].sort((left, right) => left[0] - right[0])
})

function messageOf(cause: unknown) {
  return cause instanceof Error && cause.message ? cause.message : '扫码订单没有加载出来，请稍后重试。'
}

async function poll() {
  if (!cashier.selectedStore || cashier.isPlatform) return
  try {
    const page = await desktop.listOrders({ source: 'qr_order', acceptance: 'pending', incomplete: true, page: 1, pageSize: 20 })
    const next = page.items ?? []
    const result = freshPendingKeys(seen.value, next, primed.value)
    seen.value = result.nextSeen
    primed.value = true
    orders.value = next
    if (result.play) playScanChime()
    if (detail.value && !next.some((item) => item.id === detail.value?.id)) {
      detail.value = next[0] ? await desktop.getOrder(next[0].id) : null
    }
  } catch (cause) {
    error.value = messageOf(cause)
  }
}

async function choose(orderId: string) {
  error.value = ''
  rejecting.value = false
  detail.value = await desktop.getOrder(orderId)
}

async function accept() {
  if (!detail.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await desktop.decideOrderAcceptance(detail.value.id, 'accept')
    await cashier.loadFloor()
    await poll()
    if (!orders.value.length) open.value = false
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

async function reject() {
  if (!detail.value || busy.value) return
  const reason = rejectReason.value.trim()
  if (!reason) {
    error.value = '请填写拒单原因'
    return
  }
  busy.value = true
  error.value = ''
  try {
    await desktop.decideOrderAcceptance(detail.value.id, 'reject', reason)
    rejectReason.value = ''
    rejecting.value = false
    await cashier.loadFloor()
    await poll()
    if (!orders.value.length) open.value = false
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

async function show() {
  open.value = true
  if (!detail.value && orders.value[0]) await choose(orders.value[0].id)
}

onMounted(() => {
  void poll()
  timer = window.setInterval(() => { void poll() }, intervalMs)
})
onUnmounted(() => window.clearInterval(timer))
</script>

<template>
  <div v-if="orders.length" class="pointer-events-none fixed inset-x-0 top-3 z-40 flex justify-center px-4">
    <button type="button" class="pointer-events-auto flex items-center gap-2 rounded-ds-md border border-warning/30 bg-warning-subtle px-4 py-2 text-sm text-warning shadow-dropdown" @click="show">
      <Bell :size="16" />
      {{ orders.length }} 笔扫码订单待接单
    </button>
  </div>
  <DsDialog :model-value="open" title="扫码订单待接单" :show-confirm="false" :show-cancel="false" width="40rem" @update:model-value="(value) => { open = value }">
    <div class="ds-root grid gap-4 text-sm text-fg">
      <p v-if="error" class="m-0 rounded-ds-md bg-danger-subtle px-3 py-2 text-danger">{{ error }}</p>
      <div class="grid gap-2">
        <button v-for="order in orders" :key="`${order.id}:${order.pendingBatchNo || 0}`" type="button" class="rounded-ds-md border px-3 py-2 text-left" :class="detail?.id === order.id ? 'border-primary bg-primary-subtle/60' : 'border-border'" @click="choose(order.id)">
          <span class="flex items-center justify-between gap-2">
            <strong>{{ order.orderNo }}<template v-if="order.tableCode"> · {{ order.tableCode }}</template></strong>
            <DsStatusTag tone="warning">{{ scanProgressLabel(order.status, order.acceptanceStatus, order.source) }}</DsStatusTag>
          </span>
          <span class="mt-1 block text-xs text-fg-muted">{{ orderSourceLabel(order.source) }} · 第 {{ order.pendingBatchNo || 1 }} 批 · {{ money(order.totalAmount) }}</span>
        </button>
      </div>
      <div v-if="detail">
        <div v-for="[batch, items] in batches" :key="batch" class="mb-3 rounded-ds-md border px-3 py-2" :class="batch === (detail.pendingBatchNo || 1) ? 'border-warning bg-warning-subtle/40' : 'border-border'">
          <p class="m-0 text-xs font-semibold text-fg-muted">第 {{ batch }} 批<template v-if="batch === (detail.pendingBatchNo || 1)"> · 待接单</template></p>
          <p v-for="item in items" :key="item.id" class="m-0 mt-1 flex justify-between gap-3">
            <span>{{ item.productName }}<template v-if="item.skuName"> · {{ item.skuName }}</template> × {{ item.quantity }}</span>
            <span class="tabular-nums">{{ money(item.amount) }}</span>
          </p>
        </div>
        <label v-if="rejecting" class="grid gap-1 text-xs text-fg-muted">拒单原因
          <textarea v-model="rejectReason" rows="3" maxlength="500" class="rounded-ds-md border border-border bg-surface px-3 py-2 text-sm text-fg" placeholder="请填写拒单原因"></textarea>
        </label>
      </div>
      <div class="flex justify-end gap-2">
        <DsButton variant="secondary" :disabled="busy" @click="open = false">稍后处理</DsButton>
        <DsButton v-if="!rejecting" variant="danger" :disabled="busy || !detail || !cashier.canCancelOrder" @click="rejecting = true">拒单</DsButton>
        <DsButton v-else variant="danger" :disabled="busy || !detail" @click="reject">确认拒单</DsButton>
        <DsButton :disabled="busy || !detail || !cashier.canConfirmOrder" @click="accept">接单</DsButton>
      </div>
    </div>
  </DsDialog>
</template>
