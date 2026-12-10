import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { desktop } from '../api/desktop'
import { availableSkus, defaultSelection, needsConfiguration, selectionError, selectionKey, selectionSummary, unavailableReason } from '../lib/menuSelection'
import { emptyMenuSnapshot, isPlatformSession } from '../lib/session'
import type {
  CartItem,
  CashierDataDTO,
  MeDTO,
  MenuSnapshotV2,
  DiningAreaDTO,
  DiningTableDTO,
  HeldOrderDTO,
  ItemSelection,
  OrderDetailDTO,
  OrderSummaryDTO,
  AutoRefundDTO,
  PaidTicket,
  QuickSaleResultDTO,
  SaleSuccessInfo,
  SaleChannel,
  QuoteOrderDTO,
  SaleProduct,
  AuthMenuNode,
  SessionDTO,
  ShiftDTO,
  StoreDTO,
  TenantDTO,
} from '../types/desktop'

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(error: unknown): string {
  if (error instanceof Error) return error.message
  if (typeof error === 'string') return error
  if (error && typeof error === 'object' && 'message' in error && typeof error.message === 'string') return error.message
  try {
    const serialized = JSON.stringify(error)
    if (serialized && serialized !== '{}') return serialized
  } catch { /* use the fallback below */ }
  return '操作失败，请稍后重试。'
}

/** 解析已发布菜单快照。 */
function parseSnapshot(raw: CashierDataDTO['menu']['snapshot']): MenuSnapshotV2 {
  const value = typeof raw === 'string' ? JSON.parse(raw) : raw
  if (!value || value.schemaVersion !== 2 || !Array.isArray(value.categories)) {
    throw new Error('当前发布菜单不是受支持的 schemaVersion 2。')
  }
  return value
}

export const useCashierStore = defineStore('cashier', () => {
  const session = ref<SessionDTO | null>(null)
  const stores = ref<StoreDTO[]>([])
  const tenants = ref<TenantDTO[]>([])
  const selectedTenant = ref<TenantDTO | null>(null)
  const selectedStore = ref<StoreDTO | null>(null)
  const identity = ref<MeDTO | null>(null)
  const cashierData = ref<CashierDataDTO | null>(null)
  const permissions = ref<string[]>([])
  const menus = ref<AuthMenuNode[]>([])
  const snapshot = ref<MenuSnapshotV2 | null>(null)
  const shift = ref<ShiftDTO | null>(null)
  const cart = ref<CartItem[]>([])
  const quote = ref<QuoteOrderDTO | null>(null)
  const quoteKey = ref('')
  const quoting = ref(false)
  let quoteSerial = 0
  const areas = ref<DiningAreaDTO[]>([])
  const tables = ref<DiningTableDTO[]>([])
  const orderingTable = ref<DiningTableDTO | null>(null)
  /** 离线状态：断网时为 true，楼面/菜单来自本机快照，微信支付禁用。 */
  const offline = ref(false)

  /** 联网状态翻转：恢复联网后全量刷新营业数据。 */
  function setOffline(value: boolean) {
    if (offline.value === value) return
    offline.value = value
    if (!value && selectedStore.value && !isPlatform.value) {
      notice.value = '网络已恢复，正在刷新营业数据。'
      void refreshData()
    }
  }
  const saleChannel = ref<SaleChannel>('dine_in')
  const recalled = ref<HeldOrderDTO | null>(null)
  const heldOrders = ref<HeldOrderDTO[]>([])
  const placedOrder = ref<OrderDetailDTO | null>(null)
  const sessionOrders = ref<OrderSummaryDTO[]>([])
  const lastSale = ref<QuickSaleResultDTO | null>(null)
  /** 收款成功信息：收款完成后写入，全局成功弹窗按它展示并倒计时返回桌台。 */
  const saleSuccess = ref<SaleSuccessInfo | null>(null)

  /** 记录一次收款成功：同步保留 lastSale（退款入口等旧逻辑用），并写入成功弹窗信息。 */
  function markSaleSuccess(result: QuickSaleResultDTO, methodLabel = '现金支付') {
    lastSale.value = result
    saleSuccess.value = {
      orderId: result.order.id,
      totalAmount: result.order.totalAmount,
      methodLabel,
      receivedAmount: result.payment?.receivedAmount,
      changeAmount: result.payment?.changeAmount,
    }
  }

  /** 微信等不走 QuickSaleResult 的收款完成后，手动写入成功弹窗信息。 */
  function showSaleSuccess(info: SaleSuccessInfo) {
    saleSuccess.value = info
  }

  /** 成功弹窗关闭时清理成功状态。 */
  function clearSaleSuccess() {
    saleSuccess.value = null
    lastSale.value = null
  }

  /** 成功弹窗倒计时结束并销毁后调用：清掉当前单据状态、切回堂食楼面并刷新桌台（桌台会话由服务端自动关台）。 */
  async function completeSaleSuccessReturn() {
    recalled.value = null
    orderingTable.value = null
    placedOrder.value = null
    cart.value = []
    sessionOrders.value = []
    saleChannel.value = 'dine_in'
    await run(() => loadFloor())
  }
  const paidTickets = ref<PaidTicket[]>([])
  const showCashRefund = ref(false)
  const refundFocusOrderId = ref('')
  const loading = ref(false)
  const error = ref('')
  const notice = ref('')

  function clearNotice() {
    notice.value = ''
  }

  /** 把退菜联动自动退款的结果拼成收银员能看懂的一句话。 */
  function autoRefundNotice(auto: AutoRefundDTO): string {
    const amount = `¥${(auto.amount / 100).toFixed(2)}`
    switch (auto.status) {
      case 'completed':
        return auto.channel === 'wechat_jsapi' ? `已自动退款 ${amount}（微信原路退回）。` : `已自动退款 ${amount}（现金，钱箱已记账）。`
      case 'processing':
        return `已提交微信退款 ${amount}，处理中，到账状态会自动更新。`
      case 'pending':
        return `已生成退款申请 ${amount}，待审批通过后退回。`
      case 'approved':
        return `退款 ${amount} 已批准，请到历史订单完成退款。`
      case 'failed':
        return auto.message || '自动退款失败，请到历史订单手动退款。'
      default:
        return ''
    }
  }

  const products = computed<SaleProduct[]>(() => {
    if (!snapshot.value) return []
    return snapshot.value.categories.flatMap((category) => category.products.map((product) => {
      const reason = unavailableReason(product)
      const skus = availableSkus(product)
      const sku = skus.find((item) => item.isDefault) ?? skus[0] ?? null
      return {
        id: product.id,
        categoryId: category.id,
        categoryName: category.name,
        name: product.name,
        code: product.code,
        menuProduct: product,
        sku,
        enabled: reason === '',
        needsConfiguration: reason === '' && needsConfiguration(product),
        unavailableReason: reason || undefined,
      }
    }))
  })

  /** 当前购物车对应的就餐方式。堂食只来自已开台桌，外带和快速收银可以不绑桌。 */
  function currentOrderType(): SaleChannel {
    if (orderingTable.value?.openSession?.serviceMode === 'takeaway') return 'takeaway'
    if (orderingTable.value?.openSession) return 'dine_in'
    return saleChannel.value === 'dine_in' ? 'dine_in' : saleChannel.value
  }

  /** 当前可以继续加菜的订单。制作中及之后的订单不再接受加菜。 */
  function acceptingOrderId() {
    const id = placedOrder.value?.id || recalled.value?.id || orderingTable.value?.openSession?.activeOrderId || ''
    if (!id) return ''
    const status = placedOrder.value?.status
    if (status && status !== 'draft' && status !== 'confirmed') return ''
    return id
  }

  const quoteFingerprint = computed(() => JSON.stringify({
    publicationId: acceptingOrderId() ? '' : (cashierData.value?.menu.id || ''),
    orderId: acceptingOrderId(),
    orderType: acceptingOrderId() ? '' : currentOrderType(),
    items: cart.value.map((item) => ({ skuId: item.skuId, quantity: item.quantity, modifiers: item.modifiers, combo: item.combo })),
  }))
  const quoteReady = computed(() => cart.value.length === 0 || (quote.value !== null && quoteKey.value === quoteFingerprint.value))
  const quotedTotal = computed(() => quoteReady.value && cart.value.length ? quote.value?.totalAmount ?? null : null)
  const totalAmount = computed(() => quotedTotal.value ?? 0)
  const itemCount = computed(() => cart.value.reduce((total, item) => total + item.quantity, 0))
  const activeDrawers = computed(() => cashierData.value?.cashDrawers.filter((drawer) => drawer.status === 1) ?? [])
  const canOpenShift = computed(() => cashierData.value?.permissions.includes('shift.open') ?? false)
  const canCheckout = computed(() => ['order.create', 'order.confirm', 'payment.cash.create'].every(
    (permission) => cashierData.value?.permissions.includes(permission),
  ))
  const canOpenTable = computed(() => cashierData.value?.permissions.includes('dining.session.open') ?? false)
  const canCloseTable = computed(() => cashierData.value?.permissions.includes('dining.session.close') ?? false)
  const canManageTables = computed(() => cashierData.value?.permissions.includes('dining.manage') ?? false)
  const canPlaceOrder = computed(() => cashierData.value?.permissions.includes('order.create') ?? false)
  const canModifyOrder = computed(() => cashierData.value?.permissions.includes('order.modify') ?? false)
  const canReturnOrder = computed(() => cashierData.value?.permissions.includes('order.return') ?? false)
  const canConfirmOrder = computed(() => cashierData.value?.permissions.includes('order.confirm') ?? false)
  const canCompleteOrder = computed(() => cashierData.value?.permissions.includes('order.complete') ?? false)
  const canCancelOrder = computed(() => cashierData.value?.permissions.includes('order.cancel') ?? false)
  const canHoldOrder = computed(() => ['order.create', 'order.modify'].every((permission) => cashierData.value?.permissions.includes(permission)))
  const canRequestCashRefund = computed(() => cashierData.value?.permissions.includes('refund.cash.create') ?? false)
  const canApproveCashRefund = computed(() => cashierData.value?.permissions.includes('refund.approve') ?? false)
  const canOpenCashRefund = computed(() => canRequestCashRefund.value || canApproveCashRefund.value)
  const canRecallOrder = computed(() => ['order.read', 'order.modify'].every((permission) => cashierData.value?.permissions.includes(permission)))
  const openOrderId = computed(() => placedOrder.value?.id || recalled.value?.id || orderingTable.value?.openSession?.activeOrderId || '')
  const blocksNewItems = computed(() => {
    if (!openOrderId.value) return false
    if (!canModifyOrder.value) return true
    const status = placedOrder.value?.status
    return Boolean(status && status !== 'draft' && status !== 'confirmed')
  })
  const canAddItems = computed(() => {
    const status = placedOrder.value?.status || (recalled.value ? 'draft' : '')
    return Boolean(openOrderId.value && (status === 'draft' || status === 'confirmed') && canModifyOrder.value && cart.value.length && quoteReady.value && !quoting.value && !loading.value)
  })
  const canVoidItems = computed(() => Boolean(canReturnOrder.value && placedOrder.value && ['confirmed', 'preparing', 'ready'].includes(placedOrder.value.status)))
  const statusActions = computed(() => {
    const status = placedOrder.value?.status || (recalled.value && !placedOrder.value ? 'draft' : '')
    if (!openOrderId.value || !status) return [] as Array<{ status: string; label: string; tone: 'primary' | 'danger' }>
    const actions: Array<{ status: string; label: string; tone: 'primary' | 'danger' }> = []
    const allow = (next: string, label: string, permitted: boolean, tone: 'primary' | 'danger' = 'primary') => {
      if (permitted) actions.push({ status: next, label, tone })
    }
    if (status === 'draft') {
      allow('confirmed', '确认', canConfirmOrder.value)
      allow('canceled', '取消订单', canCancelOrder.value, 'danger')
    } else if (status === 'confirmed') {
      allow('preparing', '制作', canConfirmOrder.value)
      allow('canceled', '取消订单', canCancelOrder.value, 'danger')
    } else if (status === 'preparing') {
      allow('ready', '出餐', canConfirmOrder.value)
      allow('canceled', '取消订单', canCancelOrder.value, 'danger')
    } else if (status === 'ready') {
      // 未结清不能手动完成：结清后系统会自动完成，这里只给已结清的订单留兜底入口。
      const settled = (placedOrder.value?.payment?.paidAmount ?? 0) >= (placedOrder.value?.totalAmount ?? 0)
      if (settled) allow('completed', '完成', canCompleteOrder.value)
      allow('canceled', '取消订单', canCancelOrder.value, 'danger')
    }
    return actions
  })
  const isPlatform = computed(() => isPlatformSession(session.value, identity.value))

  /** 执行一次异步操作：期间打开 loading，失败时写入 error 并返回 undefined。 */
  async function run<T>(operation: () => Promise<T>): Promise<T | undefined> {
    loading.value = true
    error.value = ''
    try {
      return await operation()
    } catch (cause) {
      error.value = messageOf(cause)
      return undefined
    } finally {
      loading.value = false
    }
  }

  /** 把登录或会话结果应用到本地账号状态。 */
  async function applyAccount(nextSession: SessionDTO, accountIdentity: MeDTO, availableStores: StoreDTO[], grants: string[], accountMenus: AuthMenuNode[]) {
    stores.value = availableStores
    permissions.value = grants
    menus.value = accountMenus
    selectedStore.value = null
    cashierData.value = null
    snapshot.value = null
    tenants.value = []
    selectedTenant.value = null
    if (isPlatformSession(nextSession, accountIdentity)) {
      await loadTenants(nextSession.tenantId)
      session.value = session.value ?? nextSession
      identity.value = { ...accountIdentity, tenantId: session.value.tenantId || accountIdentity.tenantId }
      return
    }
    session.value = nextSession
    identity.value = accountIdentity
  }

  /** 启动时恢复本地会话并加载必要数据。 */
  async function bootstrap() {
    const current = await run(() => desktop.getSession())
    if (!current?.authenticated) return
    const account = await run(() => Promise.all([desktop.getMe(), desktop.listStores(), desktop.getPermissions(), desktop.getMyMenus()]))
    // 加载失败不销毁桥接层会话：令牌过期会由桥接层自动刷新，后端短暂不可用时下次刷新页面即可恢复；
    // 会话确实失效时停留在登录页，用户重新登录即可（登录本身会先清理旧会话）。
    if (!account) { resetLocalState(); return }
    await applyAccount(current, account[0], account[1], account[2], account[3])
    if (isPlatformSession(session.value, identity.value)) return
    if (current.storeId) {
      await adoptSessionStore(current.storeId)
      return
    }
    await restoreOpenShiftStore()
  }

  /** 调用桌面端登录接口并保存会话。 */
  async function login(input: { baseURL: string; username: string; password: string }) {
    const result = await run(async () => {
      await desktop.configure(input.baseURL)
      const nextSession = await desktop.login({
        username: input.username.trim(),
        password: input.password,
        deviceId: 'nova-cashier-desktop',
      })
      try {
        const [accountIdentity, availableStores, grants, accountMenus] = await Promise.all([desktop.getMe(), desktop.listStores(), desktop.getPermissions(), desktop.getMyMenus()])
        return { nextSession, accountIdentity, availableStores, grants, accountMenus }
      } catch (cause) {
        try { await desktop.logout() } catch { /* local Go credentials are cleared even if revoke fails */ }
        throw cause
      }
    })
    if (!result) return false
    await applyAccount(result.nextSession, result.accountIdentity, result.availableStores, result.grants, result.accountMenus)
    if (!isPlatformSession(result.nextSession, result.accountIdentity)) {
      if (result.nextSession.storeId) await adoptSessionStore(result.nextSession.storeId)
      else await restoreOpenShiftStore()
    }
    return true
  }

  /** 把会话中的门店信息应用到当前状态。 */
  async function adoptSessionStore(storeId: string) {
    selectedStore.value = stores.value.find((store) => store.storeId === storeId) ?? null
    if (!selectedStore.value) return false
    return refreshData()
  }

  /** 若存在开放班次则恢复到对应门店。 */
  async function restoreOpenShiftStore() {
    if (selectedStore.value) return true
    try {
      const current = await desktop.getMyCurrentShift()
      if (!current?.storeId) return false
      const store = stores.value.find((item) => item.storeId === current.storeId)
      if (!store) return false
      return chooseStore(store)
    } catch {
      return false
    }
  }

  /** 加载平台可管理的租户列表。 */
  async function loadTenants(preferredId?: string) {
    const page = await run(() => desktop.listTenants({ keyword: '', status: 1, page: 1, pageSize: 100 }))
    if (!page) {
      tenants.value = []
      selectedTenant.value = null
      return false
    }
    const items = page.items.filter((tenant) => tenant.status === 1)
    tenants.value = items
    const preferred = preferredId && items.some((tenant) => tenant.id === preferredId) ? preferredId : ''
    const targetId = preferred || (items.length === 1 ? items[0].id : '')
    if (!targetId) {
      if (session.value?.tenantId) return selectTenant('')
      selectedTenant.value = null
      return true
    }
    return selectTenant(targetId)
  }

  /** 选择当前要管理的租户。 */
  async function selectTenant(tenantId: string) {
    const nextSession = await run(() => desktop.selectTenant(tenantId))
    if (!nextSession) return false
    session.value = nextSession
    selectedTenant.value = tenants.value.find((tenant) => tenant.id === tenantId) ?? null
    if (identity.value) identity.value = { ...identity.value, tenantId }
    return true
  }

  /** 选择当前工作门店并加载收银台数据。 */
  async function chooseStore(store: StoreDTO) {
    const nextSession = await run(() => desktop.selectStore(store.storeId))
    if (!nextSession) return false
    session.value = { ...session.value!, ...nextSession, user: session.value!.user }
    selectedStore.value = store
    shift.value = null
    cart.value = []
    orderingTable.value = null
    saleChannel.value = 'dine_in'
    recalled.value = null
    heldOrders.value = []
    placedOrder.value = null
    lastSale.value = null
    paidTickets.value = []
    showCashRefund.value = false
    refundFocusOrderId.value = ''
    return refreshData()
  }

  /** 记住本班刚收过的现金订单，便于从这张订单发起退款。这不是历史订单列表。 */
  function rememberPaid(result: QuickSaleResultDTO) {
    if (!result.payment?.id || !result.order?.id) return
    const ticket: PaidTicket = { orderId: result.order.id, paymentId: result.payment.id, amount: result.payment.amount, paidAt: new Date().toISOString() }
    paidTickets.value = [ticket, ...paidTickets.value.filter((item) => item.orderId !== ticket.orderId)].slice(0, 20)
  }

  /** 打开现金退款。可以从刚收的订单进入，也可以只处理待审批和待完成的退款。 */
  function openCashRefund(orderId = '') {
    refundFocusOrderId.value = orderId
    showCashRefund.value = true
    lastSale.value = null
  }

  /** 加载堂食楼面的区域和桌台。 */
  async function loadFloor() {
    const [areaPage, tablePage] = await Promise.all([desktop.listDiningAreas(), desktop.listDiningTables()])
    areas.value = areaPage.items ?? []
    tables.value = tablePage.items ?? []
    if (!orderingTable.value) return
    const current = tables.value.find((table) => table.id === orderingTable.value?.id)
    if (!current?.openSession) {
      if (recalled.value?.diningSessionId) {
        recalled.value = null
        placedOrder.value = null
        cart.value = []
      }
      orderingTable.value = null
      return
    }
    orderingTable.value = current
    if (recalled.value?.id && recalled.value.diningSessionId === current.openSession.id) return
    if (!current.openSession.activeOrderId && placedOrder.value) return
    try {
      await loadPlacedOrder(current.openSession.activeOrderId)
    } catch (cause) {
      placedOrder.value = null
      error.value = messageOf(cause)
    }
  }

  /** 加载当前桌台已下的订单。 */
  async function loadPlacedOrder(orderId?: string) {
    if (!orderId) {
      placedOrder.value = null
      return
    }
    const detail = await desktop.getOrder(orderId)
    placedOrder.value = { ...detail, items: detail.items ?? [] }
  }

  /** 加载当前桌台会话的全部订单（含草稿与已结束），供小票区列出并切换处理，避免活动订单看不见、关不了台。 */
  async function loadSessionOrders() {
    const sessionId = orderingTable.value?.openSession?.id
    if (!sessionId) {
      sessionOrders.value = []
      return
    }
    const page = await run(() => desktop.listOrders({ sessionId, page: 1, pageSize: 20 }))
    if (page) sessionOrders.value = page.items ?? []
  }

  /** 切换小票区正在处理的订单。本次加菜未提交时不切换，避免把未提交的菜弄丢。 */
  async function selectSessionOrder(orderId: string) {
    if (placedOrder.value?.id === orderId) return
    if (cart.value.length) {
      error.value = '本次加菜还没提交，先提交或清空再切换订单。'
      return
    }
    await run(() => loadPlacedOrder(orderId))
  }

  /** 刷新收银台菜单、楼面和班次数据。 */
  async function refreshData() {
    const data = await run(() => desktop.loadCashierData())
    if (!data) return false
    try {
      await loadFloor()
    } catch (cause) {
      areas.value = []
      tables.value = []
      error.value = messageOf(cause)
    }
    try {
      const previousPublicationID = cashierData.value?.menu.id
      cashierData.value = data
      shift.value = data.currentShift && data.currentShift.status === 'open' ? data.currentShift : null
      if (!data.menu?.id) {
        snapshot.value = emptyMenuSnapshot(data.menu?.storeId || selectedStore.value?.storeId || '')
        cart.value = []
        return true
      }
      snapshot.value = parseSnapshot(data.menu.snapshot)
      if (previousPublicationID && previousPublicationID !== data.menu.id) {
        cart.value = []
      } else {
        cart.value = cart.value.flatMap((item) => {
          const currentProduct = products.value.find((product) => product.enabled && product.id === item.product.id)
          if (!currentProduct) return []
          const selection = { skuId: item.skuId, modifiers: item.modifiers, combo: item.combo }
          if (selectionError(currentProduct.menuProduct, selection)) return []
          return [{ ...item, product: currentProduct, summary: selectionSummary(currentProduct.menuProduct, selection) }]
        })
      }
      return true
    } catch (cause) {
      cashierData.value = null
      snapshot.value = null
      shift.value = null
      error.value = messageOf(cause)
      return false
    }
  }

  /** 开启当前门店的收银班次。 */
  async function openShift(input: { drawerId: string; openingFloatAmount: number; note?: string }) {
    if (!canOpenShift.value) {
      error.value = '当前账号缺少开班权限（shift.open）。'
      return false
    }
    const opened = await run(() => desktop.openShift(input))
    if (!opened) return false
    shift.value = opened
    return true
  }

  /** 提交外带或快速收银。堂食必须走已开台桌，不从这里下单。 */
  async function checkout(receivedAmount: number, note = '', orderType: SaleChannel = currentOrderType()) {
    if (!cashierData.value?.menu.id) {
      error.value = '当前没有可用于下单的已发布菜单。'
      return false
    }
    if (!canCheckout.value) {
      error.value = '当前账号缺少创建、确认订单或现金收款权限。'
      return false
    }
    if (orderType === 'dine_in') {
      error.value = '堂食必须绑定已开台桌台。'
      return false
    }
    if (!shift.value) {
      error.value = '请先开班。'
      return false
    }
    if (!cart.value.length) {
      error.value = '请先添加商品。'
      return false
    }
    const items = saleItems()
    const quoted = await run(() => desktop.quoteOrder({ orderType, publicationId: cashierData.value!.menu.id, items }))
    if (!quoted) return false
    if (receivedAmount < quoted.totalAmount) {
      error.value = '实收金额不能少于成交价。'
      return false
    }
    const result = await run(() => desktop.checkoutQuickSale({
      orderType,
      publicationId: cashierData.value!.menu.id,
      items,
      guestCount: 1,
      note: note.trim(),
      shiftId: shift.value!.id,
      expectedAmount: quoted.totalAmount,
      receivedAmount,
    }))
    if (!result) return false
    markSaleSuccess(result)
    rememberPaid(result)
    // 购物车同样等成功弹窗返回时再清，弹窗展示期间界面保持收款前的样子。
    await loadSessionOrders()
    return true
  }

  /** 为指定桌台开台。 */
  async function openTable(tableId: string, serviceMode: 'dine_in' | 'takeaway', guestCount: number, note: string) {
    if (!canOpenTable.value) {
      error.value = '当前账号缺少开台权限。'
      return false
    }
    const opened = await run(() => desktop.openDiningSession(tableId, { guestCount, serviceMode, note: note.trim() }))
    if (!opened) return false
    await run(() => loadFloor())
    return true
  }

  /** 关闭指定桌台的就餐会话。 */
  async function closeTable(sessionId: string) {
    if (!canCloseTable.value) {
      error.value = '当前账号缺少关台权限。'
      return false
    }
    const closed = await run(() => desktop.closeDiningSession(sessionId))
    if (!closed) return false
    if (orderingTable.value?.openSession?.id === sessionId || recalled.value?.diningSessionId === sessionId) {
      orderingTable.value = null
      cart.value = []
      placedOrder.value = null
      recalled.value = null
      sessionOrders.value = []
    }
    await run(() => loadFloor())
    return true
  }

  /** 把会话整体转到目标空闲桌台，订单随会话一起走。 */
  async function transferTable(sessionId: string, targetTableId: string) {
    if (!canOpenTable.value) {
      error.value = '当前账号缺少开台权限。'
      return false
    }
    const moved = await run(() => desktop.transferDiningSession(sessionId, targetTableId))
    if (!moved) return false
    await run(() => loadFloor())
    return true
  }

  /** 把源会话的未结束订单合并到目标桌台会话，并关闭源会话。 */
  async function mergeTable(sessionId: string, targetTableId: string) {
    if (!canCloseTable.value) {
      error.value = '当前账号缺少关台权限。'
      return false
    }
    const merged = await run(() => desktop.mergeDiningSession(sessionId, targetTableId))
    if (!merged) return false
    if (orderingTable.value?.openSession?.id === sessionId || recalled.value?.diningSessionId === sessionId) {
      orderingTable.value = null
      cart.value = []
      placedOrder.value = null
      recalled.value = null
      sessionOrders.value = []
    }
    await run(() => loadFloor())
    return true
  }

  /** 创建就餐区域。 */
  async function createArea(input: { code: string; name: string }) {
    if (!canManageTables.value) {
      error.value = '当前账号缺少维护桌台权限。'
      return null
    }
    const created = await run(() => desktop.createDiningArea(input))
    if (!created) return null
    await run(() => loadFloor())
    return created
  }

  /** 创建桌台。 */
  async function createTable(input: { areaId: string; code: string; name: string; capacity: number }) {
    if (!canManageTables.value) {
      error.value = '当前账号缺少维护桌台权限。'
      return null
    }
    const created = await run(() => desktop.createDiningTable(input))
    if (!created) return null
    await run(() => loadFloor())
    return created
  }

  /** 进入指定桌台的点单流程。没有已开台会话时不能开始堂食。 */
  async function beginOrder(table: DiningTableDTO) {
    if (!table.openSession || table.openSession.status !== 'open' || table.floorStatus === 'idle' || table.floorStatus === 'disabled') return
    if (recalled.value && recalled.value.diningSessionId !== table.openSession.id) return
    const sameTable = orderingTable.value?.id === table.id
    if (!sameTable) cart.value = []
    orderingTable.value = table
    lastSale.value = null
    // 先刷新本桌订单列表：下面的提前返回分支也不能让「本桌订单」按钮失去计数。
    await loadSessionOrders()
    if (recalled.value?.diningSessionId === table.openSession.id && placedOrder.value?.id === recalled.value.id) return
    if (sameTable && placedOrder.value && !table.openSession.activeOrderId) return
    try {
      await loadPlacedOrder(table.openSession.activeOrderId)
    } catch (cause) {
      placedOrder.value = null
      error.value = messageOf(cause)
    }
  }

  /** 离开当前桌台点单并清空本地点单状态。已取回的挂单先挂回。 */
  async function leaveOrder() {
    if (recalled.value) {
      const parked = await reholdTicket()
      if (!parked) return
    }
    orderingTable.value = null
    cart.value = []
    placedOrder.value = null
    sessionOrders.value = []
  }

  /** 切换堂食楼面、外带柜台或快速收银。当前小票未处理完时不切换。 */
  function setSaleChannel(next: SaleChannel) {
    if (next === saleChannel.value && !orderingTable.value) return
    if (cart.value.length || recalled.value || (placedOrder.value && placedOrder.value.status !== 'completed' && placedOrder.value.status !== 'canceled')) {
      error.value = '请先挂单、收款、完成或取消当前订单，再切换就餐方式。'
      return
    }
    orderingTable.value = null
    placedOrder.value = null
    saleChannel.value = next
  }

  /** 把当前点单提交为桌台订单。 */
  async function submitTableOrder(pay: boolean, receivedAmount: number, note = '', table = orderingTable.value) {
    const session = table?.openSession
    const recalledTicket = recalled.value
    if (recalledTicket?.orderType === 'dine_in' && (!session || session.status !== 'open' || session.serviceMode !== 'dine_in' || session.id !== recalledTicket.diningSessionId)) {
      error.value = '堂食必须绑定已开台桌台。'
      return false
    }
    if (!table || !session || session.status !== 'open') {
      error.value = '请先开台，再点单。'
      return false
    }
    if (!recalledTicket && session.serviceMode !== 'takeaway' && session.serviceMode !== 'dine_in') {
      error.value = '堂食必须绑定已开台桌台。'
      return false
    }
    if (cart.value.length && !cashierData.value?.menu.id) {
      error.value = '当前没有可用于下单的已发布菜单。'
      return false
    }
    if (cart.value.length && !canPlaceOrder.value) {
      error.value = '当前账号缺少下单权限。'
      return false
    }
    if (pay && !canCheckout.value) {
      error.value = '当前账号缺少确认订单或现金收款权限。'
      return false
    }
    if (pay && !shift.value) {
      error.value = '请先开班。'
      return false
    }
    if (pay && cart.value.length && (recalledTicket || session.activeOrderId || placedOrder.value)) {
      error.value = '请先把本次加菜提交到订单，再收款。'
      return false
    }
    if (!cart.value.length && !session.activeOrderId && !recalledTicket && !placedOrder.value) {
      error.value = '请先添加商品。'
      return false
    }
    if (cart.value.length && !quoteReady.value) {
      error.value = quoting.value ? '正在按已发布菜单计价，请稍候。' : '成交价尚未试算完成。'
      return false
    }
    const placed = placedOrder.value
    const due = cart.value.length ? quotedTotal.value ?? 0 : (placed ? placed.totalAmount : (recalledTicket?.totalAmount ?? (session.activeOrderTotal ?? 0)))
    if (pay && receivedAmount < due) {
      error.value = '实收金额不能少于成交价。'
      return false
    }
    const orderType: SaleChannel = session.serviceMode === 'takeaway' ? 'takeaway' : 'dine_in'
    if (orderType === 'dine_in' && session.serviceMode !== 'dine_in') {
      error.value = '堂食必须绑定已开台桌台。'
      return false
    }
    const result = await run(() => desktop.submitTableOrder({
      orderType,
      sessionId: session.id,
      publicationId: cashierData.value?.menu.id || '',
      items: saleItems(),
      guestCount: session.guestCount || 1,
      note: note.trim(),
      expectedAmount: due,
      activeOrderId: recalledTicket?.id || session.activeOrderId,
      activeOrderTotal: placedOrder.value?.id === session.activeOrderId ? placedOrder.value?.totalAmount ?? 0 : (session.activeOrderTotal ?? 0),
      shiftId: shift.value?.id,
      receivedAmount,
      pay,
    }))
    if (!result) return false
    cart.value = []
    if (pay) {
      if (result.payment?.id) {
        markSaleSuccess(result)
        rememberPaid(result)
      }
      // 收款成功不在这里清桌台状态：等成功弹窗倒计时结束并销毁后，由 completeSaleSuccessReturn 统一返回楼面。
      return true
    }
    recalled.value = null
    await run(() => loadFloor())
    if (result.order?.id) {
      const detail = await run(() => desktop.getOrder(result.order.id))
      if (detail) applyServerOrder(detail)
    }
    return true
  }

  /** 把当前购物车挂成云端草稿。已取回的小票则重新挂起，不另建订单。 */
  async function holdTicket(note = '') {
    if (recalled.value && !cart.value.length) return reholdTicket()
    if (!canHoldOrder.value) {
      error.value = '当前账号缺少挂单权限。'
      return false
    }
    if (!cart.value.length || !quoteReady.value) {
      error.value = quoting.value ? '正在按已发布菜单计价，请稍候。' : '请先添加商品。'
      return false
    }
    if (!cashierData.value?.menu.id) {
      error.value = '当前没有可用于下单的已发布菜单。'
      return false
    }
    const orderType = currentOrderType()
    const session = orderingTable.value?.openSession
    if (orderType === 'dine_in' && (!session || session.status !== 'open' || session.serviceMode !== 'dine_in')) {
      error.value = '堂食必须绑定已开台桌台。'
      return false
    }
    const held = await run(() => desktop.holdTicket({
      orderType,
      sessionId: orderType === 'quick_sale' ? undefined : session?.id,
      publicationId: cashierData.value!.menu.id,
      items: saleItems(),
      guestCount: session?.guestCount || 1,
      note: note.trim(),
    }))
    if (!held) return false
    cart.value = []
    return true
  }

  /** 把已取回的草稿重新挂起。 */
  async function reholdTicket() {
    if (!recalled.value) return true
    if (!canHoldOrder.value) {
      error.value = '当前账号缺少挂单权限。'
      return false
    }
    const parked = await run(() => desktop.setOrderHeld(recalled.value!.id, true))
    if (!parked) return false
    recalled.value = null
    placedOrder.value = null
    cart.value = []
    return true
  }

  /** 读取当前门店的挂单。 */
  async function loadHeldOrders() {
    if (!canRecallOrder.value) {
      error.value = '当前账号缺少取单权限。'
      heldOrders.value = []
      return []
    }
    const page = await run(() => desktop.listHeldOrders())
    if (!page) return []
    heldOrders.value = page.items ?? []
    return heldOrders.value
  }

  /** 取回一张挂单。堂食必须仍绑定原来的已开台桌。 */
  async function recallTicket(ticket: HeldOrderDTO) {
    if (!canRecallOrder.value) {
      error.value = '当前账号缺少取单权限。'
      return false
    }
    if (cart.value.length || recalled.value) {
      error.value = '请先挂单、收款或清空当前小票，再取单。'
      return false
    }
    const bound = tables.value.find((table) => table.openSession?.id === ticket.diningSessionId && table.openSession?.status === 'open')
    if (ticket.orderType === 'dine_in' && (!bound?.openSession || bound.openSession.serviceMode !== 'dine_in')) {
      error.value = '堂食必须绑定已开台桌台。请回到原来的桌台后再取单。'
      return false
    }
    if (ticket.diningSessionId && !bound?.openSession) {
      error.value = '这张挂单绑定的桌台已经不在开台状态。'
      return false
    }
    const detail = await run(() => desktop.recallTicket(ticket.id))
    if (!detail) return false
    recalled.value = { ...ticket, totalAmount: detail.totalAmount, itemCount: detail.items?.length ?? ticket.itemCount }
    placedOrder.value = { ...detail, items: detail.items ?? [] }
    cart.value = []
    if (bound) {
      orderingTable.value = bound
      saleChannel.value = bound.openSession?.serviceMode === 'takeaway' ? 'takeaway' : 'dine_in'
    } else {
      orderingTable.value = null
      saleChannel.value = ticket.orderType === 'quick_sale' ? 'quick_sale' : 'takeaway'
    }
    return true
  }

  /** 收取已取回或已确认的柜台订单。绑定桌台的订单仍走桌台结账，柜台订单不另建一单。 */
  async function payRecalled(receivedAmount: number) {
    const ticket = recalled.value
    const orderId = ticket?.id || placedOrder.value?.id
    if (!orderId) return false
    if (ticket?.diningSessionId || ticket?.orderType === 'dine_in' || orderingTable.value) {
      return submitTableOrder(true, receivedAmount, ticket?.note || '')
    }
    if (!shift.value) {
      error.value = '请先开班。'
      return false
    }
    if (!canCheckout.value) {
      error.value = '当前账号缺少确认订单或现金收款权限。'
      return false
    }
    const result = await run(() => desktop.payRecalledOrder({ orderId, shiftId: shift.value!.id, receivedAmount }))
    if (!result) return false
    markSaleSuccess(result)
    rememberPaid(result)
    // 同 submitTableOrder：成功弹窗销毁后统一返回楼面，这里不清状态。
    return true
  }

  /** 用服务端订单替换本地小票。已离开草稿的订单不能再挂回。 */
  function applyServerOrder(detail: OrderDetailDTO) {
    const items = detail.items ?? []
    placedOrder.value = { ...detail, items }
    if (recalled.value?.id === detail.id) {
      if (detail.status === 'draft') recalled.value = { ...recalled.value, totalAmount: detail.totalAmount, itemCount: items.length }
      else recalled.value = null
    }
    if (detail.status !== 'draft' && detail.status !== 'confirmed') cart.value = []
  }

  /** 结账弹窗的现金支付：取回的订单走取单收款，桌台订单走桌台结账（均整单结清）。 */
  async function payCurrentOrderCash(receivedAmount: number) {
    if (recalled.value) return payRecalled(receivedAmount)
    if (orderingTable.value) return submitTableOrder(true, receivedAmount, '')
    error.value = '当前没有可结账的订单。'
    return false
  }

  /** 重新拉取当前订单详情（混合支付部分收款后刷新已付/待付）。 */
  async function refreshPlacedOrder() {
    const orderId = placedOrder.value?.id || recalled.value?.id || ''
    if (!orderId) return false
    const detail = await run(() => desktop.getOrder(orderId))
    if (!detail) return false
    applyServerOrder(detail)
    return true
  }

  /**
   * 对已有订单登记一笔现金收款（混合支付）：amount 为计入订单的金额，
   * received 为实付现金（差额找零）。返回 settled（已结清）/ partial（还差一部分）/ null（失败）。
   */
  async function payOrderCashAmount(amount: number, received: number): Promise<'settled' | 'partial' | null> {
    const orderId = placedOrder.value?.id || recalled.value?.id || ''
    if (!orderId) {
      error.value = '当前没有可结账的订单。'
      return null
    }
    if (!shift.value) {
      error.value = '请先开班。'
      return null
    }
    if (!canCheckout.value) {
      error.value = '当前账号缺少现金收款权限。'
      return null
    }
    if (placedOrder.value?.status === 'draft') {
      const confirmed = await transitionOrder('confirmed')
      if (!confirmed) return null
    }
    const before = placedOrder.value
    const settledLocal = before ? (before.payment?.paidAmount ?? 0) + amount >= before.totalAmount : false
    const result = await run(() => desktop.createCashPayment({ orderId, shiftId: shift.value!.id, amount, receivedAmount: received }))
    if (!result) return null
    const refreshed = await refreshPlacedOrder()
    if (orderingTable.value) await run(() => loadFloor())
    const order = placedOrder.value
    const settled = refreshed && order ? (order.payment?.paidAmount ?? 0) >= order.totalAmount : settledLocal
    return settled ? 'settled' : 'partial'
  }

  /** 微信付款码结清订单后的本地收尾：清掉当前小票状态并刷新楼面（会话由服务端自动关台）。 */
  async function finishPaidOrder() {
    recalled.value = null
    placedOrder.value = null
    cart.value = []
    orderingTable.value = null
    sessionOrders.value = []
    await run(() => loadFloor())
  }

  /** 把当前购物车加到已有订单。金额只采用服务端重算结果。 */
  async function addItemsToOrder() {
    const orderId = placedOrder.value?.id || recalled.value?.id || orderingTable.value?.openSession?.activeOrderId || ''
    if (!canAddItems.value || !orderId) {
      error.value = quoting.value ? '正在按已发布菜单计价，请稍候。' : '当前订单不能加菜。'
      return false
    }
    const detail = await run(() => desktop.addOrderItems({ orderId, items: saleItems() }))
    if (!detail) return false
    cart.value = []
    applyServerOrder(detail)
    return true
  }

  /** 按数量和原因退回已下单的菜品。订单已付清时，后端会把退菜产生的超额按原渠道自动退回。 */
  async function returnItem(itemId: string, quantity: number, reason: string) {
    const order = placedOrder.value
    const line = order?.items.find((item) => item.id === itemId)
    const trimmed = reason.trim()
    if (!order || !canVoidItems.value || !line) {
      error.value = '当前订单不能退菜。'
      return false
    }
    if (!trimmed) {
      error.value = '请填写退菜原因。'
      return false
    }
    if (!Number.isInteger(quantity) || quantity < 1 || quantity > line.quantity) {
      error.value = '退菜数量不能超过剩余数量。'
      return false
    }
    const result = await run(() => desktop.returnOrderItem({ orderId: order.id, itemId, quantity, reason: trimmed }))
    if (!result) return false
    applyServerOrder(result.order)
    if (result.autoRefund && result.autoRefund.status !== 'none') {
      notice.value = autoRefundNotice(result.autoRefund)
    }
    return true
  }

  /** 把订单流转到确认、制作、出餐、完成或取消。完成和取消后离开当前小票。 */
  async function transitionOrder(status: string) {
    const orderId = placedOrder.value?.id || recalled.value?.id || ''
    if (!orderId) {
      error.value = '请选择订单。'
      return false
    }
    const detail = await run(() => desktop.transitionOrder(orderId, status))
    if (!detail) return false
    if (detail.status === 'completed' || detail.status === 'canceled') {
      cart.value = []
      recalled.value = null
      placedOrder.value = null
      await run(() => loadFloor())
      await loadSessionOrders()
      return true
    }
    applyServerOrder(detail)
    if (orderingTable.value) await run(() => loadFloor())
    await loadSessionOrders()
    return true
  }

  /** 把当前购物车转换成云端试算和下单明细，不包含任何金额。 */
  function saleItems() {
    return cart.value.map((item) => ({ skuId: item.skuId, quantity: item.quantity, modifiers: item.modifiers, combo: item.combo }))
  }

  /** 按已发布菜单试算当前购物车成交价。 */
  async function refreshQuote() {
    const fingerprint = quoteFingerprint.value
    const serial = ++quoteSerial
    if (!cart.value.length || !cashierData.value?.menu.id) {
      quote.value = null
      quoteKey.value = ''
      quoting.value = false
      return
    }
    quoting.value = true
    try {
      const activeOrderId = acceptingOrderId()
      const result = await desktop.quoteOrder({
        orderType: activeOrderId ? '' : currentOrderType(),
        publicationId: activeOrderId ? '' : cashierData.value.menu.id,
        orderId: activeOrderId,
        items: saleItems(),
      })
      if (serial !== quoteSerial || fingerprint !== quoteFingerprint.value) return
      quote.value = { ...result, lines: result.lines ?? [] }
      quoteKey.value = fingerprint
    } catch (cause) {
      if (serial !== quoteSerial) return
      quote.value = null
      quoteKey.value = ''
      error.value = messageOf(cause)
    } finally {
      if (serial === quoteSerial) quoting.value = false
    }
  }

  /** 把已选规格、加料和套餐加入当前点单。制作中及之后的订单不能加菜。 */
  function addSelection(product: SaleProduct, selection: ItemSelection) {
    if (blocksNewItems.value || !product.enabled || selectionError(product.menuProduct, selection)) return false
    const key = selectionKey(selection)
    const sku = product.menuProduct.skus.find((item) => item.id === selection.skuId)
    const existing = cart.value.find((item) => item.key === key)
    if (existing) existing.quantity += 1
    else cart.value.push({
      key,
      product,
      skuId: selection.skuId,
      skuName: sku?.name || product.name,
      summary: selectionSummary(product.menuProduct, selection),
      quantity: 1,
      modifiers: selection.modifiers,
      combo: selection.combo,
    })
    lastSale.value = null
    return true
  }

  /** 把无需配置的商品直接加入当前点单。 */
  function add(product: SaleProduct) {
    if (!product.enabled || product.needsConfiguration) return
    const selection = defaultSelection(product.menuProduct)
    if (!selection) return
    addSelection(product, selection)
  }

  /** 修改当前点单中某项的数量。 */
  function changeQuantity(key: string, delta: number) {
    const item = cart.value.find((entry) => entry.key === key)
    if (!item) return
    item.quantity += delta
    if (item.quantity <= 0) cart.value = cart.value.filter((entry) => entry !== item)
  }

  /** 重置本地收银和点单状态。 */
  function resetLocalState() {
    session.value = null
    stores.value = []
    tenants.value = []
    selectedTenant.value = null
    selectedStore.value = null
    identity.value = null
    cashierData.value = null
    permissions.value = []
    menus.value = []
    snapshot.value = null
    shift.value = null
    cart.value = []
    areas.value = []
    tables.value = []
    orderingTable.value = null
    saleChannel.value = 'dine_in'
    recalled.value = null
    heldOrders.value = []
    placedOrder.value = null
    lastSale.value = null
    paidTickets.value = []
    showCashRefund.value = false
    refundFocusOrderId.value = ''
    error.value = ''
  }

  /** 使当前会话失效并回到未登录状态。 */
  async function invalidateSession() {
    resetLocalState()
    await desktop.clearSession()
  }

  /** 退出登录并清理本地会话。 */
  async function logout() {
    await run(async () => { await desktop.logout(); return true })
    resetLocalState()
    return true
  }


  /** 重新加载当前用户的权限和菜单。 */
  async function refreshAuthorization() {
    if (!session.value?.authenticated) {
      permissions.value = []
      menus.value = []
      return false
    }
    permissions.value = await desktop.getPermissions()
    menus.value = await desktop.getMyMenus()
    return true
  }

  watch(quoteFingerprint, () => { void refreshQuote() })

  return {
    session, stores, tenants, selectedTenant, selectedStore, identity, cashierData, permissions, menus, snapshot, shift, cart, quote, quoteReady, quoting, quotedTotal, lastSale, saleSuccess, markSaleSuccess, showSaleSuccess, clearSaleSuccess, completeSaleSuccessReturn, paidTickets, showCashRefund, refundFocusOrderId, loading, error, notice, clearNotice,
    products, totalAmount, itemCount, activeDrawers, canOpenShift, canCheckout, canOpenTable, canCloseTable, canManageTables, canPlaceOrder, canModifyOrder, canReturnOrder, canConfirmOrder, canCompleteOrder, canCancelOrder, canHoldOrder, canRecallOrder, canRequestCashRefund, canApproveCashRefund, canOpenCashRefund, openOrderId, blocksNewItems, canAddItems, canVoidItems, statusActions, isPlatform, openCashRefund,
    areas, tables, orderingTable, offline, setOffline, saleChannel, recalled, heldOrders, placedOrder, sessionOrders, loadSessionOrders, selectSessionOrder, bootstrap, login, loadTenants, selectTenant, chooseStore, refreshData, openShift,
    checkout, payCurrentOrderCash, payOrderCashAmount, refreshPlacedOrder, finishPaidOrder, openTable, closeTable, transferTable, mergeTable, createArea, createTable, beginOrder, leaveOrder, setSaleChannel, holdTicket, loadHeldOrders, recallTicket, payRecalled, submitTableOrder, addItemsToOrder, returnItem, transitionOrder, loadFloor, add, addSelection, changeQuantity, resetLocalState, refreshAuthorization, invalidateSession, logout,
  }
})
