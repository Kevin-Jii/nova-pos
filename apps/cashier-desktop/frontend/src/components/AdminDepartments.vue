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
import { AlertTriangle, ChevronDown, ChevronRight, ChevronsDownUp, ChevronsUpDown, LoaderCircle, Network, Plus, RefreshCw, Trash2 } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import type { AdminDepartmentDTO } from '../types/desktop'

const props = defineProps<{ tenantReady?: boolean; tenantDisabled?: boolean; tenantName?: string }>()
const { can } = usePermission()
const noneParent = '__root__'
const items = ref<AdminDepartmentDTO[]>([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const dialog = ref<'create'|'edit'|'delete'|null>(null)
const selected = ref<AdminDepartmentDTO|null>(null)
const collapsed = ref(new Set<string>())
const form = ref({ name: '', parentId: noneParent, sortOrder: 0, remark: '' })

type FlatDepartment = AdminDepartmentDTO & { depth: number; hasChildren: boolean }

function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}

function flatten(nodes: AdminDepartmentDTO[], depth = 0, hideCollapsed = false): FlatDepartment[] {
  const rows: FlatDepartment[] = []
  for (const node of nodes) {
    const hasChildren = Boolean(node.children?.length)
    rows.push({ ...node, depth, hasChildren })
    if (hasChildren && (!hideCollapsed || !collapsed.value.has(node.id))) {
      rows.push(...flatten(node.children, depth + 1, hideCollapsed))
    }
  }
  return rows
}

const visibleRows = computed(() => flatten(items.value, 0, true))
const allRows = computed(() => flatten(items.value, 0, false))

function collectIds(nodes: AdminDepartmentDTO[]): string[] {
  const ids: string[] = []
  for (const node of nodes) {
    if (node.children?.length) {
      ids.push(node.id, ...collectIds(node.children))
    }
  }
  return ids
}

function descendantIds(node: AdminDepartmentDTO): Set<string> {
  const ids = new Set<string>([node.id])
  for (const child of node.children || []) {
    for (const id of descendantIds(child)) ids.add(id)
  }
  return ids
}

function findDepartment(id: string, nodes: AdminDepartmentDTO[] = items.value): AdminDepartmentDTO | undefined {
  for (const node of nodes) {
    if (node.id === id) return node
    const found = findDepartment(id, node.children || [])
    if (found) return found
  }
}

const parentOptions = computed(() => {
  const excluded = selected.value && dialog.value === 'edit' ? descendantIds(selected.value) : new Set<string>()
  return allRows.value.filter((row) => !excluded.has(row.id))
})

function isCollapsed(id: string) { return collapsed.value.has(id) }
function toggleCollapse(id: string) {
  const next = new Set(collapsed.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  collapsed.value = next
}
function expandAll() { collapsed.value = new Set() }
function collapseAll() { collapsed.value = new Set(collectIds(items.value)) }

async function load() {
  if (props.tenantReady !== true || props.tenantDisabled) {
    items.value = []
    return
  }
  loading.value = true
  error.value = ''
  try {
    const result = await desktop.listAdminDepartments()
    items.value = result.items || []
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}

async function save(operation: () => Promise<void>) {
  saving.value = true
  error.value = ''
  try { await operation() }
  catch (cause) { error.value = messageOf(cause) }
  finally { saving.value = false }
}

function resetForm(parentId = noneParent) {
  form.value = { name: '', parentId, sortOrder: 0, remark: '' }
  selected.value = null
}

function openCreate(parent?: AdminDepartmentDTO) {
  resetForm(parent?.id || noneParent)
  dialog.value = 'create'
}

function openEdit(item: AdminDepartmentDTO) {
  selected.value = item
  form.value = {
    name: item.name,
    parentId: item.parentId || noneParent,
    sortOrder: item.sortOrder,
    remark: item.remark || '',
  }
  dialog.value = 'edit'
}

function openDelete(item: AdminDepartmentDTO) {
  selected.value = item
  dialog.value = 'delete'
}

function closeDialog() { dialog.value = null }

function payload() {
  return {
    name: form.value.name.trim(),
    parentId: form.value.parentId === noneParent ? '' : form.value.parentId,
    sortOrder: Number(form.value.sortOrder) || 0,
    remark: form.value.remark.trim(),
  }
}

async function saveCreate() {
  if (!can('department.create')) return
  notice.value = ''
  await save(async () => {
    await desktop.createAdminDepartment(payload())
    closeDialog()
    await load()
    notice.value = '部门已创建，编码由系统生成且不可修改'
  })
}

async function saveEdit() {
  if (!selected.value || !can('department.update')) return
  notice.value = ''
  await save(async () => {
    await desktop.updateAdminDepartment(selected.value!.id, payload())
    closeDialog()
    await load()
    notice.value = '部门资料已更新'
  })
}

async function toggleStatus(item: AdminDepartmentDTO) {
  if (!can('department.disable')) return
  const next = item.status === 1 ? 0 : 1
  notice.value = ''
  await save(async () => {
    await desktop.setAdminDepartmentStatus(item.id, next)
    await load()
    notice.value = next === 1 ? '部门已启用' : '部门已停用'
  })
}

async function confirmDelete() {
  if (!selected.value || !can('department.update')) return
  notice.value = ''
  await save(async () => {
    await desktop.deleteAdminDepartment(selected.value!.id)
    closeDialog()
    await load()
    notice.value = '部门已删除'
  })
}

watch(() => [props.tenantReady, props.tenantDisabled] as const, ([ready, disabled]) => {
  if (ready === true && !disabled) void load()
  else items.value = []
})
onMounted(() => { void load() })
</script>

<template>
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="m-0 flex items-center gap-2 text-2xl font-semibold tracking-tight"><Network :size="22" />部门管理</h1>
        <p class="mt-1 mb-0 max-w-2xl text-sm text-fg-secondary">
          {{ tenantName ? `正在管理 ${tenantName} 的组织部门。` : '维护本餐厅的组织架构，员工可以归属到某个部门。' }}
          编码由系统自动生成，创建后只读。停用父级前需先停用全部启用中的子部门；有子部门或仍有员工归属时不能删除。
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button variant="outline" :disabled="loading || saving || !allRows.length" @click="expandAll"><ChevronsUpDown :size="16" />全部展开</Button>
        <Button variant="outline" :disabled="loading || saving || !allRows.length" @click="collapseAll"><ChevronsDownUp :size="16" />全部折叠</Button>
        <Button variant="outline" :disabled="loading || saving" @click="load"><RefreshCw :size="16" :class="{ 'animate-spin': loading }" />刷新</Button>
        <Button v-permission="'department.create'" :disabled="loading || saving || tenantReady!==true || tenantDisabled" @click="openCreate()"><Plus :size="16" />新建部门</Button>
      </div>
    </header>
    <Alert v-if="tenantReady!==true" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>请先在右上角选择要管理的租户，然后即可查看和创建部门。</AlertDescription></Alert>
    <Alert v-else-if="tenantDisabled" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>当前餐厅已停用，请先到「餐厅管理」里重新启用，才能管理部门。</AlertDescription></Alert>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <div class="overflow-x-auto rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>部门</TableHead>
            <TableHead>编码</TableHead>
            <TableHead>排序</TableHead>
            <TableHead>状态</TableHead>
            <TableHead>备注</TableHead>
            <TableHead class="text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="item in visibleRows" :key="item.id">
            <TableCell>
              <span class="flex items-center gap-1.5" :style="{ paddingLeft: `${item.depth * 16}px` }">
                <button
                  v-if="item.hasChildren"
                  type="button"
                  class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-ds-sm border-0 bg-transparent p-0 text-fg-muted hover:bg-surface-secondary hover:text-fg"
                  :aria-expanded="!isCollapsed(item.id)"
                  :title="isCollapsed(item.id) ? '展开' : '折叠'"
                  @click="toggleCollapse(item.id)"
                >
                  <ChevronRight v-if="isCollapsed(item.id)" :size="16" />
                  <ChevronDown v-else :size="16" />
                </button>
                <span v-else class="inline-block h-6 w-6 shrink-0" />
                <strong class="font-medium">{{ item.name }}</strong>
              </span>
            </TableCell>
            <TableCell class="text-xs text-fg-muted">{{ item.code }}</TableCell>
            <TableCell>{{ item.sortOrder }}</TableCell>
            <TableCell>
              <DsStatusTag :tone="item.status===1 ? 'success' : 'neutral'">{{ item.status===1 ? '已启用' : '已停用' }}</DsStatusTag>
            </TableCell>
            <TableCell class="max-w-[16rem] truncate text-sm text-fg-secondary">{{ item.remark || '—' }}</TableCell>
            <TableCell class="text-right">
              <div class="flex flex-wrap justify-end gap-1">
                <Button v-permission="'department.create'" variant="ghost" size="sm" :disabled="saving || item.status!==1" @click="openCreate(item)">新建下级</Button>
                <Button v-permission="'department.update'" variant="ghost" size="sm" :disabled="saving" @click="openEdit(item)">编辑</Button>
                <Button v-permission="'department.disable'" variant="ghost" size="sm" :disabled="saving" @click="toggleStatus(item)">{{ item.status===1 ? '停用' : '启用' }}</Button>
                <Button v-permission="'department.update'" variant="ghost" size="sm" :disabled="saving" @click="openDelete(item)"><Trash2 :size="14" />删除</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !items.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin" />正在载入部门…</div>
      <div v-else-if="!items.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><Network :size="16" />还没有部门，请先创建。</div>
    </div>

    <Dialog :open="dialog==='create' || dialog==='edit'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <form class="grid gap-4" @submit.prevent="dialog==='create' ? saveCreate() : saveEdit()">
          <DialogHeader>
            <DialogTitle>{{ dialog==='create' ? '新建部门' : '编辑部门' }}</DialogTitle>
            <DialogDescription v-if="dialog==='create'">名称必填。上级可选。编码将在保存后由系统生成，之后不能修改。</DialogDescription>
            <DialogDescription v-else-if="selected">编码 {{ selected.code }}，创建后只读。</DialogDescription>
          </DialogHeader>
          <div v-if="dialog==='edit' && selected" class="grid gap-2">
            <Label>编码</Label>
            <Input :model-value="selected.code" disabled />
          </div>
          <div class="grid gap-2">
            <Label>名称</Label>
            <Input v-model="form.name" required maxlength="128" />
          </div>
          <div class="grid gap-2">
            <Label>上级部门</Label>
            <Select :model-value="form.parentId" @update:model-value="(v) => (form.parentId = String(v ?? noneParent))">
              <SelectTrigger><SelectValue placeholder="无上级（顶级部门）" /></SelectTrigger>
              <SelectContent>
                <SelectItem :value="noneParent">无上级（顶级部门）</SelectItem>
                <SelectItem v-for="item in parentOptions" :key="item.id" :value="item.id" :disabled="item.status!==1 && item.id!==selected?.parentId">{{ '—'.repeat(item.depth) }}{{ item.name }}{{ item.status===1 ? '' : '（已停用）' }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="grid gap-2">
            <Label>排序</Label>
            <Input v-model.number="form.sortOrder" type="number" />
          </div>
          <div class="grid gap-2">
            <Label>备注</Label>
            <Input v-model="form.remark" maxlength="255" />
          </div>
          <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter>
            <Button type="button" variant="outline" @click="closeDialog">取消</Button>
            <Button type="submit" :disabled="saving">{{ dialog==='create' ? '创建' : '保存' }}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <Dialog :open="dialog==='delete'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>删除部门</DialogTitle>
          <DialogDescription v-if="selected">确定删除「{{ selected.name }}」吗？有子部门或仍有员工归属时无法删除，可改为停用。</DialogDescription>
        </DialogHeader>
        <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
        <DialogFooter>
          <Button type="button" variant="outline" @click="closeDialog">取消</Button>
          <Button variant="destructive" :disabled="saving" @click="confirmDelete">确认删除</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </section>
</template>
