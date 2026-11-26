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
import { computed, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, LoaderCircle, Plus, RefreshCw, Store, WalletCards, X } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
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

const { can } = usePermission()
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
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="m-0 text-2xl font-semibold tracking-tight">{{ settings?.name || storeName || '门店设置' }}</h1>
        <p class="mt-1 mb-0 text-sm text-fg-secondary">维护门店名称、时区、营业时间和营业日切换时间，并管理这间门店的钱箱。门店编码创建后不可修改。</p>
      </div>
      <div class="flex flex-wrap gap-2">
        <Button variant="outline" :disabled="loading||saving" @click="load"><RefreshCw :size="16"/>刷新</Button>
        <Button v-if="canDisable && settings" variant="outline" :disabled="saving" @click="toggleStore">{{ settings.status===1?'停用门店':'启用门店' }}</Button>
        <Button v-if="canUpdate" :disabled="saving||loading||!settings" @click="saveSettings">保存资料</Button>
      </div>
    </header>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="loading && !settings" class="flex items-center justify-center gap-2 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin"/>正在载入门店设置…</div>
    <form v-else-if="settings" class="grid gap-4 rounded-ds-lg border border-border bg-surface p-5 shadow-card" @submit.prevent="saveSettings">
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div class="grid gap-2">
          <Label>门店编码</Label>
          <Input :model-value="settings.code" disabled />
        </div>
        <div class="grid gap-2">
          <Label>门店名称</Label>
          <Input v-model="form.name" maxlength="128" required :disabled="!canUpdate" />
        </div>
        <div class="grid gap-2">
          <Label>时区</Label>
          <Select :model-value="form.timezone" :disabled="!canUpdate" @update:model-value="(v) => (form.timezone = String(v ?? ''))">
            <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="zone in timezoneOptions" :key="zone" :value="zone">{{ zone }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2">
          <Label>营业日切换时间</Label>
          <Input v-model="form.businessDayCutoff" type="time" required :disabled="!canUpdate" />
        </div>
        <div class="grid gap-2">
          <Label>营业开始时间</Label>
          <Input v-model="form.businessHoursStart" type="time" required :disabled="!canUpdate" />
        </div>
        <div class="grid gap-2">
          <Label>营业结束时间</Label>
          <Input v-model="form.businessHoursEnd" type="time" required :disabled="!canUpdate" />
        </div>
      </div>
      <p class="m-0 text-sm text-fg-muted">营业结束时间可以早于开始时间，表示跨夜营业。停用后门店将不能用于收银，但可以在本页重新启用。</p>
      <p v-if="settings.status!==1" class="m-0 text-sm text-warning">当前门店已停用。</p>
    </form>

    <div class="mt-2 flex flex-wrap items-start justify-between gap-4">
      <div>
        <h2 class="m-0 text-xl font-semibold tracking-tight">默认钱箱与设备</h2>
        <p class="mt-1 mb-0 text-sm text-fg-secondary">每间门店在创建时会自动带一个默认钱箱，开班时会优先选中它。编码由系统生成。停用默认钱箱时，系统会改指定一个仍在使用的钱箱。</p>
      </div>
      <Button v-if="canCreateDrawer" :disabled="drawerSaving" @click="openCreateDrawer"><Plus :size="16"/>新增钱箱</Button>
    </div>
    <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>钱箱</TableHead>
            <TableHead>设备</TableHead>
            <TableHead>状态</TableHead>
            <TableHead class="w-[1%]" />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="drawer in drawers" :key="drawer.id">
            <TableCell>
              <div class="flex items-center gap-2.5">
                <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-primary"><WalletCards :size="16"/></span>
                <div>
                  <strong class="block text-sm text-fg">{{ drawer.name }}</strong>
                  <small class="text-xs text-fg-muted">{{ drawer.code }}<template v-if="drawer.isDefault"> · 默认</template></small>
                </div>
              </div>
            </TableCell>
            <TableCell>{{ drawer.deviceId || '—' }}</TableCell>
            <TableCell>
              <DsStatusTag :tone="drawer.status===1 ? 'success' : 'neutral'">{{ drawer.status===1?'已启用':'已停用' }}</DsStatusTag>
            </TableCell>
            <TableCell>
              <div class="flex flex-wrap justify-end gap-1">
                <Button v-if="canUpdateDrawer" variant="ghost" size="sm" @click="openEditDrawer(drawer)">编辑</Button>
                <Button v-if="canUpdateDrawer && !drawer.isDefault && drawer.status===1" variant="ghost" size="sm" @click="setDefault(drawer)">设为默认</Button>
                <Button v-if="canDisableDrawer" variant="ghost" size="sm" @click="toggleDrawer(drawer)">{{ drawer.status===1?'停用':'启用' }}</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !drawers.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin"/>正在载入钱箱…</div>
      <div v-else-if="!drawers.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><Store/>这间门店还没有钱箱。</div>
    </div>
    <Dialog :open="Boolean(dialog)" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="submitDrawer">
          <DialogHeader>
            <DialogTitle>{{ dialog==='create-drawer'?'新增钱箱':'编辑钱箱' }}</DialogTitle>
            <DialogDescription v-if="dialog==='create-drawer'">钱箱编码由系统自动生成，不可修改。门店创建时会自动带一个默认钱箱。</DialogDescription>
          </DialogHeader>
          <div v-if="dialog==='edit-drawer'" class="grid gap-2">
            <Label>钱箱编码</Label>
            <Input :model-value="drawerForm.code" disabled />
          </div>
          <div class="grid gap-2">
            <Label>钱箱名称</Label>
            <Input v-model="drawerForm.name" maxlength="128" required placeholder="例如 前台钱箱" />
          </div>
          <div class="grid gap-2">
            <Label>设备编号</Label>
            <Input v-model="drawerForm.deviceId" maxlength="128" placeholder="可选" />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="closeDialog">取消</Button>
            <Button type="submit" :disabled="drawerSaving">{{ dialog==='create-drawer'?'确认创建':'保存' }}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </section>
</template>

