import { computed, inject, onMounted, provide, reactive, ref, watch } from 'vue'
import { useMenu, type AppView } from './useMenu'
import { usePermission } from './usePermission'
import { useCashierStore } from '../stores/cashier'
import { parseYuan } from '../lib/money'

const appShellKey = 'nova-app-shell'

const knownViewSet = new Set(['pos', 'orders', 'users', 'roles', 'departments', 'dictionaries', 'restaurants', 'settings', 'shifts', 'tables', 'catalog', 'menus', 'printers', 'pay-config', 'audit-logs'])

/** 读取上次停留的视图，刷新页面后回到原菜单；无记录或视图已下线时回到收银台。 */
function initialView(): AppView {
  try {
    const stored = localStorage.getItem('nova-pos:active-view')
    if (stored && knownViewSet.has(stored)) return stored as AppView
  } catch { /* 存储不可用时忽略 */ }
  return 'pos'
}

/** 创建应用壳状态，包含登录、选店、导航和收银台流程。 */
function createAppShell() {
  const cashier = useCashierStore()
  const { canAccessView, firstAccessibleView, menus, menuNameOf, pageTitleOf } = useMenu()
  const { hasPermission } = usePermission()
  const showLogin = ref(true)
  const ready = ref(false)
  const selectedStoreId = ref('')
  const activeCategory = ref('all')
  const query = ref('')
  const showShift = ref(false)
  const showHandover = ref(false)
  const handoverNotice = ref('')
  const drawerId = ref('')
  const openingFloat = ref('0.00')
  const shiftNote = ref('')
  const received = ref('')
  const orderNote = ref('')
  const activeView = ref<AppView>(initialView())

  const isPlatform = computed(() => cashier.isPlatform)
  const canHandover = computed(() => !isPlatform.value && Boolean(cashier.shift) && hasPermission('shift.close'))
  const accountContextLabel = computed(() => {
    if (isPlatform.value) return '平台管理员'
    return cashier.selectedStore?.name || '未选择门店'
  })
  const upcomingMenuName = computed(() => menuNameOf(activeView.value) || '该功能')
  const pageTitleOverride = ref('')
  const pageTitle = computed(() => {
    const override = pageTitleOverride.value.trim()
    if (override) return override
    return pageTitleOf(activeView.value) || (isPlatform.value ? '平台管理' : '组织管理')
  })
  const knownViews = knownViewSet
  const toolbarMenus = computed(() => (menus.value || []).filter((item) => item.route !== 'pos' && item.code !== 'menu.pos'))
  const needsStore = computed(() => !isPlatform.value && !cashier.selectedStore && (activeView.value === 'pos' || !canAccessView(activeView.value)))
  const showAdmin = computed(() => activeView.value !== 'pos' && canAccessView(activeView.value))
  const tenantReady = computed(() => !isPlatform.value || Boolean(cashier.selectedTenant))
  const tenantDisabled = computed(() => Boolean(isPlatform.value && cashier.selectedTenant && cashier.selectedTenant.status !== 1))
  const tenantLabel = computed(() => cashier.selectedTenant ? `${cashier.selectedTenant.name}（${cashier.selectedTenant.code}）` : '')

  /** 在无法进入当前视图时回退到一个可访问的视图。 */
  function fallbackView(): AppView {
    return firstAccessibleView(isPlatform.value ? 'restaurants' : 'pos')
  }
  /** 判断视图标识是否为应用已知视图。 */
  function isKnownView(view: AppView) {
    return knownViews.has(view)
  }
  /** 菜单变化后重新计算当前可访问视图。 */
  async function onMenusChanged() {
    await cashier.refreshAuthorization()
    if (!canAccessView(activeView.value)) activeView.value = fallbackView()
  }
  const categories = computed(() => cashier.snapshot?.categories ?? [])
  const filteredProducts = computed(() => cashier.products.filter((product) => {
    const categoryMatch = activeCategory.value === 'all' || product.categoryId === activeCategory.value
    const term = query.value.trim().toLocaleLowerCase()
    return categoryMatch && (!term || `${product.name} ${product.code} ${product.sku?.code ?? ''}`.toLocaleLowerCase().includes(term))
  }))
  const selectedStore = computed(() => cashier.stores.find((store) => store.storeId === selectedStoreId.value))
  const receivedCents = computed(() => parseYuan(received.value))
  const tableDue = computed(() => {
    if (cashier.cart.length) return cashier.quotedTotal ?? 0
    if (cashier.placedOrder) return cashier.placedOrder.totalAmount
    if (cashier.recalled) return cashier.recalled.totalAmount
    return cashier.orderingTable?.openSession?.activeOrderTotal ?? 0
  })
  const discountAmount = computed(() => cashier.cart.length && cashier.quoteReady ? cashier.quote?.discountAmount ?? 0 : 0)
  const canPlace = computed(() => Boolean(cashier.orderingTable && !cashier.openOrderId && !cashier.recalled && cashier.canPlaceOrder && cashier.cart.length && cashier.quoteReady && !cashier.quoting && !cashier.loading))
  const canHold = computed(() => {
    if (cashier.loading) return false
    if (cashier.recalled && !cashier.cart.length) return cashier.canHoldOrder && (cashier.placedOrder?.status ?? 'draft') === 'draft'
    if (cashier.recalled || cashier.placedOrder || cashier.orderingTable?.openSession?.activeOrderId) return false
    const counter = cashier.saleChannel === 'takeaway' || cashier.saleChannel === 'quick_sale'
    return Boolean(cashier.canHoldOrder && cashier.cart.length && cashier.quoteReady && !cashier.quoting && (cashier.orderingTable?.openSession || counter))
  })
  const canPay = computed(() => {
    const counter = cashier.saleChannel === 'takeaway' || cashier.saleChannel === 'quick_sale'
    const openStatus = cashier.placedOrder?.status
    const payable = !openStatus || ['draft', 'confirmed', 'preparing', 'ready'].includes(openStatus)
    const hasTicket = (!cashier.cart.length && (cashier.recalled || cashier.placedOrder || cashier.orderingTable?.openSession?.activeOrderId)) || (cashier.cart.length && !cashier.openOrderId)
    return Boolean(
      cashier.shift && cashier.canCheckout && payable && tableDue.value > 0 && receivedCents.value !== null && receivedCents.value >= tableDue.value && !cashier.loading && !cashier.quoting
        && (!cashier.cart.length || cashier.quoteReady)
        && (cashier.orderingTable || counter || cashier.recalled || cashier.placedOrder)
        && hasTicket
        && !(cashier.cart.length && cashier.openOrderId),
    )
  })

  /** 根据显示名生成头像缩写。 */
  function initials(name?: string) {
    const text = name?.trim() || 'POS'
    return text.slice(0, 2).toUpperCase()
  }
  /** 清空当前界面错误提示。 */
  function clearError() { cashier.error = '' }

  /** 登录成功后加载会话并进入后续选店或工作台流程。 */
  function onLoginCompleted() {
    showLogin.value = false
    if (cashier.isPlatform) activeView.value = fallbackView()
  }
  /** 提交所选门店并进入收银台。 */
  async function submitStore() {
    if (!selectedStore.value) return
    const ok = await cashier.chooseStore(selectedStore.value)
    if (ok && activeView.value === 'pos') prepareShift()
  }
  /** 为开班准备钱箱和备用金等表单数据。 */
  function prepareShift() {
    const drawers = cashier.activeDrawers
    drawerId.value = drawers.find((drawer) => drawer.isDefault)?.id ?? drawers[0]?.id ?? ''
    showShift.value = !cashier.shift
  }
  /** 提交开班信息并开启当前班次。 */
  async function submitShift() {
    const amount = parseYuan(openingFloat.value)
    if (amount === null || !drawerId.value) return
    if (await cashier.openShift({ drawerId: drawerId.value, openingFloatAmount: amount, note: shiftNote.value })) {
      showShift.value = false
      shiftNote.value = ''
    }
  }
  /** 收取当前桌台、外带、快速收银或已取回的小票。 */
  async function submitPayment() {
    if (!canPay.value || receivedCents.value === null) return
    const paid = cashier.orderingTable
      ? await cashier.submitTableOrder(true, receivedCents.value, orderNote.value)
      : (cashier.recalled || cashier.placedOrder)
        ? await cashier.payRecalled(receivedCents.value)
        : await cashier.checkout(receivedCents.value, orderNote.value)
    if (paid) {
      received.value = ''
      orderNote.value = ''
    }
  }
  /** 挂起当前购物车，或把已取回的小票重新挂起。 */
  async function holdTicket() {
    if (!canHold.value) return
    if (await cashier.holdTicket(orderNote.value)) orderNote.value = ''
  }
  /** 提交当前桌台订单。 */
  async function submitTableOrder() {
    if (!canPlace.value) return
    if (await cashier.submitTableOrder(false, 0, orderNote.value)) orderNote.value = ''
  }
  /** 刷新当前工作台所依赖的数据。 */
  async function refresh() {
    if (await cashier.refreshData()) prepareShift()
  }
  /** 班次变化后刷新相关界面数据。 */
  async function onShiftChanged() {
    if (cashier.selectedStore) await cashier.refreshData()
  }
  /** 打开交班对话框。 */
  function openHandover() {
    if (!canHandover.value) return
    handoverNotice.value = ''
    showHandover.value = true
  }
  /** 交班完成后刷新班次和收银台状态。 */
  async function onHandoverCompleted(message: string) {
    showHandover.value = false
    handoverNotice.value = message
    if (cashier.selectedStore) await cashier.refreshData()
  }
  /** 门店设置变更后刷新相关数据。 */
  async function onStoreSettingsChanged() {
    if (await cashier.refreshData()) {
      const drawers = cashier.activeDrawers
      drawerId.value = drawers.find((drawer) => drawer.isDefault)?.id ?? drawers[0]?.id ?? drawerId.value
    }
  }
  /** 商品目录变更后刷新菜单数据。 */
  async function onCatalogChanged() {
    if (cashier.selectedStore) await cashier.refreshData()
  }
  /** 覆盖顶栏当前页标题；传入空字符串则恢复为该视图的默认标题。 */
  function setPageTitle(title = '') {
    pageTitleOverride.value = title.trim()
  }
  /** 切换到指定视图。 */
  function navigate(view: AppView) {
    if (!canAccessView(view)) return
    activeView.value = view
  }
  /** 租户列表变化后刷新平台工作台。 */
  async function onTenantsChanged() {
    await cashier.loadTenants(cashier.selectedTenant?.id)
  }
  /** 切换当前管理的租户。 */
  async function changeTenant(tenantId: string) {
    await cashier.selectTenant(tenantId)
  }
  /** 会话失效时清理状态并回到登录。 */
  async function handleSessionInvalidated() {
    activeView.value = 'pos'
    await cashier.invalidateSession()
  }
  /** 返回门店选择界面。 */
  async function backToStores() {
    cashier.selectedStore = null
    cashier.cashierData = null
    cashier.snapshot = null
    cashier.shift = null
    cashier.cart = []
    selectedStoreId.value = ''
  }

  watch(tableDue, (amount) => {
    if (amount > 0 && (!received.value || receivedCents.value === null || receivedCents.value < amount)) received.value = (amount / 100).toFixed(2)
    if (amount <= 0 && !cashier.cart.length) received.value = ''
  })
  watch([() => cashier.cart.length, () => cashier.recalled], () => {
    if (!cashier.cart.length && !cashier.recalled) received.value = ''
  })
  watch(activeView, (view) => {
    pageTitleOverride.value = ''
    try { localStorage.setItem('nova-pos:active-view', view) } catch { /* 存储不可用时忽略 */ }
  })
  watch([() => cashier.menus, () => cashier.permissions, isPlatform], () => {
    if (!canAccessView(activeView.value)) activeView.value = fallbackView()
  })
  watch(() => cashier.session?.authenticated, (authenticated, wasAuthenticated) => {
    if (wasAuthenticated && !authenticated) showLogin.value = true
  })
  onMounted(async () => {
    try {
      await cashier.bootstrap()
      if (cashier.session?.authenticated) {
        showLogin.value = false
        if (!canAccessView(activeView.value)) activeView.value = fallbackView()
      }
    } finally {
      ready.value = true
    }
  })

  return reactive({
    showLogin,
    ready,
    selectedStoreId,
    activeCategory,
    query,
    showShift,
    showHandover,
    handoverNotice,
    drawerId,
    openingFloat,
    shiftNote,
    received,
    orderNote,
    activeView,
    menus,
    isPlatform,
    canHandover,
    accountContextLabel,
    upcomingMenuName,
    pageTitle,
    setPageTitle,
    toolbarMenus,
    needsStore,
    showAdmin,
    tenantReady,
    tenantDisabled,
    tenantLabel,
    categories,
    filteredProducts,
    receivedCents,
    tableDue,
    discountAmount,
    canPlace,
    canHold,
    canPay,
    isKnownView,
    onMenusChanged,
    initials,
    clearError,
    onLoginCompleted,
    submitStore,
    prepareShift,
    submitShift,
    submitPayment,
    holdTicket,
    submitTableOrder,
    refresh,
    onShiftChanged,
    openHandover,
    onHandoverCompleted,
    onStoreSettingsChanged,
    onCatalogChanged,
    navigate,
    onTenantsChanged,
    changeTenant,
    handleSessionInvalidated,
    backToStores,
  })
}

export type AppShell = ReturnType<typeof createAppShell>

/** 向子组件提供应用壳上下文。 */
export function provideAppShell() {
  const shell = createAppShell()
  provide(appShellKey, shell)
  return shell
}

/** 获取当前应用壳上下文。 */
export function useAppShell() {
  const shell = inject<AppShell>(appShellKey)
  if (!shell) throw new Error('useAppShell 需要在应用根组件里先调用 provideAppShell')
  return shell
}
