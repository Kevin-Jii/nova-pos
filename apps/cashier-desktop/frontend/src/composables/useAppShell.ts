import { computed, inject, onMounted, provide, reactive, ref, watch } from 'vue'
import { useMenu, type AppView } from './useMenu'
import { usePermission } from './usePermission'
import { useCashierStore } from '../stores/cashier'
import { parseYuan } from '../lib/money'

const appShellKey = 'nova-app-shell'

function createAppShell() {
  const cashier = useCashierStore()
  const { canAccessView, firstAccessibleView, menus, menuNameOf } = useMenu()
  const { hasPermission } = usePermission()
  const showLogin = ref(true)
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
  const activeView = ref<AppView>('pos')

  const isPlatform = computed(() => cashier.isPlatform)
  const canHandover = computed(() => !isPlatform.value && Boolean(cashier.shift) && hasPermission('shift.close'))
  const accountContextLabel = computed(() => {
    if (isPlatform.value) return '平台管理员'
    return cashier.selectedStore?.name || '未选择门店'
  })
  const upcomingMenuName = computed(() => menuNameOf(activeView.value) || '该功能')
  const knownViews = new Set(['pos', 'users', 'roles', 'departments', 'restaurants', 'settings', 'shifts', 'tables', 'catalog', 'menus'])
  const toolbarMenus = computed(() => (menus.value || []).filter((item) => item.route !== 'pos' && item.code !== 'menu.pos'))
  const needsStore = computed(() => !isPlatform.value && !cashier.selectedStore && (activeView.value === 'pos' || !canAccessView(activeView.value)))
  const showAdmin = computed(() => activeView.value !== 'pos' && canAccessView(activeView.value))
  const tenantReady = computed(() => !isPlatform.value || Boolean(cashier.selectedTenant))
  const tenantDisabled = computed(() => Boolean(isPlatform.value && cashier.selectedTenant && cashier.selectedTenant.status !== 1))
  const tenantLabel = computed(() => cashier.selectedTenant ? `${cashier.selectedTenant.name}（${cashier.selectedTenant.code}）` : '')

  function fallbackView(): AppView {
    return firstAccessibleView(isPlatform.value ? 'restaurants' : 'pos')
  }
  function isKnownView(view: AppView) {
    return knownViews.has(view)
  }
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
  const placedDue = computed(() => cashier.placedOrder?.id && cashier.placedOrder.id === cashier.orderingTable?.openSession?.activeOrderId
    ? cashier.placedOrder.totalAmount
    : (cashier.orderingTable?.openSession?.activeOrderTotal ?? 0))
  const tableDue = computed(() => placedDue.value + (cashier.cart.length ? cashier.totalAmount : 0))
  const discountAmount = computed(() => 0)
  const canPlace = computed(() => Boolean(cashier.orderingTable && cashier.canPlaceOrder && cashier.cart.length && !cashier.loading))
  const canPay = computed(() => Boolean(
    cashier.shift && cashier.canCheckout && tableDue.value > 0 && receivedCents.value !== null && receivedCents.value >= tableDue.value && !cashier.loading
      && (cashier.cart.length || cashier.orderingTable?.openSession?.activeOrderId),
  ))

  function initials(name?: string) {
    const text = name?.trim() || 'POS'
    return text.slice(0, 2).toUpperCase()
  }
  function clearError() { cashier.error = '' }

  function onLoginCompleted() {
    showLogin.value = false
    if (cashier.isPlatform) activeView.value = fallbackView()
  }
  async function submitStore() {
    if (!selectedStore.value) return
    const ok = await cashier.chooseStore(selectedStore.value)
    if (ok && activeView.value === 'pos') prepareShift()
  }
  function prepareShift() {
    const drawers = cashier.activeDrawers
    drawerId.value = drawers.find((drawer) => drawer.isDefault)?.id ?? drawers[0]?.id ?? ''
    showShift.value = !cashier.shift
  }
  async function submitShift() {
    const amount = parseYuan(openingFloat.value)
    if (amount === null || !drawerId.value) return
    if (await cashier.openShift({ drawerId: drawerId.value, openingFloatAmount: amount, note: shiftNote.value })) {
      showShift.value = false
      shiftNote.value = ''
    }
  }
  async function submitPayment() {
    if (!canPay.value || receivedCents.value === null || !cashier.orderingTable) return
    if (await cashier.submitTableOrder(true, receivedCents.value, orderNote.value)) {
      received.value = ''
      orderNote.value = ''
    }
  }
  async function submitTableOrder() {
    if (!canPlace.value) return
    if (await cashier.submitTableOrder(false, 0, orderNote.value)) orderNote.value = ''
  }
  async function refresh() {
    if (await cashier.refreshData()) prepareShift()
  }
  async function onShiftChanged() {
    if (cashier.selectedStore) await cashier.refreshData()
  }
  function openHandover() {
    if (!canHandover.value) return
    handoverNotice.value = ''
    showHandover.value = true
  }
  async function onHandoverCompleted(message: string) {
    showHandover.value = false
    handoverNotice.value = message
    if (cashier.selectedStore) await cashier.refreshData()
  }
  async function onStoreSettingsChanged() {
    if (await cashier.refreshData()) {
      const drawers = cashier.activeDrawers
      drawerId.value = drawers.find((drawer) => drawer.isDefault)?.id ?? drawers[0]?.id ?? drawerId.value
    }
  }
  async function onCatalogChanged() {
    if (cashier.selectedStore) await cashier.refreshData()
  }
  function navigate(view: AppView) {
    if (!canAccessView(view)) return
    activeView.value = view
  }
  async function onTenantsChanged() {
    await cashier.loadTenants(cashier.selectedTenant?.id)
  }
  async function changeTenant(tenantId: string) {
    await cashier.selectTenant(tenantId)
  }
  async function handleSessionInvalidated() {
    activeView.value = 'pos'
    await cashier.invalidateSession()
  }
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
  })
  watch([() => cashier.menus, () => cashier.permissions, isPlatform], () => {
    if (!canAccessView(activeView.value)) activeView.value = fallbackView()
  })
  watch(() => cashier.session?.authenticated, (authenticated, wasAuthenticated) => {
    if (wasAuthenticated && !authenticated) showLogin.value = true
  })
  onMounted(async () => {
    await cashier.bootstrap()
    if (cashier.session?.authenticated) {
      showLogin.value = false
      if (cashier.isPlatform) activeView.value = fallbackView()
    }
  })

  return reactive({
    showLogin,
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

export function provideAppShell() {
  const shell = createAppShell()
  provide(appShellKey, shell)
  return shell
}

export function useAppShell() {
  const shell = inject<AppShell>(appShellKey)
  if (!shell) throw new Error('useAppShell 需要在应用根组件里先调用 provideAppShell')
  return shell
}
