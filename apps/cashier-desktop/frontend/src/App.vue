<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  AlertTriangle, Armchair, ChevronLeft, ChevronRight, CircleDollarSign, ClipboardList,
  Clock3, KeyRound, LoaderCircle, LogOut, Minus, Package, Plus, QrCode, RefreshCw,
  ScrollText, Search, ShieldCheck, ShoppingCart, Store, Users, WalletCards, Wifi,
} from 'lucide-vue-next'
import AdminUsers from './components/AdminUsers.vue'
import { useCashierStore } from './stores/cashier'
import type { StoreDTO } from './types/desktop'

const cashier = useCashierStore()
const baseURL = ref('http://127.0.0.1:8000')
const tenantCode = ref('')
const username = ref('')
const password = ref('')
const selectedStoreId = ref('')
const activeCategory = ref('all')
const query = ref('')
const showShift = ref(false)
const drawerId = ref('')
const openingFloat = ref('0.00')
const shiftNote = ref('')
const received = ref('')
const orderNote = ref('')
const activeView = ref<'pos' | 'users' | 'planned'>('pos')

const canReadUsers = computed(() => cashier.permissions.includes('user.read') && cashier.identity?.dataScope === 'tenant')
const categories = computed(() => cashier.snapshot?.categories ?? [])
const filteredProducts = computed(() => cashier.products.filter((product) => {
  const categoryMatch = activeCategory.value === 'all' || product.categoryId === activeCategory.value
  const term = query.value.trim().toLocaleLowerCase()
  return categoryMatch && (!term || `${product.name} ${product.code} ${product.sku?.code ?? ''}`.toLocaleLowerCase().includes(term))
}))
const selectedStore = computed(() => cashier.stores.find((store) => store.storeId === selectedStoreId.value))
const receivedCents = computed(() => parseYuan(received.value))
const canPay = computed(() => Boolean(
  cashier.shift && cashier.canCheckout && cashier.cart.length && receivedCents.value !== null && receivedCents.value >= cashier.totalAmount && !cashier.loading,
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

async function submitLogin() {
  if (!baseURL.value.trim() || !tenantCode.value.trim() || !username.value.trim() || !password.value) return
  const ok = await cashier.login({
    baseURL: baseURL.value.trim(), tenantCode: tenantCode.value, username: username.value, password: password.value,
  })
  if (ok) password.value = ''
}
async function submitStore() {
  if (!selectedStore.value) return
  const ok = await cashier.chooseStore(selectedStore.value)
  if (ok) prepareShift()
}
function prepareShift() {
  drawerId.value = cashier.activeDrawers[0]?.id ?? ''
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
  if (!canPay.value || receivedCents.value === null) return
  if (await cashier.checkout(receivedCents.value, orderNote.value)) {
    received.value = ''
    orderNote.value = ''
  }
}
async function refresh() {
  if (await cashier.refreshData()) prepareShift()
}
function navigate(view: 'pos' | 'users' | 'planned') {
  if (view === 'users' && !canReadUsers.value) return
  activeView.value = view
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

watch(() => cashier.totalAmount, (amount) => {
  if (amount > 0 && (!received.value || receivedCents.value === null || receivedCents.value < amount)) received.value = (amount / 100).toFixed(2)
})
watch(canReadUsers, (allowed) => {
  if (!allowed && activeView.value === 'users') activeView.value = 'pos'
})
onMounted(() => cashier.bootstrap())
</script>

<template>
  <div class="app-shell">
    <div v-if="cashier.loading" class="loading-bar" />

    <section v-if="!cashier.session?.authenticated" class="auth-page">
      <div class="brand-panel">
        <div class="brand-mark"><Store :size="30" /></div>
        <div class="eyebrow">NOVA RETAIL</div>
        <h1>专注每一次<br><span>快速结账</span></h1>
        <p>连接 Nova 云端服务，读取门店已发布菜单并完成真实现金收款。</p>
        <div class="online-pill"><Wifi :size="15" /> 在线模式</div>
      </div>
      <form class="auth-card" @submit.prevent="submitLogin">
        <div class="eyebrow">收银员登录</div>
        <h2>进入收银工作台</h2>
        <p class="muted">请使用所属租户的账号登录。</p>
        <label>API 地址<input v-model="baseURL" type="url" required autocomplete="url" placeholder="http://127.0.0.1:8000"></label>
        <label>租户代码<input v-model="tenantCode" required autocomplete="organization" placeholder="请输入租户代码"></label>
        <label>用户名<input v-model="username" required autocomplete="username" placeholder="请输入用户名"></label>
        <label>密码<input v-model="password" type="password" required autocomplete="current-password" placeholder="请输入密码"></label>
        <div v-if="cashier.error" class="error-box"><AlertTriangle :size="17" />{{ cashier.error }}</div>
        <button class="primary-button" :disabled="cashier.loading">
          <LoaderCircle v-if="cashier.loading" class="spin" :size="18" />
          <span>{{ cashier.loading ? '正在连接…' : '登录并连接' }}</span><ChevronRight v-if="!cashier.loading" :size="18" />
        </button>
      </form>
    </section>

    <section v-else-if="!cashier.selectedStore && activeView !== 'users'" class="store-page">
      <header class="simple-header"><div class="logo"><Store :size="21" /><strong>Nova POS</strong></div><nav class="workspace-nav"><button class="active"><ShoppingCart :size="16"/>收银台</button><button v-if="canReadUsers" @click="navigate('users')"><Users :size="16"/>员工管理</button></nav><button class="text-button" @click="cashier.logout"><LogOut :size="16" />退出登录</button></header>
      <main class="store-card">
        <div class="icon-disc"><Store :size="28" /></div>
        <div class="eyebrow">门店上下文</div><h2>选择本次收银门店</h2>
        <p class="muted">登录账号：{{ cashier.session.user.displayName || cashier.session.user.username }}</p>
        <label>可用门店
          <select v-model="selectedStoreId"><option value="" disabled>请选择门店</option><option v-for="store in cashier.stores" :key="store.storeId" :value="store.storeId">{{ store.name }} · {{ store.code }}</option></select>
        </label>
        <div v-if="!cashier.stores.length" class="empty-note">当前账号没有可用门店。</div>
        <div v-if="cashier.error" class="error-box"><AlertTriangle :size="17" />{{ cashier.error }}</div>
        <button class="primary-button" :disabled="!selectedStoreId || cashier.loading" @click="submitStore">进入收银台<ChevronRight :size="18" /></button>
      </main>
    </section>

    <section v-else-if="activeView === 'users' && canReadUsers" class="admin-shell">
      <aside class="app-sidebar"><div class="logo"><Store :size="21"/><div><strong>Nova POS</strong><small>后台工作台</small></div></div><nav><button @click="navigate('pos')"><ShoppingCart :size="18"/><span>收银台</span></button><button class="active"><Users :size="18"/><span>员工管理</span></button><button disabled><ClipboardList :size="18"/><span>订单</span><small>待建设</small></button><button disabled><Armchair :size="18"/><span>桌台</span><small>待建设</small></button><button disabled><QrCode :size="18"/><span>桌码</span><small>待建设</small></button><button disabled><Package :size="18"/><span>商品</span><small>待建设</small></button><button disabled><KeyRound :size="18"/><span>角色</span><small>待建设</small></button><button disabled><Clock3 :size="18"/><span>班次</span><small>待建设</small></button><button disabled><Store :size="18"/><span>门店</span><small>待建设</small></button><button disabled><ScrollText :size="18"/><span>操作日志</span><small>待建设</small></button></nav><div class="sidebar-user"><span>{{ initials(cashier.session?.user.displayName) }}</span><div><strong>{{ cashier.session?.user.displayName || cashier.session?.user.username }}</strong><small>{{ cashier.permissions.length }} 项权限</small></div><button title="退出登录" @click="cashier.logout"><LogOut :size="17"/></button></div></aside>
      <main class="admin-main"><header class="admin-topbar"><div><strong>组织管理</strong><span>安全地管理账号与访问范围</span></div><span class="online-pill compact"><Wifi :size="14"/>云端在线</span></header><AdminUsers :permissions="cashier.permissions" :current-user-id="cashier.session!.user.id" @session-invalidated="handleSessionInvalidated"/></main>
    </section>

    <section v-else class="pos-page">
      <header class="pos-header">
        <div class="header-left"><div class="logo"><Store :size="21" /><div><strong>Nova POS</strong><small>{{ cashier.selectedStore?.name }} · {{ cashier.selectedStore?.code }}</small></div></div><nav class="workspace-nav"><button class="active"><ShoppingCart :size="16"/>收银台</button><button v-if="canReadUsers" @click="navigate('users')"><Users :size="16"/>员工管理</button></nav></div>
        <div class="header-actions">
          <span class="online-pill compact"><Wifi :size="14" />在线模式</span>
          <button class="icon-button" title="刷新收银数据" :disabled="cashier.loading" @click="refresh"><RefreshCw :class="{ spin: cashier.loading }" :size="18" /></button>
          <button class="user-chip"><span>{{ initials(cashier.cashierData?.me.displayName) }}</span><div><strong>{{ cashier.cashierData?.me.displayName || cashier.cashierData?.me.username }}</strong><small>{{ cashier.cashierData?.permissions.length ?? 0 }} 项权限</small></div></button>
          <button class="icon-button" title="退出" @click="cashier.logout"><LogOut :size="18" /></button>
        </div>
      </header>

      <div v-if="cashier.error" class="global-error"><AlertTriangle :size="17" /><span>{{ cashier.error }}</span><button @click="clearError">关闭</button></div>
      <div class="pos-body">
        <main class="catalog">
          <div class="catalog-title"><div><div class="eyebrow">已发布菜单 V{{ cashier.cashierData?.menu.version }}</div><h1>快速收银</h1></div><button v-if="!cashier.shift" class="shift-warning" @click="prepareShift"><AlertTriangle :size="16" />尚未开班</button><span v-else class="shift-ok"><ShieldCheck :size="16" />班次 {{ cashier.shift.shiftNo }}</span></div>
          <div class="catalog-tools"><div class="search-box"><Search :size="18" /><input v-model="query" placeholder="搜索商品、商品编码或 SKU"></div></div>
          <div class="category-tabs"><button :class="{ active: activeCategory === 'all' }" @click="activeCategory = 'all'">全部</button><button v-for="category in categories" :key="category.id" :class="{ active: activeCategory === category.id }" @click="activeCategory = category.id">{{ category.name }}</button></div>
          <div v-if="filteredProducts.length" class="product-grid">
            <button v-for="product in filteredProducts" :key="product.id" class="product-card" :class="{ disabled: !product.enabled }" :disabled="!product.enabled" :title="product.unavailableReason" @click="cashier.add(product)">
              <div class="product-top"><span class="product-code">{{ product.code }}</span><Plus v-if="product.enabled" :size="17" /></div>
              <div><small>{{ product.categoryName }}</small><h3>{{ product.name }}</h3><p v-if="product.enabled">{{ product.sku?.name }}</p><p v-else class="disabled-reason">{{ product.unavailableReason }}</p></div>
              <strong>{{ product.sku ? money(product.sku.finalPriceAmount) : '不可售' }}</strong>
            </button>
          </div>
          <div v-else class="catalog-empty"><Search :size="28" /><strong>没有匹配的商品</strong><span>请尝试其他关键词或分类。</span></div>
        </main>

        <aside class="cart-panel">
          <div class="cart-header"><div><span class="eyebrow">CURRENT SALE</span><h2>当前订单</h2></div><span class="count-badge">{{ cashier.itemCount }} 件</span></div>
          <div class="cart-items">
            <div v-if="!cashier.cart.length" class="cart-empty"><div><ShoppingCart :size="30" /></div><strong>购物车为空</strong><span>从左侧选择可售商品</span></div>
            <div v-for="item in cashier.cart" :key="item.product.sku!.id" class="cart-item">
              <div class="item-info"><strong>{{ item.product.name }}</strong><span>{{ item.product.sku?.name }} · {{ money(item.product.sku?.finalPriceAmount) }}</span></div>
              <div class="quantity"><button @click="cashier.changeQuantity(item.product.sku!.id, -1)"><Minus :size="14" /></button><b>{{ item.quantity }}</b><button @click="cashier.changeQuantity(item.product.sku!.id, 1)"><Plus :size="14" /></button></div>
              <strong>{{ money((item.product.sku?.finalPriceAmount ?? 0) * item.quantity) }}</strong>
            </div>
          </div>
          <div class="checkout-box">
            <label class="note-field">订单备注<input v-model="orderNote" maxlength="200" placeholder="可选"></label>
            <div class="total-row"><span>应收合计</span><strong>{{ money(cashier.totalAmount) }}</strong></div>
            <label class="money-field"><span>现金实收（元）</span><div><span>¥</span><input v-model="received" inputmode="decimal" placeholder="0.00"></div></label>
            <div v-if="received && receivedCents === null" class="field-error">请输入最多两位小数的有效金额</div>
            <div v-else-if="receivedCents !== null && receivedCents >= cashier.totalAmount && cashier.totalAmount" class="change-row"><span>预计找零</span><strong>{{ money(receivedCents - cashier.totalAmount) }}</strong></div>
            <button v-if="!cashier.shift" class="primary-button warning" :disabled="!cashier.canOpenShift" @click="prepareShift"><WalletCards :size="18" />{{ cashier.canOpenShift ? '先开班' : '无开班权限' }}</button>
            <button v-else class="primary-button pay" :disabled="!canPay" @click="submitPayment"><CircleDollarSign :size="19" />{{ cashier.canCheckout ? '确认现金收款' : '无收款权限' }}</button>
          </div>
        </aside>
      </div>
    </section>

    <div v-if="showShift && cashier.selectedStore" class="modal-backdrop">
      <form class="modal" @submit.prevent="submitShift">
        <button class="modal-close" type="button" @click="showShift = false">×</button>
        <div class="icon-disc"><WalletCards :size="25" /></div><div class="eyebrow">OPEN SHIFT</div><h2>开班准备</h2><p class="muted">选择钱箱并确认备用金后才能完成收款。</p>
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
        <div class="success-icon">✓</div><div class="eyebrow">PAYMENT COMPLETED</div><h2>收款成功</h2>
        <p class="muted">订单 {{ cashier.lastSale.order.id }}</p>
        <div class="receipt"><div><span>订单金额</span><strong>{{ money(cashier.lastSale.order.totalAmount) }}</strong></div><div><span>现金实收</span><strong>{{ money(cashier.lastSale.payment.receivedAmount) }}</strong></div><div class="change"><span>找零</span><strong>{{ money(cashier.lastSale.payment.changeAmount) }}</strong></div></div>
        <button class="primary-button" @click="cashier.lastSale = null">开始下一单</button>
      </div>
    </div>
  </div>
</template>
