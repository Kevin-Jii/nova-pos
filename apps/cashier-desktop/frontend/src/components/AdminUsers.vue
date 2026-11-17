<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, ChevronLeft, ChevronRight, KeyRound, LoaderCircle, Plus, RefreshCw, Search, UserRoundCog, X } from 'lucide-vue-next'
import { desktop } from '../api/desktop'
import type { AdminRoleDTO, AdminStoreDTO, AdminUserDTO, AdminUserPageDTO } from '../types/desktop'

const props = defineProps<{ permissions: string[]; currentUserId: string; tenantReady?: boolean; tenantDisabled?: boolean; tenantName?: string }>()
const emit = defineEmits<{ (event: 'session-invalidated'): void }>()
const page = ref<AdminUserPageDTO>({ items: [], page: 1, pageSize: 12, total: 0 })
const keyword = ref(''); const status = ref(0); const listLoading = ref(false); const optionsLoading = ref(false); const saving = ref(false); const error = ref(''); const notice = ref('')
const roles = ref<AdminRoleDTO[]>([]); const stores = ref<AdminStoreDTO[]>([])
const dialog = ref<'create'|'edit'|'password'|null>(null); const selected = ref<AdminUserDTO|null>(null)
const form = reactive({ username: '', displayName: '', phone: '', password: '', roleIds: [] as string[], storeIds: [] as string[] })
const can = (permission: string) => props.permissions.includes(permission)
const pages = computed(() => Math.max(1, Math.ceil(page.value.total / page.value.pageSize)))
function messageOf(value: unknown) { return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。' }
let listGeneration = 0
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
async function loadOptions() {
  if (props.tenantReady !== true || props.tenantDisabled) { roles.value = []; stores.value = []; return }
  optionsLoading.value = true
  try {
    const [roleOptions, storeOptions] = await Promise.all([
      can('user.role.assign') ? desktop.listAdminRoleOptions() : Promise.resolve([]),
      can('user.store.assign') ? desktop.listAdminStoreOptions() : Promise.resolve([]),
    ])
    roles.value = roleOptions; stores.value = storeOptions
  } catch (cause) { error.value = messageOf(cause) }
  finally { optionsLoading.value = false }
}
async function save(operation: () => Promise<void>) { saving.value = true; error.value = ''; try { await operation() } catch (cause) { error.value = messageOf(cause) } finally { saving.value = false } }
function resetForm() { form.username = ''; form.displayName = ''; form.phone = ''; form.password = ''; form.roleIds = []; form.storeIds = [] }
function closeDialog() { form.password = ''; dialog.value = null }
function createUser() { resetForm(); selected.value = null; dialog.value = 'create' }
async function editUser(user: AdminUserDTO) { error.value = ''; try { selected.value = await desktop.getAdminUser(user.id); form.displayName = selected.value.displayName; form.phone = selected.value.phone ?? ''; form.roleIds = selected.value.roles.map(v => v.id); form.storeIds = selected.value.stores.map(v => v.id); form.password = ''; dialog.value = 'edit' } catch (cause) { error.value = messageOf(cause) } }
function passwordUser(user: AdminUserDTO) { selected.value = user; form.password = ''; dialog.value = 'password' }
async function saveCreate() { if (!can('user.create')) return; notice.value = ''; await save(async () => { try { await desktop.createAdminUser({ username: form.username.trim(), displayName: form.displayName.trim(), phone: form.phone.trim(), password: form.password, roleIds: can('user.role.assign') ? form.roleIds : [], storeIds: can('user.store.assign') ? form.storeIds : [] }); closeDialog(); await load(1); notice.value = '员工创建成功' } finally { form.password = '' } }) }
async function saveProfile() { if (!selected.value || !can('user.update')) return; notice.value = ''; await save(async () => { await desktop.updateAdminUser(selected.value!.id, { displayName: form.displayName.trim(), phone: form.phone.trim() }); closeDialog(); await load(); notice.value = '员工资料已更新' }) }
async function saveRoles() { if (!selected.value || !can('user.role.assign')) return; const targetID = selected.value.id; notice.value = ''; await save(async () => { selected.value = await desktop.replaceAdminUserRoles(targetID, form.roleIds); if (targetID === props.currentUserId) { closeDialog(); emit('session-invalidated'); return } await load(); notice.value = '角色分配已更新' }) }
async function saveStores() { if (!selected.value || !can('user.store.assign')) return; const targetID = selected.value.id; notice.value = ''; await save(async () => { selected.value = await desktop.replaceAdminUserStores(targetID, form.storeIds); if (targetID === props.currentUserId) { closeDialog(); emit('session-invalidated'); return } await load(); notice.value = '门店分配已更新' }) }
async function savePassword() { if (!selected.value || !can('user.password.reset')) return; const targetID = selected.value.id; notice.value = ''; await save(async () => { try { await desktop.resetAdminUserPassword(targetID, form.password); closeDialog(); if (targetID === props.currentUserId) { emit('session-invalidated'); return } notice.value = '密码已重置，原会话已失效' } finally { form.password = '' } }) }
async function toggleStatus(user: AdminUserDTO) { if (!can('user.disable')) return; if (user.id === props.currentUserId && user.status === 1) { error.value = '不能停用当前登录账号。'; return } const next = user.status === 1 ? 2 : 1; notice.value = ''; await save(async () => { await desktop.setAdminUserStatus(user.id, next); await load(); notice.value = next === 1 ? '账号已启用' : '账号已停用' }) }
let timer = 0
watch(keyword, () => { window.clearTimeout(timer); timer = window.setTimeout(() => load(1), 350) })
watch(status, () => load(1))
onBeforeUnmount(() => window.clearTimeout(timer))
watch(() => [props.tenantReady, props.tenantDisabled] as const, ([ready, disabled]) => { if (ready === true && !disabled) { void load(1); void loadOptions() } else { page.value = { items: [], page: 1, pageSize: page.value.pageSize, total: 0 }; roles.value = []; stores.value = [] } })
onMounted(() => { void load(1); void loadOptions() })
</script>

<template>
  <section class="admin-page">
    <div class="admin-heading"><div><div class="eyebrow">组织管理 / 员工</div><h1>员工管理</h1><p>{{ tenantName ? `正在管理 ${tenantName} 的员工账号、角色与门店。` : '维护租户员工账号、访问角色与可用门店。' }}</p></div><button v-if="can('user.create')" class="admin-primary" :disabled="saving || optionsLoading || tenantReady!==true || tenantDisabled" @click="createUser"><Plus :size="17"/>创建员工</button></div>
    <div class="admin-toolbar"><div class="search-box"><Search :size="18"/><input v-model="keyword" placeholder="搜索用户名、姓名或手机号"></div><select v-model.number="status"><option :value="0">全部状态</option><option :value="1">已启用</option><option :value="2">已停用</option></select><button class="icon-button" title="刷新" :disabled="listLoading" @click="load()"><RefreshCw :size="18" :class="{spin:listLoading}"/></button></div>
    <div v-if="tenantReady!==true" class="admin-alert error-box"><AlertTriangle :size="17"/>请先在右上角选择要管理的租户，然后即可查看和创建员工。</div>
    <div v-else-if="tenantDisabled" class="admin-alert error-box"><AlertTriangle :size="17"/>当前餐厅已停用，请先到「餐厅管理」里重新启用，才能管理员工。</div>
    <div v-if="error" class="admin-alert error-box"><AlertTriangle :size="17"/>{{ error }}<button @click="error=''">×</button></div><div v-if="notice" class="admin-notice">{{ notice }}</div>
    <div class="admin-table-wrap"><table class="admin-table"><thead><tr><th>员工</th><th>状态</th><th>角色</th><th>门店</th><th>最近登录</th><th></th></tr></thead><tbody><tr v-for="user in page.items" :key="user.id"><td><div class="user-cell"><span>{{ user.displayName.slice(0,2).toUpperCase() }}</span><div><strong>{{ user.displayName }}</strong><small>@{{ user.username }}<template v-if="user.phone"> · {{ user.phone }}</template></small></div></div></td><td><span class="status-pill" :class="{off:user.status!==1}">{{ user.status===1?'已启用':'已停用' }}</span></td><td><div class="tag-list"><span v-for="role in user.roles" :key="role.id">{{ role.name }}</span><em v-if="!user.roles.length">未分配</em></div></td><td><div class="tag-list"><span v-for="store in user.stores.slice(0,2)" :key="store.id">{{ store.name }}</span><em v-if="user.stores.length>2">+{{ user.stores.length-2 }}</em><em v-if="!user.stores.length">未分配</em></div></td><td>{{ user.lastLoginAt ? new Date(user.lastLoginAt).toLocaleString() : '尚未登录' }}</td><td><div class="row-actions"><button v-if="can('user.update') || can('user.role.assign') || can('user.store.assign')" @click="editUser(user)"><UserRoundCog :size="15"/>管理</button><button v-if="can('user.password.reset')" @click="passwordUser(user)"><KeyRound :size="15"/>密码</button><button v-if="can('user.disable')" :disabled="user.id===currentUserId && user.status===1" @click="toggleStatus(user)">{{ user.status===1?'停用':'启用' }}</button></div></td></tr></tbody></table><div v-if="listLoading && !page.items.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入员工…</div><div v-else-if="!page.items.length" class="admin-empty"><UserRoundCog/>没有符合条件的员工</div></div>
    <footer class="pagination"><span>共 {{ page.total }} 位员工 · 第 {{ page.page }}/{{ pages }} 页</span><div><button :disabled="listLoading||page.page<=1" @click="load(page.page-1)"><ChevronLeft :size="16"/></button><button :disabled="listLoading||page.page>=pages" @click="load(page.page+1)"><ChevronRight :size="16"/></button></div></footer>

    <div v-if="dialog" class="modal-backdrop"><form class="modal admin-modal" @submit.prevent="dialog==='create'?saveCreate():dialog==='password'?savePassword():saveProfile()"><button type="button" class="modal-close" @click="closeDialog"><X :size="20"/></button><div class="eyebrow">{{ dialog==='create'?'新建员工':dialog==='password'?'安全设置':'员工资料' }}</div><h2>{{ dialog==='create'?'创建员工':dialog==='password'?'重置密码':'管理员工' }}</h2><p v-if="dialog==='create'" class="muted">请为收银员分配「收银员」角色和可用门店，否则登录后无法操作收银台。不要把员工管理权限交给普通收银账号。</p><p v-if="dialog==='create'" class="muted">请为收银员分配「收银员」角色和可用门店，否则登录后无法操作收银台。不要把员工管理权限交给普通收银账号。</p><p v-if="selected" class="muted">{{ selected.displayName }} · @{{ selected.username }}</p>
      <template v-if="dialog!=='password'"><label v-if="dialog==='create'">用户名<input v-model="form.username" required maxlength="64" pattern="[A-Za-z0-9._-]+" autocomplete="off"></label><div class="form-grid"><label>显示名称<input v-model="form.displayName" required maxlength="128"></label><label>手机号<input v-model="form.phone" maxlength="32"></label></div><label v-if="dialog==='create'">初始密码<input v-model="form.password" type="password" required minlength="10" maxlength="72" autocomplete="new-password"></label>
      <div v-if="optionsLoading" class="admin-empty"><LoaderCircle class="spin"/>正在载入分配选项…</div><div v-else class="assignment-grid"><fieldset v-if="can('user.role.assign')"><legend>角色</legend><label v-for="role in roles" :key="role.id"><input v-model="form.roleIds" type="checkbox" :value="role.id"><span>{{ role.name }}<small>{{ role.code }}</small></span></label><em v-if="!roles.length">暂无可分配角色</em></fieldset><fieldset v-if="can('user.store.assign')"><legend>门店</legend><label v-for="store in stores" :key="store.id"><input v-model="form.storeIds" type="checkbox" :value="store.id"><span>{{ store.name }}<small>{{ store.code }}</small></span></label><em v-if="!stores.length">暂无可分配门店</em></fieldset></div></template>
      <template v-else><label>新密码<input v-model="form.password" type="password" required minlength="10" maxlength="72" autocomplete="new-password" placeholder="至少 10 个字符"></label><p class="security-note">重置后，该员工已有登录会话将失效。</p></template>
      <div v-if="error" class="error-box"><AlertTriangle :size="17"/>{{ error }}</div><div class="modal-actions"><button type="button" class="secondary-button" @click="closeDialog">取消</button><button v-if="dialog==='create'" class="primary-button" :disabled="saving || optionsLoading">创建账号</button><button v-else-if="dialog==='password'" class="primary-button" :disabled="saving">确认重置</button><button v-else class="primary-button" :disabled="saving||!can('user.update')">保存资料</button></div><div v-if="dialog==='edit'" class="split-actions"><button v-if="can('user.role.assign')" type="button" :disabled="saving || optionsLoading" @click="saveRoles">单独保存角色</button><button v-if="can('user.store.assign')" type="button" :disabled="saving || optionsLoading" @click="saveStores">单独保存门店</button></div>
    </form></div>
  </section>
</template>
