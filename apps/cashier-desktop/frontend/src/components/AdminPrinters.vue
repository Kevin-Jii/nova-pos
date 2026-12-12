<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Checkbox } from '@/components/ui/checkbox'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { DsButton, DsDataTable, DsDialog, DsStatusTag } from '@/design-system/components'
import type { DsTableColumn } from '@/design-system/components'
import { computed, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, LoaderCircle, Pencil, Plus, Printer, RefreshCw, Send, Trash2 } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { messageOf } from '../lib/errors'
import { usePageTitle } from '../composables/usePageTitle'
import { usePermission } from '../composables/usePermission'
import type { StorePrinterDTO } from '../types/desktop'
import ReceiptTemplateEditor from './ReceiptTemplateEditor.vue'

defineProps<{ permissions: string[]; storeName?: string }>()

usePageTitle(computed(() => '打印机配置'))

const { can } = usePermission()
const canManage = computed(() => can('printer.manage'))

const configured = ref(true)
const printers = ref<StorePrinterDTO[]>([])
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const settings = reactive({ autoPrintKitchen: false, autoPrintReceipt: false, receiptTemplate: '' })
const settingsSaving = ref(false)
const dialog = ref<'create' | 'edit' | 'delete' | null>(null)
const editing = ref<StorePrinterDTO | null>(null)
const form = reactive({ sn: '', name: '', purpose: 'receipt', copies: '1' })

const columns: DsTableColumn[] = [
  { key: 'name', label: '名称' },
  { key: 'sn', label: 'SN' },
  { key: 'purpose', label: '类型' },
  { key: 'copies', label: '份数' },
  { key: 'online', label: '在线状态' },
  { key: 'status', label: '启用状态' },
  { key: 'actions', label: '操作', class: 'w-[240px]' },
]

const purposeOptions = [
  { value: 'receipt', label: '前台' },
  { value: 'kitchen', label: '后厨' },
  { value: 'label', label: '标签' },
]

/** 把错误对象转换为可展示的提示文案。 */
/** 返回用途的中文标签。 */
function purposeLabel(purpose: string) {
  return purposeOptions.find((option) => option.value === purpose)?.label || purpose
}
/** 返回在线状态的文案。 */
function onlineLabel(status: number) {
  return { 0: '离线', 1: '在线', 2: '异常' }[status] || '未知'
}
/** 返回在线状态标签的颜色。 */
function onlineTone(status: number) {
  if (status === 1) return 'success'
  if (status === 2) return 'danger'
  return 'neutral'
}

/** 加载打印机列表与打印设置。 */
async function load() {
  loading.value = true
  error.value = ''
  try {
    const data = await desktop.listPrinters()
    configured.value = data.configured
    printers.value = data.printers ?? []
    settings.autoPrintKitchen = Boolean(data.settings?.autoPrintKitchen)
    settings.autoPrintReceipt = Boolean(data.settings?.autoPrintReceipt)
    settings.receiptTemplate = data.settings?.receiptTemplate ?? ''
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}

/** 打开添加打印机弹窗。 */
function openCreate() {
  editing.value = null
  form.sn = ''
  form.name = ''
  form.purpose = 'receipt'
  form.copies = '1'
  dialog.value = 'create'
}
/** 打开编辑打印机弹窗。 */
function openEdit(printer: StorePrinterDTO) {
  editing.value = printer
  form.sn = printer.sn
  form.name = printer.name
  form.purpose = printer.purpose
  form.copies = String(printer.copies)
  dialog.value = 'edit'
}
/** 打开删除确认弹窗。 */
function openDelete(printer: StorePrinterDTO) {
  editing.value = printer
  dialog.value = 'delete'
}

/** 提交添加/编辑。 */
async function submitForm() {
  const copies = Number.parseInt(form.copies, 10)
  if (!form.name.trim()) { error.value = '请填写打印机名称。'; return }
  if (dialog.value === 'create' && !form.sn.trim()) { error.value = '请填写打印机 SN。'; return }
  if (!Number.isFinite(copies) || copies < 1 || copies > 9) { error.value = '打印份数须在 1 到 9 之间。'; return }
  saving.value = true
  error.value = ''
  try {
    if (dialog.value === 'create') {
      await desktop.createPrinter({ sn: form.sn.trim(), name: form.name.trim(), purpose: form.purpose, copies })
      notice.value = '打印机已添加并绑定到芯烨云账号。'
    } else if (editing.value) {
      await desktop.updatePrinter(editing.value.id, { name: form.name.trim(), purpose: form.purpose, copies })
      notice.value = '打印机已保存。'
    }
    dialog.value = null
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}

/** 启用/停用打印机。 */
async function toggleStatus(printer: StorePrinterDTO) {
  saving.value = true
  error.value = ''
  try {
    await desktop.updatePrinter(printer.id, { status: printer.status === 1 ? 2 : 1 })
    notice.value = printer.status === 1 ? '打印机已停用。' : '打印机已启用。'
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}

/** 确认删除打印机。 */
async function confirmDelete() {
  if (!editing.value) return
  saving.value = true
  error.value = ''
  try {
    await desktop.deletePrinter(editing.value.id)
    notice.value = '打印机已删除并从芯烨云账号解绑。'
    dialog.value = null
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}

/** 发送测试小票。 */
async function testPrint(printer: StorePrinterDTO) {
  saving.value = true
  error.value = ''
  try {
    await desktop.testPrint(printer.id)
    notice.value = `测试小票已发送到「${printer.name}」，请查看打印机出纸。`
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}

/** 保存门店打印设置。 */
async function saveSettings() {
  settingsSaving.value = true
  error.value = ''
  try {
    const saved = await desktop.updatePrintSettings({ autoPrintKitchen: settings.autoPrintKitchen, autoPrintReceipt: settings.autoPrintReceipt, receiptTemplate: settings.receiptTemplate })
    settings.autoPrintKitchen = Boolean(saved.autoPrintKitchen)
    settings.autoPrintReceipt = Boolean(saved.autoPrintReceipt)
    settings.receiptTemplate = saved.receiptTemplate ?? settings.receiptTemplate
    notice.value = '打印设置已保存。'
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    settingsSaving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="flex min-h-0 flex-col gap-4 p-5">
    <Alert v-if="error" variant="destructive">
      <AlertTriangle class="h-4 w-4" />
      <AlertDescription>{{ error }}</AlertDescription>
    </Alert>
    <Alert v-if="notice">
      <AlertDescription>{{ notice }}</AlertDescription>
    </Alert>
    <Alert v-if="!configured">
      <AlertTriangle class="h-4 w-4" />
      <AlertDescription>芯烨云尚未配置（服务端未设置 XPYUN_USER / XPYUN_USER_KEY）：可以先维护打印机与设置，但添加绑定、在线状态和测试打印暂不可用。</AlertDescription>
    </Alert>

    <section class="rounded-ds-lg border border-border bg-surface shadow-card">
      <header class="flex items-center justify-between border-b border-border px-4 py-3">
        <h2 class="m-0 text-sm font-semibold text-fg">打印设置</h2>
        <DsButton v-if="canManage" variant="secondary" class="h-8 px-3 text-xs" :disabled="settingsSaving" @click="saveSettings">
          <LoaderCircle v-if="settingsSaving" :size="14" class="animate-spin motion-reduce:animate-none" />保存设置
        </DsButton>
      </header>
      <div class="grid gap-3 px-4 py-4 sm:grid-cols-2">
        <label class="flex items-start gap-3 rounded-ds-md border border-border px-3 py-3">
          <Checkbox :checked="settings.autoPrintKitchen" :disabled="!canManage" class="mt-0.5" @update:checked="(value) => { settings.autoPrintKitchen = Boolean(value) }" />
          <span>
            <span class="block text-sm font-medium text-fg">下单自动打印后厨单</span>
            <span class="mt-0.5 block text-xs text-fg-muted">下单后自动把菜品单（不显示金额、菜品加粗）发到类型为「后厨」的打印机。</span>
          </span>
        </label>
        <label class="flex items-start gap-3 rounded-ds-md border border-border px-3 py-3">
          <Checkbox :checked="settings.autoPrintReceipt" :disabled="!canManage" class="mt-0.5" @update:checked="(value) => { settings.autoPrintReceipt = Boolean(value) }" />
          <span>
            <span class="block text-sm font-medium text-fg">下单自动打印前台上菜单</span>
            <span class="mt-0.5 block text-xs text-fg-muted">下单后自动把上菜单（不显示金额）发到类型为「前台」的打印机，供核对上菜；结账小票按需打印。</span>
          </span>
        </label>
      </div>
    </section>

    <section class="flex min-h-[560px] flex-col rounded-ds-lg border border-border bg-surface shadow-card">
      <header class="border-b border-border px-4 py-3">
        <h2 class="m-0 text-sm font-semibold text-fg">结账小票模板</h2>
        <p class="m-0 mt-0.5 text-xs text-fg-muted">无限画布拖拽排版，左侧点选参数插入；保存后同步到服务端，多台收银机共用，按模板打印结账小票。</p>
      </header>
      <div class="flex min-h-0 flex-1 p-4"><ReceiptTemplateEditor :template="settings.receiptTemplate" @save="(tpl: string) => { settings.receiptTemplate = tpl; void saveSettings() }" /></div>
    </section>

    <section class="flex min-h-0 flex-1 flex-col rounded-ds-lg border border-border bg-surface shadow-card">
      <header class="flex items-center justify-between border-b border-border px-4 py-3">
        <h2 class="m-0 flex items-center gap-2 text-sm font-semibold text-fg"><Printer :size="16" class="text-primary" />门店打印机<span class="text-xs font-normal text-fg-muted">{{ printers.length }} 台</span></h2>
        <div class="flex items-center gap-2">
          <DsButton variant="secondary" class="h-8 px-3 text-xs" :disabled="loading" @click="load"><RefreshCw :size="14" />刷新状态</DsButton>
          <DsButton v-if="canManage" class="h-8 px-3 text-xs" :disabled="saving" @click="openCreate"><Plus :size="14" />添加打印机</DsButton>
        </div>
      </header>
      <div class="min-h-0 flex-1 p-4">
        <DsDataTable fill :columns="columns" :rows="printers" :loading="loading" row-key="id" empty-title="还没有打印机" empty-description="点击「添加打印机」，填写打印机底部的 SN 即可绑定。">
          <template #cell-name="{ row }">
            <span class="font-medium text-fg">{{ row.name }}</span>
          </template>
          <template #cell-sn="{ row }"><span class="font-mono text-xs">{{ row.sn }}</span></template>
          <template #cell-purpose="{ row }">{{ purposeLabel(row.purpose) }}</template>
          <template #cell-copies="{ row }">{{ row.copies }} 份</template>
          <template #cell-online="{ row }">
            <DsStatusTag :tone="onlineTone(row.onlineStatus)">{{ onlineLabel(row.onlineStatus) }}</DsStatusTag>
          </template>
          <template #cell-status="{ row }">
            <DsStatusTag :tone="row.status === 1 ? 'success' : 'neutral'">{{ row.status === 1 ? '启用' : '已停用' }}</DsStatusTag>
          </template>
          <template #cell-actions="{ row }">
            <div v-if="canManage" class="flex items-center gap-1">
              <DsButton variant="ghost" class="h-8 w-8 p-0" :disabled="saving" title="编辑" @click="openEdit(row)"><Pencil :size="14" /></DsButton>
              <DsButton variant="ghost" class="h-8 px-2 text-xs" :disabled="saving || !configured" @click="testPrint(row)"><Send :size="14" />测试打印</DsButton>
              <DsButton variant="secondary" class="h-8 px-2 text-xs" :disabled="saving" @click="toggleStatus(row)">{{ row.status === 1 ? '停用' : '启用' }}</DsButton>
              <DsButton variant="ghost" class="h-8 w-8 p-0" :disabled="saving" title="删除" @click="openDelete(row)"><Trash2 :size="14" /></DsButton>
            </div>
            <span v-else class="text-xs text-fg-muted">只读</span>
          </template>
        </DsDataTable>
      </div>
    </section>

    <DsDialog
      :model-value="dialog === 'create' || dialog === 'edit'"
      :title="dialog === 'create' ? '添加打印机' : '编辑打印机'"
      :confirm-text="dialog === 'create' ? '添加并绑定' : '保存'"
      :confirm-loading="saving"
      @update:model-value="(value) => { if (!value) dialog = null }"
      @confirm="submitForm"
    >
      <div class="grid gap-4">
        <div class="grid gap-1.5">
          <Label for="printer-name">打印机名称</Label>
          <Input id="printer-name" v-model="form.name" placeholder="如：前台小票机、后厨 1 号机" />
        </div>
        <div class="grid gap-1.5">
          <Label for="printer-sn">打印机 SN</Label>
          <Input id="printer-sn" v-model="form.sn" :disabled="dialog === 'edit'" placeholder="打印机机身标签上的 SN 编号" />
          <p v-if="dialog === 'create'" class="m-0 text-xs text-fg-muted">添加后会同时绑定到芯烨云账号；同一台打印机只能添加一次。</p>
        </div>
        <div class="grid grid-cols-2 gap-4">
          <div class="grid gap-1.5">
            <Label>类型</Label>
            <Select v-model="form.purpose">
              <SelectTrigger class="border-solid"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem v-for="option in purposeOptions" :key="option.value" :value="option.value">{{ option.label }}</SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="grid gap-1.5">
            <Label for="printer-copies">默认打印份数</Label>
            <Input id="printer-copies" v-model="form.copies" type="number" min="1" max="9" />
          </div>
        </div>
      </div>
    </DsDialog>

    <DsDialog
      :model-value="dialog === 'delete'"
      title="删除打印机"
      confirm-text="删除"
      :confirm-loading="saving"
      @update:model-value="(value) => { if (!value) dialog = null }"
      @confirm="confirmDelete"
    >
      <p class="m-0 text-sm text-fg">确定删除「{{ editing?.name }}」（SN：{{ editing?.sn }}）吗？删除后会同时从芯烨云账号解绑，需要重新添加才能再用。</p>
    </DsDialog>
  </div>
</template>
