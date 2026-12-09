<script setup lang="ts">
import {
  AlertTriangle, ArrowRightLeft, Banknote, CheckCircle2, ChevronDown, ChevronLeft, ChevronRight, CircleDollarSign, LayoutDashboard, LoaderCircle, LogOut, Minus, Plus, RefreshCw, Search, ShieldCheck, Trash2, Wifi, XCircle,
} from '@lucide/vue'
import { parseYuan } from '@/lib/money'
import { flattenMenus, isPageMenu, menuViewOf } from '@/composables/useMenu'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { usePageTitle } from '@/composables/usePageTitle'
import ItemConfigDialog from '@/components/cashier/ItemConfigDialog.vue'
import QuickCollectPanel from '@/components/cashier/QuickCollectPanel.vue'
import PayBrandIcon from '@/components/cashier/PayBrandIcon.vue'
import { desktop } from '@/api/desktop'
import type { HeldOrderDTO, ItemSelection, OrderLineDTO, SaleChannel, SaleProduct, WechatMicropayResultDTO } from '@/types/desktop'

const shell = useAppShell()
const cashier = useCashierStore()
const configuring = ref<SaleProduct | null>(null)
const showHeld = ref(false)
const voiding = ref<OrderLineDTO | null>(null)
const voidQty = ref('1')
const voidReason = ref('')
const cancelOpen = ref(false)
const channelLabels: Record<SaleChannel, string> = { dine_in: '堂食', takeaway: '外带', quick_sale: '快速收银' }
const statusLabels: Record<string, string> = { draft: '草稿', confirmed: '已确认', preparing: '制作中', ready: '已出餐', completed: '已完成', canceled: '已取消' }

/** 把订单类型显示成中文就餐方式。 */
function orderTypeLabel(type: string) {
  if (type === 'quick_sale') return '快速收银'
  if (type === 'takeaway') return '外带'
  return '堂食'
}

const showTicket = computed(() => Boolean(cashier.orderingTable || cashier.saleChannel !== 'dine_in'))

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
/** 快速收银（新定义）：输金额扫付款码收款，整块区域换成收款面板；
 * 取回的旧快速收银挂单（recalled）仍走原来的选商品流程，不受影响。 */
const showQuickPanel = computed(() => cashier.saleChannel === 'quick_sale' && !cashier.recalled && !cashier.orderingTable)
const modeLabel = computed(() => {
  if (cashier.recalled) return `取单 · ${orderTypeLabel(String(cashier.recalled.orderType))}`
  if (cashier.orderingTable?.openSession?.serviceMode === 'takeaway') return '外带'
  if (cashier.orderingTable) return '堂食'
  return channelLabels[cashier.saleChannel]
})

/** 商品卡副标题：固定套餐展示打包内容，跟踪库存的 SKU 展示剩余数量，其余沿用原有提示。 */
function productHint(product: SaleProduct) {
  if (!product.enabled) return product.unavailableReason
  const items = product.menuProduct.combo?.items ?? []
  if (items.length) return items.map((item) => `${item.productName || item.name}×${item.quantity}`).join(' · ')
  if (product.needsConfiguration) return '选择规格 / 加料 / 套餐'
  const sku = product.sku
  if (sku?.trackStock && sku.stockQty != null) return `${sku.name} · 剩 ${sku.stockQty}`
  return sku?.name
}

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

/** 打开挂单列表并读取云端草稿。 */
async function openHeld() {
  showHeld.value = true
  await cashier.loadHeldOrders()
}

/** 取回选中的挂单并关闭列表。 */
async function pickHeld(ticket: HeldOrderDTO) {
  if (await cashier.recallTicket(ticket)) showHeld.value = false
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

/** 在独立桌面窗口中打开本桌订单（Wails 多窗口），查看这桌全部订单的菜品并推进状态。 */
function openSessionOrdersWindow() {
  const table = cashier.orderingTable
  const sessionId = table?.openSession?.id
  if (!table || !sessionId) return
  const label = table.name || table.code
  const baseURL = `${location.origin}${location.pathname}`
  void desktop.openSessionOrdersWindow(sessionId, label, baseURL, table.openSession?.openedAt ?? '').catch((cause) => console.error('打开本桌订单窗口失败', cause))
}

/* ---------- 结账：左侧小票确认下单，结账弹窗选支付方式，成功页 3 秒自动回桌台 ---------- */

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
  openCheckout()
}

const checkoutOpen = ref(false)
const payMethod = ref<'wechat' | 'cash' | null>(null)
const checkoutError = ref('')
const cashReceivedText = ref('')
const cashReceivedCents = computed(() => parseYuan(cashReceivedText.value))
const checkoutDue = computed(() => (cashier.openOrderId ? placedDue.value : cashier.quotedTotal ?? 0))
const checkoutOrderId = computed(() => cashier.placedOrder?.id || cashier.recalled?.id || '')

/** 预留的支付方式（尚未对接，按钮禁用占位）。 */
const reservedMethods = [
  { key: 'alipay', brand: 'alipay', label: '支付宝支付', hint: '即将上线' },
  { key: 'meituan', brand: 'meituan', label: '美团团购', hint: '团购券核销 · 即将上线' },
  { key: 'douyin', brand: 'douyin', label: '抖音团购', hint: '团购券核销 · 即将上线' },
  { key: 'dianping', brand: 'dianping', label: '大众点评团购', hint: '团购券核销 · 即将上线' },
] as const

/** 打开结账弹窗并重置内部状态，现金实收默认填待付金额。 */
function openCheckout() {
  payMethod.value = null
  checkoutError.value = ''
  wxPhase.value = 'scan'
  wxCode.value = ''
  wxFailure.value = ''
  cashReceivedText.value = checkoutDue.value > 0 ? (checkoutDue.value / 100).toFixed(2) : ''
  checkoutOpen.value = true
}

/** 关闭结账弹窗时停掉微信轮询。 */
function closeCheckout() {
  stopWxPolling()
  checkoutOpen.value = false
}

/** 选择支付方式；微信支付自动聚焦付款码输入框等扫码枪。 */
function chooseMethod(method: 'wechat' | 'cash') {
  payMethod.value = method
  checkoutError.value = ''
  if (method === 'wechat') {
    wxPhase.value = 'scan'
    wxCode.value = ''
    focusWxCode()
  }
}

/* 微信付款码（与快速收银同一套接口与轮询口径）。 */
const wxPhase = ref<'scan' | 'paying' | 'waiting' | 'failed'>('scan')
const wxCode = ref('')
const wxFailure = ref('')
const wxCodeInput = ref<unknown>(null)
let wxPollTimer: number | null = null
let wxPollCount = 0

function stopWxPolling() {
  if (wxPollTimer != null) {
    window.clearInterval(wxPollTimer)
    wxPollTimer = null
  }
}

function focusWxCode() {
  void nextTick(() => {
    const el = (wxCodeInput.value as { $el?: HTMLInputElement } | null)?.$el
    el?.focus()
  })
}

/** 提交付款码：草稿订单先确认；网络结果未知时转入轮询查单，不重复提交付款码。 */
async function submitWxCode() {
  const code = wxCode.value.trim()
  const orderId = checkoutOrderId.value
  if (!orderId || code.length < 10 || wxPhase.value === 'paying') return
  checkoutError.value = ''
  if (cashier.placedOrder?.status === 'draft') {
    const confirmed = await cashier.transitionOrder('confirmed')
    if (!confirmed) {
      checkoutError.value = cashier.error || '订单确认失败，暂时不能收款。'
      return
    }
  }
  wxPhase.value = 'paying'
  try {
    handleWxResult(await desktop.createWechatMicropayPayment(orderId, code))
  } catch {
    wxPhase.value = 'waiting'
    startWxPolling()
  }
}

function handleWxResult(result: WechatMicropayResultDTO) {
  if (result.status === 'succeeded') {
    stopWxPolling()
    const amount = placedDue.value
    const orderNo = cashier.placedOrder?.orderNo ?? ''
    void cashier.finishPaidOrder().then(() => showSuccess('微信支付', amount, orderNo))
  } else if (result.status === 'failed' || result.status === 'closed') {
    stopWxPolling()
    wxFailure.value = result.failureReason || '收款失败，请重新扫码。'
    wxPhase.value = 'failed'
  } else {
    wxPhase.value = 'waiting'
    startWxPolling()
  }
}

function startWxPolling() {
  stopWxPolling()
  wxPollCount = 0
  const orderId = checkoutOrderId.value
  wxPollTimer = window.setInterval(async () => {
    wxPollCount += 1
    if (!orderId || !checkoutOpen.value) {
      stopWxPolling()
      return
    }
    try {
      const result = await desktop.queryWechatMicropayPayment(orderId)
      if (result.status !== 'processing') {
        handleWxResult(result)
      } else if (wxPollCount >= 40) {
        stopWxPolling()
        wxFailure.value = '等待顾客付款超时。如顾客随后完成了付款，可在历史订单里查看这笔订单的支付状态。'
        wxPhase.value = 'failed'
      }
    } catch {
      if (wxPollCount >= 40) {
        stopWxPolling()
        wxFailure.value = '查询支付状态失败，请在历史订单里确认这笔订单。'
        wxPhase.value = 'failed'
      }
    }
  }, 2500)
}

function rescanWx() {
  wxPhase.value = 'scan'
  wxCode.value = ''
  wxFailure.value = ''
  focusWxCode()
}

/** 现金收款：桌台/取回订单整单结清，柜台外带创建订单并收款。 */
async function submitCashPay() {
  const due = checkoutDue.value
  if (cashReceivedCents.value === null) {
    checkoutError.value = '请输入有效的实收金额。'
    return
  }
  if (cashReceivedCents.value < due) {
    checkoutError.value = '实收金额不能少于应付金额。'
    return
  }
  checkoutError.value = ''
  const orderNo = cashier.placedOrder?.orderNo ?? ''
  const ok = cashier.openOrderId
    ? await cashier.payCurrentOrderCash(cashReceivedCents.value)
    : await cashier.checkout(cashReceivedCents.value, shell.orderNote)
  if (ok) {
    shell.orderNote = ''
    showSuccess('现金支付', due, orderNo)
  } else {
    checkoutError.value = cashier.error || '收款失败，请重试。'
  }
}

/* 结账成功页：展示 3 秒后自动返回桌台（桌台已由服务端自动清台），也可点按钮立即返回。 */
const successInfo = ref<{ amount: number; orderNo: string; method: string } | null>(null)
const successCountdown = ref(3)
let successTimer: number | null = null

function stopSuccessTimer() {
  if (successTimer != null) {
    window.clearInterval(successTimer)
    successTimer = null
  }
}

function showSuccess(method: string, amount: number, orderNo: string) {
  stopWxPolling()
  checkoutOpen.value = false
  successInfo.value = { amount, orderNo, method }
  successCountdown.value = 3
  stopSuccessTimer()
  successTimer = window.setInterval(() => {
    successCountdown.value -= 1
    if (successCountdown.value <= 0) void exitSuccess()
  }, 1000)
}

async function exitSuccess() {
  stopSuccessTimer()
  successInfo.value = null
  if (!cashier.orderingTable && !cashier.recalled && !cashier.placedOrder && !cashier.cart.length && cashier.saleChannel !== 'dine_in') {
    cashier.setSaleChannel('dine_in')
  }
  await cashier.refreshData()
}

onBeforeUnmount(() => {
  stopWxPolling()
  stopSuccessTimer()
})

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
      <aside v-if="showTicket" class="flex min-h-0 flex-col border-r border-border bg-surface">
        <div class="flex items-center justify-between border-b border-border px-5 py-4">
          <div>
            <h2 class="m-0 text-lg font-semibold text-fg">{{ cashier.recalled ? '取单' : cashier.orderingTable ? `${cashier.orderingTable.code} 收银台` : modeLabel }}</h2>
            <p class="m-0 mt-0.5 text-xs text-fg-muted">{{ modeLabel }}<template v-if="cashier.orderingTable?.openSession"> · {{ cashier.orderingTable.openSession.guestCount }} 人</template><template v-if="cashier.placedOrder"> · {{ statusLabels[cashier.placedOrder.status] || cashier.placedOrder.status }}</template></p>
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
                <button v-if="cashier.canVoidItems" type="button" class="grid h-7 w-7 shrink-0 appearance-none place-items-center rounded-ds-md border-none bg-transparent text-danger transition-colors hover:bg-danger-subtle" title="退菜" @click="openVoid(item)"><Trash2 :size="15" /></button>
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
            <DsButton v-for="action in cashier.statusActions" :key="action.status" :variant="action.tone === 'danger' ? 'danger' : 'secondary'" :disabled="cashier.loading" @click="requestStatus(action.status)">{{ action.label }}</DsButton>
          </div>
          <DsButton v-if="cashier.cart.length" variant="secondary" class="mt-4" :disabled="!canSubmitOrder || cashier.loading" @click="submitOrderMain" block>确认下单</DsButton>
          <DsButton v-if="canCheckout" class="mt-2 text-base" size="emphasis" :disabled="cashier.loading" @click="openCheckout" block>
            <CircleDollarSign :size="19" />结账 {{ money(placedDue) }}
          </DsButton>
          <p v-if="cashier.placedOrder && placedDue > 0 && cashier.cart.length" class="m-0 mt-2 text-xs text-fg-muted">有未下单的菜品，先点「确认下单」把菜下到订单里，再结账。</p>
        </div>
      </aside>
      <CashierFloor v-if="!showTicket" @shift="shell.prepareShift" @held="openHeld" />
      <main v-else class="min-w-0 overflow-auto p-6">
        <div class="flex items-center gap-3">
          <DsButton v-if="cashier.orderingTable" variant="secondary" class="shrink-0" @click="cashier.leaveOrder()"><ChevronLeft :size="16" />返回桌台</DsButton>
          <DsButton v-else-if="!cashier.recalled && cashier.saleChannel !== 'dine_in'" variant="secondary" class="shrink-0" @click="cashier.setSaleChannel('dine_in')"><ChevronLeft :size="16" />返回桌台</DsButton>
          <div class="relative min-w-0 max-w-xl flex-1">
            <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
            <Input v-model="shell.query" class="pl-9" placeholder="搜索商品、商品编码或 SKU" />
          </div>
          <DsButton v-if="!cashier.shift" variant="secondary" class="shrink-0 border-warning/40 bg-warning-subtle text-warning" @click="shell.prepareShift">
            <AlertTriangle :size="16" />开班
          </DsButton>
        </div>
        <div class="mt-4 flex gap-2 overflow-auto pb-1">
          <DsButton :variant="shell.activeCategory === 'all' ? 'primary' : 'secondary'" @click="shell.activeCategory = 'all'">全部</DsButton>
          <DsButton v-for="category in shell.categories" :key="category.id" :variant="shell.activeCategory === category.id ? 'primary' : 'secondary'" @click="shell.activeCategory = category.id">{{ category.name }}</DsButton>
        </div>
        <div v-if="shell.filteredProducts.length" class="mt-5 grid grid-cols-[repeat(auto-fill,minmax(180px,1fr))] gap-3">
          <button
            v-for="product in shell.filteredProducts"
            :key="product.id"
            type="button"
            class="flex appearance-none flex-col gap-3 rounded-ds-lg border border-solid border-border bg-surface p-4 text-left shadow-card transition-colors hover:border-primary hover:bg-primary-subtle disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="!product.enabled || cashier.blocksNewItems"
            :title="product.unavailableReason"
            @click="chooseProduct(product)"
          >
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-fg-muted">{{ product.code }}</span>
              <Plus v-if="product.enabled" :size="16" class="text-primary" />
            </div>
            <div>
              <small class="text-xs text-fg-muted">{{ product.categoryName }}</small>
              <h3 class="m-0 mt-0.5 text-sm font-semibold text-fg">{{ product.name }}</h3>
              <p class="m-0 mt-1 text-xs text-fg-secondary">{{ productHint(product) }}</p>
            </div>
            <strong class="mt-auto text-base text-fg">{{ product.sku ? money(product.sku.finalPriceAmount) : '不可售' }}<span v-if="product.sku && product.menuProduct.unitName" class="text-xs font-normal text-fg-muted"> /{{ product.menuProduct.unitName }}</span></strong>
          </button>
        </div>
        <div v-else class="mt-16 flex flex-col items-center gap-2 text-center text-fg-muted">
          <Search :size="28" class="text-fg-placeholder" />
          <strong class="text-fg">{{ cashier.cashierData?.menu.id ? '没有匹配的商品' : '门店尚未发布菜单' }}</strong>
          <span class="text-sm">{{ cashier.cashierData?.menu.id ? '请尝试其他关键词或分类。' : '这张桌还没有可售商品。请先在后台发布菜单后再刷新。' }}</span>
        </div>
      </main>


    </div>
    <DsDialog
      :model-value="checkoutOpen"
      title="结账"
      :show-confirm="false"
      :show-cancel="false"
      width="38rem"
      @update:model-value="(open) => { if (!open) closeCheckout() }"
    >
      <div class="grid gap-4">
        <div class="grid gap-1 rounded-ds-md bg-surface-secondary px-4 py-3 text-sm text-fg-secondary">
          <div class="flex justify-between"><span>订单</span><span class="text-fg">{{ cashier.placedOrder?.orderNo || '柜台外带（下单后生成）' }}</span></div>
          <div class="flex justify-between"><span>应付</span><span class="tabular-nums">{{ money(cashier.placedOrder?.totalAmount ?? checkoutDue) }}</span></div>
          <div v-if="cashier.placedOrder" class="flex justify-between"><span>已付</span><span class="tabular-nums">{{ money(cashier.placedOrder.payment?.paidAmount ?? 0) }}</span></div>
          <div class="flex items-end justify-between"><span>待付</span><strong class="text-amount text-fg tabular-nums">{{ money(checkoutDue) }}</strong></div>
        </div>

        <div class="grid grid-cols-3 gap-2">
          <button
            type="button"
            class="flex flex-col items-start gap-1 rounded-ds-md border border-solid px-3 py-3 text-left transition-colors disabled:cursor-not-allowed disabled:opacity-50"
            :class="payMethod === 'wechat' ? 'border-primary bg-primary-subtle' : 'border-border bg-surface hover:border-primary/50'"
            :disabled="!checkoutOrderId"
            :title="checkoutOrderId ? '' : '柜台外带暂不支持微信付款码，请用现金'"
            @click="chooseMethod('wechat')"
          >
            <PayBrandIcon brand="wechat" />
            <strong class="text-sm text-fg">微信支付</strong>
            <span class="text-xs text-fg-muted">{{ checkoutOrderId ? '扫顾客付款码' : '柜台外带暂不支持' }}</span>
          </button>
          <button
            type="button"
            class="flex flex-col items-start gap-1 rounded-ds-md border border-solid px-3 py-3 text-left transition-colors"
            :class="payMethod === 'cash' ? 'border-primary bg-primary-subtle' : 'border-border bg-surface hover:border-primary/50'"
            @click="chooseMethod('cash')"
          >
            <Banknote :size="18" class="text-success" />
            <strong class="text-sm text-fg">现金支付</strong>
            <span class="text-xs text-fg-muted">现金收款找零</span>
          </button>
          <button
            v-for="method in reservedMethods"
            :key="method.key"
            type="button"
            disabled
            class="flex cursor-not-allowed flex-col items-start gap-1 rounded-ds-md border border-solid border-border bg-surface px-3 py-3 text-left opacity-50"
          >
            <PayBrandIcon :brand="method.brand" />
            <strong class="text-sm text-fg">{{ method.label }}</strong>
            <span class="text-xs text-fg-muted">{{ method.hint }}</span>
          </button>
        </div>

        <div v-if="payMethod === 'wechat'" class="grid gap-3 border-t border-border pt-4">
          <template v-if="wxPhase === 'scan' || wxPhase === 'paying'">
            <p class="m-0 text-xs text-fg-muted">请让顾客打开微信「付款码」，用扫码枪扫描（扫码后自动提交），或手动输入付款码后回车。</p>
            <Input
              ref="wxCodeInput"
              v-model="wxCode"
              inputmode="numeric"
              autocomplete="off"
              placeholder="扫描或输入顾客付款码"
              :disabled="wxPhase === 'paying'"
              @keyup.enter="submitWxCode"
            />
            <DsButton class="h-11 w-full" :disabled="wxCode.trim().length < 10 || wxPhase === 'paying'" @click="submitWxCode">
              <LoaderCircle v-if="wxPhase === 'paying'" :size="16" class="animate-spin motion-reduce:animate-none" />
              {{ wxPhase === 'paying' ? '正在提交…' : `确认收款 ${money(checkoutDue)}` }}
            </DsButton>
          </template>
          <div v-else-if="wxPhase === 'waiting'" class="grid justify-items-center gap-3 py-2 text-center">
            <LoaderCircle :size="32" class="animate-spin text-primary motion-reduce:animate-none" />
            <strong class="text-fg">等待顾客在手机上确认付款…</strong>
            <p class="m-0 text-sm text-fg-muted">金额 {{ money(checkoutDue) }} · 顾客确认后会自动进入结账成功页。</p>
          </div>
          <div v-else class="grid justify-items-center gap-3 py-2 text-center">
            <XCircle :size="36" class="text-danger" />
            <strong class="text-fg">收款未完成</strong>
            <p class="m-0 text-sm text-fg-secondary">{{ wxFailure }}</p>
            <DsButton class="h-11 w-full" @click="rescanWx">重新扫码</DsButton>
          </div>
        </div>

        <div v-else-if="payMethod === 'cash'" class="grid gap-3 border-t border-border pt-4">
          <template v-if="cashier.shift">
            <div class="grid gap-2">
              <Label for="checkout-received">现金实收（元）</Label>
              <AmountKeypadInput id="checkout-received" v-model="cashReceivedText" placement="top" input-class="text-lg font-semibold" :quick-amounts="[10, 20, 50, 100]" :exact-amount="checkoutDue / 100" />
            </div>
            <div class="flex items-end justify-between text-sm">
              <span class="text-fg-secondary">实收金额</span>
              <strong class="tabular-nums text-fg">{{ money(cashReceivedCents ?? 0) }}</strong>
            </div>
            <div v-if="cashReceivedCents !== null && cashReceivedCents >= checkoutDue && checkoutDue" class="flex items-center justify-between text-sm">
              <span class="text-fg-secondary">预计找零</span>
              <strong class="tabular-nums text-success">{{ money(cashReceivedCents - checkoutDue) }}</strong>
            </div>
            <DsButton class="h-11 w-full" :disabled="cashier.loading || cashReceivedCents === null || cashReceivedCents < checkoutDue" @click="submitCashPay">
              <Banknote :size="17" />确认收款 {{ money(checkoutDue) }}
            </DsButton>
          </template>
          <div v-else class="grid justify-items-center gap-3 py-2 text-center">
            <p class="m-0 text-sm text-fg-secondary">现金支付需要先开班。</p>
            <DsButton variant="secondary" :disabled="!cashier.canOpenShift" @click="shell.prepareShift">去开班</DsButton>
          </div>
        </div>

        <p v-if="checkoutError" class="m-0 rounded-ds-md bg-danger-subtle px-3 py-2 text-sm text-danger">{{ checkoutError }}</p>
      </div>
    </DsDialog>

    <div v-if="successInfo" class="fixed inset-0 z-50 grid place-items-center bg-surface">
      <div class="grid justify-items-center gap-3 px-6 text-center">
        <CheckCircle2 :size="72" class="text-success" />
        <h2 class="m-0 text-2xl font-semibold text-fg">结账成功</h2>
        <p class="m-0 text-sm text-fg-muted">{{ successInfo.method }}<template v-if="successInfo.orderNo"> · 订单 {{ successInfo.orderNo }}</template></p>
        <strong class="text-amount text-fg tabular-nums">{{ money(successInfo.amount) }}</strong>
        <p class="m-0 text-sm text-fg-muted">桌台已自动清台，感谢惠顾。</p>
        <DsButton class="mt-3 h-12 min-w-52 text-base" @click="exitSuccess">返回桌台（{{ successCountdown }}s）</DsButton>
      </div>
    </div>
    <div v-if="cashier.shift" class="pointer-events-none absolute bottom-4 right-4 z-40">
      <DsStatusTag tone="success" class="shadow-dropdown"><ShieldCheck :size="14" />班次 {{ cashier.shift.shiftNo }}</DsStatusTag>
    </div>
    <ItemConfigDialog :open="Boolean(configuring)" :product="configuring" @update:open="closeConfiguration" @confirm="confirmSelection" />
    <Dialog :open="showHeld" @update:open="showHeld = $event">
      <DialogContent class="ds-root max-w-lg">
        <DialogHeader>
          <DialogTitle>取单</DialogTitle>
          <DialogDescription>只显示当前门店还没结账的挂单。取回后可以加菜、确认、收款或重新挂回。</DialogDescription>
        </DialogHeader>
        <p v-if="!cashier.heldOrders.length" class="text-sm text-fg-muted">没有挂单</p>
        <div v-else class="grid max-h-80 gap-2 overflow-auto">
          <button v-for="ticket in cashier.heldOrders" :key="ticket.id" type="button" class="flex appearance-none items-center justify-between gap-3 rounded-ds-md border border-solid border-border bg-surface px-3 py-2 text-left hover:bg-primary-subtle" @click="pickHeld(ticket)">
            <span class="min-w-0">
              <strong class="block text-sm text-fg">{{ ticket.orderNo }} · {{ orderTypeLabel(ticket.orderType) }}</strong>
              <span class="text-xs text-fg-muted">{{ ticket.tableCode || '无桌台' }}<template v-if="ticket.note"> · {{ ticket.note }}</template></span>
            </span>
            <strong class="shrink-0 tabular-nums text-fg">{{ money(ticket.totalAmount) }}</strong>
          </button>
        </div>
      </DialogContent>
    </Dialog>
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
