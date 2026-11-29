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
import { AlertTriangle, ChevronDown, ChevronRight, LoaderCircle, Plus, RefreshCw, Trash2 } from '@lucide/vue'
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

const typeLabel: Record<string, string> = { directory: '目录', page: '菜单', action: '按钮' }
const audienceLabel: Record<string, string> = { platform: '仅平台', tenant: '仅租户', all: '平台和租户' }
const collapsed = ref(new Set<string>())

type FlatMenu = PlatformMenuDTO & { depth: number; hasChildren: boolean }

const allFlatMenus = computed(() => flatten(items.value, 0, false))
const visibleMenus = computed(() => flatten(items.value, 0, true))
const parentOptions = computed(() => {
  const exclude = new Set<string>()
  if (dialog.value === 'edit' && selected.value) {
    /** 按父子关系收集菜单节点。 */
    const collect = (node: PlatformMenuDTO) => {
      exclude.add(node.id)
      node.children?.forEach(collect)
    }
    collect(selected.value)
  }
  const allowed = allowedParentTypes(form.menuType)
  return allFlatMenus.value.filter((item) => !exclude.has(item.id) && allowed.includes(item.type))
})
const allowedTypes = computed(() => allowedChildTypes(parentType(form.parentId)))
const dialogTitle = computed(() => {
  const labels: Record<string, [string, string]> = {
    directory: ['新建目录', '编辑目录'],
    page: ['新建菜单', '编辑菜单'],
    action: ['新建按钮', '编辑按钮'],
  }
  const pair = labels[form.menuType] || labels.page
  return dialog.value === 'edit' ? pair[1] : pair[0]
})

/** 判断节点是否包含子节点。 */
function hasChildren(node: PlatformMenuDTO) {
  return Boolean(node.children?.length)
}
/** 把菜单树展平为一维列表。 */
function flatten(nodes: PlatformMenuDTO[], depth = 0, hideCollapsed = false): FlatMenu[] {
  const out: FlatMenu[] = []
  for (const node of nodes) {
    out.push({ ...node, depth, hasChildren: hasChildren(node) })
    if (node.children?.length && (!hideCollapsed || !collapsed.value.has(node.id))) {
      out.push(...flatten(node.children, depth + 1, hideCollapsed))
    }
  }
  return out
}
/** 按 ID 查找菜单节点。 */
function findMenu(id: string, nodes: PlatformMenuDTO[] = items.value): PlatformMenuDTO | undefined {
  for (const node of nodes) {
    if (node.id === id) return node
    const found = node.children?.length ? findMenu(id, node.children) : undefined
    if (found) return found
  }
}
/** 返回上级菜单的类型。 */
function parentType(parentId: string) {
  if (!parentId || parentId === rootValue) return ''
  return findMenu(parentId)?.type || ''
}
/** 返回当前菜单允许添加的子类型。 */
function allowedChildTypes(type: string) {
  if (!type) return ['directory', 'page']
  if (type === 'directory') return ['directory', 'page']
  if (type === 'page') return ['action']
  return []
}
/** 返回指定类型允许挂靠的上级类型。 */
function allowedParentTypes(menuType: string) {
  if (menuType === 'directory' || menuType === 'page') return ['directory']
  if (menuType === 'action') return ['page']
  return []
}
/** 返回当前菜单默认要添加的子类型。 */
function defaultChildType(type?: string) {
  if (type === 'directory') return 'page'
  if (type === 'page') return 'action'
  return 'directory'
}
/** 返回添加子菜单按钮的文案。 */
function addChildLabel(item: PlatformMenuDTO) {
  if (item.type === 'directory') return '添加菜单'
  if (item.type === 'page') return '添加按钮'
  return ''
}
/** 判断节点是否处于折叠状态。 */
function isCollapsed(id: string) {
  return collapsed.value.has(id)
}
/** 切换节点的展开或折叠。 */
function toggleCollapse(id: string) {
  const next = new Set(collapsed.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  collapsed.value = next
}
/** 收集节点及其子级的 ID。 */
function collectIds(nodes: PlatformMenuDTO[]): string[] {
  return nodes.flatMap((node) => [node.id, ...collectIds(node.children || [])])
}
/** 展开全部树节点。 */
function expandAll() { collapsed.value = new Set() }
/** 折叠全部树节点。 */
function collapseAll() {
  collapsed.value = new Set(collectIds(items.value).filter((id) => {
    const node = findMenu(id)
    return Boolean(node && hasChildren(node))
  }))
}
/** 上级菜单变化时校正类型和表单。 */
function onParentChange(value: string) {
  form.parentId = value
  const allowed = allowedChildTypes(parentType(value))
  if (!allowed.includes(form.menuType)) form.menuType = allowed[0] || 'page'
}
/** 菜单类型变化时校正可选项。 */
function onTypeChange(value: string) {
  form.menuType = value
  const allowed = allowedParentTypes(value)
  const parent = form.parentId === rootValue ? undefined : findMenu(form.parentId)
  if (value === 'action' && parent?.type !== 'page') form.parentId = rootValue
  else if ((value === 'directory' || value === 'page') && parent && !allowed.includes(parent.type)) form.parentId = rootValue
}
/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
/** 重置表单到空白或默认状态。 */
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
/** 关闭当前对话框。 */
function closeDialog() { dialog.value = null; selected.value = null }
/** 根据表单组装提交给接口的数据。 */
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
/** 加载当前页面所需的列表或详情数据。 */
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
/** 打开新建对话框。 */
function openCreate(parent?: PlatformMenuDTO) {
  resetForm(parent?.id || rootValue)
  form.menuType = defaultChildType(parent?.type)
  if (parent) form.audience = parent.audience || 'tenant'
  dialog.value = 'create'
}
/** 打开编辑对话框。 */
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
/** 打开删除确认对话框。 */
function openDelete(item: PlatformMenuDTO) {
  selected.value = item
  dialog.value = 'delete'
}
/** 保存当前表单数据。 */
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
/** 提交新建表单。 */
async function saveCreate() {
  await save(async () => {
    await desktop.createPlatformMenu(payload())
    closeDialog()
    await load()
    notice.value = '菜单已创建。若这是新的租户菜单，需要在角色里勾选后才会出现在对应账号的侧栏。超级管理员会自动获得该菜单。'
    emit('menus-changed')
  })
}
/** 提交编辑表单。 */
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
/** 确认并执行删除。 */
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
/** 切换菜单的显示或隐藏。 */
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
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-nowrap items-center justify-between gap-3">
      <h1 class="m-0 text-xl font-semibold tracking-tight">菜单与路由</h1>
      <Button :disabled="loading || saving" @click="openCreate()"><Plus :size="16" />新建菜单</Button>
    </header>
    <div class="flex flex-nowrap items-center justify-end gap-2">
      <Button variant="outline" :disabled="loading || saving || !allFlatMenus.length" @click="expandAll">全部展开</Button>
      <Button variant="outline" :disabled="loading || saving || !allFlatMenus.length" @click="collapseAll">全部折叠</Button>
      <Button variant="outline" :disabled="loading || saving" @click="load"><RefreshCw :size="16" :class="{ 'animate-spin motion-reduce:animate-none': loading }" />刷新</Button>
    </div>
    <Alert v-if="notice" class="border-success/20 bg-success-subtle text-success"><AlertDescription>{{ notice }}</AlertDescription></Alert>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="loading && !allFlatMenus.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入菜单定义…</div>
    <div v-else class="overflow-x-auto rounded-ds-lg border border-border bg-surface shadow-card">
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
          <TableRow v-if="!allFlatMenus.length">
            <TableCell colspan="8">
              <div class="flex flex-col items-center justify-center gap-2 px-4 py-12 text-center text-sm text-fg-muted">
                <span>还没有菜单定义。</span>
                <Button :disabled="loading || saving" @click="openCreate()"><Plus :size="16" />新建菜单</Button>
              </div>
            </TableCell>
          </TableRow>
          <TableRow v-for="item in visibleMenus" :key="item.id">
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
                <AppNavIcon :name="item.icon" :size="16" />
                <strong class="font-medium">{{ item.name }}</strong>
                <span class="text-xs text-fg-muted">{{ typeLabel[item.type] || item.type }}</span>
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
                <Button v-if="addChildLabel(item)" variant="ghost" size="sm" :disabled="saving" @click="openCreate(item)">{{ addChildLabel(item) }}</Button>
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
              <Select :model-value="form.menuType" @update:model-value="(v) => onTypeChange(String(v ?? 'page'))">
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-if="allowedTypes.includes('directory')" value="directory">目录（仅分组）</SelectItem>
                  <SelectItem v-if="allowedTypes.includes('page')" value="page">菜单（页面）</SelectItem>
                  <SelectItem v-if="allowedTypes.includes('action')" value="action">按钮（不在侧栏显示）</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2">
              <Label>上级菜单</Label>
              <Select :model-value="form.parentId" :disabled="form.menuType==='action' && !parentOptions.length" @update:model-value="(v) => onParentChange(String(v ?? rootValue))">
                <SelectTrigger><SelectValue placeholder="顶级" /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-if="form.menuType!=='action'" :value="rootValue">无（顶级）</SelectItem>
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
            {{ form.menuType==='action' ? '启用该按钮（取消后角色授权树中不再出现）' : '在侧栏显示（取消后仍保留定义，只是登录后看不到）' }}
          </label>
          <p class="m-0 text-xs text-fg-muted">目录下面只能挂菜单或子目录，菜单下面只能挂按钮。菜单的路由需对应桌面已有页面，例如 pos、catalog、users；没有对应页面时会进入占位页。按钮可填写操作标识，不会出现在侧栏。</p>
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
