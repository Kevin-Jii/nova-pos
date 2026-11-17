<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, ChevronLeft, ChevronRight, KeyRound, LoaderCircle, Plus, RefreshCw, Search, Shield, UserPlus, X } from 'lucide-vue-next'
import { desktop } from '../api/desktop'
import type { AdminPermissionTreeDTO, AdminRoleDetailDTO, AdminRoleMemberPageDTO, AdminRolePageDTO } from '../types/desktop'

const props = defineProps<{ permissions: string[]; currentUserId: string; dataScope?: string; tenantReady?: boolean; tenantDisabled?: boolean; tenantName?: string }>()
const emit = defineEmits<{ (event: 'session-invalidated'): void }>()

const page = ref<AdminRolePageDTO>({ items: [], page: 1, pageSize: 12, total: 0 })
const keyword = ref(''); const status = ref(0); const listLoading = ref(false); const saving = ref(false); const error = ref(''); const notice = ref('')
const tree = ref<AdminPermissionTreeDTO>({ modules: [], menus: [] }); const treeLoading = ref(false)
const dialog = ref<'create'|'edit'|null>(null); const memberDialog = ref(false)
const selected = ref<AdminRoleDetailDTO|null>(null)
const form = reactive({ code: '', name: '', dataScope: 'assigned_stores', permissionIds: [] as string[] })
const members = ref<AdminRoleMemberPageDTO>({ items: [], page: 1, pageSize: 8, total: 0 })
const candidates = ref<AdminRoleMemberPageDTO>({ items: [], page: 1, pageSize: 8, total: 0 })
const memberKeyword = ref(''); const candidateKeyword = ref(''); const membersLoading = ref(false); const candidatesLoading = ref(false)

const can = (permission: string) => props.permissions.includes(permission)
const isTenantAdmin = computed(() => props.dataScope === 'tenant' || props.dataScope === 'platform')
const pages = computed(() => Math.max(1, Math.ceil(page.value.total / page.value.pageSize)))
const memberPages = computed(() => Math.max(1, Math.ceil(members.value.total / members.value.pageSize)))
const candidatePages = computed(() => Math.max(1, Math.ceil(candidates.value.total / candidates.value.pageSize)))
const scopeLabel: Record<string, string> = { self: '本人', assigned_stores: '指定门店', tenant: '全租户' }
function isSuperAdminRole(role?: { code: string; builtIn: boolean } | null) { return Boolean(role && role.builtIn && role.code === 'super_admin') }
function isStoreAdminRole(role?: { code: string; builtIn: boolean } | null) { return Boolean(role && role.builtIn && role.code === 'store_admin') }
function isProtected(role?: { code: string; builtIn: boolean } | null) { return isSuperAdminRole(role) || (isStoreAdminRole(role) && !isTenantAdmin.value) }
function isScopeLocked(role?: { code: string; builtIn: boolean } | null) { return isSuperAdminRole(role) || isStoreAdminRole(role) }
function canDisable(role?: { code: string; builtIn: boolean } | null) { return can('role.disable') && !isSuperAdminRole(role) && !isStoreAdminRole(role) }
const grantsLocked = computed(() => isProtected(selected.value) || !can('role.permission.assign'))
const visiblePermissionIds = computed(() => new Set(tree.value.modules.flatMap((module) => module.permissions.map((item) => item.id))))
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
function maybeInvalidate(role: AdminRoleDetailDTO | null, membersPage?: AdminRoleMemberPageDTO) {
  const list = membersPage?.items ?? members.value.items
  if (list.some((item) => item.id === props.currentUserId) || (role && role.code === 'super_admin' && role.builtIn)) {
    // session may already have been revoked server-side; caller decides when to emit
  }
  return list.some((item) => item.id === props.currentUserId)
}

let listGeneration = 0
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
async function loadTree() {
  if (props.tenantReady !== true || props.tenantDisabled) { tree.value = { modules: [], menus: [] }; return }
  if (!can('role.read')) return
  treeLoading.value = true
  try { tree.value = await desktop.getAdminPermissionTree() }
  catch (cause) { error.value = messageOf(cause) }
  finally { treeLoading.value = false }
}
async function loadMembers(roleId: string, target = 1) {
  membersLoading.value = true
  try { members.value = await desktop.listAdminRoleMembers(roleId, { keyword: memberKeyword.value.trim(), page: target, pageSize: members.value.pageSize }) }
  catch (cause) { error.value = messageOf(cause) }
  finally { membersLoading.value = false }
}
async function loadCandidates(roleId: string, target = 1) {
  if (!can('role.member.assign')) return
  candidatesLoading.value = true
  try { candidates.value = await desktop.listAdminRoleMemberCandidates(roleId, { keyword: candidateKeyword.value.trim(), page: target, pageSize: candidates.value.pageSize }) }
  catch (cause) { error.value = messageOf(cause) }
  finally { candidatesLoading.value = false }
}
async function save(operation: () => Promise<void>) { saving.value = true; error.value = ''; try { await operation() } catch (cause) { error.value = messageOf(cause) } finally { saving.value = false } }
function resetForm() { form.code = ''; form.name = ''; form.dataScope = 'assigned_stores'; form.permissionIds = [] }
function closeDialog() { dialog.value = null }
function createRole() { resetForm(); selected.value = null; dialog.value = 'create' }
async function editRole(role: AdminRoleDetailDTO) {
  error.value = ''
  try {
    selected.value = await desktop.getAdminRole(role.id)
    form.code = selected.value.code; form.name = selected.value.name; form.dataScope = selected.value.dataScope
    const ids = selected.value.permissions.map((item) => item.id)
    form.permissionIds = isTenantAdmin.value ? ids : ids.filter((id) => visiblePermissionIds.value.has(id))
    dialog.value = 'edit'
    await loadMembers(selected.value.id, 1)
  } catch (cause) { error.value = messageOf(cause) }
}
async function saveCreate() {
  if (!can('role.create')) return
  notice.value = ''
  await save(async () => {
    await desktop.createAdminRole({ code: form.code.trim(), name: form.name.trim(), dataScope: form.dataScope, permissionIds: can('role.permission.assign') ? form.permissionIds : [] })
    closeDialog(); await load(1); notice.value = '角色创建成功'
  })
}
async function saveProfile() {
  if (!selected.value || !can('role.update')) return
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.updateAdminRole(selected.value!.id, { name: form.name.trim(), dataScope: form.dataScope })
    await load(); notice.value = '角色资料已更新'
    if (maybeInvalidate(selected.value)) { closeDialog(); emit('session-invalidated') }
  })
}
async function savePermissions() {
  if (!selected.value || !can('role.permission.assign') || isProtected(selected.value)) return
  const targetID = selected.value.id
  notice.value = ''
  await save(async () => {
    selected.value = await desktop.replaceAdminRolePermissions(targetID, form.permissionIds)
    await load(); await loadMembers(targetID, members.value.page); notice.value = '权限已更新，相关会话已失效'
    if (maybeInvalidate(selected.value)) { closeDialog(); emit('session-invalidated') }
  })
}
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
async function openMembers(role: AdminRoleDetailDTO) {
  error.value = ''; selected.value = await desktop.getAdminRole(role.id)
  memberKeyword.value = ''; candidateKeyword.value = ''
  await loadMembers(selected.value.id, 1); await loadCandidates(selected.value.id, 1)
  memberDialog.value = true
}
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
function toggleModule(modulePermissions: string[], checked: boolean) {
  const set = new Set(form.permissionIds)
  for (const id of modulePermissions) { if (checked) set.add(id); else set.delete(id) }
  form.permissionIds = Array.from(set)
}
function onModuleChange(ids: string[], event: Event) {
  const target = event.target as HTMLInputElement
  toggleModule(ids, target.checked)
}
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
  <section class="admin-page">
    <div class="admin-heading"><div><div class="eyebrow">组织管理 / 角色</div><h1>角色与权限</h1><p v-if="tenantName">正在管理 {{ tenantName }} 的角色、权限与菜单。</p><p v-else-if="isTenantAdmin">先为门店管理员分配权限，被授权的门店管理员才能再把这些权限分给下级角色。</p><p v-else>你只能把已拥有的权限分配给下级角色，不能修改超级管理员和门店管理员。</p></div><button v-if="can('role.create')" class="admin-primary" :disabled="saving || treeLoading || tenantReady!==true || tenantDisabled" @click="createRole"><Plus :size="17"/>创建角色</button></div>
    <div v-if="tenantReady!==true" class="admin-alert error-box"><AlertTriangle :size="17"/>请先在右上角选择要管理的租户，然后即可查看和配置角色权限。</div>
    <div v-else-if="tenantDisabled" class="admin-alert error-box"><AlertTriangle :size="17"/>当前餐厅已停用，请先到「餐厅管理」里重新启用，才能管理角色。</div>
    <div class="admin-toolbar"><div class="search-box"><Search :size="18"/><input v-model="keyword" placeholder="搜索角色编码或名称"></div><select v-model.number="status"><option :value="0">全部状态</option><option :value="1">已启用</option><option :value="2">已停用</option></select><button class="icon-button" title="刷新" :disabled="listLoading" @click="load()"><RefreshCw :size="18" :class="{spin:listLoading}"/></button></div>
    <div v-if="error" class="admin-alert error-box"><AlertTriangle :size="17"/>{{ error }}<button @click="error=''">×</button></div><div v-if="notice" class="admin-notice">{{ notice }}</div>
    <div class="admin-table-wrap"><table class="admin-table"><thead><tr><th>角色</th><th>数据范围</th><th>权限</th><th>成员</th><th>状态</th><th></th></tr></thead><tbody><tr v-for="role in page.items" :key="role.id"><td><div class="user-cell"><span><Shield :size="14"/></span><div><strong>{{ role.name }}</strong><small>{{ role.code }}<template v-if="role.builtIn"> · 内置</template></small></div></div></td><td>{{ scopeLabel[role.dataScope] || role.dataScope }}</td><td>{{ role.permissions.length }} 项</td><td>{{ role.memberCount }} 人</td><td><span class="status-pill" :class="{off:role.status!==1}">{{ role.status===1?'已启用':'已停用' }}</span></td><td><div class="row-actions"><button v-if="can('role.update') || can('role.permission.assign')" @click="editRole(role)"><KeyRound :size="15"/>配置</button><button v-if="can('role.read') || can('role.member.assign')" @click="openMembers(role)"><UserPlus :size="15"/>成员</button><button v-if="canDisable(role)" @click="toggleStatus(role)">{{ role.status===1?'停用':'启用' }}</button></div></td></tr></tbody></table><div v-if="listLoading && !page.items.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入角色…</div><div v-else-if="!page.items.length" class="admin-empty"><Shield/>没有符合条件的角色</div></div>
    <footer class="pagination"><span>共 {{ page.total }} 个角色 · 第 {{ page.page }}/{{ pages }} 页</span><div><button :disabled="listLoading||page.page<=1" @click="load(page.page-1)"><ChevronLeft :size="16"/></button><button :disabled="listLoading||page.page>=pages" @click="load(page.page+1)"><ChevronRight :size="16"/></button></div></footer>

    <div v-if="dialog" class="modal-backdrop"><form class="modal admin-modal role-modal" @submit.prevent="dialog==='create'?saveCreate():saveProfile()"><button type="button" class="modal-close" @click="closeDialog"><X :size="20"/></button><div class="eyebrow">{{ dialog==='create'?'新建角色':'角色配置' }}</div><h2>{{ dialog==='create'?'创建角色':'管理角色' }}</h2><p v-if="selected" class="muted">{{ selected.name }} · {{ selected.code }}<template v-if="selected.builtIn"> · 内置</template></p>
      <div class="form-grid"><label v-if="dialog==='create'">编码<input v-model="form.code" required maxlength="64" pattern="[A-Za-z0-9._-]+" autocomplete="off"></label><label>名称<input v-model="form.name" required maxlength="128"></label></div>
      <fieldset class="scope-fieldset"><legend>数据范围</legend><label><input v-model="form.dataScope" type="radio" value="self" :disabled="isScopeLocked(selected)">本人</label><label><input v-model="form.dataScope" type="radio" value="assigned_stores" :disabled="isScopeLocked(selected)">指定门店</label><label v-if="isTenantAdmin"><input v-model="form.dataScope" type="radio" value="tenant" :disabled="isScopeLocked(selected)">全租户</label></fieldset>
      <p v-if="isSuperAdminRole(selected)" class="security-note">内置超级管理员的数据范围和权限不可修改，且不能停用；至少保留一名启用中的成员。</p>
      <p v-else-if="isStoreAdminRole(selected) && isTenantAdmin" class="security-note">门店管理员是内置角色，数据范围不能改为全租户，也不能停用。请先为该角色分配权限，被授权的门店管理员才能再把这些权限分给下级。</p>
      <p v-else-if="!isTenantAdmin" class="security-note">你只能把已拥有的权限分配给下级角色，不能修改超级管理员和门店管理员。</p>
      <div v-if="treeLoading" class="admin-empty"><LoaderCircle class="spin"/>正在载入权限树…</div>
      <div v-else class="permission-tree" :class="{locked: grantsLocked}"><div v-for="module in tree.modules" :key="module.module" class="permission-module"><label class="module-title"><input type="checkbox" :checked="moduleChecked(module.permissions.map(v => v.id))" :disabled="grantsLocked" @change="onModuleChange(module.permissions.map(v => v.id), $event)"><span>{{ module.name }}</span></label><label v-for="permission in module.permissions" :key="permission.id"><input v-model="form.permissionIds" type="checkbox" :value="permission.id" :disabled="grantsLocked"><span>{{ permission.name }}<small>{{ permission.code }}</small></span></label></div><em v-if="!tree.modules.length">暂无权限定义</em></div>
      <div v-if="error" class="error-box"><AlertTriangle :size="17"/>{{ error }}</div>
      <div class="modal-actions"><button type="button" class="secondary-button" @click="closeDialog">取消</button><button v-if="dialog==='create'" class="primary-button" :disabled="saving || treeLoading">创建角色</button><button v-else class="primary-button" :disabled="saving||!can('role.update')">保存资料</button></div>
      <div v-if="dialog==='edit' && can('role.permission.assign')" class="split-actions"><button type="button" :disabled="saving || treeLoading || isProtected(selected)" @click="savePermissions">单独保存权限</button></div>
    </form></div>

    <div v-if="memberDialog && selected" class="modal-backdrop"><div class="modal admin-modal role-modal"><button type="button" class="modal-close" @click="memberDialog=false"><X :size="20"/></button><div class="eyebrow">角色成员</div><h2>{{ selected.name }}</h2><p class="muted">{{ selected.memberCount }} 名成员 · {{ selected.code }}</p>
      <div class="admin-toolbar compact"><div class="search-box"><Search :size="18"/><input v-model="memberKeyword" placeholder="搜索已有成员"></div></div>
      <div class="admin-table-wrap compact"><table class="admin-table"><thead><tr><th>员工</th><th>状态</th><th></th></tr></thead><tbody><tr v-for="member in members.items" :key="member.id"><td><div class="user-cell"><span>{{ member.displayName.slice(0,2).toUpperCase() }}</span><div><strong>{{ member.displayName }}</strong><small>@{{ member.username }}</small></div></div></td><td><span class="status-pill" :class="{off:member.status!==1}">{{ member.status===1?'已启用':'已停用' }}</span></td><td><button v-if="can('role.member.assign')" :disabled="saving || (isProtected(selected) && member.status===1 && members.items.filter(v => v.status===1).length<=1 && members.total<=1)" @click="removeMember(member.id)">移出</button></td></tr></tbody></table><div v-if="membersLoading && !members.items.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入成员…</div><div v-else-if="!members.items.length" class="admin-empty">暂无成员</div></div>
      <footer class="pagination"><span>第 {{ members.page }}/{{ memberPages }} 页</span><div><button :disabled="membersLoading||members.page<=1" @click="loadMembers(selected.id, members.page-1)"><ChevronLeft :size="16"/></button><button :disabled="membersLoading||members.page>=memberPages" @click="loadMembers(selected.id, members.page+1)"><ChevronRight :size="16"/></button></div></footer>
      <template v-if="can('role.member.assign')"><h3 class="member-subtitle">加入员工</h3><div class="admin-toolbar compact"><div class="search-box"><Search :size="18"/><input v-model="candidateKeyword" placeholder="搜索可加入的启用员工"></div></div>
      <div class="admin-table-wrap compact"><table class="admin-table"><thead><tr><th>员工</th><th></th></tr></thead><tbody><tr v-for="candidate in candidates.items" :key="candidate.id"><td><div class="user-cell"><span>{{ candidate.displayName.slice(0,2).toUpperCase() }}</span><div><strong>{{ candidate.displayName }}</strong><small>@{{ candidate.username }}</small></div></div></td><td><button :disabled="saving || selected.status!==1" @click="addMember(candidate.id)">加入</button></td></tr></tbody></table><div v-if="candidatesLoading && !candidates.items.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入候选员工…</div><div v-else-if="!candidates.items.length" class="admin-empty">没有可加入的员工</div></div>
      <footer class="pagination"><span>第 {{ candidates.page }}/{{ candidatePages }} 页</span><div><button :disabled="candidatesLoading||candidates.page<=1" @click="loadCandidates(selected.id, candidates.page-1)"><ChevronLeft :size="16"/></button><button :disabled="candidatesLoading||candidates.page>=candidatePages" @click="loadCandidates(selected.id, candidates.page+1)"><ChevronRight :size="16"/></button></div></footer></template>
      <div v-if="error" class="error-box"><AlertTriangle :size="17"/>{{ error }}</div>
      <div class="modal-actions"><button type="button" class="secondary-button" @click="memberDialog=false">关闭</button></div>
    </div></div>
  </section>
</template>
