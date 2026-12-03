<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { DsButton, DsDataTable, DsDialog, DsPagination, DsStatusTag } from '@/design-system/components'
import type { DsTableColumn } from '@/design-system/components'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch, type Component } from 'vue'
import { AlertTriangle, KeyRound, LoaderCircle, Plus, RefreshCw, Search, UserPlus, UserRoundCog } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import type { AdminDepartmentDTO, AdminRoleDTO, AdminStoreDTO, AdminUserDTO, AdminUserPageDTO } from '../types/desktop'

const props = defineProps<{ permissions: string[]; currentUserId: string; tenantReady?: boolean; tenantDisabled?: boolean; tenantName?: string }>()
const emit = defineEmits<{ (event: 'session-invalidated'): void }>()
const page = ref<AdminUserPageDTO>({ items: [], page: 1, pageSize: 12, total: 0 })
const keyword = ref(''); const status = ref(0); const listLoading = ref(false); const optionsLoading = ref(false); const saving = ref(false); const error = ref(''); const notice = ref('')
const roles = ref<AdminRoleDTO[]>([]); const stores = ref<AdminStoreDTO[]>([]); const departments = ref<AdminDepartmentDTO[]>([])
const dialog = ref<'create'|'edit'|'password'|null>(null); const selected = ref<AdminUserDTO|null>(null)
const noneDepartment = '__none__'
const form = reactive({ username: '', displayName: '', phone: '', password: '', roleIds: [] as string[], storeIds: [] as string[], departmentId: noneDepartment })
const { can } = usePermission()
const userColumns: DsTableColumn[] = [
  { key: 'displayName', label: '员工' },
  { key: 'status', label: '状态' },
  { key: 'department', label: '部门' },
  { key: 'roles', label: '角色' },
  { key: 'stores', label: '门店' },
  { key: 'lastLoginAt', label: '最近登录' },
  { key: 'actions', label: '', class: 'w-[1%]' },
]

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
let listGeneration = 0
/** 加载当前页面所需的列表或详情数据。 */
async function load(target = page.value.page) {
  if (props.tenantReady !== true || props.tenantDisabled) {
    page.value = { items: [], page: 1, pageSize: page.value.pageSize, total: 0 }
    return
  }
  const generation = ++listGeneration
  const query = { keyword: keyword.value.trim(), status: status.value, page: target, pageSize: page.value.pageSize }
  listLoading.value = true; error.value = ''
  try { const result = await desktop.listAdminUsers(query); if (generation === listGeneration) page.value = result }
  catch (cause) { if (generation === listGeneration) error.value = messageOf(cause) }
  finally { if (generation === listGeneration) listLoading.value = false }
}
/** 加载角色和门店等下拉选项。 */
async function loadOptions() {
  if (props.tenantReady !== true || props.tenantDisabled) { roles.value = []; stores.value = []; departments.value = []; return }
  optionsLoading.value = true
  try {
    const [roleOptions, storeOptions, departmentOptions] = await Promise.all([
      can('user.role.assign') ? desktop.listAdminRoleOptions() : Promise.resolve([]),
      can('user.store.assign') ? desktop.listAdminStoreOptions() : Promise.resolve([]),
      can('department.read') ? desktop.listAdminDepartments().then((result) => result.items || []) : Promise.resolve([] as AdminDepartmentDTO[]),
    ])
    roles.value = roleOptions; stores.value = storeOptions; departments.value = departmentOptions
  } catch (cause) { error.value = messageOf(cause) }
  finally { optionsLoading.value = false }
}
/** 保存当前用户管理表单。 */
async function save(operation: () => Promise<void>) { saving.value = true; error.value = ''; try { await operation() } catch (cause) { error.value = messageOf(cause) } finally { saving.value = false } }
/** 把部门树展平为一维列表。 */
function flattenDepartments(items: AdminDepartmentDTO[], depth = 0): Array<AdminDepartmentDTO & { depth: number }> {
  const rows: Array<AdminDepartmentDTO & { depth: number }> = []
  for (const item of items) {
    rows.push(Object.assign({}, item, { depth }))
    if (item.children?.length) rows.push(...flattenDepartments(item.children, depth + 1))
  }
  return rows
}
const departmentOptions = computed(() => flattenDepartments(departments.value))
/** 返回部门的显示名称。 */
function departmentLabel(user: AdminUserDTO) { return user.departmentName || '未分配' }
/** 返回用户当前所属部门 ID。 */
function assignedDepartmentId(user?: AdminUserDTO | null) { return user?.departmentId || noneDepartment }
/** 返回表单中选中的部门 ID。 */
function formDepartmentId() { return form.departmentId === noneDepartment ? '' : form.departmentId }
/** 重置表单到空白或默认状态。 */
function resetForm() { form.username = ''; form.displayName = ''; form.phone = ''; form.password = ''; form.roleIds = []; form.storeIds = []; form.departmentId = noneDepartment }
/** 关闭当前对话框。 */
function closeDialog() { form.password = ''; dialog.value = null }
/** 打开新建用户对话框。 */
function createUser() { resetForm(); selected.value = null; dialog.value = 'create' }
/** 打开编辑用户对话框。 */
async function editUser(user: AdminUserDTO) { error.value = ''; try { selected.value = await desktop.getAdminUser(user.id); form.displayName = selected.value.displayName; form.phone = selected.value.phone ?? ''; form.roleIds = selected.value.roles.map(v => v.id); form.storeIds = selected.value.stores.map(v => v.id); form.departmentId = assignedDepartmentId(selected.value); form.password = ''; dialog.value = 'edit' } catch (cause) { error.value = messageOf(cause) } }
/** 打开重置用户密码对话框。 */
function passwordUser(user: AdminUserDTO) { selected.value = user; form.password = ''; dialog.value = 'password' }
/** 提交新建表单。 */
async function saveCreate() { if (!can('user.create')) return; notice.value = ''; await save(async () => { try { await desktop.createAdminUser({ username: form.username.trim(), displayName: form.displayName.trim(), phone: form.phone.trim(), password: form.password, roleIds: can('user.role.assign') ? form.roleIds : [], storeIds: can('user.store.assign') ? form.storeIds : [], departmentId: can('department.read') ? formDepartmentId() : '' }); closeDialog(); await load(1); notice.value = '员工创建成功' } finally { form.password = '' } }) }
/** 保存角色或用户的基础资料。 */
async function saveProfile() {
  if (!selected.value || !can('user.update')) return
  const targetID = selected.value.id
  notice.value = ''
  await save(async () => {
    const departmentId = can('department.read') ? formDepartmentId() : (selected.value?.departmentId || '')
    await desktop.updateAdminUser(targetID, { displayName: form.displayName.trim(), phone: form.phone.trim(), departmentId })
    if (can('user.role.assign')) {
      selected.value = await desktop.replaceAdminUserRoles(targetID, form.roleIds)
    }
    if (can('user.store.assign')) {
      selected.value = await desktop.replaceAdminUserStores(targetID, form.storeIds)
    }
    const selfChanged = targetID === props.currentUserId && (can('user.role.assign') || can('user.store.assign'))
    closeDialog()
    if (selfChanged) {
      emit('session-invalidated')
      return
    }
    await load()
    notice.value = '员工资料已更新。多个角色的权限会合并生效。'
  })
}
/** 保存用户的角色分配。 */
async function saveRoles() {
  if (!selected.value || !can('user.role.assign')) return
  const targetID = selected.value.id
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.replaceAdminUserRoles(targetID, form.roleIds)
    closeDialog()
    if (targetID === props.currentUserId) {
      emit('session-invalidated')
      return
    }
    await load()
    notice.value = '角色分配已更新。多个角色的权限会合并生效。'
  })
}
/** 保存用户的门店分配。 */
async function saveStores() {
  if (!selected.value || !can('user.store.assign')) return
  const targetID = selected.value.id
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.replaceAdminUserStores(targetID, form.storeIds)
    closeDialog()
    if (targetID === props.currentUserId) {
      emit('session-invalidated')
      return
    }
    await load()
    notice.value = '门店分配已更新'
  })
}
/** 提交重置用户密码。 */
async function savePassword() { if (!selected.value || !can('user.password.reset')) return; const targetID = selected.value.id; notice.value = ''; await save(async () => { try { await desktop.resetAdminUserPassword(targetID, form.password); closeDialog(); if (targetID === props.currentUserId) { emit('session-invalidated'); return } notice.value = '密码已重置，原会话已失效' } finally { form.password = '' } }) }
/** 提交当前打开的员工对话框表单。 */
function submitDialog() {
  if (dialog.value === 'create') return saveCreate()
  if (dialog.value === 'password') return savePassword()
  return saveProfile()
}
/** 同步员工对话框开关，关闭时清理表单。 */
function onDialogOpenChange(open: boolean) {
  if (!open) closeDialog()
}
/** 当前对话框标题。 */
const dialogTitle = computed(() => {
  if (dialog.value === 'create') return '新建员工'
  if (dialog.value === 'password') return '重置密码'
  return '管理员工'
})
/** 当前对话框头部图标。 */
const dialogIcon = computed((): Component => {
  if (dialog.value === 'create') return UserPlus
  if (dialog.value === 'password') return KeyRound
  return UserRoundCog
})
/** 当前对话框确认按钮文字。 */
const dialogConfirmText = computed(() => {
  if (dialog.value === 'create') return '创建账号'
  if (dialog.value === 'password') return '确认重置'
  return '保存资料'
})
/** 当前对话框确认按钮是否禁用。 */
const dialogConfirmDisabled = computed(() => {
  if (dialog.value === 'create') return saving.value || optionsLoading.value
  if (dialog.value === 'password') return saving.value
  return saving.value || !can('user.update')
})
/** 切换当前记录的启用或停用状态。 */
async function toggleStatus(user: AdminUserDTO) { if (!can('user.disable')) return; if (user.id === props.currentUserId && user.status === 1) { error.value = '不能停用当前登录账号。'; return } const next = user.status === 1 ? 2 : 1; notice.value = ''; await save(async () => { await desktop.setAdminUserStatus(user.id, next); await load(); notice.value = next === 1 ? '账号已启用' : '账号已停用' }) }
let timer = 0
watch(keyword, () => { window.clearTimeout(timer); timer = window.setTimeout(() => load(1), 350) })
watch(status, () => load(1))
onBeforeUnmount(() => window.clearTimeout(timer))
watch(() => [props.tenantReady, props.tenantDisabled] as const, ([ready, disabled]) => { if (ready === true && !disabled) { void load(1); void loadOptions() } else { page.value = { items: [], page: 1, pageSize: page.value.pageSize, total: 0 }; roles.value = []; stores.value = []; departments.value = [] } })
onMounted(() => { void load(1); void loadOptions() })
</script>

<template>
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <div class="flex flex-nowrap items-center gap-2">
      <div class="relative w-64 max-w-full shrink-0">
        <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
        <Input v-model="keyword" class="pl-9" placeholder="搜索用户名、姓名或手机号" />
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
        <DsButton variant="secondary" :disabled="listLoading" @click="load()">
          <RefreshCw :size="16" :class="{'animate-spin motion-reduce:animate-none': listLoading}"/>刷新
        </DsButton>
        <DsButton v-permission="'user.create'" :disabled="saving || optionsLoading || tenantReady!==true || tenantDisabled" @click="createUser">
          <Plus :size="16"/>新建员工
        </DsButton>
      </div>
    </div>
    <Alert v-if="tenantReady!==true"><AlertTriangle :size="16" /><AlertDescription>请先在右上角选择要管理的租户，然后即可查看和新建员工。</AlertDescription></Alert>
    <Alert v-else-if="tenantDisabled"><AlertTriangle :size="16" /><AlertDescription>当前餐厅已停用，请先到「餐厅管理」里重新启用，才能管理员工。</AlertDescription></Alert>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <DsDataTable
      :columns="userColumns"
      :rows="page.items"
      :loading="listLoading"
      loading-title="正在载入员工…"
      empty-description=""
    >
      <template #empty>
        <div class="flex flex-col items-center justify-center gap-2 text-sm text-fg-muted">
          <UserRoundCog />
          <span>{{ keyword || status ? '没有符合条件的员工，试试清除筛选。' : '还没有员工。' }}</span>
        </div>
      </template>
      <template #cell-displayName="{ row }">
        <div class="flex items-center gap-2.5">
          <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-[11px] font-bold text-primary">{{ row.displayName.slice(0,2).toUpperCase() }}</span>
          <div>
            <strong class="block text-sm text-fg">{{ row.displayName }}</strong>
            <small class="text-xs text-fg-muted">@{{ row.username }}<template v-if="row.phone"> · {{ row.phone }}</template></small>
          </div>
        </div>
      </template>
      <template #cell-status="{ row }">
        <DsStatusTag :tone="row.status===1 ? 'success' : 'neutral'">{{ row.status===1?'已启用':'已停用' }}</DsStatusTag>
      </template>
      <template #cell-department="{ row }">
        <span class="text-sm text-fg-secondary">{{ departmentLabel(row) }}</span>
      </template>
      <template #cell-roles="{ row }">
        <div class="flex flex-wrap gap-1">
          <Badge v-for="role in row.roles" :key="role.id" variant="secondary">{{ role.name }}</Badge>
          <span v-if="!row.roles.length" class="text-xs text-fg-muted">未分配</span>
        </div>
      </template>
      <template #cell-stores="{ row }">
        <div class="flex flex-wrap gap-1">
          <Badge v-for="store in row.stores.slice(0,2)" :key="store.id" variant="outline">{{ store.name }}</Badge>
          <span v-if="row.stores.length>2" class="text-xs text-fg-muted">+{{ row.stores.length-2 }}</span>
          <span v-if="!row.stores.length" class="text-xs text-fg-muted">未分配</span>
        </div>
      </template>
      <template #cell-lastLoginAt="{ row }">
        <span class="text-sm text-fg-secondary">{{ row.lastLoginAt ? new Date(row.lastLoginAt).toLocaleString() : '尚未登录' }}</span>
      </template>
      <template #cell-actions="{ row }">
        <div class="flex flex-wrap justify-end gap-1">
          <DsButton v-if="can('user.update') || can('user.role.assign') || can('user.store.assign')" variant="ghost" @click="editUser(row)"><UserRoundCog :size="15"/>管理</DsButton>
          <DsButton v-permission="'user.password.reset'" variant="ghost" @click="passwordUser(row)"><KeyRound :size="15"/>密码</DsButton>
          <DsButton v-permission="'user.disable'" variant="ghost" :disabled="row.id===currentUserId && row.status===1" @click="toggleStatus(row)">{{ row.status===1?'停用':'启用' }}</DsButton>
        </div>
      </template>
      <template #pagination>
        <DsPagination
          :page="page.page"
          :page-size="page.pageSize"
          :total="page.total"
          :disabled="listLoading"
          item-label="位员工"
          @update:page="load"
        />
      </template>
    </DsDataTable>
    <DsDialog
      :model-value="Boolean(dialog)"
      :title="dialogTitle"
      :icon="dialogIcon"
      :confirm-text="dialogConfirmText"
      :confirm-loading="saving"
      :confirm-disabled="dialogConfirmDisabled"
      form="admin-user-dialog-form"
      width="32rem"
      @update:model-value="onDialogOpenChange"
    >
      <form id="admin-user-dialog-form" class="grid gap-4" @submit.prevent="submitDialog">
        <p v-if="dialog==='create'" class="m-0 text-sm text-fg-secondary">请为收银员分配「收银员」角色和可用门店，否则登录后无法操作收银台。不要把员工管理权限交给普通收银账号。</p>
        <p v-else-if="selected" class="m-0 text-sm text-fg-secondary">{{ selected.displayName }} · @{{ selected.username }}</p>
        <template v-if="dialog!=='password'">
          <div v-if="dialog==='create'" class="grid gap-2">
            <Label>用户名</Label>
            <Input v-model="form.username" required maxlength="64" pattern="[A-Za-z0-9._-]+" autocomplete="off" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="grid gap-2">
              <Label>显示名称</Label>
              <Input v-model="form.displayName" required maxlength="128" />
            </div>
            <div class="grid gap-2">
              <Label>手机号</Label>
              <Input v-model="form.phone" maxlength="32" />
            </div>
          </div>
          <div class="grid gap-2">
            <Label>部门</Label>
            <Select v-if="can('department.read')" :model-value="form.departmentId" @update:model-value="(v) => (form.departmentId = String(v ?? noneDepartment))">
              <SelectTrigger><SelectValue placeholder="未分配" /></SelectTrigger>
              <SelectContent>
                <SelectItem :value="noneDepartment">未分配</SelectItem>
                <SelectItem v-for="item in departmentOptions" :key="item.id" :value="item.id" :disabled="item.status!==1 && item.id!==selected?.departmentId">{{ '—'.repeat(item.depth) }}{{ item.name }}{{ item.status===1 ? '' : '（已停用）' }}</SelectItem>
              </SelectContent>
            </Select>
            <p v-else class="m-0 text-sm text-fg-secondary">{{ selected ? departmentLabel(selected) : '未分配' }}</p>
          </div>
          <div v-if="dialog==='create'" class="grid gap-2">
            <Label>初始密码</Label>
            <Input v-model="form.password" type="password" required minlength="10" maxlength="72" autocomplete="new-password" />
          </div>
          <div v-if="optionsLoading" class="flex items-center gap-2 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入分配选项…</div>
          <div v-else class="grid gap-4 sm:grid-cols-2">
            <fieldset v-permission="'user.role.assign'" class="rounded-ds-md border border-border p-3">
              <legend class="px-1 text-sm font-medium">角色</legend>
              <p class="mb-1 text-xs text-fg-muted">可同时勾选多个角色，权限和菜单会合并，数据范围取最宽的一项。</p>
              <label v-for="role in roles" :key="role.id" class="flex items-center gap-2 py-1 text-sm">
                <input v-model="form.roleIds" type="checkbox" class="h-4 w-4 accent-primary" :value="role.id">
                <span>{{ role.name }} <small class="text-fg-muted">{{ role.code }}</small></span>
              </label>
              <em v-if="!roles.length" class="text-xs text-fg-muted">暂无可分配角色</em>
            </fieldset>
            <fieldset v-permission="'user.store.assign'" class="rounded-ds-md border border-border p-3">
              <legend class="px-1 text-sm font-medium">门店</legend>
              <label v-for="store in stores" :key="store.id" class="flex items-center gap-2 py-1 text-sm">
                <input v-model="form.storeIds" type="checkbox" class="h-4 w-4 accent-primary" :value="store.id">
                <span>{{ store.name }} <small class="text-fg-muted">{{ store.code }}</small></span>
              </label>
              <em v-if="!stores.length" class="text-xs text-fg-muted">暂无可分配门店</em>
            </fieldset>
          </div>
        </template>
        <template v-else>
          <div class="grid gap-2">
            <Label>新密码</Label>
            <Input v-model="form.password" type="password" required minlength="10" maxlength="72" autocomplete="new-password" placeholder="至少 10 个字符" />
          </div>
          <p class="text-xs text-fg-muted">重置后，该员工已有登录会话将失效。</p>
        </template>
        <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
      </form>
      <template v-if="dialog==='edit'" #footer-left>
        <DsButton v-permission="'user.role.assign'" type="button" variant="ghost" :disabled="saving || optionsLoading" @click="saveRoles">单独保存角色</DsButton>
        <DsButton v-permission="'user.store.assign'" type="button" variant="ghost" :disabled="saving || optionsLoading" @click="saveStores">单独保存门店</DsButton>
      </template>
    </DsDialog>
  </section>
</template>

