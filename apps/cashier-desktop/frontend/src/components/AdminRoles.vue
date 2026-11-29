<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DsStatusTag } from '@/design-system/components'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, ChevronLeft, ChevronRight, KeyRound, LoaderCircle, Plus, RefreshCw, Search, Shield, UserPlus, X } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import RoleMenuTree from './RoleMenuTree.vue'
import type { AdminMenuDTO, AdminPermissionTreeDTO, AdminRoleDetailDTO, AdminRoleMemberPageDTO, AdminRolePageDTO } from '../types/desktop'

const props = defineProps<{ permissions: string[]; currentUserId: string; dataScope?: string; tenantReady?: boolean; tenantDisabled?: boolean; tenantName?: string }>()
const emit = defineEmits<{ (event: 'session-invalidated'): void }>()

const page = ref<AdminRolePageDTO>({ items: [], page: 1, pageSize: 12, total: 0 })
const keyword = ref(''); const status = ref(0); const listLoading = ref(false); const saving = ref(false); const error = ref(''); const notice = ref('')
const tree = ref<AdminPermissionTreeDTO>({ modules: [], menus: [] }); const treeLoading = ref(false)
const dialog = ref<'create'|'edit'|null>(null); const memberDialog = ref(false)
const selected = ref<AdminRoleDetailDTO|null>(null)
const form = reactive({ code: '', name: '', dataScope: 'assigned_stores', permissionIds: [] as string[], menuIds: [] as string[] })
const members = ref<AdminRoleMemberPageDTO>({ items: [], page: 1, pageSize: 8, total: 0 })
const candidates = ref<AdminRoleMemberPageDTO>({ items: [], page: 1, pageSize: 8, total: 0 })
const memberKeyword = ref(''); const candidateKeyword = ref(''); const membersLoading = ref(false); const candidatesLoading = ref(false)

const { can } = usePermission()
const isTenantAdmin = computed(() => props.dataScope === 'tenant' || props.dataScope === 'platform')
const pages = computed(() => Math.max(1, Math.ceil(page.value.total / page.value.pageSize)))
const memberPages = computed(() => Math.max(1, Math.ceil(members.value.total / members.value.pageSize)))
const candidatePages = computed(() => Math.max(1, Math.ceil(candidates.value.total / candidates.value.pageSize)))
const scopeLabel: Record<string, string> = { self: '本人', assigned_stores: '指定门店', tenant: '全租户' }
/** 判断角色是否为内置超级管理员。 */
function isSuperAdminRole(role?: { code: string; builtIn: boolean } | null) { return Boolean(role && role.builtIn && role.code === 'super_admin') }
/** 判断角色是否为内置门店管理员。 */
function isStoreAdminRole(role?: { code: string; builtIn: boolean } | null) { return Boolean(role && role.builtIn && role.code === 'store_admin') }
/** 判断角色是否受保护、不可随意删除或改编码。 */
function isProtected(role?: { code: string; builtIn: boolean } | null) { return isSuperAdminRole(role) || (isStoreAdminRole(role) && !isTenantAdmin.value) }
/** 判断角色的数据范围是否被锁定。 */
function isScopeLocked(role?: { code: string; builtIn: boolean } | null) { return isSuperAdminRole(role) || isStoreAdminRole(role) }
/** 判断当前用户是否可以停用该角色。 */
function canDisable(role?: { code: string; builtIn: boolean } | null) { return can('role.disable') && !isSuperAdminRole(role) && !isStoreAdminRole(role) }
const grantsLocked = computed(() => isProtected(selected.value) || !can('role.permission.assign'))
const visiblePermissionIds = computed(() => new Set(tree.value.modules.flatMap((module) => module.permissions.map((item) => item.id))))
/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
/** 在权限变更可能影响自己时刷新或作废会话。 */
function maybeInvalidate(role: AdminRoleDetailDTO | null, membersPage?: AdminRoleMemberPageDTO) {
  const list = membersPage?.items ?? members.value.items
  if (list.some((item) => item.id === props.currentUserId) || (role && role.code === 'super_admin' && role.builtIn)) {
    // session may already have been revoked server-side; caller decides when to emit
  }
  return list.some((item) => item.id === props.currentUserId)
}

let listGeneration = 0
/** 加载当前页面所需的列表或详情数据。 */
async function load(target = page.value.page) {
  if (props.tenantReady !== true || props.tenantDisabled) {
    page.value = { items: [], page: 1, pageSize: page.value.pageSize, total: 0 }
    return
  }
  const generation = ++listGeneration
  listLoading.value = true; error.value = ''
  try {
    const result = await desktop.listAdminRoles({ keyword: keyword.value.trim(), status: status.value, page: target, pageSize: page.value.pageSize })
    if (generation === listGeneration) page.value = result
  } catch (cause) { if (generation === listGeneration) error.value = messageOf(cause) }
  finally { if (generation === listGeneration) listLoading.value = false }
}
/** 加载权限和菜单树。 */
async function loadTree() {
  if (props.tenantReady !== true || props.tenantDisabled) { tree.value = { modules: [], menus: [] }; return }
  if (!can('role.read')) return
  treeLoading.value = true
  try { tree.value = await desktop.getAdminPermissionTree() }
  catch (cause) { error.value = messageOf(cause) }
  finally { treeLoading.value = false }
}
/** 加载角色成员列表。 */
async function loadMembers(roleId: string, target = 1) {
  membersLoading.value = true
  try { members.value = await desktop.listAdminRoleMembers(roleId, { keyword: memberKeyword.value.trim(), page: target, pageSize: members.value.pageSize }) }
  catch (cause) { error.value = messageOf(cause) }
  finally { membersLoading.value = false }
}
/** 加载可加入角色的用户列表。 */
async function loadCandidates(roleId: string, target = 1) {
  if (!can('role.member.assign')) return
  candidatesLoading.value = true
  try { candidates.value = await desktop.listAdminRoleMemberCandidates(roleId, { keyword: candidateKeyword.value.trim(), page: target, pageSize: candidates.value.pageSize }) }
  catch (cause) { error.value = messageOf(cause) }
  finally { candidatesLoading.value = false }
}
/** 保存当前角色管理表单。 */
async function save(operation: () => Promise<void>) { saving.value = true; error.value = ''; try { await operation() } catch (cause) { error.value = messageOf(cause) } finally { saving.value = false } }
/** 重置表单到空白或默认状态。 */
function resetForm() { form.code = ''; form.name = ''; form.dataScope = 'assigned_stores'; form.permissionIds = []; form.menuIds = [] }
/** 关闭当前对话框。 */
function closeDialog() { dialog.value = null }
/** 打开并准备新建角色。 */
function createRole() { resetForm(); selected.value = null; dialog.value = 'create' }
/** 打开并填充要编辑的角色。 */
async function editRole(role: AdminRoleDetailDTO) {
  error.value = ''
  try {
    selected.value = await desktop.getAdminRole(role.id)
    form.code = selected.value.code; form.name = selected.value.name; form.dataScope = selected.value.dataScope
    const ids = selected.value.permissions.map((item) => item.id)
    form.permissionIds = isTenantAdmin.value ? ids : ids.filter((id) => visiblePermissionIds.value.has(id))
    form.menuIds = selected.value.menus.map((item) => item.id)
    dialog.value = 'edit'
    await loadMembers(selected.value.id, 1)
  } catch (cause) { error.value = messageOf(cause) }
}
/** 提交新建表单。 */
async function saveCreate() {
  if (!can('role.create')) return
  notice.value = ''
  await save(async () => {
    await desktop.createAdminRole({ code: form.code.trim(), name: form.name.trim(), dataScope: form.dataScope, permissionIds: can('role.permission.assign') ? form.permissionIds : [], menuIds: can('role.permission.assign') ? form.menuIds : [] })
    closeDialog(); await load(1); notice.value = '角色创建成功'
  })
}
/** 保存角色或用户的基础资料。 */
async function saveProfile() {
  if (!selected.value || !can('role.update')) return
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.updateAdminRole(selected.value!.id, { name: form.name.trim(), dataScope: form.dataScope })
    const invalidate = maybeInvalidate(selected.value)
    closeDialog()
    await load()
    notice.value = '角色资料已更新'
    if (invalidate) emit('session-invalidated')
  })
}
/** 保存角色的权限和菜单分配。 */
async function savePermissions() {
  if (!selected.value || !can('role.permission.assign') || isProtected(selected.value)) return
  const targetID = selected.value.id
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.replaceAdminRolePermissions(targetID, form.permissionIds, form.menuIds)
    const invalidate = maybeInvalidate(selected.value)
    closeDialog()
    await load()
    notice.value = '权限已更新，相关会话已失效'
    if (invalidate) emit('session-invalidated')
  })
}
/** 切换当前记录的启用或停用状态。 */
async function toggleStatus(role: AdminRoleDetailDTO) {
  if (!canDisable(role)) return
  const next = role.status === 1 ? 2 : 1
  notice.value = ''
  await save(async () => {
    const updated = await desktop.setAdminRoleStatus(role.id, next)
    await load(); notice.value = next === 1 ? '角色已启用' : '角色已停用'
    if (role.memberCount > 0 && maybeInvalidate(updated, { items: [], page: 1, pageSize: 1, total: 0 })) {
      // If current user might be a member, refresh session after disable/enable of their role.
    }
    if (updated.id) {
      try {
        const currentMembers = await desktop.listAdminRoleMembers(updated.id, { keyword: '', page: 1, pageSize: 100 })
        if (currentMembers.items.some((item) => item.id === props.currentUserId)) emit('session-invalidated')
      } catch { /* ignore follow-up load errors after status change */ }
    }
  })
}
/** 打开角色成员管理对话框。 */
async function openMembers(role: AdminRoleDetailDTO) {
  error.value = ''; selected.value = await desktop.getAdminRole(role.id)
  memberKeyword.value = ''; candidateKeyword.value = ''
  await loadMembers(selected.value.id, 1); await loadCandidates(selected.value.id, 1)
  memberDialog.value = true
}
/** 把选中的用户加入角色。 */
async function addMember(userId: string) {
  if (!selected.value || !can('role.member.assign')) return
  const roleId = selected.value.id
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.addAdminRoleMember(roleId, userId)
    await Promise.all([loadMembers(roleId, members.value.page), loadCandidates(roleId, 1), load()])
    notice.value = '已加入角色，该员工会话已失效'
    if (userId === props.currentUserId) { memberDialog.value = false; closeDialog(); emit('session-invalidated') }
  })
}
/** 把用户从角色中移除。 */
async function removeMember(userId: string) {
  if (!selected.value || !can('role.member.assign')) return
  const roleId = selected.value.id
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.removeAdminRoleMember(roleId, userId)
    await Promise.all([loadMembers(roleId, 1), loadCandidates(roleId, 1), load()])
    notice.value = '已移出角色，该员工会话已失效'
    if (userId === props.currentUserId) { memberDialog.value = false; closeDialog(); emit('session-invalidated') }
  })
}
/** 展开或收起权限模块。 */
function toggleModule(modulePermissions: string[], checked: boolean) {
  const set = new Set(form.permissionIds)
  for (const id of modulePermissions) { if (checked) set.add(id); else set.delete(id) }
  form.permissionIds = Array.from(set)
}
/** 在模块全选状态变化时同步其子权限。 */
function onModuleChange(ids: string[], event: Event) {
  const target = event.target as HTMLInputElement
  toggleModule(ids, target.checked)
}

type MenuTreeNode = AdminMenuDTO & { children: MenuTreeNode[] }

const menuForest = computed(() => {
  const items = [...tree.value.menus].sort((a, b) => a.sortOrder - b.sortOrder || a.code.localeCompare(b.code))
  const nodes = new Map<string, MenuTreeNode>()
  for (const item of items) nodes.set(item.id, { ...item, children: [] })
  const roots: MenuTreeNode[] = []
  for (const item of items) {
    const node = nodes.get(item.id)!
    const parent = item.parentId ? nodes.get(item.parentId) : undefined
    if (parent) parent.children.push(node)
    else roots.push(node)
  }
  return roots
})

/** 收集当前已勾选的菜单 ID。 */
function collectMenuIds(node: MenuTreeNode): string[] {
  return [node.id, ...node.children.flatMap(collectMenuIds)]
}

/** 返回指定菜单的全部祖先 ID。 */
function menuAncestors(id: string): string[] {
  const byId = new Map(tree.value.menus.map((item) => [item.id, item]))
  const ancestors: string[] = []
  let current = byId.get(id)
  while (current?.parentId) {
    ancestors.push(current.parentId)
    current = byId.get(current.parentId)
  }
  return ancestors
}

/** 判断菜单是否被完全勾选。 */
function isMenuChecked(id: string) {
  return form.menuIds.includes(id)
}

/** 判断菜单是否处于半选状态。 */
function isMenuIndeterminate(node: MenuTreeNode) {
  const descendantIds = collectMenuIds(node).slice(1)
  if (!descendantIds.length) return false
  const selectedCount = descendantIds.filter((id) => form.menuIds.includes(id)).length
  return selectedCount > 0 && selectedCount < descendantIds.length
}

/** 处理菜单勾选变化并同步祖先和子级。 */
function onToggleMenu(node: MenuTreeNode, event: Event) {
  const target = event.target as HTMLInputElement | null
  toggleMenu(node, Boolean(target?.checked))
}
/** 切换菜单的勾选状态。 */
function toggleMenu(node: MenuTreeNode, checked: boolean) {
  if (grantsLocked.value) return
  const related = new Set([...collectMenuIds(node), ...menuAncestors(node.id)])
  if (checked) {
    form.menuIds = Array.from(new Set([...form.menuIds, ...related]))
    return
  }
  const drop = new Set(collectMenuIds(node))
  form.menuIds = form.menuIds.filter((id) => !drop.has(id))
}

/** 判断权限模块是否全部勾选。 */
function moduleChecked(ids: string[]) { return ids.length > 0 && ids.every((id) => form.permissionIds.includes(id)) }

let timer = 0; let memberTimer = 0; let candidateTimer = 0
watch(keyword, () => { window.clearTimeout(timer); timer = window.setTimeout(() => load(1), 350) })
watch(status, () => load(1))
watch(memberKeyword, () => { window.clearTimeout(memberTimer); memberTimer = window.setTimeout(() => { if (selected.value) void loadMembers(selected.value.id, 1) }, 350) })
watch(candidateKeyword, () => { window.clearTimeout(candidateTimer); candidateTimer = window.setTimeout(() => { if (selected.value) void loadCandidates(selected.value.id, 1) }, 350) })
onBeforeUnmount(() => { window.clearTimeout(timer); window.clearTimeout(memberTimer); window.clearTimeout(candidateTimer) })
watch(() => [props.tenantReady, props.tenantDisabled] as const, ([ready, disabled]) => {
  if (ready === true && !disabled) { void load(1); void loadTree() }
  else { page.value = { items: [], page: 1, pageSize: page.value.pageSize, total: 0 }; tree.value = { modules: [], menus: [] } }
})
onMounted(() => { if (props.tenantReady === true && !props.tenantDisabled) { void load(1); void loadTree() } })
</script>

<template>
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-nowrap items-center justify-between gap-3">
      <h1 class="m-0 text-xl font-semibold tracking-tight">角色与权限</h1>
    </header>
    <Alert v-if="tenantReady!==true"><AlertTriangle :size="16" /><AlertDescription>请先在右上角选择要管理的租户，然后即可查看和配置角色权限。</AlertDescription></Alert>
    <Alert v-else-if="tenantDisabled"><AlertTriangle :size="16" /><AlertDescription>当前餐厅已停用，请先到「餐厅管理」里重新启用，才能管理角色。</AlertDescription></Alert>
    <div class="flex flex-nowrap items-center gap-2">
      <div class="relative w-64 max-w-full shrink-0">
        <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
        <Input v-model="keyword" class="pl-9" placeholder="搜索角色编码或名称" />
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
        <Button v-permission="'role.create'" :disabled="saving || treeLoading || tenantReady!==true || tenantDisabled" @click="createRole">
          <Plus :size="16"/>新建角色
        </Button>
      </div>
    </div>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>角色</TableHead>
            <TableHead>数据范围</TableHead>
            <TableHead>权限</TableHead>
            <TableHead>成员</TableHead>
            <TableHead>状态</TableHead>
            <TableHead class="w-[1%]" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="role in page.items" :key="role.id">
            <TableCell>
              <div class="flex items-center gap-2.5">
                <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-primary"><Shield :size="14"/></span>
                <div>
                  <strong class="block text-sm text-fg">{{ role.name }}</strong>
                  <small class="text-xs text-fg-muted">{{ role.code }}<template v-if="role.builtIn"> · 内置</template></small>
                </div>
              </div>
            </TableCell>
            <TableCell>{{ scopeLabel[role.dataScope] || role.dataScope }}</TableCell>
            <TableCell>{{ role.permissions.length }} 项</TableCell>
            <TableCell>{{ role.memberCount }} 人</TableCell>
            <TableCell><DsStatusTag :tone="role.status===1 ? 'success' : 'neutral'">{{ role.status===1?'已启用':'已停用' }}</DsStatusTag></TableCell>
            <TableCell>
              <div class="flex flex-wrap justify-end gap-1">
                <Button v-if="can('role.update') || can('role.permission.assign')" variant="ghost" size="sm" @click="editRole(role)"><KeyRound :size="15"/>配置</Button>
                <Button v-if="can('role.read') || can('role.member.assign')" variant="ghost" size="sm" @click="openMembers(role)"><UserPlus :size="15"/>成员</Button>
                <Button v-if="canDisable(role)" variant="ghost" size="sm" @click="toggleStatus(role)">{{ role.status===1?'停用':'启用' }}</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="listLoading && !page.items.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入角色…</div>
      <div v-else-if="!page.items.length" class="flex flex-col items-center justify-center gap-2 px-4 py-12 text-center text-sm text-fg-muted">
        <Shield />
        <span>{{ keyword || status ? '没有符合条件的角色，试试清除筛选。' : '还没有角色。' }}</span>
      </div>
    </div>
    <footer class="flex items-center justify-between text-sm text-fg-muted">
      <span>共 {{ page.total }} 个角色 · 第 {{ page.page }}/{{ pages }} 页</span>
      <div class="flex gap-1">
        <Button variant="outline" size="icon" class="h-8 w-8" :disabled="listLoading||page.page<=1" @click="load(page.page-1)"><ChevronLeft :size="16"/></Button>
        <Button variant="outline" size="icon" class="h-8 w-8" :disabled="listLoading||page.page>=pages" @click="load(page.page+1)"><ChevronRight :size="16"/></Button>
      </div>
    </footer>

    <Dialog :open="Boolean(dialog)" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
        <form class="grid gap-4" @submit.prevent="dialog==='create'?saveCreate():saveProfile()">
          <DialogHeader>
            <DialogTitle>{{ dialog==='create'?'新建角色':'管理角色' }}</DialogTitle>
            <DialogDescription v-if="selected">{{ selected.name }} · {{ selected.code }}<template v-if="selected.builtIn"> · 内置</template></DialogDescription>
          </DialogHeader>
          <div class="grid gap-3 sm:grid-cols-2">
            <div v-if="dialog==='create'" class="grid gap-2">
              <Label>编码</Label>
              <Input v-model="form.code" required maxlength="64" pattern="[A-Za-z0-9._-]+" autocomplete="off" />
            </div>
            <div class="grid gap-2">
              <Label>名称</Label>
              <Input v-model="form.name" required maxlength="128" />
            </div>
          </div>
          <fieldset class="rounded-ds-md border border-border p-3">
            <legend class="px-1 text-sm font-medium">数据权限</legend>
            <p class="m-0 mb-2 text-xs text-fg-muted">决定该角色能看到哪些门店的业务数据。本人、指定门店或全租户，取用户全部角色里最宽的一项。</p>
            <div class="flex flex-wrap gap-4 text-sm">
              <label class="inline-flex items-center gap-2"><input v-model="form.dataScope" type="radio" class="accent-primary" value="self" :disabled="isScopeLocked(selected)">本人</label>
              <label class="inline-flex items-center gap-2"><input v-model="form.dataScope" type="radio" class="accent-primary" value="assigned_stores" :disabled="isScopeLocked(selected)">指定门店</label>
              <label v-if="isTenantAdmin" class="inline-flex items-center gap-2"><input v-model="form.dataScope" type="radio" class="accent-primary" value="tenant" :disabled="isScopeLocked(selected)">全租户</label>
            </div>
          </fieldset>
          <p v-if="isSuperAdminRole(selected)" class="m-0 text-xs text-fg-muted">内置超级管理员的数据范围和权限不可修改，且不能停用；至少保留一名启用中的成员。</p>
          <p v-else-if="isStoreAdminRole(selected) && isTenantAdmin" class="m-0 text-xs text-fg-muted">门店管理员是内置角色，数据范围不能改为全租户，也不能停用。请先为该角色分配权限，被授权的门店管理员才能再把这些权限分给下级。</p>
          <p v-else-if="!isTenantAdmin" class="m-0 text-xs text-fg-muted">你只能把已拥有的权限分配给下级角色，不能修改超级管理员和门店管理员。</p>
          <div v-if="treeLoading" class="flex items-center gap-2 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入权限树…</div>
          <fieldset v-else class="rounded-ds-md border border-border p-3" :class="{ 'pointer-events-none opacity-60': grantsLocked }">
            <legend class="px-1 text-sm font-medium">菜单与路由权限</legend>
            <p class="m-0 mb-2 text-xs text-fg-muted">按目录、菜单、按钮三级勾选，每一级都可以折叠。未勾选时该角色看不到对应菜单，也无法进入该页面；按钮项控制该页里对应入口是否授权。</p>
            <em v-if="!menuForest.length" class="text-xs text-fg-muted">还没有菜单定义，请联系平台管理员。</em>
            <RoleMenuTree v-else :nodes="menuForest" :is-checked="isMenuChecked" :is-indeterminate="isMenuIndeterminate" :disabled="grantsLocked" @toggle="onToggleMenu" />
          </fieldset>
          <div v-if="!treeLoading" class="grid gap-3" :class="{ 'pointer-events-none opacity-60': grantsLocked }">
            <p class="m-0 text-sm font-medium">按钮权限</p>
            <p class="m-0 -mt-1 text-xs text-fg-muted">控制页面内的新建、编辑、删除等操作。即便能进入菜单，没有对应按钮权限也不能执行这些操作。</p>
            <div v-for="module in tree.modules" :key="module.module" class="rounded-ds-md border border-border p-3">
              <label class="mb-2 flex items-center gap-2 text-sm font-medium">
                <input type="checkbox" class="h-4 w-4 accent-primary" :checked="moduleChecked(module.permissions.map(v => v.id))" :disabled="grantsLocked" @change="onModuleChange(module.permissions.map(v => v.id), $event)">
                <span>{{ module.name }}</span>
              </label>
              <label v-for="permission in module.permissions" :key="permission.id" class="flex items-center gap-2 py-0.5 pl-6 text-sm">
                <input v-model="form.permissionIds" type="checkbox" class="h-4 w-4 accent-primary" :value="permission.id" :disabled="grantsLocked">
                <span>{{ permission.name }} <small class="text-fg-muted">{{ permission.code }}</small></span>
              </label>
            </div>
            <em v-if="!tree.modules.length" class="text-xs text-fg-muted">暂无权限定义</em>
          </div>
          <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter class="flex-col sm:flex-col">
            <div class="flex w-full justify-end gap-2">
              <Button type="button" variant="outline" @click="closeDialog">取消</Button>
              <Button v-if="dialog==='create'" type="submit" :disabled="saving || treeLoading">创建角色</Button>
              <Button v-else type="submit" :disabled="saving||!can('role.update')">保存资料</Button>
            </div>
            <div v-if="dialog==='edit'" v-permission="'role.permission.assign'" class="flex w-full justify-end">
              <Button type="button" variant="ghost" size="sm" :disabled="saving || treeLoading || isProtected(selected)" @click="savePermissions">单独保存权限</Button>
            </div>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <Dialog :open="Boolean(memberDialog && selected)" @update:open="(v: boolean) => { if (!v) memberDialog=false }">
      <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{{ selected?.name }}</DialogTitle>
          <DialogDescription>{{ selected?.memberCount }} 名成员 · {{ selected?.code }}</DialogDescription>
        </DialogHeader>
        <div class="relative">
          <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
          <Input v-model="memberKeyword" class="pl-9" placeholder="搜索已有成员" />
        </div>
        <div class="overflow-hidden rounded-ds-md border border-border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>员工</TableHead>
                <TableHead>状态</TableHead>
                <TableHead class="w-[1%]" />
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="member in members.items" :key="member.id">
                <TableCell>
                  <div class="flex items-center gap-2.5">
                    <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-[11px] font-bold text-primary">{{ member.displayName.slice(0,2).toUpperCase() }}</span>
                    <div>
                      <strong class="block text-sm text-fg">{{ member.displayName }}</strong>
                      <small class="text-xs text-fg-muted">@{{ member.username }}</small>
                    </div>
                  </div>
                </TableCell>
                <TableCell><DsStatusTag :tone="member.status===1 ? 'success' : 'neutral'">{{ member.status===1?'已启用':'已停用' }}</DsStatusTag></TableCell>
                <TableCell>
                  <Button v-if="can('role.member.assign')" variant="ghost" size="sm" :disabled="saving || (isProtected(selected) && member.status===1 && members.items.filter(v => v.status===1).length<=1 && members.total<=1)" @click="removeMember(member.id)">移出</Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <div v-if="membersLoading && !members.items.length" class="flex items-center justify-center gap-2 px-4 py-8 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入成员…</div>
          <div v-else-if="!members.items.length" class="px-4 py-8 text-center text-sm text-fg-muted">暂无成员</div>
        </div>
        <footer class="flex items-center justify-between text-sm text-fg-muted">
          <span>第 {{ members.page }}/{{ memberPages }} 页</span>
          <div class="flex gap-1">
            <Button variant="outline" size="icon" class="h-8 w-8" :disabled="membersLoading||members.page<=1" @click="loadMembers(selected!.id, members.page-1)"><ChevronLeft :size="16"/></Button>
            <Button variant="outline" size="icon" class="h-8 w-8" :disabled="membersLoading||members.page>=memberPages" @click="loadMembers(selected!.id, members.page+1)"><ChevronRight :size="16"/></Button>
          </div>
        </footer>
        <template v-if="can('role.member.assign')">
          <h3 class="m-0 text-sm font-semibold">加入员工</h3>
          <div class="relative">
            <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
            <Input v-model="candidateKeyword" class="pl-9" placeholder="搜索可加入的启用员工" />
          </div>
          <div class="overflow-hidden rounded-ds-md border border-border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>员工</TableHead>
                  <TableHead class="w-[1%]" />
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow v-for="candidate in candidates.items" :key="candidate.id">
                  <TableCell>
                    <div class="flex items-center gap-2.5">
                      <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-[11px] font-bold text-primary">{{ candidate.displayName.slice(0,2).toUpperCase() }}</span>
                      <div>
                        <strong class="block text-sm text-fg">{{ candidate.displayName }}</strong>
                        <small class="text-xs text-fg-muted">@{{ candidate.username }}</small>
                      </div>
                    </div>
                  </TableCell>
                  <TableCell>
                    <Button variant="ghost" size="sm" :disabled="saving || selected?.status!==1" @click="addMember(candidate.id)">加入</Button>
                  </TableCell>
                </TableRow>
              </TableBody>
            </Table>
            <div v-if="candidatesLoading && !candidates.items.length" class="flex items-center justify-center gap-2 px-4 py-8 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入候选员工…</div>
            <div v-else-if="!candidates.items.length" class="px-4 py-8 text-center text-sm text-fg-muted">没有可加入的员工</div>
          </div>
          <footer class="flex items-center justify-between text-sm text-fg-muted">
            <span>第 {{ candidates.page }}/{{ candidatePages }} 页</span>
            <div class="flex gap-1">
              <Button variant="outline" size="icon" class="h-8 w-8" :disabled="candidatesLoading||candidates.page<=1" @click="loadCandidates(selected!.id, candidates.page-1)"><ChevronLeft :size="16"/></Button>
              <Button variant="outline" size="icon" class="h-8 w-8" :disabled="candidatesLoading||candidates.page>=candidatePages" @click="loadCandidates(selected!.id, candidates.page+1)"><ChevronRight :size="16"/></Button>
            </div>
          </footer>
        </template>
        <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
        <DialogFooter>
          <Button type="button" variant="outline" @click="memberDialog=false">关闭</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </section>
</template>

