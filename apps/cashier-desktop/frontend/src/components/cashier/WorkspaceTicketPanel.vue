<script setup lang="ts">
import { CircleDollarSign, Minus, Plus, Trash2 } from '@lucide/vue'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { DsButton } from '@/design-system/components'
import { desktop } from '@/api/desktop'
import { orderStatusLabel, orderTypeLabel } from '@/lib/orderHistory'
import type { OrderLineDTO, SaleChannel } from '@/types/desktop'

/** 工作台左侧小票面板：已下单批次、购物车、金额汇总与状态动作（自 CashierWorkspace 拆分）。 */
defineProps<{ placedDue: number, canCheckout: boolean, canSubmitOrder: boolean }>()
const emit = defineEmits<{
  'open-void': [item: OrderLineDTO]
  'request-status': [status: string]
  'submit-order': []
  'checkout': []
}>()

const shell = useAppShell()
const cashier = useCashierStore()
const channelLabels: Record<SaleChannel, string> = { dine_in: '堂食', takeaway: '外带', quick_sale: '快速收银' }

const modeLabel = computed(() => {
  if (cashier.recalled) return `取单 · ${orderTypeLabel(String(cashier.recalled.orderType))}`
  if (cashier.orderingTable?.openSession?.serviceMode === 'takeaway') return '外带'
  if (cashier.orderingTable) return '堂食'
  return channelLabels[cashier.saleChannel]
})

/** 已下单菜品按批次分组：第 1 次下单、每次加菜各成一批，组内保持行号顺序。 */
const batchGroups = computed(() => {
  const groups = new Map<number, OrderLineDTO[]>()
  for (const item of cashier.placedOrder?.items ?? []) {
    const batch = item.batchNo && item.batchNo > 0 ? item.batchNo : 1
    const lines = groups.get(batch)
    if (lines) lines.push(item)
    else groups.set(batch, [item])
  }
  return [...groups.entries()].sort((a, b) => a[0] - b[0]).map(([batch, lines]) => ({ batch, lines }))
})

/** 批次标题：第一次下单、第二次下单……超过十次用数字。 */
function batchLabel(batch: number) {
  const numerals = ['一', '二', '三', '四', '五', '六', '七', '八', '九', '十']
  return `第${numerals[batch - 1] ?? batch}次下单`
}

/** 在独立桌面窗口中打开本桌订单（Wails 多窗口），查看这桌全部订单的菜品并推进状态。 */
function openSessionOrdersWindow() {
  const table = cashier.orderingTable
  const sessionId = table?.openSession?.id
  if (!table || !sessionId) return
  const label = table.name || table.code
  const baseURL = `${location.origin}${location.pathname}`
  void desktop.openSessionOrdersWindow(sessionId, label, baseURL, table.openSession?.openedAt ?? '', table.id).catch((cause) => console.error('打开本桌订单窗口失败', cause))
}
</script>

<template>
      <aside class="flex min-h-0 flex-col border-r border-border bg-surface">
        <div class="flex items-center justify-between border-b border-border px-5 py-4">
          <div>
            <h2 class="m-0 text-lg font-semibold text-fg">{{ cashier.recalled ? '取单' : cashier.orderingTable ? `${cashier.orderingTable.code} 收银台` : modeLabel }}</h2>
            <p class="m-0 mt-0.5 text-xs text-fg-muted">{{ modeLabel }}<template v-if="cashier.orderingTable?.openSession"> · {{ cashier.orderingTable.openSession.guestCount }} 人</template><template v-if="cashier.placedOrder"> · {{ orderStatusLabel(cashier.placedOrder.status) }}</template></p>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <DsButton v-if="cashier.orderingTable?.openSession" variant="secondary" @click="openSessionOrdersWindow">本桌订单<template v-if="cashier.sessionOrders.length"> {{ cashier.sessionOrders.length }}</template></DsButton>
            <Badge variant="secondary">{{ (cashier.placedOrder?.items.length ?? 0) + cashier.itemCount }} 件</Badge>
          </div>
        </div>
        <div class="min-h-0 flex-1 overflow-auto px-5 py-3">
          <p v-if="cashier.recalled && cashier.placedOrder?.status === 'draft'" class="mb-3 text-sm text-fg-secondary">已取单。可以加菜或确认，也可以直接结账。退菜要等确认之后。</p>
          <p v-if="!cashier.placedOrder?.items.length && !cashier.cart.length" class="text-sm text-fg-muted">这桌还没有下单，从右侧选择商品开始点餐。</p>
          <p v-else-if="!cashier.placedOrder?.items.length" class="text-sm text-fg-muted">这桌还没有下单</p>
          <div v-for="group in batchGroups" :key="group.batch" class="mb-5">
            <p class="mb-1 text-xs font-semibold uppercase tracking-wide text-fg-muted">{{ batchLabel(group.batch) }}</p>
            <div class="divide-y divide-border/60">
              <div v-for="item in group.lines" :key="item.id" class="flex items-start justify-between gap-3 py-2.5">
                <div class="min-w-0">
                  <strong class="block text-sm text-fg">{{ item.productName }}</strong>
                  <span class="text-xs text-fg-muted">{{ item.skuName }}<template v-if="item.selectionSummary"> · {{ item.selectionSummary }}</template><template v-if="item.note"> · {{ item.note }}</template></span>
                </div>
                <b class="shrink-0 text-xs text-fg-secondary">× {{ item.quantity }}</b>
                <strong class="shrink-0 text-sm tabular-nums text-fg">{{ money(item.amount) }}</strong>
                <button v-if="cashier.canVoidItems" type="button" class="grid h-7 w-7 shrink-0 appearance-none place-items-center rounded-ds-md border-none bg-transparent text-danger transition-colors hover:bg-danger-subtle" title="退菜" @click="emit('open-void', item)"><Trash2 :size="15" /></button>
              </div>
            </div>
          </div>
          <div v-if="cashier.cart.length">
            <p class="mb-1 flex items-center gap-2 text-xs font-semibold uppercase tracking-wide text-fg-muted">{{ batchLabel(batchGroups.length + 1) }}<span class="font-normal normal-case tracking-normal text-fg-placeholder">未下单</span></p>
            <div class="divide-y divide-border/60">
              <div v-for="(item, index) in cashier.cart" :key="item.key" class="flex items-start justify-between gap-3 py-2.5">
                <div class="min-w-0">
                  <strong class="block text-sm text-fg">{{ item.product.name }}</strong>
                  <span class="text-xs text-fg-muted">{{ item.summary || item.skuName }}</span>
                </div>
                <div class="flex shrink-0 items-center gap-1">
                  <DsButton variant="secondary" class="h-7 w-7 p-0" @click="cashier.changeQuantity(item.key, -1)"><Minus :size="14" /></DsButton>
                  <b class="w-5 text-center text-sm">{{ item.quantity }}</b>
                  <DsButton variant="secondary" class="h-7 w-7 p-0" @click="cashier.changeQuantity(item.key, 1)"><Plus :size="14" /></DsButton>
                </div>
                <strong class="shrink-0 text-sm tabular-nums text-fg">{{ cashier.quoteReady && cashier.quote?.lines[index] ? money(cashier.quote.lines[index].totalAmount) : '计价中' }}</strong>
              </div>
            </div>
          </div>
          <p v-else-if="cashier.placedOrder?.items.length" class="text-sm text-fg-muted">继续从右侧选择商品加菜，或直接结账</p>
        </div>
        <div class="border-t border-border bg-surface-secondary p-5">
          <div class="mb-4 grid gap-2">
            <Label for="order-note">订单备注</Label>
            <Input id="order-note" v-model="shell.orderNote" maxlength="200" placeholder="可选" />
          </div>
          <p v-if="cashier.cart.length && cashier.openOrderId" class="mb-2 text-xs text-fg-muted">小计和合计是加菜后的整单金额，由服务端按已发布菜单重算。</p>
          <div v-if="cashier.cart.length && cashier.quoteReady && cashier.quote" class="mb-3 grid gap-1 text-sm text-fg-secondary">
            <div class="flex justify-between"><span>订单小计</span><span class="tabular-nums">{{ money(cashier.quote.subtotalAmount) }}</span></div>
            <div v-if="cashier.quote.serviceChargeAmount" class="flex justify-between"><span>服务费</span><span class="tabular-nums">{{ money(cashier.quote.serviceChargeAmount) }}</span></div>
            <div v-if="cashier.quote.packagingFeeAmount" class="flex justify-between"><span>打包费</span><span class="tabular-nums">{{ money(cashier.quote.packagingFeeAmount) }}</span></div>
            <div v-if="cashier.quote.taxAmount" class="flex justify-between"><span>税额</span><span class="tabular-nums">{{ money(cashier.quote.taxAmount) }}</span></div>
            <div v-if="cashier.quote.roundingAmount" class="flex justify-between"><span>抹零</span><span class="tabular-nums">{{ money(cashier.quote.roundingAmount) }}</span></div>
          </div>
          <p v-else-if="cashier.cart.length" class="mb-3 text-sm text-fg-muted">正在按已发布菜单计算成交价…</p>
          <div class="flex items-end justify-between gap-3">
            <span class="text-sm text-fg-secondary">应收合计</span>
            <strong class="text-amount text-fg tabular-nums">{{ cashier.cart.length && !cashier.quoteReady ? '计价中' : money(shell.tableDue) }}</strong>
          </div>
          <div class="mt-2 flex items-end justify-between gap-3">
            <span class="text-sm text-fg-secondary">优惠金额</span>
            <strong class="ds-amount-discount">{{ money(shell.discountAmount) }}</strong>
          </div>
          <div v-if="cashier.statusActions.length" class="mt-4 grid grid-cols-2 gap-2">
            <DsButton v-for="action in cashier.statusActions" :key="action.status" :variant="action.tone === 'danger' ? 'danger' : 'secondary'" :disabled="cashier.loading" @click="emit('request-status', action.status)">{{ action.label }}</DsButton>
          </div>
          <DsButton v-if="cashier.cart.length" variant="secondary" class="mt-4" :disabled="!canSubmitOrder || cashier.loading" @click="emit('submit-order')" block>确认下单</DsButton>
          <DsButton v-if="canCheckout" class="mt-2 text-base" size="emphasis" :disabled="cashier.loading" @click="emit('checkout')" block>
            <CircleDollarSign :size="19" />结账 {{ money(placedDue) }}
          </DsButton>
          <p v-if="cashier.placedOrder && placedDue > 0 && cashier.cart.length" class="m-0 mt-2 text-xs text-fg-muted">有未下单的菜品，先点「确认下单」把菜下到订单里，再结账。</p>
        </div>
      </aside>
</template>
