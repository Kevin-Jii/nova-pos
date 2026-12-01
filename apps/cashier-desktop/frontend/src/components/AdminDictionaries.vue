<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DsStatusTag } from '@/design-system/components'
import { computed, onMounted, ref, watch } from 'vue'
import { AlertTriangle, ChevronLeft, ChevronRight, LoaderCircle, Plus, RefreshCw, ScrollText, Search, Trash2 } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import type { AdminDictionaryItemDTO, AdminDictionaryItemPageDTO, AdminDictionaryTypeDTO, AdminDictionaryTypePageDTO } from '../types/desktop'

const props = defineProps<{ tenantReady?: boolean; tenantDisabled?: boolean; tenantName?: string }>()
const { can } = usePermission()

const types = ref<AdminDictionaryTypePageDTO>({ items: [], page: 1, pageSize: 12, total: 0 })
const items = ref<AdminDictionaryItemPageDTO>({ items: [], page: 1, pageSize: 12, total: 0 })
const typeKeyword = ref('')
const itemKeyword = ref('')
const typeStatus = ref(0)
const itemStatus = ref(0)
const selectedType = ref<AdminDictionaryTypeDTO | null>(null)
const selectedItem = ref<AdminDictionaryItemDTO | null>(null)
const typeLoading = ref(false)
const itemLoading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const dialog = ref<'create-type' | 'edit-type' | 'delete-type' | 'create-item' | 'edit-item' | 'delete-item' | null>(null)
const typeForm = ref({ code: '', name: '', sortOrder: 0, remark: '' })
const itemForm = ref({ code: '', name: '', value: '', sortOrder: 0, remark: '' })

let typeTimer = 0
let itemTimer = 0

const typePages = computed(() => Math.max(1, Math.ceil(types.value.total / types.value.pageSize)))
const itemPages = computed(() => Math.max(1, Math.ceil(items.value.total / items.value.pageSize)))

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}

/** 判断当前租户是否已就绪且未停用。 */
function tenantUsable() {
  return props.tenantReady === true && !props.tenantDisabled
}

/** 分页加载字典类型列表。 */
async function loadTypes(target = types.value.page) {
  if (!tenantUsable()) {
    types.value = { items: [], page: 1, pageSize: types.value.pageSize, total: 0 }
    selectedType.value = null
    items.value = { items: [], page: 1, pageSize: items.value.pageSize, total: 0 }
    return
  }
  typeLoading.value = true
  error.value = ''
  try {
    const result = await desktop.listAdminDictionaryTypes({
      keyword: typeKeyword.value.trim(),
      status: typeStatus.value,
      page: target,
      pageSize: types.value.pageSize,
    })
    types.value = { ...result, items: result.items || [] }
    if (selectedType.value) {
      const current = types.value.items.find((item) => item.id === selectedType.value?.id)
      if (current) selectedType.value = current
      else if (types.value.items.length) {
        selectedType.value = types.value.items[0]
        await loadItems(1)
      } else {
        selectedType.value = null
        items.value = { items: [], page: 1, pageSize: items.value.pageSize, total: 0 }
      }
    } else if (types.value.items.length) {
      selectedType.value = types.value.items[0]
      await loadItems(1)
    }
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    typeLoading.value = false
  }
}

/** 分页加载当前选中类型下的字典项。 */
async function loadItems(target = items.value.page) {
  if (!tenantUsable() || !selectedType.value) {
    items.value = { items: [], page: 1, pageSize: items.value.pageSize, total: 0 }
    return
  }
  itemLoading.value = true
  error.value = ''
  try {
    const result = await desktop.listAdminDictionaryItems(selectedType.value.id, {
      keyword: itemKeyword.value.trim(),
      status: itemStatus.value,
      page: target,
      pageSize: items.value.pageSize,
    })
    items.value = { ...result, items: result.items || [] }
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    itemLoading.value = false
  }
}

/** 选中一个字典类型并加载其字典项。 */
async function selectType(item: AdminDictionaryTypeDTO) {
  selectedType.value = item
  itemKeyword.value = ''
  itemStatus.value = 0
  await loadItems(1)
}

/** 执行写操作并在成功或失败后恢复保存状态。 */
async function save(operation: () => Promise<void>) {
  saving.value = true
  error.value = ''
  try { await operation() }
  catch (cause) { error.value = messageOf(cause) }
  finally { saving.value = false }
}

/** 重置字典类型表单。 */
function resetTypeForm() { typeForm.value = { code: '', name: '', sortOrder: 0, remark: '' } }
/** 重置字典项表单。 */
function resetItemForm() { itemForm.value = { code: '', name: '', value: '', sortOrder: 0, remark: '' } }
/** 关闭当前对话框。 */
function closeDialog() { dialog.value = null }

/** 打开新建字典类型对话框。 */
function openCreateType() {
  if (!can('dictionary.create')) return
  resetTypeForm()
  dialog.value = 'create-type'
}

/** 打开编辑字典类型对话框。 */
function openEditType(item: AdminDictionaryTypeDTO) {
  if (!can('dictionary.update')) return
  selectedType.value = item
  typeForm.value = { code: item.code, name: item.name, sortOrder: item.sortOrder, remark: item.remark || '' }
  dialog.value = 'edit-type'
}

/** 打开删除字典类型确认框。 */
function openDeleteType(item: AdminDictionaryTypeDTO) {
  if (!can('dictionary.update')) return
  selectedType.value = item
  dialog.value = 'delete-type'
}

/** 打开新建字典项对话框。 */
function openCreateItem() {
  if (!can('dictionary.create') || !selectedType.value) return
  resetItemForm()
  dialog.value = 'create-item'
}

/** 打开编辑字典项对话框。 */
function openEditItem(item: AdminDictionaryItemDTO) {
  if (!can('dictionary.update')) return
  selectedItem.value = item
  itemForm.value = { code: item.code, name: item.name, value: item.value || '', sortOrder: item.sortOrder, remark: item.remark || '' }
  dialog.value = 'edit-item'
}

/** 打开删除字典项确认框。 */
function openDeleteItem(item: AdminDictionaryItemDTO) {
  if (!can('dictionary.update')) return
  selectedItem.value = item
  dialog.value = 'delete-item'
}

/** 提交新建字典类型。 */
async function saveCreateType() {
  if (!can('dictionary.create')) return
  notice.value = ''
  await save(async () => {
    const created = await desktop.createAdminDictionaryType({
      code: typeForm.value.code.trim(),
      name: typeForm.value.name.trim(),
      sortOrder: Number(typeForm.value.sortOrder) || 0,
      remark: typeForm.value.remark.trim(),
    })
    closeDialog()
    await loadTypes(1)
    selectedType.value = created
    await loadItems(1)
    notice.value = '字典类型已创建，编码创建后不可修改'
  })
}

/** 提交编辑字典类型。 */
async function saveEditType() {
  if (!selectedType.value || !can('dictionary.update')) return
  notice.value = ''
  await save(async () => {
    const updated = await desktop.updateAdminDictionaryType(selectedType.value!.id, {
      name: typeForm.value.name.trim(),
      sortOrder: Number(typeForm.value.sortOrder) || 0,
      remark: typeForm.value.remark.trim(),
    })
    closeDialog()
    await loadTypes(types.value.page)
    selectedType.value = updated
    notice.value = '字典类型已更新'
  })
}

/** 切换字典类型启用状态。 */
async function toggleTypeStatus(item: AdminDictionaryTypeDTO) {
  if (!can('dictionary.disable')) return
  const next = item.status === 1 ? 0 : 1
  notice.value = ''
  await save(async () => {
    const updated = await desktop.setAdminDictionaryTypeStatus(item.id, next)
    await loadTypes(types.value.page)
    if (selectedType.value?.id === updated.id) selectedType.value = updated
    notice.value = next === 1 ? '字典类型已启用' : '字典类型已停用'
  })
}

/** 确认删除字典类型。 */
async function confirmDeleteType() {
  if (!selectedType.value || !can('dictionary.update')) return
  notice.value = ''
  await save(async () => {
    await desktop.deleteAdminDictionaryType(selectedType.value!.id)
    closeDialog()
    selectedType.value = null
    await loadTypes(1)
    notice.value = '字典类型已删除'
  })
}

/** 提交新建字典项。 */
async function saveCreateItem() {
  if (!selectedType.value || !can('dictionary.create')) return
  notice.value = ''
  await save(async () => {
    await desktop.createAdminDictionaryItem(selectedType.value!.id, {
      code: itemForm.value.code.trim(),
      name: itemForm.value.name.trim(),
      value: itemForm.value.value.trim(),
      sortOrder: Number(itemForm.value.sortOrder) || 0,
      remark: itemForm.value.remark.trim(),
    })
    closeDialog()
    await loadTypes(types.value.page)
    await loadItems(1)
    notice.value = '字典项已创建，编码创建后不可修改'
  })
}

/** 提交编辑字典项。 */
async function saveEditItem() {
  if (!selectedItem.value || !can('dictionary.update')) return
  notice.value = ''
  await save(async () => {
    await desktop.updateAdminDictionaryItem(selectedItem.value!.id, {
      name: itemForm.value.name.trim(),
      value: itemForm.value.value.trim(),
      sortOrder: Number(itemForm.value.sortOrder) || 0,
      remark: itemForm.value.remark.trim(),
    })
    closeDialog()
    await loadItems(items.value.page)
    notice.value = '字典项已更新'
  })
}

/** 切换字典项启用状态。 */
async function toggleItemStatus(item: AdminDictionaryItemDTO) {
  if (!can('dictionary.disable')) return
  const next = item.status === 1 ? 0 : 1
  notice.value = ''
  await save(async () => {
    await desktop.setAdminDictionaryItemStatus(item.id, next)
    await loadItems(items.value.page)
    notice.value = next === 1 ? '字典项已启用' : '字典项已停用'
  })
}

/** 确认删除字典项。 */
async function confirmDeleteItem() {
  if (!selectedItem.value || !can('dictionary.update')) return
  notice.value = ''
  await save(async () => {
    await desktop.deleteAdminDictionaryItem(selectedItem.value!.id)
    closeDialog()
    await loadTypes(types.value.page)
    await loadItems(items.value.page)
    notice.value = '字典项已删除'
  })
}

watch(typeKeyword, () => { window.clearTimeout(typeTimer); typeTimer = window.setTimeout(() => { void loadTypes(1) }, 350) })
watch(typeStatus, () => { void loadTypes(1) })
watch(itemKeyword, () => { window.clearTimeout(itemTimer); itemTimer = window.setTimeout(() => { void loadItems(1) }, 350) })
watch(itemStatus, () => { void loadItems(1) })
watch(() => [props.tenantReady, props.tenantDisabled] as const, ([ready, disabled]) => {
  if (ready === true && !disabled) void loadTypes(1)
  else {
    types.value = { items: [], page: 1, pageSize: types.value.pageSize, total: 0 }
    items.value = { items: [], page: 1, pageSize: items.value.pageSize, total: 0 }
    selectedType.value = null
  }
})
onMounted(() => { void loadTypes(1) })
</script>

<template>
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-nowrap items-center justify-between gap-3">
      <h1 class="m-0 text-xl font-semibold tracking-tight">数据字典</h1>
      <Button v-permission="'dictionary.create'" :disabled="typeLoading || saving || tenantReady!==true || tenantDisabled" @click="openCreateType()"><Plus :size="16" />新建类型</Button>
    </header>
    <Alert v-if="tenantReady!==true"><AlertTriangle :size="16" /><AlertDescription>请先在右上角选择要管理的租户，然后即可查看和新建数据字典。</AlertDescription></Alert>
    <Alert v-else-if="tenantDisabled"><AlertTriangle :size="16" /><AlertDescription>当前餐厅已停用，请先到「餐厅管理」里重新启用，才能管理数据字典。</AlertDescription></Alert>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>

    <div class="grid min-h-0 gap-5 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
      <div class="flex min-h-0 flex-col gap-3">
        <div class="flex flex-nowrap items-center gap-2">
          <div class="relative w-48 max-w-full shrink-0">
            <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
            <Input v-model="typeKeyword" class="pl-9" placeholder="搜索类型编码或名称" />
          </div>
          <Select :model-value="String(typeStatus)" @update:model-value="(v) => (typeStatus = Number(v))">
            <SelectTrigger class="w-[120px] shrink-0"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="0">全部状态</SelectItem>
              <SelectItem value="1">已启用</SelectItem>
              <SelectItem value="2">已停用</SelectItem>
            </SelectContent>
          </Select>
          <Button variant="outline" class="ml-auto shrink-0" :disabled="typeLoading" @click="loadTypes()">
            <RefreshCw :size="16" :class="{ 'animate-spin motion-reduce:animate-none': typeLoading }" />刷新
          </Button>
        </div>
        <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>类型</TableHead>
                <TableHead>编码</TableHead>
                <TableHead>状态</TableHead>
                <TableHead class="text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="item in types.items"
                :key="item.id"
                class="cursor-pointer"
                :class="item.id===selectedType?.id ? 'bg-primary-subtle' : ''"
                @click="selectType(item)"
              >
                <TableCell>
                  <strong class="block text-sm text-fg">{{ item.name }}</strong>
                  <small class="text-xs text-fg-muted">{{ item.itemCount }} 项 · 排序 {{ item.sortOrder }}</small>
                </TableCell>
                <TableCell class="font-mono text-sm text-fg-secondary">{{ item.code }}</TableCell>
                <TableCell>
                  <DsStatusTag :tone="item.status===1 ? 'success' : 'neutral'">{{ item.status===1 ? '已启用' : '已停用' }}</DsStatusTag>
                </TableCell>
                <TableCell>
                  <div class="flex flex-wrap justify-end gap-1" @click.stop>
                    <Button v-permission="'dictionary.update'" variant="ghost" size="sm" :disabled="saving" @click="openEditType(item)">编辑</Button>
                    <Button v-permission="'dictionary.disable'" variant="ghost" size="sm" :disabled="saving" @click="toggleTypeStatus(item)">{{ item.status===1 ? '停用' : '启用' }}</Button>
                    <Button v-permission="'dictionary.update'" variant="ghost" size="sm" :disabled="saving" @click="openDeleteType(item)"><Trash2 :size="14" />删除</Button>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <div v-if="typeLoading && !types.items.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入字典类型…</div>
          <div v-else-if="!types.items.length" class="flex flex-col items-center justify-center gap-2 px-4 py-12 text-center text-sm text-fg-muted">
            <ScrollText />
            <span>{{ typeKeyword || typeStatus ? '没有符合条件的字典类型，试试清除筛选。' : '还没有字典类型。' }}</span>
          </div>
        </div>
        <footer class="flex items-center justify-between text-sm text-fg-muted">
          <span>共 {{ types.total }} 个类型 · 第 {{ types.page }}/{{ typePages }} 页</span>
          <div class="flex gap-1">
            <Button variant="outline" size="icon" class="h-8 w-8" :disabled="typeLoading||types.page<=1" @click="loadTypes(types.page-1)"><ChevronLeft :size="16" /></Button>
            <Button variant="outline" size="icon" class="h-8 w-8" :disabled="typeLoading||types.page>=typePages" @click="loadTypes(types.page+1)"><ChevronRight :size="16" /></Button>
          </div>
        </footer>
      </div>

      <div class="flex min-h-0 flex-col gap-3">
        <div class="flex flex-nowrap items-center gap-2">
          <div class="relative w-48 max-w-full shrink-0">
            <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
            <Input v-model="itemKeyword" class="pl-9" placeholder="搜索字典项编码或名称" :disabled="!selectedType" />
          </div>
          <Select :model-value="String(itemStatus)" :disabled="!selectedType" @update:model-value="(v) => (itemStatus = Number(v))">
            <SelectTrigger class="w-[120px] shrink-0"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="0">全部状态</SelectItem>
              <SelectItem value="1">已启用</SelectItem>
              <SelectItem value="2">已停用</SelectItem>
            </SelectContent>
          </Select>
          <div class="ml-auto flex shrink-0 items-center gap-2">
            <Button variant="outline" :disabled="itemLoading || !selectedType" @click="loadItems()">
              <RefreshCw :size="16" :class="{ 'animate-spin motion-reduce:animate-none': itemLoading }" />刷新
            </Button>
            <Button v-permission="'dictionary.create'" :disabled="saving || !selectedType || selectedType.status!==1 || tenantReady!==true || tenantDisabled" @click="openCreateItem()">
              <Plus :size="16" />新建字典项
            </Button>
          </div>
        </div>
        <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>名称</TableHead>
                <TableHead>编码</TableHead>
                <TableHead>取值</TableHead>
                <TableHead>排序</TableHead>
                <TableHead>状态</TableHead>
                <TableHead class="text-right">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="item in items.items" :key="item.id">
                <TableCell>
                  <strong class="block text-sm text-fg">{{ item.name }}</strong>
                  <small v-if="item.remark" class="text-xs text-fg-muted">{{ item.remark }}</small>
                </TableCell>
                <TableCell class="font-mono text-sm text-fg-secondary">{{ item.code }}</TableCell>
                <TableCell class="font-mono text-sm text-fg-secondary">{{ item.value || item.code }}</TableCell>
                <TableCell class="text-sm text-fg-secondary">{{ item.sortOrder }}</TableCell>
                <TableCell>
                  <DsStatusTag :tone="item.status===1 ? 'success' : 'neutral'">{{ item.status===1 ? '已启用' : '已停用' }}</DsStatusTag>
                </TableCell>
                <TableCell>
                  <div class="flex flex-wrap justify-end gap-1">
                    <Button v-permission="'dictionary.update'" variant="ghost" size="sm" :disabled="saving || selectedType?.status!==1" @click="openEditItem(item)">编辑</Button>
                    <Button v-permission="'dictionary.disable'" variant="ghost" size="sm" :disabled="saving" @click="toggleItemStatus(item)">{{ item.status===1 ? '停用' : '启用' }}</Button>
                    <Button v-permission="'dictionary.update'" variant="ghost" size="sm" :disabled="saving" @click="openDeleteItem(item)"><Trash2 :size="14" />删除</Button>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <div v-if="!selectedType" class="flex flex-col items-center justify-center gap-2 px-4 py-12 text-center text-sm text-fg-muted">
            <ScrollText />
            <span>请选择左侧的字典类型，查看或维护字典项。</span>
          </div>
          <div v-else-if="itemLoading && !items.items.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入字典项…</div>
          <div v-else-if="!items.items.length" class="flex flex-col items-center justify-center gap-2 px-4 py-12 text-center text-sm text-fg-muted">
            <ScrollText />
            <span>{{ itemKeyword || itemStatus ? '没有符合条件的字典项，试试清除筛选。' : '该类型下还没有字典项。' }}</span>
          </div>
        </div>
        <footer v-if="selectedType" class="flex items-center justify-between text-sm text-fg-muted">
          <span>共 {{ items.total }} 个字典项 · 第 {{ items.page }}/{{ itemPages }} 页</span>
          <div class="flex gap-1">
            <Button variant="outline" size="icon" class="h-8 w-8" :disabled="itemLoading||items.page<=1" @click="loadItems(items.page-1)"><ChevronLeft :size="16" /></Button>
            <Button variant="outline" size="icon" class="h-8 w-8" :disabled="itemLoading||items.page>=itemPages" @click="loadItems(items.page+1)"><ChevronRight :size="16" /></Button>
          </div>
        </footer>
      </div>
    </div>

    <Dialog :open="dialog==='create-type' || dialog==='edit-type'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="dialog==='create-type' ? saveCreateType() : saveEditType()">
          <DialogHeader>
            <DialogTitle>{{ dialog==='create-type' ? '新建字典类型' : '编辑字典类型' }}</DialogTitle>
            <DialogDescription>{{ dialog==='create-type' ? '编码需在本餐厅内唯一，创建后不可修改。' : '编码创建后不可修改，仅可调整名称、排序和备注。' }}</DialogDescription>
          </DialogHeader>
          <div class="grid gap-2">
            <Label>编码</Label>
            <Input v-model="typeForm.code" maxlength="64" :disabled="dialog==='edit-type'" required />
          </div>
          <div class="grid gap-2">
            <Label>名称</Label>
            <Input v-model="typeForm.name" maxlength="128" required />
          </div>
          <div class="grid gap-2">
            <Label>排序</Label>
            <Input v-model.number="typeForm.sortOrder" type="number" />
          </div>
          <div class="grid gap-2">
            <Label>备注</Label>
            <Input v-model="typeForm.remark" maxlength="255" />
          </div>
          <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter>
            <Button type="button" variant="outline" @click="closeDialog">取消</Button>
            <Button type="submit" :disabled="saving">{{ dialog==='create-type' ? '创建' : '保存' }}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <Dialog :open="dialog==='delete-type'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>删除字典类型</DialogTitle>
          <DialogDescription v-if="selectedType">确定删除「{{ selectedType.name }}」吗？仍有字典项时无法删除。</DialogDescription>
        </DialogHeader>
        <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
        <DialogFooter>
          <Button type="button" variant="outline" @click="closeDialog">取消</Button>
          <Button variant="destructive" :disabled="saving" @click="confirmDeleteType">确认删除</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog :open="dialog==='create-item' || dialog==='edit-item'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="dialog==='create-item' ? saveCreateItem() : saveEditItem()">
          <DialogHeader>
            <DialogTitle>{{ dialog==='create-item' ? '新建字典项' : '编辑字典项' }}</DialogTitle>
            <DialogDescription>{{ dialog==='create-item' ? '编码需在当前类型内唯一，创建后不可修改。取值留空时将使用编码。' : '编码创建后不可修改，取值留空时将使用编码。' }}</DialogDescription>
          </DialogHeader>
          <div class="grid gap-2">
            <Label>编码</Label>
            <Input v-model="itemForm.code" maxlength="64" :disabled="dialog==='edit-item'" required />
          </div>
          <div class="grid gap-2">
            <Label>名称</Label>
            <Input v-model="itemForm.name" maxlength="128" required />
          </div>
          <div class="grid gap-2">
            <Label>取值</Label>
            <Input v-model="itemForm.value" maxlength="255" placeholder="可留空，默认等于编码" />
          </div>
          <div class="grid gap-2">
            <Label>排序</Label>
            <Input v-model.number="itemForm.sortOrder" type="number" />
          </div>
          <div class="grid gap-2">
            <Label>备注</Label>
            <Input v-model="itemForm.remark" maxlength="255" />
          </div>
          <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter>
            <Button type="button" variant="outline" @click="closeDialog">取消</Button>
            <Button type="submit" :disabled="saving">{{ dialog==='create-item' ? '创建' : '保存' }}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <Dialog :open="dialog==='delete-item'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>删除字典项</DialogTitle>
          <DialogDescription v-if="selectedItem">确定删除「{{ selectedItem.name }}」吗？此操作不可恢复。</DialogDescription>
        </DialogHeader>
        <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
        <DialogFooter>
          <Button type="button" variant="outline" @click="closeDialog">取消</Button>
          <Button variant="destructive" :disabled="saving" @click="confirmDeleteItem">确认删除</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </section>
</template>
