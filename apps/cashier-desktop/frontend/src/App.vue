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
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Separator } from '@/components/ui/separator'
import { DsStatusTag } from '@/design-system/components'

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
const discountAmount = computed(() => 0)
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
  <div class="app-shell ds-root bg-background text-fg font-sans">
    <div v-if="cashier.loading" class="loading-bar" />

    <section v-if="!cashier.session?.authenticated" class="grid min-h-full grid-cols-1 lg:grid-cols-[minmax(0,1.1fr)_minmax(420px,0.9fr)]">
      <div class="flex flex-col justify-center border-r border-border bg-surface-secondary px-[8vw] py-16">
        <div class="mb-8 flex h-16 w-16 items-center justify-center rounded-ds-lg border border-brand-100 bg-primary-subtle text-primary shadow-card">
          <AppLogo :size="32" label="Nova POS" />
        </div>
        <p class="text-xs font-semibold uppercase tracking-[0.16em] text-fg-muted">Nova Retail</p>
        <h1 class="mt-3 mb-5 text-[clamp(36px,4.6vw,64px)] font-semibold leading-[1.08] tracking-tight text-fg">
          专注每一次<br><span class="text-primary">快速结账</span>
        </h1>
        <p class="mb-8 max-w-xl text-body leading-7 text-fg-secondary">连接 Nova 云端服务，读取门店已发布菜单并完成真实现金收款。</p>
        <Badge variant="secondary" class="w-max gap-2 bg-success-subtle text-success">
          <Wifi :size="15" /> 在线模式
        </Badge>
      </div>
      <form class="m-auto w-[min(430px,86%)]" @submit.prevent="submitLogin">
        <Card class="border-border shadow-card rounded-ds-lg">
          <CardHeader>
            <CardTitle class="text-2xl tracking-tight">进入工作台</CardTitle>
            <CardDescription>请输入账号密码。收银员进入桌台；平台管理员进入组织管理。</CardDescription>
          </CardHeader>
          <CardContent class="flex flex-col gap-4">
            <div class="grid gap-2">
              <Label for="login-base-url">API 地址</Label>
              <Input id="login-base-url" v-model="baseURL" type="url" required autocomplete="url" placeholder="http://127.0.0.1:8000" />
            </div>
            <div class="grid gap-2">
              <Label for="login-username">用户名</Label>
              <Input id="login-username" v-model="username" required autocomplete="username" placeholder="请输入用户名" />
            </div>
            <div class="grid gap-2">
              <Label for="login-password">密码</Label>
              <Input id="login-password" v-model="password" type="password" required autocomplete="current-password" placeholder="请输入密码" />
            </div>
            <label class="flex items-center gap-2 text-sm text-fg-secondary">
              <Checkbox :checked="rememberCredentials" @update:checked="(v: boolean | 'indeterminate') => { rememberCredentials = v === true; onRememberChange() }" />
              <span>记住账号密码</span>
            </label>
            <Alert v-if="cashier.error" variant="destructive">
              <AlertTriangle :size="16" />
              <AlertDescription>{{ cashier.error }}</AlertDescription>
            </Alert>
            <Button type="submit" class="mt-2 h-12 w-full" :disabled="cashier.loading">
              <LoaderCircle v-if="cashier.loading" class="animate-spin" :size="18" />
              <span>{{ cashier.loading ? '正在连接…' : '登录并连接' }}</span>
              <ChevronRight v-if="!cashier.loading" :size="18" />
            </Button>
          </CardContent>
        </Card>
      </form>
    </section>

    <section v-else-if="!isPlatform && !cashier.selectedStore && activeView !== 'users' && activeView !== 'roles'" class="flex min-h-full flex-col">
      <header class="flex h-[70px] shrink-0 items-center justify-between gap-4 border-b border-border bg-surface px-6">
        <div class="flex items-center gap-2.5">
          <AppLogo :size="21" />
          <strong class="text-base text-fg">Nova POS</strong>
        </div>
        <nav class="flex min-w-0 flex-wrap items-center gap-1">
          <Button v-if="canReadTables" variant="ghost" size="sm" :class="activeView==='tables' && 'bg-primary-subtle text-primary'" @click="navigate('tables')"><Armchair :size="16"/>桌台</Button>
          <Button v-if="canReadCatalog" variant="ghost" size="sm" :class="activeView==='catalog' && 'bg-primary-subtle text-primary'" @click="navigate('catalog')"><Package :size="16"/>商品</Button>
          <Button v-if="canReadUsers" variant="ghost" size="sm" @click="navigate('users')"><Users :size="16"/>员工</Button>
          <Button v-if="canReadRoles" variant="ghost" size="sm" @click="navigate('roles')"><KeyRound :size="16"/>角色</Button>
          <Button v-if="canReadShifts" variant="ghost" size="sm" @click="navigate('shifts')"><Clock3 :size="16"/>班次</Button>
          <Button v-if="canReadStore" variant="ghost" size="sm" @click="navigate('settings')"><Store :size="16"/>门店</Button>
        </nav>
        <Button variant="ghost" size="sm" @click="cashier.logout"><LogOut :size="16" />退出</Button>
      </header>
      <main class="flex flex-1 items-center justify-center p-8">
        <Card class="w-[min(430px,92%)] rounded-ds-xl border-border shadow-dropdown">
          <CardHeader>
            <div class="mb-2 flex h-12 w-12 items-center justify-center rounded-ds-md bg-primary-subtle text-primary">
              <Store :size="24" />
            </div>
            <CardTitle>选择本次收银门店</CardTitle>
            <CardDescription>登录账号：{{ cashier.session.user.displayName || cashier.session.user.username }}</CardDescription>
          </CardHeader>
          <CardContent class="flex flex-col gap-4">
            <div class="grid gap-2">
              <Label>可用门店</Label>
              <Select v-model="selectedStoreId">
                <SelectTrigger class="w-full">
                  <SelectValue placeholder="请选择门店" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="store in cashier.stores" :key="store.storeId" :value="store.storeId">{{ store.name }} · {{ store.code }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <p v-if="!cashier.stores.length" class="text-sm text-fg-muted">当前账号没有可用门店。</p>
            <Alert v-if="cashier.error" variant="destructive">
              <AlertTriangle :size="16" />
              <AlertDescription>{{ cashier.error }}</AlertDescription>
            </Alert>
            <Button class="h-11 w-full" :disabled="!selectedStoreId || cashier.loading" @click="submitStore">
              {{ activeView === 'tables' ? '进入桌台维护' : activeView === 'catalog' ? '进入商品维护' : '进入门店' }}
              <ChevronRight :size="18" />
            </Button>
          </CardContent>
        </Card>
      </main>
    </section>

    <section v-else-if="isPlatform || (activeView === 'users' && canReadUsers) || (activeView === 'roles' && canReadRoles) || (activeView === 'settings' && canReadStore) || (activeView === 'shifts' && canReadShifts) || (activeView === 'tables' && canReadTables) || (activeView === 'catalog' && canReadCatalog)" class="flex min-h-full">
      <aside class="flex w-[220px] shrink-0 flex-col border-r border-border bg-surface">
        <button v-if="!isPlatform" type="button" class="flex items-center gap-2.5 border-0 bg-transparent px-5 py-5 text-left text-fg" @click="navigate('pos')">
          <AppLogo :size="21"/>
          <strong class="text-[15px]">Nova POS</strong>
        </button>
        <div v-else class="flex items-center gap-2.5 px-5 py-5 text-fg">
          <AppLogo :size="21"/>
          <strong class="text-[15px]">Nova POS</strong>
        </div>
        <nav class="flex flex-1 flex-col gap-0.5 px-3">
          <Button v-if="isPlatform" variant="ghost" class="h-10 justify-start gap-2" :class="activeView==='restaurants' && 'bg-primary-subtle text-primary'" @click="navigate('restaurants')"><UtensilsCrossed :size="18"/><span>餐厅</span></Button>
          <Button v-if="canReadUsers" variant="ghost" class="h-10 justify-start gap-2" :class="activeView==='users' && 'bg-primary-subtle text-primary'" @click="navigate('users')"><Users :size="18"/><span>员工</span></Button>
          <Button disabled variant="ghost" class="h-10 justify-start gap-2 text-fg-placeholder"><ClipboardList :size="18"/><span>订单</span></Button>
          <Button v-if="canReadTables" variant="ghost" class="h-10 justify-start gap-2" :class="activeView==='tables' && 'bg-primary-subtle text-primary'" @click="navigate('tables')"><Armchair :size="18"/><span>桌台</span></Button>
          <Button v-else disabled variant="ghost" class="h-10 justify-start gap-2 text-fg-placeholder"><Armchair :size="18"/><span>桌台</span></Button>
          <Button v-if="canReadCatalog" variant="ghost" class="h-10 justify-start gap-2" :class="activeView==='catalog' && 'bg-primary-subtle text-primary'" @click="navigate('catalog')"><Package :size="18"/><span>商品</span></Button>
          <Button v-else disabled variant="ghost" class="h-10 justify-start gap-2 text-fg-placeholder"><Package :size="18"/><span>商品</span></Button>
          <Button v-if="canReadRoles" variant="ghost" class="h-10 justify-start gap-2" :class="activeView==='roles' && 'bg-primary-subtle text-primary'" @click="navigate('roles')"><KeyRound :size="18"/><span>角色</span></Button>
          <Button v-if="canReadShifts" variant="ghost" class="h-10 justify-start gap-2" :class="activeView==='shifts' && 'bg-primary-subtle text-primary'" @click="navigate('shifts')"><Clock3 :size="18"/><span>班次</span></Button>
          <Button v-else disabled variant="ghost" class="h-10 justify-start gap-2 text-fg-placeholder"><Clock3 :size="18"/><span>班次</span></Button>
          <Button v-if="!isPlatform && canReadStore" variant="ghost" class="h-10 justify-start gap-2" :class="activeView==='settings' && 'bg-primary-subtle text-primary'" @click="navigate('settings')"><Store :size="18"/><span>门店</span></Button>
          <Button disabled variant="ghost" class="h-10 justify-start gap-2 text-fg-placeholder"><ScrollText :size="18"/><span>日志</span></Button>
        </nav>
        <div class="mt-auto flex items-center gap-2.5 border-t border-border px-4 py-4">
          <span class="grid h-9 w-9 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-xs font-bold text-primary">{{ initials(cashier.session?.user.displayName) }}</span>
          <div class="min-w-0 flex-1">
            <strong class="block truncate text-xs text-fg">{{ cashier.session?.user.displayName || cashier.session?.user.username }}</strong>
            <small class="text-[10px] text-fg-muted">{{ cashier.permissions.length }} 项权限</small>
          </div>
          <Button variant="ghost" size="icon" class="h-8 w-8 shrink-0" title="退出登录" @click="cashier.logout"><LogOut :size="16"/></Button>
        </div>
      </aside>
      <main class="flex min-w-0 flex-1 flex-col bg-background">
        <header class="flex h-[70px] shrink-0 items-center justify-between gap-4 border-b border-border bg-surface px-6">
          <strong class="text-base text-fg">{{ isPlatform ? '平台管理' : '组织管理' }}</strong>
          <div class="flex items-center gap-3">
            <div v-if="isPlatform && activeView !== 'restaurants'" class="flex items-center gap-2">
              <Label class="text-xs text-fg-muted">管理租户</Label>
              <Select :model-value="cashier.selectedTenant?.id || undefined" :disabled="cashier.loading" @update:model-value="(v) => changeTenant(String(v ?? ''))">
                <SelectTrigger class="h-9 w-[220px]">
                  <SelectValue placeholder="请选择租户" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="tenant in cashier.tenants" :key="tenant.id" :value="tenant.id">
                    {{ tenant.name }} · {{ tenant.code }}{{ tenant.status!==1 ? ' · 已停用' : '' }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>
            <Badge variant="secondary" class="gap-1.5 bg-success-subtle text-success"><Wifi :size="14"/>云端在线</Badge>
          </div>
        </header>
        <div class="min-h-0 flex-1 overflow-auto">
          <AdminRestaurants v-if="activeView==='restaurants' && isPlatform" @tenants-changed="onTenantsChanged" @session-invalidated="handleSessionInvalidated"/>
          <AdminUsers v-else-if="activeView==='users' && canReadUsers" :permissions="cashier.permissions" :current-user-id="cashier.session!.user.id" :tenant-ready="!isPlatform || Boolean(cashier.selectedTenant)" :tenant-disabled="Boolean(isPlatform && cashier.selectedTenant && cashier.selectedTenant.status!==1)" :tenant-name="cashier.selectedTenant ? `${cashier.selectedTenant.name}（${cashier.selectedTenant.code}）` : ''" @session-invalidated="handleSessionInvalidated"/>
          <AdminRoles v-else-if="activeView==='roles' && canReadRoles" :permissions="cashier.permissions" :data-scope="cashier.identity?.dataScope || ''" :current-user-id="cashier.session!.user.id" :tenant-ready="!isPlatform || Boolean(cashier.selectedTenant)" :tenant-disabled="Boolean(isPlatform && cashier.selectedTenant && cashier.selectedTenant.status!==1)" :tenant-name="cashier.selectedTenant ? `${cashier.selectedTenant.name}（${cashier.selectedTenant.code}）` : ''" @session-invalidated="handleSessionInvalidated"/>
          <AdminStoreSettings v-else-if="activeView==='settings' && canReadStore" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}` : ''" @store-updated="onStoreSettingsChanged" @drawers-changed="onStoreSettingsChanged"/>
          <AdminShifts v-else-if="activeView==='shifts' && canReadShifts" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''" :is-platform="isPlatform" :store-ready="!isPlatform && Boolean(cashier.selectedStore)" :current-shift-id="cashier.shift?.id || ''" @shift-changed="onShiftChanged"/>
          <AdminTables v-else-if="activeView==='tables' && canReadTables" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''"/>
          <AdminCatalog v-else-if="activeView==='catalog' && canReadCatalog" :permissions="cashier.permissions" :store-name="cashier.selectedStore ? `${cashier.selectedStore.name}（${cashier.selectedStore.code}）` : ''" @catalog-changed="onCatalogChanged"/>
        </div>
      </main>
    </section>

    <section v-else class="flex h-full min-h-0 flex-col">
      <header class="flex h-[70px] shrink-0 flex-wrap items-center justify-between gap-3 border-b border-border bg-surface px-5">
        <div class="flex min-w-0 flex-1 flex-wrap items-center gap-3">
          <div class="flex items-center gap-2.5">
            <AppLogo :size="21" />
            <div>
              <strong class="block text-sm text-fg">Nova POS</strong>
              <small class="text-[11px] text-fg-muted">{{ cashier.selectedStore?.name }}</small>
            </div>
          </div>
          <nav class="flex flex-wrap items-center gap-1">
            <Button v-if="canReadTables" variant="ghost" size="sm" :class="activeView==='tables' && 'bg-primary-subtle text-primary'" @click="navigate('tables')"><Armchair :size="16"/>桌台</Button>
            <Button v-if="canReadCatalog" variant="ghost" size="sm" :class="activeView==='catalog' && 'bg-primary-subtle text-primary'" @click="navigate('catalog')"><Package :size="16"/>商品</Button>
            <Button v-if="canReadUsers" variant="ghost" size="sm" @click="navigate('users')"><Users :size="16"/>员工</Button>
            <Button v-if="canReadRoles" variant="ghost" size="sm" @click="navigate('roles')"><KeyRound :size="16"/>角色</Button>
            <Button v-if="canReadShifts" variant="ghost" size="sm" @click="navigate('shifts')"><Clock3 :size="16"/>班次</Button>
            <Button v-if="canReadStore" variant="ghost" size="sm" @click="navigate('settings')"><Store :size="16"/>门店</Button>
          </nav>
        </div>
        <div class="flex items-center gap-2">
          <Badge variant="secondary" class="gap-1.5 bg-success-subtle text-success"><Wifi :size="14" />在线</Badge>
          <Button variant="outline" size="icon" class="h-9 w-9" title="刷新收银数据" :disabled="cashier.loading" @click="refresh">
            <RefreshCw :class="{ 'animate-spin': cashier.loading }" :size="16" />
          </Button>
          <Button v-if="canHandover" variant="outline" size="sm" :disabled="cashier.loading" @click="openHandover">
            <ArrowRightLeft :size="16" />交接班
          </Button>
          <div class="ml-1 flex items-center gap-2 border-l border-border pl-3">
            <span class="grid h-8 w-8 place-items-center rounded-ds-md bg-primary-subtle text-[11px] font-bold text-primary">{{ initials(cashier.cashierData?.me.displayName) }}</span>
            <div class="hidden leading-tight sm:block">
              <strong class="block text-xs text-fg">{{ cashier.cashierData?.me.displayName || cashier.cashierData?.me.username }}</strong>
              <small class="text-[10px] text-fg-muted">{{ cashier.cashierData?.permissions.length ?? 0 }} 项权限</small>
            </div>
          </div>
          <Button variant="ghost" size="icon" class="h-9 w-9" title="退出" @click="cashier.logout"><LogOut :size="16" /></Button>
        </div>
      </header>

      <div v-if="cashier.error" class="flex min-h-10 shrink-0 items-center gap-2 border-b border-danger/20 bg-danger-subtle px-5 text-sm text-danger">
        <AlertTriangle :size="16" />
        <span class="flex-1">{{ cashier.error }}</span>
        <Button variant="ghost" size="sm" class="text-danger" @click="clearError">关闭</Button>
      </div>

      <div class="grid min-h-0 flex-1" :class="cashier.orderingTable ? 'grid-cols-[minmax(0,1fr)_390px]' : 'grid-cols-1'">
        <CashierFloor v-if="!cashier.orderingTable" @shift="prepareShift" />
        <main v-else class="min-w-0 overflow-auto p-6">
          <div class="flex items-center justify-between gap-4">
            <div>
              <h1 class="m-0 text-2xl font-semibold tracking-tight text-fg">{{ cashier.orderingTable.code }} {{ cashier.orderingTable.name }}</h1>
              <p class="mt-1 text-sm text-fg-muted">{{ cashier.orderingTable.openSession?.serviceMode === 'takeaway' ? '打包' : '堂食' }} · {{ cashier.orderingTable.openSession?.guestCount }} 人</p>
            </div>
            <div class="flex items-center gap-2">
              <Button variant="outline" size="sm" @click="cashier.leaveOrder()"><ChevronLeft :size="16" />返回桌台</Button>
              <Button v-if="!cashier.shift" variant="outline" size="sm" class="border-warning/40 bg-warning-subtle text-warning" @click="prepareShift">
                <AlertTriangle :size="16" />尚未开班
              </Button>
              <DsStatusTag v-else tone="success"><ShieldCheck :size="14" />班次 {{ cashier.shift.shiftNo }}</DsStatusTag>
            </div>
          </div>
          <div class="relative mt-5 max-w-xl">
            <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
            <Input v-model="query" class="pl-9" placeholder="搜索商品、商品编码或 SKU" />
          </div>
          <div class="mt-4 flex gap-2 overflow-auto pb-1">
            <Button size="sm" :variant="activeCategory === 'all' ? 'default' : 'outline'" @click="activeCategory = 'all'">全部</Button>
            <Button v-for="category in categories" :key="category.id" size="sm" :variant="activeCategory === category.id ? 'default' : 'outline'" @click="activeCategory = category.id">{{ category.name }}</Button>
          </div>
          <div v-if="filteredProducts.length" class="mt-5 grid grid-cols-[repeat(auto-fill,minmax(180px,1fr))] gap-3">
            <button
              v-for="product in filteredProducts"
              :key="product.id"
              type="button"
              class="flex flex-col gap-3 rounded-ds-lg border border-border bg-surface p-4 text-left shadow-card transition-colors hover:border-primary hover:bg-primary-subtle disabled:cursor-not-allowed disabled:opacity-50"
              :disabled="!product.enabled"
              :title="product.unavailableReason"
              @click="cashier.add(product)"
            >
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-fg-muted">{{ product.code }}</span>
                <Plus v-if="product.enabled" :size="16" class="text-primary" />
              </div>
              <div>
                <small class="text-xs text-fg-muted">{{ product.categoryName }}</small>
                <h3 class="m-0 mt-0.5 text-sm font-semibold text-fg">{{ product.name }}</h3>
                <p class="m-0 mt-1 text-xs text-fg-secondary">{{ product.enabled ? product.sku?.name : product.unavailableReason }}</p>
              </div>
              <strong class="mt-auto text-base text-fg">{{ product.sku ? money(product.sku.finalPriceAmount) : '不可售' }}</strong>
            </button>
          </div>
          <div v-else class="mt-16 flex flex-col items-center gap-2 text-center text-fg-muted">
            <Search :size="28" class="text-fg-placeholder" />
            <strong class="text-fg">{{ cashier.cashierData?.menu.id ? '没有匹配的商品' : '门店尚未发布菜单' }}</strong>
            <span class="text-sm">{{ cashier.cashierData?.menu.id ? '请尝试其他关键词或分类。' : '这张桌还没有可售商品。请先在后台发布菜单后再刷新。' }}</span>
          </div>
        </main>

        <aside v-if="cashier.orderingTable" class="flex min-h-0 flex-col border-l border-border bg-surface">
          <div class="flex items-center justify-between border-b border-border px-5 py-4">
            <div>
              <h2 class="m-0 text-lg font-semibold text-fg">{{ cashier.orderingTable.code }} 收银台</h2>
              <p class="m-0 mt-0.5 text-xs text-fg-muted">{{ cashier.orderingTable.openSession?.serviceMode === 'takeaway' ? '打包' : '堂食' }}</p>
            </div>
            <Badge variant="secondary">{{ (cashier.placedOrder?.items.length ?? 0) + cashier.itemCount }} 件</Badge>
          </div>
          <div class="min-h-0 flex-1 overflow-auto px-5 py-3">
            <p class="mb-2 text-xs font-semibold uppercase tracking-wide text-fg-muted">已下单</p>
            <p v-if="!cashier.placedOrder?.items.length" class="mb-4 text-sm text-fg-muted">这桌还没有下单</p>
            <div v-for="item in cashier.placedOrder?.items ?? []" :key="item.id" class="mb-3 flex items-start justify-between gap-3">
              <div class="min-w-0">
                <strong class="block text-sm text-fg">{{ item.productName }}</strong>
                <span class="text-xs text-fg-muted">{{ item.skuName }}<template v-if="item.note"> · {{ item.note }}</template></span>
              </div>
              <b class="shrink-0 text-xs text-fg-secondary">× {{ item.quantity }}</b>
              <strong class="shrink-0 text-sm tabular-nums text-fg">{{ money(item.amount) }}</strong>
            </div>
            <Separator class="my-3" />
            <p class="mb-2 text-xs font-semibold uppercase tracking-wide text-fg-muted">本次加菜</p>
            <p v-if="!cashier.cart.length" class="text-sm text-fg-muted">从左侧选择商品，或直接结账</p>
            <div v-for="item in cashier.cart" :key="item.product.sku!.id" class="mb-3 flex items-start justify-between gap-3">
              <div class="min-w-0">
                <strong class="block text-sm text-fg">{{ item.product.name }}</strong>
                <span class="text-xs text-fg-muted">{{ item.product.sku?.name }} · {{ money(item.product.sku?.finalPriceAmount) }}</span>
              </div>
              <div class="flex shrink-0 items-center gap-1">
                <Button variant="outline" size="icon" class="h-7 w-7" @click="cashier.changeQuantity(item.product.sku!.id, -1)"><Minus :size="14" /></Button>
                <b class="w-5 text-center text-sm">{{ item.quantity }}</b>
                <Button variant="outline" size="icon" class="h-7 w-7" @click="cashier.changeQuantity(item.product.sku!.id, 1)"><Plus :size="14" /></Button>
              </div>
              <strong class="shrink-0 text-sm tabular-nums text-fg">{{ money((item.product.sku?.finalPriceAmount ?? 0) * item.quantity) }}</strong>
            </div>
          </div>
          <div class="border-t border-border bg-surface-secondary p-5">
            <div class="mb-4 grid gap-2">
              <Label for="order-note">订单备注</Label>
              <Input id="order-note" v-model="orderNote" maxlength="200" placeholder="可选" />
            </div>
            <div class="flex items-end justify-between gap-3">
              <span class="text-sm text-fg-secondary">应收合计</span>
              <strong class="text-amount text-fg tabular-nums">{{ money(tableDue) }}</strong>
            </div>
            <div class="mt-2 flex items-end justify-between gap-3">
              <span class="text-sm text-fg-secondary">优惠金额</span>
              <strong class="ds-amount-discount">{{ money(discountAmount) }}</strong>
            </div>
            <div class="mt-3 flex items-center justify-between gap-3">
              <span class="text-sm text-fg-secondary">支付方式</span>
              <Badge class="bg-primary-subtle text-primary">现金</Badge>
            </div>
            <div class="mt-4 grid gap-2">
              <Label for="received-amount">现金实收（元）</Label>
              <div class="relative">
                <span class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-muted">¥</span>
                <Input id="received-amount" v-model="received" class="pl-8 text-lg font-semibold tabular-nums" inputmode="decimal" placeholder="0.00" />
              </div>
            </div>
            <div class="mt-2 flex items-end justify-between gap-3">
              <span class="text-sm text-fg-secondary">实收金额</span>
              <strong class="text-amount-lg text-fg tabular-nums">{{ money(receivedCents ?? 0) }}</strong>
            </div>
            <p v-if="received && receivedCents === null" class="mt-2 text-sm text-danger">请输入最多两位小数的有效金额</p>
            <div v-else-if="receivedCents !== null && receivedCents >= tableDue && tableDue" class="mt-2 flex items-center justify-between text-sm">
              <span class="text-fg-secondary">预计找零</span>
              <strong class="tabular-nums text-success">{{ money(receivedCents - tableDue) }}</strong>
            </div>
            <Button variant="outline" class="mt-4 w-full" :disabled="!canPlace" @click="submitTableOrder">确认下单</Button>
            <Button v-if="!cashier.shift" class="mt-2 h-12 w-full" :disabled="!cashier.canOpenShift" @click="prepareShift">
              <WalletCards :size="18" />{{ cashier.canOpenShift ? '先开班再收款' : '无开班权限' }}
            </Button>
            <Button v-else class="mt-2 h-12 w-full text-base" :disabled="!canPay" @click="submitPayment">
              <CircleDollarSign :size="19" />{{ cashier.canCheckout ? '确认支付' : '无结账权限' }}
            </Button>
          </div>
        </aside>
      </div>
    </section>

    <div v-if="handoverNotice && cashier.selectedStore && cashier.shift === null" class="fixed bottom-4 left-1/2 z-40 -translate-x-1/2 rounded-ds-md border border-success/20 bg-success-subtle px-4 py-2 text-sm text-success shadow-dropdown">
      {{ handoverNotice }}
    </div>
    <ShiftHandover :open="showHandover" :shift="cashier.shift" @close="showHandover = false" @completed="onHandoverCompleted" />

    <Dialog :open="showShift && Boolean(cashier.selectedStore)" @update:open="(v: boolean) => (showShift = v)">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="submitShift">
          <DialogHeader>
            <div class="mb-1 flex h-11 w-11 items-center justify-center rounded-ds-md bg-primary-subtle text-primary">
              <WalletCards :size="22" />
            </div>
            <DialogTitle>开班准备</DialogTitle>
            <DialogDescription>选择钱箱并确认备用金后才能完成收款。</DialogDescription>
          </DialogHeader>
          <div class="grid gap-2">
            <Label>钱箱</Label>
            <Select v-model="drawerId">
              <SelectTrigger class="w-full">
                <SelectValue placeholder="请选择钱箱" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="drawer in cashier.activeDrawers" :key="drawer.id" :value="drawer.id">{{ drawer.name }} · {{ drawer.code }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="grid gap-2">
            <Label for="opening-float">备用金（元）</Label>
            <Input id="opening-float" v-model="openingFloat" inputmode="decimal" required placeholder="0.00" />
          </div>
          <div class="grid gap-2">
            <Label for="shift-note">开班备注</Label>
            <Input id="shift-note" v-model="shiftNote" maxlength="200" placeholder="可选" />
          </div>
          <Alert v-if="!cashier.canOpenShift" variant="destructive">
            <AlertTriangle :size="16" />
            <AlertDescription>当前账号缺少开班权限（shift.open）。</AlertDescription>
          </Alert>
          <Alert v-else-if="!cashier.activeDrawers.length" variant="destructive">
            <AlertTriangle :size="16" />
            <AlertDescription>门店没有可用的钱箱，无法开班。</AlertDescription>
          </Alert>
          <DialogFooter>
            <Button type="button" variant="outline" @click="backToStores"><ChevronLeft :size="16" />返回选店</Button>
            <Button type="submit" :disabled="!cashier.canOpenShift || !drawerId || parseYuan(openingFloat) === null || cashier.loading">确认开班</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <Dialog :open="Boolean(cashier.lastSale)" @update:open="(v: boolean) => { if (!v) cashier.lastSale = null }">
      <DialogContent class="sm:max-w-md">
        <DialogHeader class="items-center text-center">
          <div class="mb-2 grid h-14 w-14 place-items-center rounded-full bg-success-subtle text-success">
            <Check :size="28" />
          </div>
          <DialogTitle>收款成功</DialogTitle>
          <DialogDescription>订单 {{ cashier.lastSale?.order.id }}</DialogDescription>
        </DialogHeader>
        <div class="space-y-3 rounded-ds-md bg-surface-secondary p-4">
          <div class="flex justify-between text-sm"><span class="text-fg-secondary">订单金额</span><strong class="tabular-nums text-fg">{{ money(cashier.lastSale?.order.totalAmount) }}</strong></div>
          <div class="flex justify-between text-sm"><span class="text-fg-secondary">现金实收</span><strong class="tabular-nums text-fg">{{ money(cashier.lastSale?.payment.receivedAmount) }}</strong></div>
          <div class="flex justify-between text-sm"><span class="text-fg-secondary">找零</span><strong class="tabular-nums text-success">{{ money(cashier.lastSale?.payment.changeAmount) }}</strong></div>
        </div>
        <DialogFooter>
          <Button class="w-full" @click="cashier.lastSale = null">开始下一单</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
