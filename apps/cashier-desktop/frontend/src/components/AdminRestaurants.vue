<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, ChevronLeft, ChevronRight, LoaderCircle, Plus, RefreshCw, Search, Store, UtensilsCrossed, X } from 'lucide-vue-next'
import { desktop } from '../api/desktop'
import type { CreateRestaurantStoreInput, RestaurantStoreDTO, TenantDTO, TenantPageDTO } from '../types/desktop'

const emit = defineEmits<{ (event: 'tenants-changed'): void; (event: 'session-invalidated'): void }>()
const page = ref<TenantPageDTO>({ items: [], page: 1, pageSize: 12, total: 0 })
const keyword = ref('')
const status = ref(0)
const listLoading = ref(false)
const storesLoading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const selected = ref<TenantDTO | null>(null)
const stores = ref<RestaurantStoreDTO[]>([])
const dialog = ref<'create' | 'edit' | 'create-store' | 'edit-store' | null>(null)
const editingStore = ref<RestaurantStoreDTO | null>(null)
const form = reactive({
  name: '',
  storeName: '默认门店',
  businessDayCutoff: '04:00',
})
const pages = computed(() => Math.max(1, Math.ceil(page.value.total / page.value.pageSize)))
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
function cutoffDisplay(value?: string) { return (value || '04:00:00').slice(0, 5) }
function storePayload(): CreateRestaurantStoreInput {
  return {
    name: form.storeName.trim(),
    businessDayCutoff: form.businessDayCutoff.trim() || '04:00',
  }
}
function resetForm() {
  form.name = ''
  form.storeName = '默认门店'
  form.businessDayCutoff = '04:00'
  editingStore.value = null
}
function closeDialog() { resetForm(); dialog.value = null }
async function save(operation: () => Promise<void>) {
  saving.value = true
  error.value = ''
  try { await operation() } catch (cause) { error.value = messageOf(cause) } finally { saving.value = false }
}
let listGeneration = 0
async function load(target = page.value.page) {
  const generation = ++listGeneration
  listLoading.value = true
  error.value = ''
  try {
    const result = await desktop.listTenants({ keyword: keyword.value.trim(), status: status.value, page: target, pageSize: page.value.pageSize })
    if (generation !== listGeneration) return
    page.value = result
    if (selected.value) {
      const next = result.items.find((item) => item.id === selected.value!.id)
      if (next) selected.value = next
    }
  } catch (cause) {
    if (generation === listGeneration) error.value = messageOf(cause)
  } finally {
    if (generation === listGeneration) listLoading.value = false
  }
}
async function loadStores(tenant: TenantDTO) {
  storesLoading.value = true
  try {
    stores.value = await desktop.listRestaurantStores(tenant.id)
  } catch (cause) {
    stores.value = []
    error.value = messageOf(cause)
  } finally {
    storesLoading.value = false
  }
}
async function selectRestaurant(tenant: TenantDTO) {
  selected.value = tenant
  notice.value = ''
  await loadStores(tenant)
}
function createRestaurant() { resetForm(); dialog.value = 'create' }
function editRestaurant(tenant: TenantDTO) {
  selected.value = tenant
  form.name = tenant.name
  dialog.value = 'edit'
}
function createStore(tenant: TenantDTO) {
  selected.value = tenant
  form.storeName = ''
  form.businessDayCutoff = '04:00'
  editingStore.value = null
  dialog.value = 'create-store'
}
function editStore(store: RestaurantStoreDTO) {
  editingStore.value = store
  form.storeName = store.name
  form.businessDayCutoff = cutoffDisplay(store.businessDayCutoff)
  dialog.value = 'edit-store'
}
async function saveCreate() {
  notice.value = ''
  if (!form.storeName.trim()) {
    error.value = '请填写默认门店名称。'
    return
  }
  await save(async () => {
    const tenant = await desktop.createRestaurant({ name: form.name.trim(), store: storePayload() })
    closeDialog()
    await load(1)
    emit('tenants-changed')
    await selectRestaurant(page.value.items.find((item) => item.id === tenant.id) ?? tenant)
    notice.value = `餐厅创建成功，编码为 ${tenant.code}，默认门店已使用相同编码，并已初始化超级管理员和收银员角色。`
  })
}
async function saveEdit() {
  if (!selected.value) return
  notice.value = ''
  await save(async () => {
    const tenant = await desktop.updateRestaurant(selected.value!.id, { name: form.name.trim() })
    closeDialog()
    await load()
    emit('tenants-changed')
    selected.value = page.value.items.find((item) => item.id === tenant.id) ?? tenant
    notice.value = '餐厅资料已更新'
  })
}
async function toggleRestaurant(tenant: TenantDTO) {
  const next = tenant.status === 1 ? 2 : 1
  notice.value = ''
  await save(async () => {
    const updated = await desktop.setRestaurantStatus(tenant.id, next)
    await load()
    emit('tenants-changed')
    if (selected.value?.id === tenant.id) selected.value = page.value.items.find((item) => item.id === updated.id) ?? updated
    notice.value = next === 1 ? '餐厅已启用' : '餐厅已停用，收银账号将无法继续登录该餐厅。'
  })
}
async function saveCreateStore() {
  if (!selected.value) return
  notice.value = ''
  await save(async () => {
    const store = await desktop.createRestaurantStore(selected.value!.id, storePayload())
    closeDialog()
    await loadStores(selected.value!)
    notice.value = `门店创建成功，编码为 ${store.code}`
  })
}
async function saveEditStore() {
  if (!selected.value || !editingStore.value) return
  notice.value = ''
  await save(async () => {
    await desktop.updateRestaurantStore(selected.value!.id, editingStore.value!.id, storePayload())
    closeDialog()
    await loadStores(selected.value!)
    notice.value = '门店资料已更新'
  })
}
async function toggleStore(store: RestaurantStoreDTO) {
  if (!selected.value) return
  const next = store.status === 1 ? 2 : 1
  notice.value = ''
  await save(async () => {
    await desktop.setRestaurantStoreStatus(selected.value!.id, store.id, next)
    await loadStores(selected.value!)
    notice.value = next === 1 ? '门店已启用' : '门店已停用'
  })
}
function submitDialog() {
  if (dialog.value === 'create') return saveCreate()
  if (dialog.value === 'edit') return saveEdit()
  if (dialog.value === 'create-store') return saveCreateStore()
  if (dialog.value === 'edit-store') return saveEditStore()
}
let timer = 0
watch(keyword, () => { window.clearTimeout(timer); timer = window.setTimeout(() => load(1), 350) })
watch(status, () => load(1))
onBeforeUnmount(() => window.clearTimeout(timer))
onMounted(() => { void load(1) })
</script>

<template>
  <section class="admin-page">
    <div class="admin-heading">
      <div>
        <div class="eyebrow">平台管理 / 餐厅</div>
        <h1>餐厅管理</h1>
        <p>创建餐厅租户、维护门店，并启用或停用它们。只有平台管理员可以进入此页面。</p>
      </div>
      <button class="admin-primary" :disabled="saving" @click="createRestaurant"><Plus :size="17"/>创建餐厅</button>
    </div>
    <div class="admin-toolbar">
      <div class="search-box"><Search :size="18"/><input v-model="keyword" placeholder="搜索餐厅名称或编码"></div>
      <select v-model.number="status">
        <option :value="0">全部状态</option>
        <option :value="1">已启用</option>
        <option :value="2">已停用</option>
      </select>
      <button class="icon-button" title="刷新" :disabled="listLoading" @click="load()"><RefreshCw :size="18" :class="{spin:listLoading}"/></button>
    </div>
    <div v-if="error" class="admin-alert error-box"><AlertTriangle :size="17"/>{{ error }}<button @click="error=''">×</button></div>
    <div v-if="notice" class="admin-notice">{{ notice }}</div>
    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>餐厅</th><th>状态</th><th></th></tr></thead>
        <tbody>
          <tr v-for="tenant in page.items" :key="tenant.id" :class="{active: selected?.id===tenant.id}" @click="selectRestaurant(tenant)">
            <td>
              <div class="user-cell">
                <span>{{ tenant.name.slice(0,2) }}</span>
                <div><strong>{{ tenant.name }}</strong><small>{{ tenant.code }}</small></div>
              </div>
            </td>
            <td><span class="status-pill" :class="{off:tenant.status!==1}">{{ tenant.status===1?'已启用':'已停用' }}</span></td>
            <td>
              <div class="row-actions">
                <button @click.stop="editRestaurant(tenant)">编辑</button>
                <button @click.stop="toggleRestaurant(tenant)">{{ tenant.status===1?'停用':'启用' }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="listLoading && !page.items.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入餐厅…</div>
      <div v-else-if="!page.items.length" class="admin-empty"><UtensilsCrossed/>还没有餐厅，请先创建一个。</div>
    </div>
    <footer class="pagination">
      <span>共 {{ page.total }} 家餐厅 · 第 {{ page.page }}/{{ pages }} 页</span>
      <div>
        <button :disabled="listLoading||page.page<=1" @click="load(page.page-1)"><ChevronLeft :size="16"/></button>
        <button :disabled="listLoading||page.page>=pages" @click="load(page.page+1)"><ChevronRight :size="16"/></button>
      </div>
    </footer>

    <section v-if="selected" class="admin-heading" style="margin-top:24px">
      <div>
        <div class="eyebrow">门店</div>
        <h1>{{ selected.name }} 的门店</h1>
        <p>可以为餐厅创建多个门店。停用门店后，该门店将不能再被分配给员工或用于收银。门店编码会按餐厅编码自动生成，不可修改。</p>
      </div>
      <button class="admin-primary" :disabled="saving" @click="createStore(selected)"><Plus :size="17"/>添加门店</button>
    </section>
    <div v-if="selected" class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>门店</th><th>营业时间</th><th>状态</th><th></th></tr></thead>
        <tbody>
          <tr v-for="store in stores" :key="store.id">
            <td>
              <div class="user-cell">
                <span><Store :size="16"/></span>
                <div><strong>{{ store.name }}</strong><small>{{ store.code }}</small></div>
              </div>
            </td>
            <td>{{ cutoffDisplay(store.businessDayCutoff) }}</td>
            <td><span class="status-pill" :class="{off:store.status!==1}">{{ store.status===1?'已启用':'已停用' }}</span></td>
            <td>
              <div class="row-actions">
                <button @click="editStore(store)">编辑</button>
                <button @click="toggleStore(store)">{{ store.status===1?'停用':'启用' }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="storesLoading && !stores.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入门店…</div>
      <div v-else-if="!stores.length" class="admin-empty"><Store/>这家餐厅还没有门店。</div>
    </div>

    <div v-if="dialog" class="modal-backdrop">
      <form class="modal admin-modal" @submit.prevent="submitDialog">
        <button type="button" class="modal-close" @click="closeDialog"><X :size="20"/></button>
        <div class="eyebrow">{{ dialog==='create'?'新建餐厅':dialog==='edit'?'餐厅资料':dialog==='create-store'?'新建门店':'门店资料' }}</div>
        <h2>{{ dialog==='create'?'创建餐厅':dialog==='edit'?'编辑餐厅':dialog==='create-store'?'添加门店':'编辑门店' }}</h2>
        <p v-if="dialog==='create'" class="muted">餐厅编码由系统生成 8 位数字，创建时必须同时建立默认门店，门店编码与餐厅编码相同。创建后会自动初始化「超级管理员」和「收银员」角色。</p>
        <template v-if="dialog==='create' || dialog==='edit'">
          <div class="form-grid">
            <label v-if="dialog==='edit'">餐厅编码<input :value="selected?.code" disabled></label>
            <label>餐厅名称<input v-model="form.name" required maxlength="128" placeholder="例如 演示餐厅"></label>
          </div>
        </template>
        <template v-if="dialog==='create' || dialog==='create-store' || dialog==='edit-store'">
          <div class="form-grid">
            <label v-if="dialog==='edit-store'">门店编码<input :value="editingStore?.code" disabled></label>
            <label v-else-if="dialog==='create-store'">门店编码<input value="保存后按餐厅编码自动生成" disabled></label>
            <label>门店名称<input v-model="form.storeName" required maxlength="128" :placeholder="dialog==='create'?'例如 默认门店':'例如 分店'"></label>
            <label>营业时间<input v-model="form.businessDayCutoff" type="time" required></label>
          </div>
        </template>
        <div v-if="error" class="error-box"><AlertTriangle :size="17"/>{{ error }}</div>
        <div class="modal-actions">
          <button type="button" class="secondary-button" @click="closeDialog">取消</button>
          <button class="primary-button" :disabled="saving">{{ dialog==='create'||dialog==='create-store'?'确认创建':'保存' }}</button>
        </div>
      </form>
    </div>
  </section>
</template>
