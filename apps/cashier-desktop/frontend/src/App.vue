<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  AlertTriangle, Armchair, ArrowRightLeft, Check, ChevronLeft, ChevronRight, CircleDollarSign, ClipboardList,
  Clock3, KeyRound, LoaderCircle, LogOut, Minus, Package, Plus, RefreshCw,
  ScrollText, Search, ShieldCheck, ShoppingCart, Store, Users, UtensilsCrossed, WalletCards, Wifi,
} from '@lucide/vue'
import AppLogo from './components/AppLogo.vue'
import AdminUsers from './components/AdminUsers.vue'
import AdminRoles from './components/AdminRoles.vue'
import AdminRestaurants from './components/AdminRestaurants.vue'
import AdminStoreSettings from './components/AdminStoreSettings.vue'
import AdminShifts from './components/AdminShifts.vue'
import AdminTables from './components/AdminTables.vue'
import AdminCatalog from './components/AdminCatalog.vue'
import ShiftHandover from './components/ShiftHandover.vue'
import CashierFloor from './components/CashierFloor.vue'
import { desktop } from './api/desktop'
import { canManageRoles, canManageStoreSettings, canManageUsers } from './lib/session'
import { useCashierStore } from './stores/cashier'
import type { StoreDTO } from './types/desktop'

const cashier = useCashierStore()
const baseURL = ref('http://127.0.0.1:8000')
const username = ref('')
const password = ref('')
const rememberCredentials = ref(false)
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
const activeView = ref<'pos' | 'users' | 'roles' | 'restaurants' | 'settings' | 'shifts' | 'tables' | 'catalog' | 'planned'>('pos')

const isPlatform = computed(() => cashier.isPlatform)
const canReadUsers = computed(() => canManageUsers(cashier.permissions, cashier.identity, cashier.session))
const canReadRoles = computed(() => canManageRoles(cashier.permissions, cashier.identity, cashier.session))
const canReadStore = computed(() => canManageStoreSettings(cashier.permissions, cashier.identity, cashier.session))
const canReadShifts = computed(() => isPlatform.value || cashier.permissions.includes('shift.read'))
const canReadTables = computed(() => !isPlatform.value && (cashier.permissions.includes('dining.read') || cashier.permissions.includes('dining.manage')))
const canReadCatalog = computed(() => !isPlatform.value && cashier.permissions.includes('catalog.read'))
const canHandover = computed(() => !isPlatform.value && Boolean(cashier.shift) && cashier.permissions.includes('shift.close'))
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
const canPlace = computed(() => Boolean(cashier.orderingTable && cashier.canPlaceOrder && cashier.cart.length && !cashier.loading))
const canPay = computed(() => Boolean(
  cashier.shift && cashier.canCheckout && tableDue.value > 0 && receivedCents.value !== null && receivedCents.value >= tableDue.value && !cashier.loading
    && (cashier.cart.length || cashier.orderingTable?.openSession?.activeOrderId),
))

function parseYuan(value: string): number | null {
  const normalized = value.trim()
  if (!/^\d+(?:\.\d{0,2})?$/.test(normalized)) return null
  const [yuan, fraction = ''] = normalized.split('.')
  const cents = Number(yuan) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}
function money(cents: number | undefined | null) {
  return `¥${((cents ?? 0) / 100).toFixed(2)}`
}
function initials(name?: string) {
  const text = name?.trim() || 'POS'
  return text.slice(0, 2).toUpperCase()
}
function clearError() { cashier.error = '' }

async function restoreLoginPreferences() {
  try {
    const saved = await desktop.loadLoginPreferences()
    if (!saved?.remember) return
    rememberCredentials.value = true
    if (saved.baseURL) baseURL.value = saved.baseURL
    if (saved.username) username.value = saved.username
    if (saved.password) password.value = saved.password
  } catch {
    rememberCredentials.value = false
  }
}

async function persistLoginPreferences() {
  try {
    if (rememberCredentials.value) {
      await desktop.saveLoginPreferences({
        remember: true,
        baseURL: baseURL.value.trim(),
        username: username.value.trim(),
        password: password.value,
      })
    } else {
      await desktop.saveLoginPreferences({ remember: false, baseURL: '', username: '', password: '' })
    }
  } catch {
    // 本地保存失败不阻断登录。
  }
}

async function onRememberChange() {
  if (!rememberCredentials.value) await persistLoginPreferences()
}

async function submitLogin() {
  if (!baseURL.value.trim() || !username.value.trim() || !password.value) return
  const ok = await cashier.login({
    baseURL: baseURL.value.trim(), username: username.value, password: password.value,
  })
  if (ok) {
    await persistLoginPreferences()
    if (!rememberCredentials.value) password.value = ''
    if (cashier.isPlatform) activeView.value = 'restaurants'
  }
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
function navigate(view: 'pos' | 'users' | 'roles' | 'restaurants' | 'settings' | 'shifts' | 'tables' | 'catalog' | 'planned') {
  if (view === 'pos' && isPlatform.value) return
  if (view === 'restaurants' && !isPlatform.value) return
  if (view === 'users' && !canReadUsers.value) return
  if (view === 'roles' && !canReadRoles.value) return
  if (view === 'settings' && !canReadStore.value) return
  if (view === 'shifts' && !canReadShifts.value) return
  if (view === 'tables' && !canReadTables.value) return
  if (view === 'catalog' && !canReadCatalog.value) return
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
watch([canReadUsers, canReadRoles, canReadStore, canReadShifts, canReadTables, canReadCatalog, isPlatform], () => {
  if (isPlatform.value) {
    if (activeView.value !== 'restaurants' && activeView.value !== 'users' && activeView.value !== 'roles' && activeView.value !== 'shifts') activeView.value = 'restaurants'
    return
  }
  if (activeView.value === 'restaurants' || (activeView.value === 'users' && !canReadUsers.value) || (activeView.value === 'roles' && !canReadRoles.value) || (activeView.value === 'settings' && !canReadStore.value) || (activeView.value === 'shifts' && !canReadShifts.value) || (activeView.value === 'tables' && !canReadTables.value) || (activeView.value === 'catalog' && !canReadCatalog.value)) activeView.value = 'pos'
})
onMounted(async () => {
  await restoreLoginPreferences()
  await cashier.bootstrap()
})
</script>

<template>
  <div class="app-shell">
    <div v-if="cashier.loading" class="loading-bar" />

    <section v-if="!cashier.session?.authenticated" class="auth-page">
      <div class="brand-panel">
        <div class="brand-mark"><AppLogo :size="32" label="Nova POS" /></div>
        <div class="eyebrow">NOVA RETAIL</div>
        <h1>专注每一次<br><span>快速结账</span></h1>
        <p>连接 Nova 云端服务，读取门店已发布菜单并完成真实现金收款。</p>
        <div class="online-pill"><Wifi :size="15" /> 在线模式</div>
      </div>
      <form class="auth-card" @submit.prevent="submitLogin">
        <div class="eyebrow">账号登录</div>
        <h2>进入工作台</h2>
        <p class="muted">请输入账号密码。收银员进入桌台，点击已开台的桌后结账；平台管理员进入员工管理。</p>
        <label>API 地址<input v-model="baseURL" type="url" required autocomplete="url" placeholder="http://127.0.0.1:8000"></label>
        <label>用户名<input v-model="username" required autocomplete="username" placeholder="请输入用户名"></label>
        <label>密码<input v-model="password" type="password" required autocomplete="current-password" placeholder="请输入密码"></label>
        <label class="remember-row"><input type="checkbox" v-model="rememberCredentials" @change="onRememberChange"><span>记住账号密码</span></label>
        <div v-if="cashier.error" class="error-box"><AlertTriangle :size="17" />{{ cashier.error }}</div>
        <button class="primary-button" :disabled="cashier.loading">
          <LoaderCircle v-if="cashier.loading" class="spin" :size="18" />
          <span>{{ cashier.loading ? '正在连接…' : '登录并连接' }}</span><ChevronRight v-if="!cashier.loading" :size="18" />
        </button>
      </form>
    </section>

    <section v-else-if="!isPlatform && !cashier.selectedStore && activeView !== 'users' && activeView !== 'roles'" class="store-page">
      <header class="simple-header"><div class="logo"><AppLogo :size="21" /><strong>Nova POS</strong></div><nav class="workspace-nav"><button v-if="canReadTables" :class="{active: activeView==='tables'}" @click="navigate('tables')"><Armchair :size="16"/>桌台</button><button v-if="canReadCatalog" :class="{active: activeView==='catalog'}" @click="navigate('catalog')"><Package :size="16"/>商品</button><button v-if="canReadUsers" @click="navigate('users')"><Users :size="16"/>员工管理</button><button v-if="canReadRoles" @click="navigate('roles')"><KeyRound :size="16"/>角色权限</button><button v-if="canReadShifts" @click="navigate('shifts')"><Clock3 :size="16"/>班次</button><button v-if="canReadStore" @click="navigate('settings')"><Store :size="16"/>门店设置</button></nav><button class="text-button" @click="cashier.logout"><LogOut :size="16" />退出登录</button></header>
      <main class="store-card">
        <div class="icon-disc"><Store :size="28" /></div>
        <div class="eyebrow">门店上下文</div><h2>选择本次收银门店</h2>
        <p class="muted">登录账号：{{ cashier.session.user.displayName || cashier.session.user.username }}</p>
        <label>可用门店
          <select v-model="selectedStoreId"><option value="" disabled>请选择门店</option><option v-for="store in cashier.stores" :key="store.storeId" :value="store.storeId">{{ store.name }} · {{ store.code }}</option></select>
        </label>
        <div v-if="!cashier.stores.length" class="empty-note">当前账号没有可用门店。</div>
        <div v-if="cashier.error" class="error-box"><AlertTriangle :size="17" />{{ cashier.error }}</div>
        <button class="primary-button" :disabled="!selectedStoreId || cashier.loading" @click="submitStore">{{ activeView === 'tables' ? '进入桌台维护' : activeView === 'catalog' ? '进入商品维护' : '进入门店' }}<ChevronRight :size="18" /></button>
      </main>
    </section>

    <section v-else-if="isPlatform || (activeView === 'users' && canReadUsers) || (activeView === 'roles' && canReadRoles) || (activeView === 'settings' && canReadStore) || (activeView === 'shifts' && canReadShifts) || (activeView === 'tables' && canReadTables) || (activeView === 'catalog' && canReadCatalog)" class="admin-shell">
      <aside class="app-sidebar"><button v-if="!isPlatform" class="logo logo-link" type="button" @click="navigate('pos')"><AppLogo :size="21"/><div><strong>Nova POS</strong><small>返回桌台</small></div></button><div v-else class="logo"><AppLogo :size="21"/><div><strong>Nova POS</strong><small>后台工作台</small></div></div><nav><button v-if="isPlatform" :class="{active: activeView==='restaurants'}" @click="navigate('restaurants')"><UtensilsCrossed :size="18"/><span>餐厅管理</span></button><button v-if="canReadUsers" :class="{active: activeView==='users'}" @click="navigate('users')"><Users :size="18"/><span>员工管理</span></button><button disabled><ClipboardList :size="18"/><span>订单</span><small>待建设</small></button><button v-if="canReadTables" :class="{active: activeView==='tables'}" @click="navigate('tables')"><Armchair :size="18"/><span>桌台</span></button><button v-else disabled><Armchair :size="18"/><span>桌台</span><small>{{ isPlatform ? '平台账号不可用' : '需要桌台权限' }}</small></button><button v-if="canReadCatalog" :class="{active: activeView==='catalog'}" @click="navigate('catalog')"><Package :size="18"/><span>商品</span></button><button v-else disabled><Package :size="18"/><span>商品</span><small>{{ isPlatform ? '平台账号不可用' : '需要商品权限' }}</small></button><button v-if="canReadRoles" :class="{active: activeView==='roles'}" @click="navigate('roles')"><KeyRound :size="18"/><span>角色</span></button><button v-if="canReadShifts" :class="{active: activeView==='shifts'}" @click="navigate('shifts')"><Clock3 :size="18"/><span>班次</span></button><button v-else disabled><Clock3 :size="18"/><span>班次</span><small>待建设</small></button><button v-if="!isPlatform && canReadStore" :class="{active: activeView==='settings'}" @click="navigate('settings')"><Store :size="18"/><span>门店</span></button><button disabled><ScrollText :size="18"/><span>操作日志</span><small>待建设</small></button></nav><div class="sidebar-user"><span>{{ initials(cashier.session?.user.displayName) }}</span><div><strong>{{ cashier.session?.user.displayName || cashier.session?.user.username }}</strong><small>{{ cashier.permissions.length }} 项权限</small></div><button title="退出登录" @click="cashier.logout"><LogOut :size="17"/></button></div></aside>
      <main class="admin-main"><header class="admin-topbar"><strong>{{ isPlatform ? '平台管理' : '组织管理' }}</strong><label v-if="isPlatform && activeView !== 'restaurants'" class="tenant-picker">管理租户<select :value="cashier.selectedTenant?.id || ''" :disabled="cashier.loading" @change="changeTenant(($event.target as HTMLSelectElement).value)"><option value="" disabled>请选择租户</option><option v-for="tenant in cashier.tenants" :key="tenant.id" :value="tenant.id">{{ tenant.name }} · {{ tenant.code }}<template v-if="tenant.status!==1"> · 已停用</template></option></select></label><span class="online-pill compact"><Wifi :size="14"/>云端在线</span></header><AdminRestaurants v-if="activeView==='restaurants' && isPlatform" @tenants-changed="onTenantsChanged" @session-invalidated="handleSessionInvalidated"/><AdminUsers v-else-if="activeView==='users' && canReadUsers" :permissions="cashier.permissions" :current-user-id="cashier.session!.user.id" :tenant-ready="!isPlatform || Boolean(cashier.selectedTenant)" :tenant-disabled="Boolean(isPlatform && cashier.selectedTenant && cashier.selectedTenant.status!==1)" :tenant-name="cashier.selectedTenant ? `${cashier.selectedTenant.name}（${cashier.selectedTenant.code}）` : ''" @session-invalidated="handleSessionInvalidated"/><AdminRoles v-else-if="activeView==='roles' && canReadRoles" :permissions="cashier.permissions" :data-scope="cashier.identity?.dataScope || ''" :current-user-id="cashier.session!.user.id" :tenant-ready="!isPlatform || Boolean(cashier.selectedTenant)" :tenant-disabled="Boolean(isPlatform && cashier.selectedTenant && cashier.selectedTenant.status!==1)" :tenant-name="cashier.selectedTenant ? `${cashier.selectedTenant.name}（${cashier.selectedTenant.code}）` : ''" @session-invalidated="handleSessionInvalidated"/><AdminStoreSettings v-else-if="activeView==='settings' && canReadStore" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}` : ''" @store-updated="onStoreSettingsChanged" @drawers-changed="onStoreSettingsChanged"/><AdminShifts v-else-if="activeView==='shifts' && canReadShifts" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''" :is-platform="isPlatform" :store-ready="!isPlatform && Boolean(cashier.selectedStore)" :current-shift-id="cashier.shift?.id || ''" @shift-changed="onShiftChanged"/><AdminTables v-else-if="activeView==='tables' && canReadTables" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''"/><AdminCatalog v-else-if="activeView==='catalog' && canReadCatalog" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''" @catalog-changed="onCatalogChanged"/></main>
    </section>

    <section v-else class="pos-page">
      <header class="pos-header">
        <div class="header-left"><div class="logo"><AppLogo :size="21" /><div><strong>Nova POS</strong><small>{{ cashier.selectedStore?.name }} · {{ cashier.selectedStore?.code }}</small></div></div><nav class="workspace-nav"><button v-if="canReadTables" :class="{active: activeView==='tables'}" @click="navigate('tables')"><Armchair :size="16"/>桌台</button><button v-if="canReadCatalog" :class="{active: activeView==='catalog'}" @click="navigate('catalog')"><Package :size="16"/>商品</button><button v-if="canReadUsers" @click="navigate('users')"><Users :size="16"/>员工管理</button><button v-if="canReadRoles" @click="navigate('roles')"><KeyRound :size="16"/>角色权限</button><button v-if="canReadShifts" @click="navigate('shifts')"><Clock3 :size="16"/>班次</button><button v-if="canReadStore" @click="navigate('settings')"><Store :size="16"/>门店设置</button></nav></div>
        <div class="header-actions">
          <span class="online-pill compact"><Wifi :size="14" />在线模式</span>
          <button class="icon-button" title="刷新收银数据" :disabled="cashier.loading" @click="refresh"><RefreshCw :class="{ spin: cashier.loading }" :size="18" /></button>
          <button v-if="canHandover" class="handover-button" title="结束班次或交班给同事" :disabled="cashier.loading" @click="openHandover"><ArrowRightLeft :size="16" />交接班</button>
          <button class="user-chip"><span>{{ initials(cashier.cashierData?.me.displayName) }}</span><div><strong>{{ cashier.cashierData?.me.displayName || cashier.cashierData?.me.username }}</strong><small>{{ cashier.cashierData?.permissions.length ?? 0 }} 项权限</small></div></button>
          <button class="icon-button" title="退出" @click="cashier.logout"><LogOut :size="18" /></button>
        </div>
      </header>

      <div v-if="cashier.error" class="global-error"><AlertTriangle :size="17" /><span>{{ cashier.error }}</span><button @click="clearError">关闭</button></div>
      <div class="pos-body" :class="{ 'floor-only': !cashier.orderingTable }">
        <CashierFloor v-if="!cashier.orderingTable" @shift="prepareShift" />
        <main v-else class="catalog">
          <div class="catalog-title"><div><div class="eyebrow">{{ cashier.orderingTable.openSession?.serviceMode === 'takeaway' ? '打包' : '堂食' }} · {{ cashier.orderingTable.openSession?.guestCount }} 人</div><h1>{{ cashier.orderingTable.code }} {{ cashier.orderingTable.name }}</h1></div><div class="floor-actions"><button class="secondary-button floor-manage" @click="cashier.leaveOrder()"><ChevronLeft :size="16" />返回桌台</button><button v-if="!cashier.shift" class="shift-warning" @click="prepareShift"><AlertTriangle :size="16" />尚未开班</button><span v-else class="shift-ok"><ShieldCheck :size="16" />班次 {{ cashier.shift.shiftNo }}</span></div></div>
          <div class="catalog-tools"><div class="search-box"><Search :size="18" /><input v-model="query" placeholder="搜索商品、商品编码或 SKU"></div></div>
          <div class="category-tabs"><button :class="{ active: activeCategory === 'all' }" @click="activeCategory = 'all'">全部</button><button v-for="category in categories" :key="category.id" :class="{ active: activeCategory === category.id }" @click="activeCategory = category.id">{{ category.name }}</button></div>
          <div v-if="filteredProducts.length" class="product-grid">
            <button v-for="product in filteredProducts" :key="product.id" class="product-card" :class="{ disabled: !product.enabled }" :disabled="!product.enabled" :title="product.unavailableReason" @click="cashier.add(product)">
              <div class="product-top"><span class="product-code">{{ product.code }}</span><Plus v-if="product.enabled" :size="17" /></div>
              <div><small>{{ product.categoryName }}</small><h3>{{ product.name }}</h3><p v-if="product.enabled">{{ product.sku?.name }}</p><p v-else class="disabled-reason">{{ product.unavailableReason }}</p></div>
              <strong>{{ product.sku ? money(product.sku.finalPriceAmount) : '不可售' }}</strong>
            </button>
          </div>
          <div v-else class="catalog-empty"><Search :size="28" /><strong>{{ cashier.cashierData?.menu.id ? '没有匹配的商品' : '门店尚未发布菜单' }}</strong><span>{{ cashier.cashierData?.menu.id ? '请尝试其他关键词或分类。' : '这张桌还没有可售商品。请先在后台发布菜单后再刷新。' }}</span></div>
        </main>

        <aside v-if="cashier.orderingTable" class="cart-panel">
          <div class="cart-header"><div><span class="eyebrow">{{ cashier.orderingTable.openSession?.serviceMode === 'takeaway' ? '打包' : '堂食' }}</span><h2>{{ cashier.orderingTable.code }} 收银台</h2></div><span class="count-badge">{{ (cashier.placedOrder?.items.length ?? 0) + cashier.itemCount }} 件</span></div>
          <div class="cart-items">
            <div class="cart-section">已下单</div>
            <div v-if="!cashier.placedOrder?.items.length" class="cart-note">这桌还没有下单</div>
            <div v-for="item in cashier.placedOrder?.items ?? []" :key="item.id" class="cart-item placed">
              <div class="item-info"><strong>{{ item.productName }}</strong><span>{{ item.skuName }}<template v-if="item.note"> · {{ item.note }}</template></span></div>
              <b>× {{ item.quantity }}</b>
              <strong>{{ money(item.amount) }}</strong>
            </div>
            <div class="cart-section">本次加菜</div>
            <div v-if="!cashier.cart.length" class="cart-note">从左侧选择商品，或直接结账</div>
            <div v-for="item in cashier.cart" :key="item.product.sku!.id" class="cart-item">
              <div class="item-info"><strong>{{ item.product.name }}</strong><span>{{ item.product.sku?.name }} · {{ money(item.product.sku?.finalPriceAmount) }}</span></div>
              <div class="quantity"><button @click="cashier.changeQuantity(item.product.sku!.id, -1)"><Minus :size="14" /></button><b>{{ item.quantity }}</b><button @click="cashier.changeQuantity(item.product.sku!.id, 1)"><Plus :size="14" /></button></div>
              <strong>{{ money((item.product.sku?.finalPriceAmount ?? 0) * item.quantity) }}</strong>
            </div>
          </div>
          <div class="checkout-box">
            <label class="note-field">订单备注<input v-model="orderNote" maxlength="200" placeholder="可选"></label>
            <div class="total-row"><span>应收合计</span><strong>{{ money(tableDue) }}</strong></div>
            <label class="money-field"><span>现金实收（元）</span><div><span>¥</span><input v-model="received" inputmode="decimal" placeholder="0.00"></div></label>
            <div v-if="received && receivedCents === null" class="field-error">请输入最多两位小数的有效金额</div>
            <div v-else-if="receivedCents !== null && receivedCents >= tableDue && tableDue" class="change-row"><span>预计找零</span><strong>{{ money(receivedCents - tableDue) }}</strong></div>
            <button class="secondary-button" :disabled="!canPlace" @click="submitTableOrder">确认下单</button>
            <button v-if="!cashier.shift" class="primary-button warning" :disabled="!cashier.canOpenShift" @click="prepareShift"><WalletCards :size="18" />{{ cashier.canOpenShift ? '先开班再收款' : '无开班权限' }}</button>
            <button v-else class="primary-button pay" :disabled="!canPay" @click="submitPayment"><CircleDollarSign :size="19" />{{ cashier.canCheckout ? '结账' : '无结账权限' }}</button>
          </div>
        </aside>
      </div>
    </section>

    <div v-if="handoverNotice && cashier.selectedStore && cashier.shift === null" class="handover-banner">{{ handoverNotice }}</div>
    <ShiftHandover :open="showHandover" :shift="cashier.shift" @close="showHandover = false" @completed="onHandoverCompleted" />

    <div v-if="showShift && cashier.selectedStore" class="modal-backdrop">
      <form class="modal" @submit.prevent="submitShift">
        <button class="modal-close" type="button" @click="showShift = false">×</button>
        <div class="icon-disc"><WalletCards :size="25" /></div><div class="eyebrow">开启班次</div><h2>开班准备</h2><p class="muted">选择钱箱并确认备用金后才能完成收款。</p>
        <label>钱箱<select v-model="drawerId" required><option value="" disabled>请选择钱箱</option><option v-for="drawer in cashier.activeDrawers" :key="drawer.id" :value="drawer.id">{{ drawer.name }} · {{ drawer.code }}</option></select></label>
        <label>备用金（元）<input v-model="openingFloat" inputmode="decimal" required placeholder="0.00"></label>
        <label>开班备注<input v-model="shiftNote" maxlength="200" placeholder="可选"></label>
        <div v-if="!cashier.canOpenShift" class="error-box"><AlertTriangle :size="17" />当前账号缺少开班权限（shift.open）。</div>
        <div v-else-if="!cashier.activeDrawers.length" class="error-box"><AlertTriangle :size="17" />门店没有可用的钱箱，无法开班。</div>
        <div class="modal-actions"><button type="button" class="secondary-button" @click="backToStores"><ChevronLeft :size="16" />返回选店</button><button class="primary-button" :disabled="!cashier.canOpenShift || !drawerId || parseYuan(openingFloat) === null || cashier.loading">确认开班</button></div>
      </form>
    </div>

    <div v-if="cashier.lastSale" class="modal-backdrop">
      <div class="modal success-modal">
        <div class="success-icon"><Check :size="29" /></div><div class="eyebrow">收款完成</div><h2>收款成功</h2>
        <p class="muted">订单 {{ cashier.lastSale.order.id }}</p>
        <div class="receipt"><div><span>订单金额</span><strong>{{ money(cashier.lastSale.order.totalAmount) }}</strong></div><div><span>现金实收</span><strong>{{ money(cashier.lastSale.payment.receivedAmount) }}</strong></div><div class="change"><span>找零</span><strong>{{ money(cashier.lastSale.payment.changeAmount) }}</strong></div></div>
        <button class="primary-button" @click="cashier.lastSale = null">开始下一单</button>
      </div>
    </div>
  </div>
</template>
