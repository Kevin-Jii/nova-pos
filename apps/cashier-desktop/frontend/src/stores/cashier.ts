import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { desktop } from '../api/desktop'
import type {
  CartItem,
  CashierDataDTO,
  MeDTO,
  MenuSnapshotV2,
  QuickSaleResultDTO,
  SaleProduct,
  SessionDTO,
  ShiftDTO,
  StoreDTO,
} from '../types/desktop'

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
  const selectedStore = ref<StoreDTO | null>(null)
  const identity = ref<MeDTO | null>(null)
  const cashierData = ref<CashierDataDTO | null>(null)
  const permissions = ref<string[]>([])
  const snapshot = ref<MenuSnapshotV2 | null>(null)
  const shift = ref<ShiftDTO | null>(null)
  const cart = ref<CartItem[]>([])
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

  async function bootstrap() {
    const current = await run(() => desktop.getSession())
    if (!current?.authenticated) return
    session.value = current
    const account = await run(() => Promise.all([desktop.getMe(), desktop.listStores(), desktop.getPermissions()]))
    if (!account) { resetLocalState(); await desktop.clearSession(); return }
    identity.value = account[0]
    stores.value = account[1]
    permissions.value = account[2]
    if (current.storeId) {
      selectedStore.value = stores.value.find((store) => store.storeId === current.storeId) ?? null
      await refreshData()
    }
  }

  async function login(input: { baseURL: string; tenantCode: string; username: string; password: string }) {
    const result = await run(async () => {
      await desktop.configure(input.baseURL)
      const nextSession = await desktop.login({
        tenantCode: input.tenantCode.trim(),
        username: input.username.trim(),
        password: input.password,
        deviceId: 'nova-cashier-desktop',
      })
      try {
        const [accountIdentity, availableStores, grants] = await Promise.all([desktop.getMe(), desktop.listStores(), desktop.getPermissions()])
        return { nextSession, accountIdentity, availableStores, grants }
      } catch (cause) {
        try { await desktop.logout() } catch { /* local Go credentials are cleared even if revoke fails */ }
        throw cause
      }
    })
    if (!result) return false
    session.value = result.nextSession
    identity.value = result.accountIdentity
    stores.value = result.availableStores
    permissions.value = result.grants
    selectedStore.value = null
    cashierData.value = null
    snapshot.value = null
    return true
  }

  async function chooseStore(store: StoreDTO) {
    const nextSession = await run(() => desktop.selectStore(store.storeId))
    if (!nextSession) return false
    session.value = { ...session.value!, ...nextSession, user: session.value!.user }
    selectedStore.value = store
    shift.value = null
    cart.value = []
    lastSale.value = null
    return refreshData()
  }

  async function refreshData() {
    const data = await run(() => desktop.loadCashierData())
    if (!data) return false
    try {
      const previousPublicationID = cashierData.value?.menu.id
      cashierData.value = data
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
      error.value = messageOf(cause)
      return false
    }
  }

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

  function add(product: SaleProduct) {
    if (!product.enabled || !product.sku) return
    const existing = cart.value.find((item) => item.product.sku?.id === product.sku?.id)
    if (existing) existing.quantity += 1
    else cart.value.push({ product, quantity: 1 })
    lastSale.value = null
  }

  function changeQuantity(skuId: string, delta: number) {
    const item = cart.value.find((entry) => entry.product.sku?.id === skuId)
    if (!item) return
    item.quantity += delta
    if (item.quantity <= 0) cart.value = cart.value.filter((entry) => entry !== item)
  }

  function resetLocalState() {
    session.value = null
    stores.value = []
    selectedStore.value = null
    identity.value = null
    cashierData.value = null
    permissions.value = []
    snapshot.value = null
    shift.value = null
    cart.value = []
    lastSale.value = null
    error.value = ''
  }

  async function invalidateSession() {
    resetLocalState()
    await desktop.clearSession()
  }

  async function logout() {
    await run(async () => { await desktop.logout(); return true })
    resetLocalState()
    return true
  }

  return {
    session, stores, selectedStore, identity, cashierData, permissions, snapshot, shift, cart, lastSale, loading, error,
    products, totalAmount, itemCount, activeDrawers, canOpenShift, canCheckout, bootstrap, login, chooseStore, refreshData, openShift,
    checkout, add, changeQuantity, resetLocalState, invalidateSession, logout,
  }
})
