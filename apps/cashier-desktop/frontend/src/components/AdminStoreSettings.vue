<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, LoaderCircle, Plus, RefreshCw, Store, WalletCards, X } from 'lucide-vue-next'
import { desktop } from '../api/desktop'
import type { CashDrawerDTO, StoreSettingsDTO } from '../types/desktop'

const props = defineProps<{ permissions: string[]; storeName?: string }>()
const emit = defineEmits<{ (event: 'store-updated'): void; (event: 'drawers-changed'): void }>()

const settings = ref<StoreSettingsDTO | null>(null)
const drawers = ref<CashDrawerDTO[]>([])
const loading = ref(false)
const saving = ref(false)
const drawerSaving = ref(false)
const error = ref('')
const notice = ref('')
const dialog = ref<'create-drawer' | 'edit-drawer' | null>(null)
const editingDrawer = ref<CashDrawerDTO | null>(null)
const form = reactive({
  name: '',
  timezone: 'Asia/Shanghai',
  businessDayCutoff: '04:00',
  businessHoursStart: '10:00',
  businessHoursEnd: '22:00',
})
const drawerForm = reactive({ code: '', name: '', deviceId: '' })
const timezones = [
  'Asia/Shanghai',
  'Asia/Urumqi',
  'Asia/Hong_Kong',
  'Asia/Tokyo',
  'Asia/Seoul',
  'Asia/Singapore',
  'UTC',
]

const can = (permission: string) => props.permissions.includes(permission)
const canUpdate = computed(() => can('store.update'))
const canDisable = computed(() => can('store.disable'))
const canCreateDrawer = computed(() => can('cash_drawer.create'))
const canUpdateDrawer = computed(() => can('cash_drawer.update'))
const canDisableDrawer = computed(() => can('cash_drawer.disable'))
const timezoneOptions = computed(() => {
  const current = settings.value?.timezone || form.timezone
  return current && !timezones.includes(current) ? [current, ...timezones] : timezones
})

function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
function toTimeInput(value?: string) {
  const text = (value || '').trim()
  return text.length >= 5 ? text.slice(0, 5) : text
}
function fillForm(value: StoreSettingsDTO) {
  form.name = value.name
  form.timezone = value.timezone || 'Asia/Shanghai'
  form.businessDayCutoff = toTimeInput(value.businessDayCutoff) || '04:00'
  form.businessHoursStart = toTimeInput(value.businessHoursStart) || '10:00'
  form.businessHoursEnd = toTimeInput(value.businessHoursEnd) || '22:00'
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [nextSettings, nextDrawers] = await Promise.all([
      desktop.getStoreSettings(),
      desktop.listCashDrawers().catch((cause) => {
        error.value = messageOf(cause)
        return [] as CashDrawerDTO[]
      }),
    ])
    settings.value = nextSettings
    drawers.value = nextDrawers
    fillForm(nextSettings)
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}

async function saveSettings() {
  if (!canUpdate.value) return
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    settings.value = await desktop.updateStoreSettings({
      name: form.name.trim(),
      timezone: form.timezone,
      businessDayCutoff: form.businessDayCutoff,
      businessHoursStart: form.businessHoursStart,
      businessHoursEnd: form.businessHoursEnd,
    })
    fillForm(settings.value)
    notice.value = '门店资料已保存'
    emit('store-updated')
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}

async function toggleStore() {
  if (!settings.value || !canDisable.value) return
  const nextStatus = settings.value.status === 1 ? 2 : 1
  if (nextStatus === 2 && !confirm('停用后门店将不能用于收银。确定停用当前门店吗？')) return
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    settings.value = await desktop.setStoreStatus(nextStatus)
    fillForm(settings.value)
    notice.value = nextStatus === 1 ? '门店已启用' : '门店已停用'
    emit('store-updated')
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}

function openCreateDrawer() {
  editingDrawer.value = null
  drawerForm.code = ''
  drawerForm.name = ''
  drawerForm.deviceId = ''
  dialog.value = 'create-drawer'
}
function openEditDrawer(drawer: CashDrawerDTO) {
  editingDrawer.value = drawer
  drawerForm.code = drawer.code
  drawerForm.name = drawer.name
  drawerForm.deviceId = drawer.deviceId || ''
  dialog.value = 'edit-drawer'
}
function closeDialog() {
  dialog.value = null
  editingDrawer.value = null
}

async function submitDrawer() {
  drawerSaving.value = true
  error.value = ''
  notice.value = ''
  try {
    if (dialog.value === 'create-drawer') {
      await desktop.createCashDrawer({
        name: drawerForm.name.trim(),
        deviceId: drawerForm.deviceId.trim(),
      })
      notice.value = '钱箱已创建'
    } else if (editingDrawer.value) {
      await desktop.updateCashDrawer(editingDrawer.value.id, {
        name: drawerForm.name.trim(),
        deviceId: drawerForm.deviceId.trim(),
      })
      notice.value = '钱箱已保存'
    }
    closeDialog()
    drawers.value = await desktop.listCashDrawers()
    emit('drawers-changed')
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    drawerSaving.value = false
  }
}

async function toggleDrawer(drawer: CashDrawerDTO) {
  if (!canDisableDrawer.value) return
  const nextStatus = drawer.status === 1 ? 2 : 1
  error.value = ''
  notice.value = ''
  try {
    await desktop.setCashDrawerStatus(drawer.id, nextStatus)
    drawers.value = await desktop.listCashDrawers()
    notice.value = nextStatus === 1 ? '钱箱已启用' : '钱箱已停用'
    emit('drawers-changed')
  } catch (cause) {
    error.value = messageOf(cause)
  }
}

async function setDefault(drawer: CashDrawerDTO) {
  if (!canUpdateDrawer.value || drawer.status !== 1) return
  error.value = ''
  notice.value = ''
  try {
    await desktop.setDefaultCashDrawer(drawer.id)
    drawers.value = await desktop.listCashDrawers()
    notice.value = `已将「${drawer.name}」设为默认钱箱`
    emit('drawers-changed')
  } catch (cause) {
    error.value = messageOf(cause)
  }
}

onMounted(() => { load() })
</script>

<template>
  <section class="admin-page">
    <header class="admin-heading">
      <div>
        <div class="eyebrow">当前门店</div>
        <h1>{{ settings?.name || storeName || '门店设置' }}</h1>
        <p>维护门店名称、时区、营业时间和营业日切换时间，并管理这间门店的钱箱。门店编码创建后不可修改。</p>
      </div>
      <div class="row-actions">
        <button class="admin-secondary" :disabled="loading||saving" @click="load"><RefreshCw :size="16"/>刷新</button>
        <button v-if="canDisable && settings" class="admin-secondary" :disabled="saving" @click="toggleStore">{{ settings.status===1?'停用门店':'启用门店' }}</button>
        <button v-if="canUpdate" class="admin-primary" :disabled="saving||loading||!settings" @click="saveSettings">保存资料</button>
      </div>
    </header>

    <div v-if="notice" class="admin-notice">{{ notice }}</div>
    <div v-if="error" class="error-box"><AlertTriangle :size="17"/>{{ error }}</div>
    <div v-if="loading && !settings" class="admin-empty"><LoaderCircle class="spin"/>正在载入门店设置…</div>

    <form v-else-if="settings" class="admin-form" @submit.prevent="saveSettings">
      <div class="form-grid">
        <label>门店编码<input :value="settings.code" disabled></label>
        <label>门店名称<input v-model="form.name" maxlength="128" required :disabled="!canUpdate"></label>
        <label>时区
          <select v-model="form.timezone" :disabled="!canUpdate">
            <option v-for="zone in timezoneOptions" :key="zone" :value="zone">{{ zone }}</option>
          </select>
        </label>
        <label>营业日切换时间<input v-model="form.businessDayCutoff" type="time" required :disabled="!canUpdate"></label>
        <label>营业开始时间<input v-model="form.businessHoursStart" type="time" required :disabled="!canUpdate"></label>
        <label>营业结束时间<input v-model="form.businessHoursEnd" type="time" required :disabled="!canUpdate"></label>
      </div>
      <p class="muted">营业结束时间可以早于开始时间，表示跨夜营业。停用后门店将不能用于收银，但可以在本页重新启用。</p>
      <p v-if="settings.status!==1" class="muted">当前门店已停用。</p>
    </form>

    <section class="admin-heading" style="margin-top:24px">
      <div>
        <div class="eyebrow">钱箱</div>
        <h1>默认钱箱与设备</h1>
        <p>每间门店在创建时会自动带一个默认钱箱，开班时会优先选中它。编码由系统生成。停用默认钱箱时，系统会改指定一个仍在使用的钱箱。</p>
      </div>
      <button v-if="canCreateDrawer" class="admin-primary" :disabled="drawerSaving" @click="openCreateDrawer"><Plus :size="17"/>新增钱箱</button>
    </section>
    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>钱箱</th><th>设备</th><th>状态</th><th></th></tr></thead>
        <tbody>
          <tr v-for="drawer in drawers" :key="drawer.id">
            <td>
              <div class="user-cell">
                <span><WalletCards :size="16"/></span>
                <div>
                  <strong>{{ drawer.name }}</strong>
                  <small>{{ drawer.code }}<template v-if="drawer.isDefault"> · 默认</template></small>
                </div>
              </div>
            </td>
            <td>{{ drawer.deviceId || '—' }}</td>
            <td><span class="status-pill" :class="{off:drawer.status!==1}">{{ drawer.status===1?'已启用':'已停用' }}</span></td>
            <td>
              <div class="row-actions">
                <button v-if="canUpdateDrawer" @click="openEditDrawer(drawer)">编辑</button>
                <button v-if="canUpdateDrawer && !drawer.isDefault && drawer.status===1" @click="setDefault(drawer)">设为默认</button>
                <button v-if="canDisableDrawer" @click="toggleDrawer(drawer)">{{ drawer.status===1?'停用':'启用' }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="loading && !drawers.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入钱箱…</div>
      <div v-else-if="!drawers.length" class="admin-empty"><Store/>这间门店还没有钱箱。</div>
    </div>

    <div v-if="dialog" class="modal-backdrop">
      <form class="modal admin-modal" @submit.prevent="submitDrawer">
        <button type="button" class="modal-close" @click="closeDialog"><X :size="20"/></button>
        <div class="eyebrow">{{ dialog==='create-drawer'?'新建钱箱':'钱箱资料' }}</div>
        <h2>{{ dialog==='create-drawer'?'新增钱箱':'编辑钱箱' }}</h2>
        <div class="form-grid">
          <label v-if="dialog==='edit-drawer'">钱箱编码<input :value="drawerForm.code" disabled></label>
          <label>钱箱名称<input v-model="drawerForm.name" maxlength="128" required placeholder="例如 前台钱箱"></label>
          <label>设备编号<input v-model="drawerForm.deviceId" maxlength="128" placeholder="可选"></label>
        </div>
        <p v-if="dialog==='create-drawer'" class="muted">钱箱编码由系统自动生成，不可修改。门店创建时会自动带一个默认钱箱。</p>
        <div class="modal-actions">
          <button type="button" class="secondary-button" @click="closeDialog">取消</button>
          <button class="primary-button" :disabled="drawerSaving">{{ dialog==='create-drawer'?'确认创建':'保存' }}</button>
        </div>
      </form>
    </div>
  </section>
</template>
