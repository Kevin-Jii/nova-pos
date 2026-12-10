<script setup lang="ts">
import {
  AlertTriangle, ArrowRightLeft, CheckCircle2, ChevronDown, ChevronRight, CircleDollarSign, LayoutDashboard, LogOut, RefreshCw, ShieldCheck, Wifi,
} from '@lucide/vue'
import { flattenMenus, isPageMenu, menuViewOf } from '@/composables/useMenu'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import { usePageTitle } from '@/composables/usePageTitle'
import ItemConfigDialog from '@/components/cashier/ItemConfigDialog.vue'
import QuickCollectPanel from '@/components/cashier/QuickCollectPanel.vue'
import WorkspaceTicketPanel from '@/components/cashier/WorkspaceTicketPanel.vue'
import WorkspaceProductArea from '@/components/cashier/WorkspaceProductArea.vue'
import CheckoutDialog from '@/components/cashier/CheckoutDialog.vue'
import HeldOrdersDialog from '@/components/cashier/HeldOrdersDialog.vue'
import type { ItemSelection, OrderLineDTO, SaleProduct } from '@/types/desktop'

const shell = useAppShell()
const cashier = useCashierStore()
const configuring = ref<SaleProduct | null>(null)
const showHeld = ref(false)
const voiding = ref<OrderLineDTO | null>(null)
const voidQty = ref('1')
const voidReason = ref('')
const cancelOpen = ref(false)
const checkoutOpen = ref(false)

const showTicket = computed(() => Boolean(cashier.orderingTable || cashier.saleChannel !== 'dine_in'))

/** 快速收银（新定义）：输金额扫付款码收款，整块区域换成收款面板；
 * 取回的旧快速收银挂单（recalled）仍走原来的选商品流程，不受影响。 */
const showQuickPanel = computed(() => cashier.saleChannel === 'quick_sale' && !cashier.recalled && !cashier.orderingTable)

/** 点击商品：制作中及之后的订单不能加菜；需要规格、加料或套餐时打开选择，否则直接加入。 */
function chooseProduct(product: SaleProduct) {
  if (cashier.blocksNewItems || !product.enabled) return
  if (product.needsConfiguration) {
    configuring.value = product
    return
  }
  cashier.add(product)
}

/** 把对话框里确认的选择加入点单。 */
function confirmSelection(selection: ItemSelection) {
  if (!configuring.value) return
  cashier.addSelection(configuring.value, selection)
  configuring.value = null
}

/** 关闭规格、加料和套餐选择。 */
function closeConfiguration(open: boolean) {
  if (!open) configuring.value = null
}

/** 数据中心入口：顶栏不再平铺后台菜单，点账号菜单里的「数据中心」进入第一个有权限的后台页面（带侧栏菜单列表）。 */
const dataCenterView = computed(() => flattenMenus(shell.toolbarMenus).filter(isPageMenu).map(menuViewOf).find((view) => view && view !== 'pos') || '')
/** 进入数据中心（后台）。没有后台菜单权限时入口不显示。 */
function goDataCenter() {
  if (dataCenterView.value) shell.navigate(dataCenterView.value)
}

/** 打开退菜对话框，默认退回这一行的剩余数量。 */
function openVoid(item: OrderLineDTO) {
  voiding.value = item
  voidQty.value = String(item.quantity)
  voidReason.value = ''
}

/** 提交退菜。退菜只记录菜品和原因，不会退款。 */
async function confirmVoid() {
  if (!voiding.value) return
  const quantity = Number(voidQty.value)
  if (await cashier.returnItem(voiding.value.id, quantity, voidReason.value)) voiding.value = null
}

/** 确认或推进订单状态。取消需要再确认一次。 */
function requestStatus(status: string) {
  if (status === 'canceled') {
    cancelOpen.value = true
    return
  }
  void cashier.transitionOrder(status)
}

/** 确认取消当前订单。 */
async function confirmCancel() {
  if (await cashier.transitionOrder('canceled')) cancelOpen.value = false
}

/* ---------- 结账：左侧小票确认下单，结账弹窗（CheckoutDialog）选支付方式收款 ---------- */

/** 当前已下单订单的待付金额（整单结清口径）。 */
const placedDue = computed(() => {
  const order = cashier.placedOrder
  if (!order) return 0
  return Math.max(0, order.totalAmount - (order.payment?.paidAmount ?? 0))
})

/** 结账按钮是否可用：已有订单、待付大于 0、购物车已清空、订单状态可收款且有收款权限。 */
const canCheckout = computed(() => Boolean(
  cashier.placedOrder && placedDue.value > 0 && !cashier.cart.length
    && ['draft', 'confirmed', 'preparing', 'ready'].includes(cashier.placedOrder.status)
    && cashier.canCheckout,
))

/** 「确认下单」是否可点：已有订单时是加菜，新单时是下单，柜台外带时打开结账弹窗。 */
const canSubmitOrder = computed(() => {
  if (!cashier.cart.length || !cashier.quoteReady || cashier.quoting || cashier.loading) return false
  if (cashier.openOrderId) return cashier.canAddItems
  if (cashier.orderingTable) return shell.canPlace
  return true
})

/** 确认下单：已有订单走加菜，桌台新单走下单，柜台外带直接打开结账弹窗（现金创建并收款）。 */
function submitOrderMain() {
  if (cashier.openOrderId && cashier.placedOrder) {
    void cashier.addItemsToOrder()
    return
  }
  if (cashier.orderingTable) {
    void shell.submitTableOrder()
    return
  }
  checkoutOpen.value = true
}

/** 点餐中时用桌台或就餐方式覆盖顶栏标题。 */
const orderingTitle = computed(() => {
  if (cashier.recalled?.tableCode) return `${cashier.recalled.tableCode} 取单`
  const table = cashier.orderingTable
  if (table) return [table.code, table.name].filter(Boolean).join(' ')
  if (cashier.saleChannel === 'takeaway') return '外带'
  if (cashier.saleChannel === 'quick_sale') return '快速收银'
  return ''
})
usePageTitle(orderingTitle)
</script>


<template>
  <section class="relative flex h-full min-h-0 flex-col">
    <header class="flex h-[70px] shrink-0 items-center justify-between gap-3 border-b border-border bg-surface px-5">
      <div class="flex min-w-0 flex-1 items-center gap-3">
        <div class="flex shrink-0 items-center gap-2.5">
          <AppLogo :size="21" />
          <div>
            <strong class="block text-sm font-semibold text-fg">Nova POS</strong>
            <small class="text-[11px] text-fg-muted">{{ cashier.selectedStore?.name }}</small>
          </div>
        </div>
        <h1 class="m-0 min-w-0 max-w-[240px] truncate border-l border-border pl-3 text-xl font-semibold tracking-tight text-fg">{{ shell.pageTitle }}</h1>
      </div>
      <div class="flex items-center gap-2">
        <Badge variant="secondary" class="gap-1.5 bg-success-subtle text-success"><Wifi :size="14" />在线</Badge>
        <DsButton variant="secondary" class="h-9 w-9 p-0" title="刷新收银数据" :disabled="cashier.loading" @click="shell.refresh">
          <RefreshCw :class="{ 'animate-spin motion-reduce:animate-none': cashier.loading }" :size="16" />
        </DsButton>
        <DropdownMenu>
          <DropdownMenuTrigger class="ml-1 flex h-11 shrink-0 appearance-none items-center gap-2.5 whitespace-nowrap rounded-full border border-solid border-border bg-surface py-1 pl-1 pr-3 text-left shadow-card outline-none transition-colors hover:border-primary/50 hover:bg-primary-subtle/50" title="账号功能">
            <span class="grid h-8 w-8 shrink-0 place-items-center rounded-full text-[11px] font-bold text-white" style="background-color: var(--primary)">{{ shell.initials(cashier.cashierData?.me.displayName) }}</span>
            <span class="hidden leading-tight sm:block">
              <strong class="block text-xs font-semibold text-fg">{{ cashier.cashierData?.me.displayName || cashier.cashierData?.me.username }}</strong>
              <small class="block truncate text-[10px] text-fg-muted">{{ shell.isPlatform ? shell.accountContextLabel : (cashier.shift ? '班次进行中' : '未开班') }}</small>
            </span>
            <ChevronDown :size="14" class="shrink-0 text-fg-muted" />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" :side-offset="8" class="w-72 rounded-ds-lg border-border bg-surface p-2 shadow-dropdown">
            <div class="mb-1.5 flex items-center gap-3 rounded-ds-md bg-surface-secondary px-3 py-2.5">
              <span class="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-primary text-xs font-bold text-white">{{ shell.initials(cashier.cashierData?.me.displayName) }}</span>
              <span class="min-w-0 leading-tight">
                <strong class="block truncate text-sm font-semibold text-fg">{{ cashier.cashierData?.me.displayName || cashier.cashierData?.me.username }}</strong>
                <small class="block truncate text-xs text-fg-muted">{{ shell.accountContextLabel }}</small>
              </span>
              <span v-if="cashier.shift" class="ml-auto flex shrink-0 items-center gap-1.5 text-[11px] font-medium text-success"><span class="h-1.5 w-1.5 rounded-full bg-success" />班次中</span>
              <span v-else class="ml-auto shrink-0 text-[11px] font-medium text-fg-muted">未开班</span>
            </div>
            <DropdownMenuItem v-if="dataCenterView" class="h-12 cursor-pointer gap-3 rounded-ds-md px-2 focus:bg-primary-subtle" @select="goDataCenter">
              <span class="grid h-9 w-9 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-primary"><LayoutDashboard :size="17" /></span>
              <span class="grid leading-tight">
                <span class="text-sm font-medium text-fg">数据中心</span>
                <small class="text-[11px] font-normal text-fg-muted">经营数据与后台管理</small>
              </span>
              <ChevronRight :size="15" class="ml-auto shrink-0 text-fg-placeholder" />
            </DropdownMenuItem>
            <DropdownMenuItem class="h-12 cursor-pointer gap-3 rounded-ds-md px-2 focus:bg-warning-subtle" :disabled="!shell.canHandover || cashier.loading" @select="shell.openHandover">
              <span class="grid h-9 w-9 shrink-0 place-items-center rounded-ds-md bg-warning-subtle text-warning"><ArrowRightLeft :size="17" /></span>
              <span class="grid leading-tight">
                <span class="text-sm font-medium text-fg">交接班</span>
                <small class="text-[11px] font-normal text-fg-muted">{{ shell.canHandover ? '结束当前班次并交接' : '开班后可交接班' }}</small>
              </span>
              <ChevronRight :size="15" class="ml-auto shrink-0 text-fg-placeholder" />
            </DropdownMenuItem>
            <DropdownMenuItem v-if="cashier.canOpenCashRefund" class="h-12 cursor-pointer gap-3 rounded-ds-md px-2 focus:bg-success-subtle" :disabled="cashier.loading" @select="cashier.openCashRefund()">
              <span class="grid h-9 w-9 shrink-0 place-items-center rounded-ds-md bg-success-subtle text-success"><CircleDollarSign :size="17" /></span>
              <span class="grid leading-tight">
                <span class="text-sm font-medium text-fg">现金退款</span>
                <small class="text-[11px] font-normal text-fg-muted">处理现金退款</small>
              </span>
              <ChevronRight :size="15" class="ml-auto shrink-0 text-fg-placeholder" />
            </DropdownMenuItem>
            <DropdownMenuSeparator class="my-1.5" />
            <DropdownMenuItem class="h-12 cursor-pointer gap-3 rounded-ds-md px-2 focus:bg-danger-subtle" @select="cashier.logout">
              <span class="grid h-9 w-9 shrink-0 place-items-center rounded-ds-md bg-danger-subtle text-danger"><LogOut :size="17" /></span>
              <span class="grid leading-tight">
                <span class="text-sm font-medium text-danger">退出账号</span>
                <small class="text-[11px] font-normal text-fg-muted">退出当前收银账号</small>
              </span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>

    <div v-if="cashier.offline" class="flex min-h-10 shrink-0 items-center gap-2 border-b border-warning/30 bg-warning-subtle px-5 text-sm text-warning">
      <AlertTriangle :size="16" />
      <span class="flex-1">网络已断开，当前显示本机缓存的桌台与菜单；微信支付与扫码点餐暂不可用，恢复联网后自动刷新。</span>
    </div>

    <div v-if="cashier.error" class="flex min-h-10 shrink-0 items-center gap-2 border-b border-danger/20 bg-danger-subtle px-5 text-sm text-danger">
      <AlertTriangle :size="16" />
      <span class="flex-1">{{ cashier.error }}</span>
      <DsButton variant="ghost" class="text-danger" @click="shell.clearError">关闭</DsButton>
    </div>

    <div v-if="cashier.notice" class="flex min-h-10 shrink-0 items-center gap-2 border-b border-success/20 bg-success-subtle px-5 text-sm text-success">
      <CheckCircle2 :size="16" />
      <span class="flex-1">{{ cashier.notice }}</span>
      <DsButton variant="ghost" class="text-success" @click="cashier.clearNotice()">关闭</DsButton>
    </div>

    <QuickCollectPanel v-if="showQuickPanel" />
    <div v-else class="grid min-h-0 flex-1" :class="showTicket ? 'grid-cols-[390px_minmax(0,1fr)]' : 'grid-cols-1'">

      <WorkspaceTicketPanel v-if="showTicket" :placed-due="placedDue" :can-checkout="canCheckout" :can-submit-order="canSubmitOrder" @open-void="openVoid" @request-status="requestStatus" @submit-order="submitOrderMain" @checkout="checkoutOpen = true" />
      <CashierFloor v-if="!showTicket" @shift="shell.prepareShift" @held="showHeld = true" />
      <WorkspaceProductArea v-else @choose="chooseProduct" />



    </div>


    <CheckoutDialog v-model="checkoutOpen" />
    <div v-if="cashier.shift" class="pointer-events-none absolute bottom-4 right-4 z-40">
      <DsStatusTag tone="success" class="shadow-dropdown"><ShieldCheck :size="14" />班次 {{ cashier.shift.shiftNo }}</DsStatusTag>
    </div>
    <ItemConfigDialog :open="Boolean(configuring)" :product="configuring" @update:open="closeConfiguration" @confirm="confirmSelection" />

    <HeldOrdersDialog :open="showHeld" @update:open="showHeld = $event" />
    <DsDialog
      :model-value="Boolean(voiding)"
      title="退菜"
      confirm-text="确认退菜"
      confirm-variant="danger"
      :confirm-loading="cashier.loading"
      :confirm-disabled="!voidReason.trim() || !Number.isInteger(Number(voidQty)) || Number(voidQty) < 1"
      width="28rem"
      @update:model-value="(open) => { if (!open) voiding = null }"
      @confirm="confirmVoid"
    >
      <div class="grid gap-3">
        <p class="m-0 text-sm text-fg-secondary">退回「{{ voiding?.productName }}」。退菜只记下菜品和原因，不会把已收的钱退回。</p>
        <div class="grid gap-2">
          <Label for="void-qty">退菜数量</Label>
          <Input id="void-qty" v-model="voidQty" inputmode="numeric" :max="voiding?.quantity" />
        </div>
        <div class="grid gap-2">
          <Label for="void-reason">退菜原因</Label>
          <Textarea id="void-reason" v-model="voidReason" maxlength="500" placeholder="必填，例如上错菜、客人不要了" />
        </div>
      </div>
    </DsDialog>
    <DsDialog
      :model-value="cancelOpen"
      title="取消订单"
      confirm-text="确认取消"
      confirm-variant="danger"
      :confirm-loading="cashier.loading"
      width="28rem"
      @update:model-value="cancelOpen = $event"
      @confirm="confirmCancel"
    >
      <p class="m-0 text-sm text-fg-secondary">取消后这张单不能再加菜或收款。已经退回的菜不会自动退款。</p>
    </DsDialog>
  </section>
</template>
