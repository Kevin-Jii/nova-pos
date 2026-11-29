<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DsStatusTag } from '@/design-system/components'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, ChevronLeft, ChevronRight, LoaderCircle, Plus, RefreshCw, Search, Store, UtensilsCrossed, X } from '@lucide/vue'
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
/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
/** 把营业日切时间格式化为展示文本。 */
function cutoffDisplay(value?: string) { return (value || '04:00:00').slice(0, 5) }
/** 根据门店表单组装提交数据。 */
function storePayload(): CreateRestaurantStoreInput {
  return {
    name: form.storeName.trim(),
    businessDayCutoff: form.businessDayCutoff.trim() || '04:00',
  }
}
/** 重置表单到空白或默认状态。 */
function resetForm() {
  form.name = ''
  form.storeName = '默认门店'
  form.businessDayCutoff = '04:00'
  editingStore.value = null
}
/** 关闭当前对话框。 */
function closeDialog() { resetForm(); dialog.value = null }
/** 保存当前表单数据。 */
async function save(operation: () => Promise<void>) {
  saving.value = true
  error.value = ''
  try { await operation() } catch (cause) { error.value = messageOf(cause) } finally { saving.value = false }
}
let listGeneration = 0
/** 加载当前页面所需的列表或详情数据。 */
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
/** 加载当前餐厅下的门店列表。 */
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
/** 选中一个餐厅并加载其门店。 */
async function selectRestaurant(tenant: TenantDTO) {
  selected.value = tenant
  notice.value = ''
  await loadStores(tenant)
}
/** 打开新建餐厅对话框。 */
function createRestaurant() { resetForm(); dialog.value = 'create' }
/** 打开编辑餐厅对话框。 */
function editRestaurant(tenant: TenantDTO) {
  selected.value = tenant
  form.name = tenant.name
  dialog.value = 'edit'
}
/** 打开新建门店对话框。 */
function createStore(tenant: TenantDTO) {
  selected.value = tenant
  form.storeName = ''
  form.businessDayCutoff = '04:00'
  editingStore.value = null
  dialog.value = 'create-store'
}
/** 打开编辑门店对话框。 */
function editStore(store: RestaurantStoreDTO) {
  editingStore.value = store
  form.storeName = store.name
  form.businessDayCutoff = cutoffDisplay(store.businessDayCutoff)
  dialog.value = 'edit-store'
}
/** 提交新建表单。 */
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
/** 提交编辑表单。 */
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
/** 启用或停用指定餐厅。 */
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
/** 提交新建门店。 */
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
/** 提交编辑门店。 */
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
/** 启用或停用当前门店。 */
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
/** 提交当前打开的对话框表单。 */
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
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-nowrap items-center justify-between gap-3">
      <h1 class="m-0 text-xl font-semibold tracking-tight">餐厅管理</h1>
    </header>
    <div class="flex flex-nowrap items-center gap-2">
      <div class="relative w-64 max-w-full shrink-0">
        <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
        <Input v-model="keyword" class="pl-9" placeholder="搜索餐厅名称或编码" />
      </div>
      <Select :model-value="String(status)" @update:model-value="(v) => (status = Number(v))">
        <SelectTrigger class="w-[140px] shrink-0"><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="0">全部状态</SelectItem>
          <SelectItem value="1">已启用</SelectItem>
          <SelectItem value="2">已停用</SelectItem>
        </SelectContent>
      </Select>
      <div class="ml-auto flex shrink-0 items-center gap-2">
        <Button variant="outline" :disabled="listLoading" @click="load()">
          <RefreshCw :size="16" :class="{'animate-spin motion-reduce:animate-none': listLoading}"/>刷新
        </Button>
        <Button :disabled="saving" @click="createRestaurant"><Plus :size="16"/>新建餐厅</Button>
      </div>
    </div>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>餐厅</TableHead>
            <TableHead>状态</TableHead>
            <TableHead class="w-[1%]" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="tenant in page.items" :key="tenant.id" class="cursor-pointer" :class="selected?.id===tenant.id ? 'bg-primary-subtle' : ''" @click="selectRestaurant(tenant)">
            <TableCell>
              <div class="flex items-center gap-2.5">
                <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-[11px] font-bold text-primary">{{ tenant.name.slice(0,2) }}</span>
                <div>
                  <strong class="block text-sm text-fg">{{ tenant.name }}</strong>
                  <small class="text-xs text-fg-muted">{{ tenant.code }}</small>
                </div>
              </div>
            </TableCell>
            <TableCell><DsStatusTag :tone="tenant.status===1 ? 'success' : 'neutral'">{{ tenant.status===1?'已启用':'已停用' }}</DsStatusTag></TableCell>
            <TableCell>
              <div class="flex justify-end gap-1">
                <Button variant="ghost" size="sm" @click.stop="editRestaurant(tenant)">编辑</Button>
                <Button variant="ghost" size="sm" @click.stop="toggleRestaurant(tenant)">{{ tenant.status===1?'停用':'启用' }}</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="listLoading && !page.items.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入餐厅…</div>
      <div v-else-if="!page.items.length" class="flex flex-col items-center justify-center gap-2 px-4 py-12 text-center text-sm text-fg-muted">
        <UtensilsCrossed />
        <span>{{ keyword || status ? '没有符合条件的餐厅，试试清除筛选。' : '还没有餐厅。' }}</span>
      </div>
    </div>
    <footer class="flex items-center justify-between text-sm text-fg-muted">
      <span>共 {{ page.total }} 家餐厅 · 第 {{ page.page }}/{{ pages }} 页</span>
      <div class="flex gap-1">
        <Button variant="outline" size="icon" class="h-8 w-8" :disabled="listLoading||page.page<=1" @click="load(page.page-1)"><ChevronLeft :size="16"/></Button>
        <Button variant="outline" size="icon" class="h-8 w-8" :disabled="listLoading||page.page>=pages" @click="load(page.page+1)"><ChevronRight :size="16"/></Button>
      </div>
    </footer>
    <template v-if="selected">
      <div class="mt-2 flex flex-nowrap items-center justify-between gap-3">
        <h2 class="m-0 text-lg font-semibold tracking-tight">{{ selected.name }} 的门店</h2>
        <Button :disabled="saving" @click="createStore(selected)"><Plus :size="16"/>新建门店</Button>
      </div>
      <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>门店</TableHead>
              <TableHead>营业时间</TableHead>
              <TableHead>状态</TableHead>
              <TableHead class="w-[1%]" />
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="store in stores" :key="store.id">
              <TableCell>
                <div class="flex items-center gap-2.5">
                  <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-primary"><Store :size="16"/></span>
                  <div>
                    <strong class="block text-sm text-fg">{{ store.name }}</strong>
                    <small class="text-xs text-fg-muted">{{ store.code }}</small>
                  </div>
                </div>
              </TableCell>
              <TableCell>{{ cutoffDisplay(store.businessDayCutoff) }}</TableCell>
              <TableCell><DsStatusTag :tone="store.status===1 ? 'success' : 'neutral'">{{ store.status===1?'已启用':'已停用' }}</DsStatusTag></TableCell>
              <TableCell>
                <div class="flex justify-end gap-1">
                  <Button variant="ghost" size="sm" @click="editStore(store)">编辑</Button>
                  <Button variant="ghost" size="sm" @click="toggleStore(store)">{{ store.status===1?'停用':'启用' }}</Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <div v-if="storesLoading && !stores.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入门店…</div>
        <div v-else-if="!stores.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><Store/>这家餐厅还没有门店。</div>
      </div>
    </template>
    <Dialog :open="Boolean(dialog)" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="submitDialog">
          <DialogHeader>
            <DialogTitle>{{ dialog==='create'?'新建餐厅':dialog==='edit'?'编辑餐厅':dialog==='create-store'?'新建门店':'编辑门店' }}</DialogTitle>
            <DialogDescription v-if="dialog==='create'">餐厅编码由系统生成 8 位数字，创建时必须同时建立默认门店，门店编码与餐厅编码相同。创建后会自动初始化「超级管理员」和「收银员」角色。</DialogDescription>
          </DialogHeader>
          <template v-if="dialog==='create' || dialog==='edit'">
            <div v-if="dialog==='edit'" class="grid gap-2">
              <Label>餐厅编码</Label>
              <Input :model-value="selected?.code" disabled />
            </div>
            <div class="grid gap-2">
              <Label>餐厅名称</Label>
              <Input v-model="form.name" required maxlength="128" placeholder="例如 演示餐厅" />
            </div>
          </template>
          <template v-if="dialog==='create' || dialog==='create-store' || dialog==='edit-store'">
            <div v-if="dialog==='edit-store'" class="grid gap-2">
              <Label>门店编码</Label>
              <Input :model-value="editingStore?.code" disabled />
            </div>
            <div v-else-if="dialog==='create-store'" class="grid gap-2">
              <Label>门店编码</Label>
              <Input model-value="保存后按餐厅编码自动生成" disabled />
            </div>
            <div class="grid gap-2">
              <Label>门店名称</Label>
              <Input v-model="form.storeName" required maxlength="128" :placeholder="dialog==='create'?'例如 默认门店':'例如 分店'" />
            </div>
            <div class="grid gap-2">
              <Label>营业时间</Label>
              <Input v-model="form.businessDayCutoff" type="time" required />
            </div>
          </template>
          <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter>
            <Button type="button" variant="outline" @click="closeDialog">取消</Button>
            <Button type="submit" :disabled="saving">{{ dialog==='create'||dialog==='create-store'?'确认创建':'保存' }}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </section>
</template>

