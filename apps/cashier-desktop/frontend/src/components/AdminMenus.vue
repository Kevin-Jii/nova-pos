<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DsStatusTag } from '@/design-system/components'
import { computed, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, LoaderCircle, PanelLeft, Plus, RefreshCw, Trash2 } from '@lucide/vue'
import { desktop } from '../api/desktop'
import AppNavIcon from './AppNavIcon.vue'
import type { CreatePlatformMenuInput, PlatformMenuDTO, PlatformPermissionOptionDTO } from '../types/desktop'

const emit = defineEmits<{ (event: 'menus-changed'): void }>()

const items = ref<PlatformMenuDTO[]>([])
const permissions = ref<PlatformPermissionOptionDTO[]>([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const dialog = ref<'create' | 'edit' | 'delete' | null>(null)
const selected = ref<PlatformMenuDTO | null>(null)
const rootValue = '__root__'

const form = reactive({
  name: '',
  route: '',
  icon: 'layout-grid',
  parentId: rootValue,
  menuType: 'page',
  sortOrder: '0',
  visible: true,
  permissionCode: '',
  audience: 'tenant',
})

const typeLabel: Record<string, string> = { directory: '目录', page: '页面', action: '按钮' }
const audienceLabel: Record<string, string> = { platform: '仅平台', tenant: '仅租户', all: '平台和租户' }

const flatMenus = computed(() => flatten(items.value))
const parentOptions = computed(() => {
  const exclude = new Set<string>()
  if (dialog.value === 'edit' && selected.value) {
    const collect = (node: PlatformMenuDTO) => {
      exclude.add(node.id)
      node.children?.forEach(collect)
    }
    collect(selected.value)
  }
  return flatMenus.value.filter((item) => !exclude.has(item.id))
})

function flatten(nodes: PlatformMenuDTO[], depth = 0): Array<PlatformMenuDTO & { depth: number }> {
  const out: Array<PlatformMenuDTO & { depth: number }> = []
  for (const node of nodes) {
    out.push({ ...node, depth })
    if (node.children?.length) out.push(...flatten(node.children, depth + 1))
  }
  return out
}
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
function resetForm(parentId = rootValue) {
  form.name = ''
  form.route = ''
  form.icon = 'layout-grid'
  form.parentId = parentId
  form.menuType = 'page'
  form.sortOrder = '0'
  form.visible = true
  form.permissionCode = ''
  form.audience = 'tenant'
  selected.value = null
}
function closeDialog() { dialog.value = null; selected.value = null }
function payload(): CreatePlatformMenuInput {
  return {
    name: form.name.trim(),
    route: form.route.trim(),
    icon: form.icon.trim(),
    parentId: form.parentId === rootValue ? '' : form.parentId,
    menuType: form.menuType,
    sortOrder: Number.parseInt(form.sortOrder, 10) || 0,
    visible: form.visible,
    permissionCode: form.permissionCode.trim(),
    audience: form.audience,
  }
}
async function load() {
  loading.value = true
  error.value = ''
  try {
    const [tree, options] = await Promise.all([
      desktop.listPlatformMenus(),
      desktop.listPlatformMenuPermissionOptions(),
    ])
    items.value = tree
    permissions.value = options
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}
function openCreate(parent?: PlatformMenuDTO) {
  resetForm(parent?.id || rootValue)
  if (parent) form.audience = parent.audience || 'tenant'
  dialog.value = 'create'
}
function openEdit(item: PlatformMenuDTO) {
  selected.value = item
  form.name = item.name
  form.route = item.route || ''
  form.icon = item.icon || 'layout-grid'
  form.parentId = item.parentId || rootValue
  form.menuType = item.type || 'page'
  form.sortOrder = String(item.sortOrder ?? 0)
  form.visible = item.visible
  form.permissionCode = item.permissionCode || ''
  form.audience = item.audience || 'all'
  dialog.value = 'edit'
}
function openDelete(item: PlatformMenuDTO) {
  selected.value = item
  dialog.value = 'delete'
}
async function save(operation: () => Promise<void>) {
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    await operation()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
async function saveCreate() {
  await save(async () => {
    await desktop.createPlatformMenu(payload())
    closeDialog()
    await load()
    notice.value = '菜单已创建。若这是新的租户菜单，需要在角色里勾选后才会出现在对应账号的侧栏。超级管理员会自动获得该菜单。'
    emit('menus-changed')
  })
}
async function saveEdit() {
  if (!selected.value) return
  const id = selected.value.id
  await save(async () => {
    await desktop.updatePlatformMenu(id, payload())
    closeDialog()
    await load()
    notice.value = '菜单已更新'
    emit('menus-changed')
  })
}
async function confirmDelete() {
  if (!selected.value) return
  const id = selected.value.id
  await save(async () => {
    await desktop.deletePlatformMenu(id)
    closeDialog()
    await load()
    notice.value = '菜单已删除'
    emit('menus-changed')
  })
}
async function toggleVisible(item: PlatformMenuDTO) {
  await save(async () => {
    await desktop.updatePlatformMenu(item.id, {
      name: item.name,
      route: item.route || '',
      icon: item.icon || '',
      parentId: item.parentId || '',
      menuType: item.type,
      sortOrder: item.sortOrder,
      visible: !item.visible,
      permissionCode: item.permissionCode || '',
      audience: item.audience || 'all',
    })
    await load()
    notice.value = item.visible ? '菜单已隐藏，不会再出现在侧栏' : '菜单已重新显示'
    emit('menus-changed')
  })
}
onMounted(() => { void load() })
</script>

<template>
  <section class="flex min-h-0 flex-1 flex-col gap-4 p-6">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="m-0 flex items-center gap-2 text-lg font-semibold text-fg"><PanelLeft :size="20" />菜单与路由</h1>
        <p class="m-0 mt-1 max-w-2xl text-sm text-fg-muted">这里配置桌面端的系统菜单定义，全平台共用一份。名称、图标、路由和排序会直接反映到登录后的左侧栏。租户账号能否看到某一项，还要在「角色」里勾选对应菜单。</p>
      </div>
      <div class="flex items-center gap-2">
        <Button variant="outline" :disabled="loading || saving" @click="load"><RefreshCw :size="16" :class="{ 'animate-spin': loading }" />刷新</Button>
        <Button :disabled="loading || saving" @click="openCreate()"><Plus :size="16" />新建菜单</Button>
      </div>
    </header>
    <Alert v-if="notice" class="border-border bg-surface"><AlertDescription>{{ notice }}</AlertDescription></Alert>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="loading && !flatMenus.length" class="flex items-center gap-2 text-sm text-fg-muted"><LoaderCircle class="animate-spin" />正在载入菜单定义…</div>
    <div v-else class="overflow-hidden rounded-ds-md border border-border bg-surface">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>名称</TableHead>
            <TableHead>编码</TableHead>
            <TableHead>路由</TableHead>
            <TableHead>类型</TableHead>
            <TableHead>受众</TableHead>
            <TableHead>排序</TableHead>
            <TableHead>状态</TableHead>
            <TableHead class="text-right">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-if="!flatMenus.length">
            <TableCell colspan="8" class="py-8 text-center text-sm text-fg-muted">还没有菜单定义。请先创建，或确认数据库迁移已执行。</TableCell>
          </TableRow>
          <TableRow v-for="item in flatMenus" :key="item.id">
            <TableCell>
              <span class="flex items-center gap-2" :style="{ paddingLeft: `${item.depth * 16}px` }">
                <AppNavIcon :name="item.icon" :size="16" />
                <strong class="font-medium">{{ item.name }}</strong>
              </span>
            </TableCell>
            <TableCell class="text-xs text-fg-muted">{{ item.code }}</TableCell>
            <TableCell class="text-sm">{{ item.route || '—' }}</TableCell>
            <TableCell>{{ typeLabel[item.type] || item.type }}</TableCell>
            <TableCell>{{ audienceLabel[item.audience || 'all'] || item.audience }}</TableCell>
            <TableCell>{{ item.sortOrder }}</TableCell>
            <TableCell>
              <DsStatusTag :tone="item.visible ? 'success' : 'neutral'">{{ item.visible ? '显示' : '隐藏' }}</DsStatusTag>
            </TableCell>
            <TableCell class="text-right">
              <div class="flex justify-end gap-1">
                <Button variant="ghost" size="sm" :disabled="saving" @click="openCreate(item)">添加子级</Button>
                <Button variant="ghost" size="sm" :disabled="saving" @click="openEdit(item)">编辑</Button>
                <Button variant="ghost" size="sm" :disabled="saving" @click="toggleVisible(item)">{{ item.visible ? '隐藏' : '显示' }}</Button>
                <Button variant="ghost" size="sm" :disabled="saving" @click="openDelete(item)"><Trash2 :size="14" />删除</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <Dialog :open="dialog==='create' || dialog==='edit'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <form class="grid gap-4" @submit.prevent="dialog==='create'?saveCreate():saveEdit()">
          <DialogHeader>
            <DialogTitle>{{ dialog==='create' ? '新建菜单' : '编辑菜单' }}</DialogTitle>
            <DialogDescription v-if="dialog==='edit' && selected">编码由系统生成，创建后不可修改：{{ selected.code }}</DialogDescription>
            <DialogDescription v-else>编码会在保存时由系统按路由自动生成，例如 menu.catalog。</DialogDescription>
          </DialogHeader>
          <div class="grid gap-3 sm:grid-cols-2">
            <div class="grid gap-2">
              <Label>名称</Label>
              <Input v-model="form.name" required maxlength="64" placeholder="例如：商品" />
            </div>
            <div class="grid gap-2">
              <Label>路由</Label>
              <Input v-model="form.route" maxlength="128" :required="form.menuType!=='directory'" placeholder="例如：catalog" />
            </div>
            <div class="grid gap-2">
              <Label>图标</Label>
              <div class="flex items-center gap-2">
                <AppNavIcon :name="form.icon" :size="18" />
                <Input v-model="form.icon" maxlength="64" placeholder="Lucide 图标名，如 package" />
              </div>
            </div>
            <div class="grid gap-2">
              <Label>排序</Label>
              <Input v-model="form.sortOrder" type="number" min="0" max="9999" />
            </div>
            <div class="grid gap-2">
              <Label>类型</Label>
              <Select :model-value="form.menuType" @update:model-value="(v) => form.menuType = String(v ?? 'page')">
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="directory">目录（仅分组）</SelectItem>
                  <SelectItem value="page">页面</SelectItem>
                  <SelectItem value="action">按钮（不在侧栏显示）</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2">
              <Label>上级菜单</Label>
              <Select :model-value="form.parentId" @update:model-value="(v) => form.parentId = String(v ?? rootValue)">
                <SelectTrigger><SelectValue placeholder="顶级菜单" /></SelectTrigger>
                <SelectContent>
                  <SelectItem :value="rootValue">无（顶级）</SelectItem>
                  <SelectItem v-for="item in parentOptions" :key="item.id" :value="item.id">{{ '—'.repeat(item.depth) }}{{ item.name }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2">
              <Label>受众</Label>
              <Select :model-value="form.audience" @update:model-value="(v) => form.audience = String(v ?? 'tenant')">
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="platform">仅平台管理员</SelectItem>
                  <SelectItem value="tenant">仅租户账号</SelectItem>
                  <SelectItem value="all">平台和租户都可见</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2">
              <Label>关联权限码（可选）</Label>
              <Select :model-value="form.permissionCode || rootValue" @update:model-value="(v) => form.permissionCode = String(v === rootValue ? '' : v ?? '')">
                <SelectTrigger><SelectValue placeholder="不关联" /></SelectTrigger>
                <SelectContent>
                  <SelectItem :value="rootValue">不关联</SelectItem>
                  <SelectItem v-for="item in permissions" :key="item.id" :value="item.code">{{ item.name }} · {{ item.code }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
          <label class="flex items-center gap-2 text-sm">
            <input v-model="form.visible" type="checkbox" class="h-4 w-4 accent-primary">
            在侧栏显示（取消后仍保留定义，只是登录后看不到）
          </label>
          <p class="m-0 text-xs text-fg-muted">路由需对应桌面已有页面，例如 pos、catalog、users、roles、shifts、settings、tables、restaurants、menus。没有对应页面时会进入占位页，不会报错。</p>
          <Alert v-if="error && dialog" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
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
          <DialogTitle>删除菜单</DialogTitle>
          <DialogDescription>删除「{{ selected?.name }}」后无法恢复。若仍有角色勾选了该菜单，或它还有子菜单，系统会拒绝删除。</DialogDescription>
        </DialogHeader>
        <Alert v-if="error && dialog==='delete'" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
        <DialogFooter>
          <Button type="button" variant="outline" @click="closeDialog">取消</Button>
          <Button type="button" :disabled="saving" @click="confirmDelete"><Trash2 :size="16" />确认删除</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </section>
</template>
