<script setup lang="ts">
import {
  AlertTriangle, ArrowRightLeft, CheckCircle2, ChevronDown, ChevronLeft, ChevronRight, CircleDollarSign, LayoutDashboard, LogOut, Minus, Plus, RefreshCw, Search, ShieldCheck, WalletCards, Wifi,
} from '@lucide/vue'
import { flattenMenus, isPageMenu, menuViewOf } from '@/composables/useMenu'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { usePageTitle } from '@/composables/usePageTitle'
import ItemConfigDialog from '@/components/cashier/ItemConfigDialog.vue'
import QuickCollectPanel from '@/components/cashier/QuickCollectPanel.vue'
import { desktop } from '@/api/desktop'
import type { HeldOrderDTO, ItemSelection, OrderLineDTO, SaleChannel, SaleProduct } from '@/types/desktop'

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
  void desktop.openSessionOrdersWindow(sessionId, label, baseURL).catch((cause) => console.error('打开本桌订单窗口失败', cause))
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
  <section class="flex h-full min-h-0 flex-col">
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
    <div v-else class="grid min-h-0 flex-1" :class="showTicket ? 'grid-cols-[minmax(0,1fr)_390px]' : 'grid-cols-1'">
      <CashierFloor v-if="!showTicket" @shift="shell.prepareShift" @held="openHeld" />
      <main v-else class="min-w-0 overflow-auto p-6">
        <div class="flex items-center justify-between gap-4">
          <p class="m-0 text-sm text-fg-muted">{{ modeLabel }}<template v-if="cashier.orderingTable?.openSession"> · {{ cashier.orderingTable.openSession.guestCount }} 人</template></p>
          <div class="flex items-center gap-2">
            <DsButton v-if="cashier.orderingTable" variant="secondary" @click="cashier.leaveOrder()"><ChevronLeft :size="16" />返回桌台</DsButton>
            <DsButton v-else-if="!cashier.recalled && cashier.saleChannel !== 'dine_in'" variant="secondary" @click="cashier.setSaleChannel('dine_in')"><ChevronLeft :size="16" />返回桌台</DsButton>
            <DsButton v-if="!cashier.shift" variant="secondary" class="border-warning/40 bg-warning-subtle text-warning" @click="shell.prepareShift">
              <AlertTriangle :size="16" />开班
            </DsButton>
            <DsStatusTag v-else tone="success"><ShieldCheck :size="14" />班次 {{ cashier.shift.shiftNo }}</DsStatusTag>
          </div>
        </div>
        <div class="relative mt-5 max-w-xl">
          <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
          <Input v-model="shell.query" class="pl-9" placeholder="搜索商品、商品编码或 SKU" />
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

      <aside v-if="showTicket" class="flex min-h-0 flex-col border-l border-border bg-surface">
        <div class="flex items-center justify-between border-b border-border px-5 py-4">
          <div>
            <h2 class="m-0 text-lg font-semibold text-fg">{{ cashier.recalled ? '取单' : cashier.orderingTable ? `${cashier.orderingTable.code} 收银台` : modeLabel }}</h2>
            <p class="m-0 mt-0.5 text-xs text-fg-muted">{{ modeLabel }}<template v-if="cashier.placedOrder"> · {{ statusLabels[cashier.placedOrder.status] || cashier.placedOrder.status }}</template></p>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <DsButton v-if="cashier.orderingTable && cashier.sessionOrders.length" variant="secondary" @click="openSessionOrdersWindow">本桌订单 {{ cashier.sessionOrders.length }}</DsButton>
            <Badge variant="secondary">{{ (cashier.placedOrder?.items.length ?? 0) + cashier.itemCount }} 件</Badge>
          </div>
        </div>
        <div class="min-h-0 flex-1 overflow-auto px-5 py-3">
          <p v-if="cashier.recalled && cashier.placedOrder?.status === 'draft'" class="mb-3 text-sm text-fg-secondary">已取单。可以加菜或确认，也可以收款或挂回。退菜要等确认之后。</p>
          <p v-else-if="cashier.placedOrder && ['confirmed', 'preparing', 'ready'].includes(cashier.placedOrder.status)" class="mb-3 text-sm text-fg-secondary">退菜只记录菜品退回和原因，不会把钱退回。</p>
          <p class="mb-2 text-xs font-semibold uppercase tracking-wide text-fg-muted">{{ cashier.recalled ? '小票' : '已下单' }}</p>
          <p v-if="!cashier.placedOrder?.items.length" class="mb-4 text-sm text-fg-muted">这桌还没有下单</p>
          <div v-for="item in cashier.placedOrder?.items ?? []" :key="item.id" class="mb-3 flex items-start justify-between gap-3">
            <div class="min-w-0">
              <strong class="block text-sm text-fg">{{ item.productName }}</strong>
              <span class="text-xs text-fg-muted">{{ item.skuName }}<template v-if="item.selectionSummary"> · {{ item.selectionSummary }}</template><template v-if="item.note"> · {{ item.note }}</template></span>
            </div>
            <b class="shrink-0 text-xs text-fg-secondary">× {{ item.quantity }}</b>
            <strong class="shrink-0 text-sm tabular-nums text-fg">{{ money(item.amount) }}</strong>
            <DsButton v-if="cashier.canVoidItems" variant="ghost" class="h-7 shrink-0 px-2 text-danger" @click="openVoid(item)">退菜</DsButton>
          </div>
          <Separator class="my-3" />
          <p class="mb-2 text-xs font-semibold uppercase tracking-wide text-fg-muted">本次加菜</p>
          <p v-if="!cashier.cart.length" class="text-sm text-fg-muted">从左侧选择商品，或直接结账</p>
          <div v-for="(item, index) in cashier.cart" :key="item.key" class="mb-3 flex items-start justify-between gap-3">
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
          <div class="mt-3 flex items-center justify-between gap-3">
            <span class="text-sm text-fg-secondary">支付方式</span>
            <Badge class="bg-primary-subtle text-primary">现金</Badge>
          </div>
          <div class="mt-4 grid gap-2">
            <Label for="received-amount">现金实收（元）</Label>
            <AmountKeypadInput id="received-amount" v-model="shell.received" placement="top" input-class="text-lg font-semibold" :quick-amounts="[10, 20, 50, 100]" :exact-amount="shell.tableDue / 100" />
          </div>
          <div class="mt-2 flex items-end justify-between gap-3">
            <span class="text-sm text-fg-secondary">实收金额</span>
            <strong class="text-amount-lg text-fg tabular-nums">{{ money(shell.receivedCents ?? 0) }}</strong>
          </div>
          <p v-if="shell.received && shell.receivedCents === null" class="mt-2 text-sm text-danger">请输入最多两位小数的有效金额</p>
          <div v-else-if="shell.receivedCents !== null && shell.receivedCents >= shell.tableDue && shell.tableDue" class="mt-2 flex items-center justify-between text-sm">
            <span class="text-fg-secondary">预计找零</span>
            <strong class="tabular-nums text-success">{{ money(shell.receivedCents - shell.tableDue) }}</strong>
          </div>
          <div v-if="cashier.statusActions.length" class="mt-4 grid grid-cols-2 gap-2">
            <DsButton v-for="action in cashier.statusActions" :key="action.status" :variant="action.tone === 'danger' ? 'danger' : 'secondary'" :disabled="cashier.loading" @click="requestStatus(action.status)">{{ action.label }}</DsButton>
          </div>
          <DsButton variant="secondary" class="mt-4" :disabled="!shell.canHold" @click="shell.holdTicket" block>{{ cashier.recalled && !cashier.cart.length ? '挂回' : '挂单' }}</DsButton>
          <DsButton v-if="cashier.canAddItems" variant="secondary" class="mt-2" :disabled="cashier.loading" @click="cashier.addItemsToOrder" block>加菜</DsButton>
          <DsButton v-if="cashier.orderingTable && !cashier.openOrderId && !cashier.recalled" variant="secondary" class="mt-2" :disabled="!shell.canPlace" @click="shell.submitTableOrder" block>确认下单</DsButton>
          <DsButton v-if="!cashier.shift" class="mt-2" :disabled="!cashier.canOpenShift" @click="shell.prepareShift" size="emphasis" block>
            <WalletCards :size="18" />{{ cashier.canOpenShift ? '先开班再收款' : '无开班权限' }}
          </DsButton>
          <DsButton v-else class="mt-2 text-base" :disabled="!shell.canPay" @click="shell.submitPayment" size="emphasis" block>
            <CircleDollarSign :size="19" />{{ cashier.canCheckout ? '确认支付' : '无结账权限' }}
          </DsButton>
        </div>
      </aside>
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
