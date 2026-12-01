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
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { AlertTriangle, Armchair, LoaderCircle, Plus, QrCode, RefreshCw } from '@lucide/vue'
import QRCode from 'qrcode'
import { Events } from '@wailsio/runtime'
import { TableQrSaveProgress } from '../../bindings/events'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import type { DiningAreaDTO, DiningTableDTO } from '../types/desktop'

const props = defineProps<{ permissions: string[]; storeName?: string }>()

const areas = ref<DiningAreaDTO[]>([])
const tables = ref<DiningTableDTO[]>([])
const codes = ref<Record<string, string>>({})
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const qrSave = ref<{ name: string; percent: number; label: string } | null>(null)
let stopQRProgress: (() => void) | null = null
const dialog = ref<'area' | 'table' | null>(null)
const areaCode = ref('')
const areaName = ref('')
const tableKind = ref<'hall' | 'room' | 'pack'>('hall')
const tableCapacity = ref('4')
const kindCapacity = { hall: '4', room: '8', pack: '1' }

const { hasPermission } = usePermission()
const canManage = computed(() => hasPermission('dining.manage'))

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
/** 按 ID 查找就餐区域。 */
function areaOf(id: string) {
  return areas.value.find((area) => area.id === id)
}
/** 返回就餐区域的显示名称。 */
function areaNameOf(id: string) {
  return areaOf(id)?.name || '未分区'
}
/** 返回桌台或区域的类型标签。 */
function areaKind(id: string) {
  const area = areaOf(id)
  const code = (area?.code || '').toLowerCase()
  const name = area?.name || ''
  if (code === 'hall' || name === '大厅') return 'hall'
  if (code === 'room' || name === '包厢' || name === '包间') return 'room'
  if (code === 'pack' || name === '打包') return 'pack'
  return ''
}
/** 根据表单组装提交给接口的数据。 */
function payload(token: string) {
  return `nova-pos:table:${token}`
}
/** 绘制或刷新桌码展示。 */
async function paintCodes(items: DiningTableDTO[]) {
  const next: Record<string, string> = {}
  await Promise.all(items.map(async (table) => {
    if (!table.qrToken) return
    next[table.id] = await QRCode.toDataURL(payload(table.qrToken), { margin: 1, width: 180 })
  }))
  codes.value = next
}
/** 加载当前页面所需的列表或详情数据。 */
async function load() {
  loading.value = true
  error.value = ''
  try {
    const [areaPage, tablePage] = await Promise.all([desktop.listDiningAreas(), desktop.listDiningTables()])
    areas.value = areaPage.items ?? []
    tables.value = tablePage.items ?? []
    await paintCodes(tables.value)
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}
/** 打开新建或编辑就餐区域。 */
function openArea() {
  areaCode.value = ''
  areaName.value = ''
  error.value = ''
  dialog.value = 'area'
}
/** 打开新建或编辑桌台。 */
function openTable() {
  tableKind.value = 'hall'
  tableCapacity.value = kindCapacity.hall
  error.value = ''
  dialog.value = 'table'
}
/** 选择要创建的桌台类型。 */
function chooseKind(kind: 'hall' | 'room' | 'pack') {
  tableKind.value = kind
  tableCapacity.value = kindCapacity[kind]
}
/** 解析并校验桌台人数容量。 */
function parseCapacity(value: string) {
  if (!/^\d+$/.test(value.trim())) return null
  const count = Number(value)
  return count >= 1 && count <= 65535 ? count : null
}
/** 保存就餐区域。 */
async function saveArea() {
  if (!canManage.value || !areaCode.value.trim() || !areaName.value.trim()) return
  saving.value = true
  error.value = ''
  try {
    await desktop.createDiningArea({ code: areaCode.value.trim(), name: areaName.value.trim() })
    dialog.value = null
    notice.value = '区域已保存。'
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
/** 保存桌台。 */
async function saveTable() {
  const capacity = parseCapacity(tableCapacity.value)
  if (!canManage.value || capacity === null) {
    error.value = '请选择桌台类型，并填写容纳人数。'
    return
  }
  saving.value = true
  error.value = ''
  try {
    const created = await desktop.createDiningTable({ kind: tableKind.value, capacity })
    dialog.value = null
    notice.value = `已创建 ${created.name}，并生成了对应桌码。`
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
/** 下载或保存桌码图片。 */
async function download(table: DiningTableDTO) {
  const href = codes.value[table.id]
  if (!href || qrSave.value) return
  const name = table.name || table.code
  qrSave.value = { name, percent: 0, label: '正在准备桌码' }
  error.value = ''
  try {
    const saved = await desktop.saveTableQR(`${name}-桌码.png`, href)
    if (!saved) {
      qrSave.value = null
      return
    }
    qrSave.value = { name, percent: 100, label: '保存完成' }
    await new Promise((resolve) => window.setTimeout(resolve, 360))
    notice.value = `${name} 的桌码已保存成功，文件在 ${saved}`
    qrSave.value = null
  } catch (cause) {
    qrSave.value = null
    error.value = messageOf(cause)
  }
}

onMounted(() => {
  void load()
  stopQRProgress = Events.On(TableQrSaveProgress, (ev) => {
    const progress = ev.data as { percent?: number; label?: string }
    if (!qrSave.value || typeof progress?.percent !== 'number') return
    qrSave.value = { ...qrSave.value, percent: progress.percent, label: progress.label || qrSave.value.label }
  })
})
onUnmounted(() => stopQRProgress?.())
</script>

<template>
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-nowrap items-center justify-between gap-3">
      <h1 class="m-0 text-xl font-semibold tracking-tight">桌台</h1>
      <div class="flex shrink-0 items-center gap-2">
        <Button variant="outline" :disabled="loading || saving" @click="load"><RefreshCw :size="16" :class="{'animate-spin motion-reduce:animate-none': loading}" />刷新</Button>
        <Button v-if="canManage" variant="outline" :disabled="saving" @click="openArea"><Plus :size="16" />新建区域</Button>
        <Button v-if="canManage" :disabled="saving" @click="openTable"><Plus :size="16" />新建桌台</Button>
      </div>
    </header>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <p v-if="!canManage" class="m-0 text-sm text-fg-muted">当前账号可以查看桌台和桌码。新建区域或桌台需要桌台维护权限。</p>
    <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>桌台</TableHead>
            <TableHead>区域</TableHead>
            <TableHead>人数</TableHead>
            <TableHead>状态</TableHead>
            <TableHead>桌码</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="table in tables" :key="table.id">
            <TableCell>
              <div class="flex items-center gap-2.5">
                <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-primary"><Armchair :size="16" /></span>
                <div>
                  <strong class="block text-sm text-fg">{{ table.name }}</strong>
                  <small class="text-xs text-fg-muted">{{ table.code }}</small>
                </div>
              </div>
            </TableCell>
            <TableCell><Badge variant="secondary">{{ areaNameOf(table.areaId) }}</Badge></TableCell>
            <TableCell>{{ table.capacity }} 人</TableCell>
            <TableCell>
              <DsStatusTag :tone="table.status === 1 ? 'success' : 'neutral'">{{ table.status === 1 ? '使用中' : '已停用' }}</DsStatusTag>
            </TableCell>
            <TableCell>
              <div v-if="codes[table.id]" class="flex items-center gap-3">
                <img :src="codes[table.id]" :alt="`${table.code} 桌码`" class="h-14 w-14 rounded-ds-sm border border-border bg-white object-contain" />
                <Button variant="outline" size="sm" :disabled="Boolean(qrSave)" @click="download(table)">{{ qrSave?.name === (table.name || table.code) ? '保存中' : '下载' }}</Button>
              </div>
              <span v-else class="text-xs text-fg-muted">尚未生成</span>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !tables.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入桌台…</div>
      <div v-else-if="!tables.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><QrCode :size="18" />还没有桌台。选择大厅、包厢或打包后，系统会按顺序生成名称和桌码。</div>
    </div>
    <Dialog :open="Boolean(qrSave)" @update:open="() => {}">
      <DialogContent class="sm:max-w-sm [&>button]:hidden">
        <DialogHeader>
          <DialogTitle>保存桌码 · {{ qrSave?.name }}</DialogTitle>
          <DialogDescription>{{ qrSave?.label }}</DialogDescription>
        </DialogHeader>
        <div class="h-2 overflow-hidden rounded-full bg-surface-secondary" role="progressbar" :aria-valuenow="qrSave?.percent" aria-valuemin="0" aria-valuemax="100">
          <div class="h-full bg-primary transition-[width]" :style="{ width: `${qrSave?.percent ?? 0}%` }" />
        </div>
        <strong class="text-sm tabular-nums text-fg">{{ qrSave?.percent }}%</strong>
      </DialogContent>
    </Dialog>
    <Dialog :open="Boolean(dialog)" @update:open="(v: boolean) => { if (!v) dialog = null }">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="dialog === 'area' ? saveArea() : saveTable()">
          <DialogHeader>
            <DialogTitle>{{ dialog === 'area' ? '新建区域' : '新建桌台' }}</DialogTitle>
            <DialogDescription v-if="dialog !== 'area'">选择类型后，名称和编码自动生成，例如大厅-1、包厢1、打包-1。</DialogDescription>
          </DialogHeader>
          <template v-if="dialog === 'area'">
            <div class="grid gap-2">
              <Label>编码</Label>
              <Input v-model="areaCode" maxlength="64" required placeholder="例如 hall" />
            </div>
            <div class="grid gap-2">
              <Label>名称</Label>
              <Input v-model="areaName" maxlength="128" required placeholder="例如 大厅" />
            </div>
          </template>
          <template v-else>
            <div class="flex gap-2">
              <Button type="button" class="flex-1" :variant="tableKind === 'hall' ? 'default' : 'outline'" @click="chooseKind('hall')">大厅</Button>
              <Button type="button" class="flex-1" :variant="tableKind === 'room' ? 'default' : 'outline'" @click="chooseKind('room')">包厢</Button>
              <Button type="button" class="flex-1" :variant="tableKind === 'pack' ? 'default' : 'outline'" @click="chooseKind('pack')">打包</Button>
            </div>
            <div class="grid gap-2">
              <Label>容纳人数</Label>
              <Input v-model="tableCapacity" inputmode="numeric" required />
            </div>
          </template>
          <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter>
            <Button type="button" variant="outline" @click="dialog = null">取消</Button>
            <Button type="submit" :disabled="saving">保存</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </section>
</template>

