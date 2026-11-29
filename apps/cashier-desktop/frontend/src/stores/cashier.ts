import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { desktop } from '../api/desktop'
import { emptyMenuSnapshot, isPlatformSession } from '../lib/session'
import type {
  CartItem,
  CashierDataDTO,
  MeDTO,
  MenuSnapshotV2,
  DiningAreaDTO,
  DiningTableDTO,
  OrderDetailDTO,
  QuickSaleResultDTO,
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
  const areas = ref<DiningAreaDTO[]>([])
  const tables = ref<DiningTableDTO[]>([])
  const orderingTable = ref<DiningTableDTO | null>(null)
  const placedOrder = ref<OrderDetailDTO | null>(null)
  const lastSale = ref<QuickSaleResultDTO | null>(null)
  const loading = ref(false)
  const error = ref('')

  const products = computed<SaleProduct[]>(() => {
    if (!snapshot.value) return []
    return snapshot.value.categories.flatMap((category) => category.products.map((product) => {
      const defaultSku = product.skus.find((sku) => sku.isDefault) ?? null
      let unavailableReason = ''
      if (product.productType === 'combo' || product.combo) unavailableReason = '套餐选择暂未支持'
      else if (product.modifierGroups.some((group) => group.minSelect > 0)) unavailableReason = '含必选加料，暂未支持'
      else if (!defaultSku) unavailableReason = '未配置默认 SKU'
      else if (!defaultSku.available) unavailableReason = '默认 SKU 当前不可售'
      return {
        id: product.id,
        categoryId: category.id,
        categoryName: category.name,
        name: product.name,
        code: product.code,
        sku: defaultSku,
        enabled: unavailableReason === '',
        unavailableReason: unavailableReason || undefined,
      }
    }))
  })

  const totalAmount = computed(() => cart.value.reduce(
    (total, item) => total + (item.product.sku?.finalPriceAmount ?? 0) * item.quantity,
    0,
  ))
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
    if (!account) { resetLocalState(); await desktop.clearSession(); return }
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
    placedOrder.value = null
    lastSale.value = null
    return refreshData()
  }

  /** 加载堂食楼面的区域和桌台。 */
  async function loadFloor() {
    const [areaPage, tablePage] = await Promise.all([desktop.listDiningAreas(), desktop.listDiningTables()])
    areas.value = areaPage.items ?? []
    tables.value = tablePage.items ?? []
    if (!orderingTable.value) return
    const current = tables.value.find((table) => table.id === orderingTable.value?.id)
    if (!current?.openSession) {
      orderingTable.value = null
      cart.value = []
      placedOrder.value = null
      return
    }
    orderingTable.value = current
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
          const currentProduct = products.value.find(
            (product) => product.enabled && product.sku?.id === item.product.sku?.id,
          )
          return currentProduct ? [{ product: currentProduct, quantity: item.quantity }] : []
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

  /** 提交快餐结账。 */
  async function checkout(receivedAmount: number, note = '') {
    if (!cashierData.value?.menu.id) {
      error.value = '当前没有可用于下单的已发布菜单。'
      return false
    }
    if (!canCheckout.value) {
      error.value = '当前账号缺少创建、确认订单或现金收款权限。'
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
    const result = await run(() => desktop.checkoutQuickSale({
      publicationId: cashierData.value!.menu.id,
      items: cart.value.map((item) => ({ skuId: item.product.sku!.id, quantity: item.quantity })),
      guestCount: 1,
      note: note.trim(),
      shiftId: shift.value!.id,
      expectedAmount: totalAmount.value,
      receivedAmount,
    }))
    if (!result) return false
    lastSale.value = result
    cart.value = []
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
    if (orderingTable.value?.openSession?.id === sessionId) {
      orderingTable.value = null
      cart.value = []
      placedOrder.value = null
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

  /** 进入指定桌台的点单流程。 */
  async function beginOrder(table: DiningTableDTO) {
    if (!table.openSession || table.floorStatus === 'idle' || table.floorStatus === 'disabled') return
    if (orderingTable.value?.id !== table.id) cart.value = []
    orderingTable.value = table
    lastSale.value = null
    try {
      await loadPlacedOrder(table.openSession.activeOrderId)
    } catch (cause) {
      placedOrder.value = null
      error.value = messageOf(cause)
    }
  }

  /** 离开当前桌台点单并清空本地点单状态。 */
  function leaveOrder() {
    orderingTable.value = null
    cart.value = []
    placedOrder.value = null
  }

  /** 把当前点单提交为桌台订单。 */
  async function submitTableOrder(pay: boolean, receivedAmount: number, note = '', table = orderingTable.value) {
    const session = table?.openSession
    if (!table || !session) {
      error.value = '请先开台，再点单。'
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
    if (!cart.value.length && !session.activeOrderId) {
      error.value = '请先添加商品。'
      return false
    }
    const result = await run(() => desktop.submitTableOrder({
      orderType: session.serviceMode === 'takeaway' ? 'takeaway' : 'dine_in',
      sessionId: session.id,
      publicationId: cashierData.value?.menu.id || '',
      items: cart.value.map((item) => ({ skuId: item.product.sku!.id, quantity: item.quantity })),
      guestCount: session.guestCount || 1,
      note: note.trim(),
      expectedAmount: totalAmount.value,
      activeOrderId: session.activeOrderId,
      activeOrderTotal: placedOrder.value?.id === session.activeOrderId ? placedOrder.value?.totalAmount ?? 0 : (session.activeOrderTotal ?? 0),
      shiftId: shift.value?.id,
      receivedAmount,
      pay,
    }))
    if (!result) return false
    cart.value = []
    orderingTable.value = null
    placedOrder.value = null
    if (pay && result.payment?.id) lastSale.value = result
    await run(() => loadFloor())
    return true
  }

  /** 把商品加入当前点单。 */
  function add(product: SaleProduct) {
    if (!product.enabled || !product.sku) return
    const existing = cart.value.find((item) => item.product.sku?.id === product.sku?.id)
    if (existing) existing.quantity += 1
    else cart.value.push({ product, quantity: 1 })
    lastSale.value = null
  }

  /** 修改当前点单中某项的数量。 */
  function changeQuantity(skuId: string, delta: number) {
    const item = cart.value.find((entry) => entry.product.sku?.id === skuId)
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
    placedOrder.value = null
    lastSale.value = null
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

  return {
    session, stores, tenants, selectedTenant, selectedStore, identity, cashierData, permissions, menus, snapshot, shift, cart, lastSale, loading, error,
    products, totalAmount, itemCount, activeDrawers, canOpenShift, canCheckout, canOpenTable, canCloseTable, canManageTables, canPlaceOrder, isPlatform,
    areas, tables, orderingTable, placedOrder, bootstrap, login, loadTenants, selectTenant, chooseStore, refreshData, openShift,
    checkout, openTable, closeTable, createArea, createTable, beginOrder, leaveOrder, submitTableOrder, add, changeQuantity, resetLocalState, refreshAuthorization, invalidateSession, logout,
  }
})
