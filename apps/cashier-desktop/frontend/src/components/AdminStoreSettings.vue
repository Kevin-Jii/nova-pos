<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DsButton, DsStatusTag } from '@/design-system/components'
import { computed, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, LoaderCircle, Plus, RefreshCw, Store, WalletCards, X } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePageTitle } from '../composables/usePageTitle'
import { usePermission } from '../composables/usePermission'
import { parseYuan } from '../lib/money'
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
  serviceChargePercent: '0.00',
  packagingFeeYuan: '0.00',
  roundingMode: 'none',
  refundApprovalRequired: true,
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
/** 顶栏展示门店名称，未加载时回退为默认「门店设置」。 */
const pageTitle = computed(() => settings.value?.name || props.storeName || '')
usePageTitle(pageTitle)
const canDisable = computed(() => can('store.disable'))
const canCreateDrawer = computed(() => can('cash_drawer.create'))
const canUpdateDrawer = computed(() => can('cash_drawer.update'))
const canDisableDrawer = computed(() => can('cash_drawer.disable'))
const timezoneOptions = computed(() => {
  const current = settings.value?.timezone || form.timezone
  return current && !timezones.includes(current) ? [current, ...timezones] : timezones
})

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
/** 把营业日切时间转为输入框可用的值。 */
function toTimeInput(value?: string) {
  const text = (value || '').trim()
  return text.length >= 5 ? text.slice(0, 5) : text
}
/** 把万分比格式化为百分比输入。 */
function basisPointsToPercent(value?: number) {
  return ((value ?? 0) / 100).toFixed(2)
}
/** 把百分比输入转换为万分比，超出 0 到 100 时返回空。 */
function percentToBasisPoints(value: string) {
  const normalized = value.trim()
  if (!/^\d+(?:\.\d{0,2})?$/.test(normalized)) return null
  const [whole, fraction = ''] = normalized.split('.')
  const points = Number(whole) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(points) && points <= 10000 ? points : null
}
/** 把分格式化为元输入。 */
function fenToYuan(value?: number | null) {
  return ((value ?? 0) / 100).toFixed(2)
}
/** 用当前门店设置填充表单。 */
function fillForm(value: StoreSettingsDTO) {
  form.name = value.name
  form.timezone = value.timezone || 'Asia/Shanghai'
  form.businessDayCutoff = toTimeInput(value.businessDayCutoff) || '04:00'
  form.businessHoursStart = toTimeInput(value.businessHoursStart) || '10:00'
  form.businessHoursEnd = toTimeInput(value.businessHoursEnd) || '22:00'
  form.serviceChargePercent = basisPointsToPercent(value.serviceChargeRateBasisPoints)
  form.packagingFeeYuan = fenToYuan(value.packagingFeeAmount)
  form.roundingMode = value.roundingMode || 'none'
  form.refundApprovalRequired = value.refundApprovalRequired !== false
}

/** 加载当前页面所需的列表或详情数据。 */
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

/** 保存门店设置。 */
async function saveSettings() {
  if (!canUpdate.value) return
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    const serviceChargeRateBasisPoints = percentToBasisPoints(form.serviceChargePercent)
    const packagingFeeAmount = parseYuan(form.packagingFeeYuan)
    if (serviceChargeRateBasisPoints === null || packagingFeeAmount === null) {
      error.value = '请输入有效的服务费百分比和打包费，金额最多两位小数'
      return
    }
    settings.value = await desktop.updateStoreSettings({
      name: form.name.trim(),
      timezone: form.timezone,
      businessDayCutoff: form.businessDayCutoff,
      businessHoursStart: form.businessHoursStart,
      businessHoursEnd: form.businessHoursEnd,
      serviceChargeRateBasisPoints,
      packagingFeeAmount,
      roundingMode: form.roundingMode,
      refundApprovalRequired: form.refundApprovalRequired,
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

/** 启用或停用当前门店。 */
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

/** 打开新建钱箱对话框。 */
function openCreateDrawer() {
  editingDrawer.value = null
  drawerForm.code = ''
  drawerForm.name = ''
  drawerForm.deviceId = ''
  dialog.value = 'create-drawer'
}
/** 打开编辑钱箱对话框。 */
function openEditDrawer(drawer: CashDrawerDTO) {
  editingDrawer.value = drawer
  drawerForm.code = drawer.code
  drawerForm.name = drawer.name
  drawerForm.deviceId = drawer.deviceId || ''
  dialog.value = 'edit-drawer'
}
/** 关闭当前对话框。 */
function closeDialog() {
  dialog.value = null
  editingDrawer.value = null
}

/** 提交钱箱新建或编辑表单。 */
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

/** 启用或停用指定钱箱。 */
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

/** 把指定钱箱设为默认钱箱。 */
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
    <div class="flex flex-nowrap items-center justify-end gap-2">
      <DsButton variant="secondary" :disabled="loading||saving" @click="load"><RefreshCw :size="16" :class="{'animate-spin motion-reduce:animate-none': loading}"/>刷新</DsButton>
      <DsButton v-if="canDisable && settings" variant="secondary" :disabled="saving" @click="toggleStore">{{ settings.status===1?'停用门店':'启用门店' }}</DsButton>
      <DsButton v-if="canUpdate" :disabled="saving||loading||!settings" @click="saveSettings">保存资料</DsButton>
    </div>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="loading && !settings" class="flex items-center justify-center gap-2 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入门店设置…</div>
    <form v-else-if="settings" class="grid gap-4 rounded-ds-lg border border-border bg-surface p-5 shadow-card" @submit.prevent="saveSettings">
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div class="grid gap-2">
          <Label>门店编码</Label>
          <Input :model-value="settings.code" disabled />
          <p class="m-0 text-xs text-fg-muted">门店编码由系统生成，创建后不可修改。</p>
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
        <div class="grid gap-2">
          <Label>服务费（%）</Label>
          <Input v-model="form.serviceChargePercent" inputmode="decimal" :disabled="!canUpdate" />
          <p class="m-0 text-xs text-fg-muted">只对堂食订单按菜品金额计收，0 表示不收。</p>
        </div>
        <div class="grid gap-2">
          <Label>打包费（元）</Label>
          <Input v-model="form.packagingFeeYuan" inputmode="decimal" :disabled="!canUpdate" />
          <p class="m-0 text-xs text-fg-muted">只对外带和快餐收取固定金额，0 表示不收。</p>
        </div>
        <div class="grid gap-2">
          <Label>抹零</Label>
          <Select :model-value="form.roundingMode" :disabled="!canUpdate" @update:model-value="(v) => (form.roundingMode = String(v ?? 'none'))">
            <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="none">不抹零</SelectItem>
              <SelectItem value="round_down_to_yuan">向下抹零到元</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2">
          <Label>退款审批</Label>
          <Select :model-value="form.refundApprovalRequired ? 'required' : 'skip'" :disabled="!canUpdate" @update:model-value="(v) => (form.refundApprovalRequired = String(v) !== 'skip')">
            <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="required">需要审批</SelectItem>
              <SelectItem value="skip">不需要审批</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
      <p class="m-0 text-sm text-fg-muted">营业结束时间可以早于开始时间，表示跨夜营业。费用规则只影响之后的开单和加菜，已完成订单保持原金额。停用后门店将不能用于收银，但可以在本页重新启用。</p>
      <p v-if="settings.status!==1" class="m-0 text-sm text-warning">当前门店已停用。</p>
    </form>

    <div class="mt-2 flex flex-wrap items-start justify-between gap-4">
      <div>
        <h2 class="m-0 text-lg font-semibold tracking-tight">默认钱箱与设备</h2>
      </div>
      <DsButton v-if="canCreateDrawer" :disabled="drawerSaving" @click="openCreateDrawer"><Plus :size="16"/>新建钱箱</DsButton>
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
                <DsButton v-if="canUpdateDrawer" variant="ghost" @click="openEditDrawer(drawer)">编辑</DsButton>
                <DsButton v-if="canUpdateDrawer && !drawer.isDefault && drawer.status===1" variant="ghost" @click="setDefault(drawer)">设为默认</DsButton>
                <DsButton v-if="canDisableDrawer" variant="ghost" @click="toggleDrawer(drawer)">{{ drawer.status===1?'停用':'启用' }}</DsButton>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !drawers.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none"/>正在载入钱箱…</div>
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
            <DsButton type="button" variant="secondary" @click="closeDialog">取消</DsButton>
            <DsButton type="submit" :disabled="drawerSaving">{{ dialog==='create-drawer'?'确认创建':'保存' }}</DsButton>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </section>
</template>

