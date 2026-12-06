<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { DsButton, DsDataTable, DsStatusTag } from '@/design-system/components'
import type { DsTableColumn } from '@/design-system/components'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { AlertTriangle, Armchair, ArrowDown, ArrowUp, LoaderCircle, Pencil, Plus, QrCode, RefreshCw } from '@lucide/vue'
import { Events } from '@wailsio/runtime'
import { TableQrSaveProgress } from '../../bindings/events'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import type { DiningAreaDTO, DiningTableDTO } from '../types/desktop'

defineProps<{ permissions: string[]; storeName?: string }>()

const areas = ref<DiningAreaDTO[]>([])
const tables = ref<DiningTableDTO[]>([])
const codes = ref<Record<string, string>>({})
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const areaFilter = ref('all')
const qrSave = ref<{ name: string; percent: number; label: string } | null>(null)
let stopQRProgress: (() => void) | null = null
const dialog = ref<'area' | 'table' | null>(null)
const editingArea = ref<DiningAreaDTO | null>(null)
const editingTable = ref<DiningTableDTO | null>(null)
const areaCode = ref('')
const areaName = ref('')
const tableAreaId = ref('')
const tableCode = ref('')
const tableName = ref('')
const tableCapacity = ref('4')

const { hasPermission } = usePermission()
const canManage = computed(() => hasPermission('dining.manage'))
const sortedAreas = computed(() => [...areas.value].sort((left, right) => left.sortOrder - right.sortOrder || left.id.localeCompare(right.id)))
const activeAreas = computed(() => sortedAreas.value.filter((area) => area.status === 1))
const visibleTables = computed(() => tables.value.filter((table) => areaFilter.value === 'all' || table.areaId === areaFilter.value))
const columns: DsTableColumn[] = [
  { key: 'code', label: '桌号' },
  { key: 'name', label: '名称' },
  { key: 'capacity', label: '容纳人数' },
  { key: 'area', label: '区域' },
  { key: 'floor', label: '楼面状态' },
  { key: 'status', label: '启用状态' },
  { key: 'actions', label: '操作', class: 'w-[180px]' },
  { key: 'qr', label: '桌码' },
]
const areaOptions = computed(() => {
  const current = editingTable.value ? areas.value.find((area) => area.id === editingTable.value?.areaId) : undefined
  const options = activeAreas.value.slice()
  if (current && !options.some((area) => area.id === current.id)) options.push(current)
  return options
})

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
/** 返回就餐区域的显示名称。 */
function areaNameOf(id: string) {
  return areas.value.find((area) => area.id === id)?.name || '未分区'
}
/** 返回楼面状态对应的中文标签。桌台本身仍启用时，停用区域单独标出。 */
function floorLabel(table: DiningTableDTO) {
  if (table.floorStatus === 'disabled' && table.status === 1) return '区域已停用'
  return { idle: '空闲', opened: '已开台', dining: '用餐中', checkout: '待结账', disabled: '已停用' }[table.floorStatus] || table.floorStatus
}
/** 返回楼面状态标签的颜色。 */
function floorTone(status: string) {
  if (status === 'idle') return 'success'
  if (status === 'opened') return 'info'
  if (status === 'dining') return 'warning'
  if (status === 'checkout') return 'danger'
  return 'neutral'
}
const codeTokens = ref<Record<string, string>>({})
/** 拉取或刷新桌台的小程序码展示：码图由后端调微信服务端接口生成，token 未变的桌台不重复请求。 */
async function paintCodes(items: DiningTableDTO[]) {
  const next: Record<string, string> = { ...codes.value }
  const nextTokens: Record<string, string> = {}
  let firstError: unknown = null
  let succeeded = 0
  await Promise.all(items.map(async (table) => {
    if (!table.qrToken) return
    nextTokens[table.id] = table.qrToken
    if (codeTokens.value[table.id] === table.qrToken && next[table.id]) {
      succeeded++
      return
    }
    try {
      const code = await desktop.getTableMiniCode(table.id)
      next[table.id] = `data:${code.contentType};base64,${code.imageBase64}`
      succeeded++
    } catch (cause) {
      // 单张失败不阻断列表：该桌台回退为「尚未生成」展示。
      delete next[table.id]
      if (firstError === null) firstError = cause
    }
  }))
  codes.value = next
  codeTokens.value = nextTokens
  if (firstError !== null && succeeded === 0 && items.some((table) => table.qrToken)) {
    error.value = `桌码生成失败：${messageOf(firstError)}`
  }
}
/** 把小程序码图片转成 PNG 数据地址（保存桥接只接受 PNG）。 */
async function toPngDataURL(src: string) {
  if (src.startsWith('data:image/png')) return src
  const image = new Image()
  await new Promise<void>((resolve, reject) => {
    image.onload = () => resolve()
    image.onerror = () => reject(new Error('桌码图片无法读取'))
    image.src = src
  })
  const canvas = document.createElement('canvas')
  canvas.width = image.naturalWidth
  canvas.height = image.naturalHeight
  const context = canvas.getContext('2d')
  if (!context) throw new Error('桌码图片无法处理')
  context.fillStyle = '#ffffff'
  context.fillRect(0, 0, canvas.width, canvas.height)
  context.drawImage(image, 0, 0)
  return canvas.toDataURL('image/png')
}
/** 加载区域和桌台。 */
async function load() {
  loading.value = true
  error.value = ''
  try {
    const [areaPage, tablePage] = await Promise.all([desktop.listDiningAreas(), desktop.listDiningTables()])
    areas.value = areaPage.items ?? []
    tables.value = tablePage.items ?? []
    if (areaFilter.value !== 'all' && !areas.value.some((area) => area.id === areaFilter.value)) areaFilter.value = 'all'
    await paintCodes(tables.value)
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}
/** 解析并校验桌台容纳人数。 */
function parseCapacity(value: string) {
  if (!/^\d+$/.test(value.trim())) return null
  const count = Number(value)
  return count >= 1 && count <= 65535 ? count : null
}
/** 打开新建或编辑就餐区域。 */
function openArea(area?: DiningAreaDTO) {
  editingArea.value = area ?? null
  areaCode.value = area?.code ?? ''
  areaName.value = area?.name ?? ''
  error.value = ''
  dialog.value = 'area'
}
/** 打开新建或编辑桌台。 */
function openTable(table?: DiningTableDTO) {
  editingTable.value = table ?? null
  tableAreaId.value = table?.areaId || activeAreas.value[0]?.id || ''
  tableCode.value = table?.code ?? ''
  tableName.value = table?.name ?? ''
  tableCapacity.value = table ? String(table.capacity) : '4'
  error.value = ''
  dialog.value = 'table'
}
/** 判断区域内是否还有已开台桌台。 */
function areaHasOpenTable(areaId: string) {
  return tables.value.some((table) => table.areaId === areaId && table.occupied)
}
/** 保存就餐区域。 */
async function saveArea() {
  const code = areaCode.value.trim()
  const name = areaName.value.trim()
  if (!canManage.value || !code || !name) return
  saving.value = true
  error.value = ''
  try {
    const sortOrder = editingArea.value?.sortOrder ?? (sortedAreas.value.at(-1)?.sortOrder ?? 0) + 1
    if (editingArea.value) {
      await desktop.updateDiningArea(editingArea.value.id, { code, name, sortOrder })
      notice.value = '区域已更新。'
    } else {
      await desktop.createDiningArea({ code, name, sortOrder })
      notice.value = '区域已创建。'
    }
    dialog.value = null
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
/** 按当前显示顺序上移或下移区域。 */
async function moveArea(area: DiningAreaDTO, direction: -1 | 1) {
  if (!canManage.value || saving.value) return
  const ids = sortedAreas.value.map((item) => item.id)
  const index = ids.indexOf(area.id)
  const target = index + direction
  if (index < 0 || target < 0 || target >= ids.length) return
  const next = ids.slice()
  const [moved] = next.splice(index, 1)
  next.splice(target, 0, moved)
  saving.value = true
  error.value = ''
  try {
    const page = await desktop.reorderDiningAreas({ areaIds: next })
    areas.value = page.items ?? []
    notice.value = '区域顺序已更新。'
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
/** 启用或停用就餐区域。停用前要求区域内没有开台。 */
async function toggleArea(area: DiningAreaDTO) {
  if (!canManage.value || saving.value) return
  const next = area.status === 1 ? 2 : 1
  if (next === 2 && areaHasOpenTable(area.id)) {
    error.value = '区域内仍有已开台桌台，不能停用。'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await desktop.setDiningAreaStatus(area.id, next)
    notice.value = next === 1 ? '区域已启用。' : '区域已停用。'
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
/** 保存桌台的桌号、名称、容纳人数和所属区域。 */
async function saveTable() {
  const capacity = parseCapacity(tableCapacity.value)
  const code = tableCode.value.trim()
  const name = tableName.value.trim()
  if (!canManage.value || !tableAreaId.value || !code || !name || capacity === null) {
    error.value = '请选择区域，并填写桌号、名称和容纳人数。'
    return
  }
  saving.value = true
  error.value = ''
  try {
    const sortOrder = editingTable.value?.sortOrder ?? tables.value.filter((table) => table.areaId === tableAreaId.value).length + 1
    const input = { areaId: tableAreaId.value, code, name, capacity, sortOrder }
    if (editingTable.value) {
      await desktop.updateDiningTable(editingTable.value.id, input)
      notice.value = '桌台已更新。'
    } else {
      await desktop.createDiningTable(input)
      notice.value = `已创建 ${name}。`
    }
    dialog.value = null
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
/** 启用或停用桌台。已开台时不能停用。 */
async function toggleTable(table: DiningTableDTO) {
  if (!canManage.value || saving.value) return
  const next = table.status === 1 ? 2 : 1
  if (next === 2 && table.occupied) {
    error.value = '桌台仍在开台，不能停用。'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await desktop.setDiningTableStatus(table.id, next)
    notice.value = next === 1 ? '桌台已启用。' : '桌台已停用。'
    await load()
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
/** 下载或保存已有桌码图片。 */
async function download(table: DiningTableDTO) {
  const href = codes.value[table.id]
  if (!href || qrSave.value) return
  const name = table.name || table.code
  qrSave.value = { name, percent: 0, label: '正在准备桌码' }
  error.value = ''
  try {
    const saved = await desktop.saveTableQR(`${name}-桌码.png`, await toPngDataURL(href))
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
    <div class="flex flex-nowrap items-center justify-end gap-2">
      <DsButton variant="secondary" :disabled="loading || saving" @click="load"><RefreshCw :size="16" :class="{'animate-spin motion-reduce:animate-none': loading}" />刷新</DsButton>
      <DsButton v-if="canManage" variant="secondary" :disabled="saving" @click="openArea()"><Plus :size="16" />新建区域</DsButton>
      <DsButton v-if="canManage" :disabled="saving || !activeAreas.length" @click="openTable()"><Plus :size="16" />新建桌台</DsButton>
    </div>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <Alert v-if="error && !dialog" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <p v-if="!canManage" class="m-0 text-sm text-fg-muted">当前账号可以查看区域和桌台。新建、编辑、排序和停用需要桌台维护权限。</p>

    <div class="grid items-start gap-5 xl:grid-cols-[320px_minmax(0,1fr)]">
      <section class="rounded-ds-lg border border-border bg-surface shadow-card">
        <header class="flex items-center justify-between border-b border-border px-4 py-3">
          <h2 class="m-0 text-sm font-semibold text-fg">区域</h2>
          <span class="text-xs text-fg-muted">{{ sortedAreas.length }} 个</span>
        </header>
        <div v-if="loading && !sortedAreas.length" class="flex items-center justify-center gap-2 px-4 py-10 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入区域…</div>
        <p v-else-if="!sortedAreas.length" class="m-0 px-4 py-10 text-center text-sm text-fg-muted">还没有区域。先新建大厅、包厢或其他区域。</p>
        <ul v-else class="m-0 list-none divide-y divide-border p-0">
          <li v-for="(area, index) in sortedAreas" :key="area.id" class="flex items-center gap-2 px-3 py-3">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <strong class="truncate text-sm text-fg">{{ area.name }}</strong>
                <DsStatusTag :tone="area.status === 1 ? 'success' : 'neutral'">{{ area.status === 1 ? '使用中' : '已停用' }}</DsStatusTag>
              </div>
              <small class="text-xs text-fg-muted">{{ area.code }}</small>
            </div>
            <div v-if="canManage" class="flex shrink-0 items-center gap-1">
              <DsButton variant="ghost" class="h-8 w-8 p-0" :disabled="saving || index === 0" title="上移" @click="moveArea(area, -1)"><ArrowUp :size="14" /></DsButton>
              <DsButton variant="ghost" class="h-8 w-8 p-0" :disabled="saving || index === sortedAreas.length - 1" title="下移" @click="moveArea(area, 1)"><ArrowDown :size="14" /></DsButton>
              <DsButton variant="ghost" class="h-8 w-8 p-0" :disabled="saving" title="编辑" @click="openArea(area)"><Pencil :size="14" /></DsButton>
              <DsButton variant="secondary" class="h-8 px-2 text-xs" :disabled="saving" @click="toggleArea(area)">{{ area.status === 1 ? '停用' : '启用' }}</DsButton>
            </div>
          </li>
        </ul>
      </section>

      <section class="min-w-0">
        <div class="mb-3 flex gap-2 overflow-auto pb-1">
          <DsButton :variant="areaFilter === 'all' ? 'primary' : 'secondary'" @click="areaFilter = 'all'">全部桌台</DsButton>
          <DsButton v-for="area in sortedAreas" :key="area.id" :variant="areaFilter === area.id ? 'primary' : 'secondary'" @click="areaFilter = area.id">{{ area.name }}</DsButton>
        </div>
        <DsDataTable :columns="columns" :rows="visibleTables" :loading="loading" row-key="id" empty-title="还没有桌台" empty-description="选择区域后填写桌号、名称和容纳人数。">
          <template #cell-code="{ row }">
            <span class="inline-flex items-center gap-2 font-medium text-fg"><Armchair :size="14" class="text-primary" />{{ row.code }}</span>
          </template>
          <template #cell-capacity="{ row }">{{ row.capacity }} 人</template>
          <template #cell-area="{ row }">{{ areaNameOf(row.areaId) }}</template>
          <template #cell-floor="{ row }">
            <DsStatusTag :tone="floorTone(row.floorStatus)">{{ floorLabel(row) }}</DsStatusTag>
          </template>
          <template #cell-status="{ row }">
            <DsStatusTag :tone="row.status === 1 ? 'success' : 'neutral'">{{ row.status === 1 ? '使用中' : '已停用' }}</DsStatusTag>
          </template>
          <template #cell-actions="{ row }">
            <div v-if="canManage" class="flex items-center gap-1">
              <DsButton variant="ghost" class="h-8 px-2 text-xs" :disabled="saving" @click="openTable(row)">编辑</DsButton>
              <DsButton variant="secondary" class="h-8 px-2 text-xs" :disabled="saving" @click="toggleTable(row)">{{ row.status === 1 ? '停用' : '启用' }}</DsButton>
            </div>
            <span v-else class="text-xs text-fg-muted">只读</span>
          </template>
          <template #cell-qr="{ row }">
            <div v-if="codes[row.id]" class="flex items-center gap-2">
              <img :src="codes[row.id]" :alt="`${row.code} 桌码`" class="h-12 w-12 rounded-ds-sm border border-border bg-white object-contain" />
              <DsButton variant="secondary" class="h-8 px-2 text-xs" :disabled="Boolean(qrSave)" @click="download(row)">下载</DsButton>
            </div>
            <span v-else class="inline-flex items-center gap-1 text-xs text-fg-muted"><QrCode :size="14" />尚未生成</span>
          </template>
        </DsDataTable>
      </section>
    </div>

    <Dialog :open="Boolean(qrSave)" @update:open="() => {}">
      <DialogContent class="ds-root sm:max-w-sm [&>button]:hidden">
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

    <Dialog :open="Boolean(dialog)" @update:open="(open: boolean) => { if (!open) dialog = null }">
      <DialogContent class="ds-root sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="dialog === 'area' ? saveArea() : saveTable()">
          <DialogHeader>
            <DialogTitle>{{ dialog === 'area' ? (editingArea ? '编辑区域' : '新建区域') : (editingTable ? '编辑桌台' : '新建桌台') }}</DialogTitle>
            <DialogDescription v-if="dialog === 'table'">填写桌号、名称和容纳人数。开台时再记录当次就餐人数。</DialogDescription>
            <DialogDescription v-else>编码在门店内唯一，名称用于收银台楼面分组。</DialogDescription>
          </DialogHeader>
          <template v-if="dialog === 'area'">
            <div class="grid gap-2">
              <Label for="area-code">编码</Label>
              <Input id="area-code" v-model="areaCode" maxlength="64" required placeholder="例如 hall" />
            </div>
            <div class="grid gap-2">
              <Label for="area-name">名称</Label>
              <Input id="area-name" v-model="areaName" maxlength="128" required placeholder="例如 大厅" />
            </div>
          </template>
          <template v-else>
            <div class="grid gap-2">
              <Label>所属区域</Label>
              <Select v-model="tableAreaId">
                <SelectTrigger><SelectValue placeholder="选择区域" /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="area in areaOptions" :key="area.id" :value="area.id">{{ area.name }}{{ area.status === 1 ? '' : ' · 已停用' }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2">
              <Label for="table-code">桌号</Label>
              <Input id="table-code" v-model="tableCode" maxlength="64" required placeholder="例如 A01" />
            </div>
            <div class="grid gap-2">
              <Label for="table-name">名称</Label>
              <Input id="table-name" v-model="tableName" maxlength="128" required placeholder="例如 靠窗一桌" />
            </div>
            <div class="grid gap-2">
              <Label for="table-capacity">容纳人数</Label>
              <Input id="table-capacity" v-model="tableCapacity" inputmode="numeric" required />
            </div>
          </template>
          <Alert v-if="error && dialog" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter>
            <DsButton type="button" variant="secondary" @click="dialog = null">取消</DsButton>
            <DsButton type="submit" :disabled="saving">保存</DsButton>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </section>
</template>
