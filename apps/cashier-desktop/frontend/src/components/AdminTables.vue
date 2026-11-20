<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { AlertTriangle, Armchair, LoaderCircle, Plus, QrCode, RefreshCw } from 'lucide-vue-next'
import QRCode from 'qrcode'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { desktop } from '../api/desktop'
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

const canManage = computed(() => props.permissions.includes('dining.manage'))

function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
function areaOf(id: string) {
  return areas.value.find((area) => area.id === id)
}
function areaNameOf(id: string) {
  return areaOf(id)?.name || '未分区'
}
function areaKind(id: string) {
  const area = areaOf(id)
  const code = (area?.code || '').toLowerCase()
  const name = area?.name || ''
  if (code === 'hall' || name === '大厅') return 'hall'
  if (code === 'room' || name === '包厢' || name === '包间') return 'room'
  if (code === 'pack' || name === '打包') return 'pack'
  return ''
}
function payload(token: string) {
  return `nova-pos:table:${token}`
}
async function paintCodes(items: DiningTableDTO[]) {
  const next: Record<string, string> = {}
  await Promise.all(items.map(async (table) => {
    if (!table.qrToken) return
    next[table.id] = await QRCode.toDataURL(payload(table.qrToken), { margin: 1, width: 180 })
  }))
  codes.value = next
}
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
function openArea() {
  areaCode.value = ''
  areaName.value = ''
  error.value = ''
  dialog.value = 'area'
}
function openTable() {
  tableKind.value = 'hall'
  tableCapacity.value = kindCapacity.hall
  error.value = ''
  dialog.value = 'table'
}
function chooseKind(kind: 'hall' | 'room' | 'pack') {
  tableKind.value = kind
  tableCapacity.value = kindCapacity[kind]
}
function parseCapacity(value: string) {
  if (!/^\d+$/.test(value.trim())) return null
  const count = Number(value)
  return count >= 1 && count <= 65535 ? count : null
}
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
  stopQRProgress = EventsOn('table-qr-save-progress', (progress: { percent?: number; label?: string }) => {
    if (!qrSave.value || typeof progress?.percent !== 'number') return
    qrSave.value = { ...qrSave.value, percent: progress.percent, label: progress.label || qrSave.value.label }
  })
})
onUnmounted(() => stopQRProgress?.())
</script>

<template>
  <section class="admin-page">
    <header class="admin-heading">
      <div>
        <div class="eyebrow">{{ storeName || '当前门店' }}</div>
        <h1>桌台</h1>
        <p>这里维护区域和桌台。每张桌对应一张桌码，扫码菜单和收银台用的是同一套已发布菜单。</p>
      </div>
      <div class="row-actions">
        <button class="admin-secondary" :disabled="loading || saving" @click="load"><RefreshCw :size="16" />刷新</button>
        <button v-if="canManage" class="admin-secondary" :disabled="saving" @click="openArea"><Plus :size="16" />新建区域</button>
        <button v-if="canManage" class="admin-primary" :disabled="saving" @click="openTable"><Plus :size="16" />新建桌台</button>
      </div>
    </header>

    <div v-if="notice" class="admin-notice">{{ notice }}</div>
    <div v-if="error" class="error-box"><AlertTriangle :size="17" />{{ error }}</div>
    <p v-if="!canManage" class="muted">当前账号可以查看桌台和桌码。新建区域或桌台需要桌台维护权限。</p>

    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>桌台</th><th>区域</th><th>人数</th><th>状态</th><th>桌码</th></tr></thead>
        <tbody>
          <tr v-for="table in tables" :key="table.id">
            <td>
              <div class="user-cell">
                <span><Armchair :size="16" /></span>
                <div><strong>{{ table.name }}</strong><small>{{ table.code }}</small></div>
              </div>
            </td>
            <td><span class="kind-chip" :class="areaKind(table.areaId)">{{ areaNameOf(table.areaId) }}</span></td>
            <td>{{ table.capacity }} 人</td>
            <td><span class="status-pill" :class="{ off: table.status !== 1 }">{{ table.status === 1 ? '使用中' : '已停用' }}</span></td>
            <td>
              <div v-if="codes[table.id]" class="table-qr">
                <img :src="codes[table.id]" :alt="`${table.code} 桌码`" />
                <button :disabled="Boolean(qrSave)" @click="download(table)">{{ qrSave?.name === (table.name || table.code) ? '保存中' : '下载' }}</button>
              </div>
              <span v-else class="muted">尚未生成</span>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="loading && !tables.length" class="admin-empty"><LoaderCircle class="spin" />正在载入桌台…</div>
      <div v-else-if="!tables.length" class="admin-empty"><QrCode :size="18" />还没有桌台。选择大厅、包厢或打包后，系统会按顺序生成名称和桌码。</div>
    </div>

    <div v-if="qrSave" class="modal-backdrop">
      <div class="modal qr-save-modal">
        <div class="eyebrow">保存桌码</div>
        <h2>{{ qrSave.name }}</h2>
        <p class="muted">{{ qrSave.label }}</p>
        <div class="qr-progress" role="progressbar" :aria-valuenow="qrSave.percent" aria-valuemin="0" aria-valuemax="100">
          <span :style="{ width: `${qrSave.percent}%` }"></span>
        </div>
        <strong>{{ qrSave.percent }}%</strong>
      </div>
    </div>

    <div v-if="dialog" class="modal-backdrop">
      <form class="modal" @submit.prevent="dialog === 'area' ? saveArea() : saveTable()">
        <button class="modal-close" type="button" @click="dialog = null">×</button>
        <div class="eyebrow">桌台维护</div>
        <h2>{{ dialog === 'area' ? '新建区域' : '新建桌台' }}</h2>
        <template v-if="dialog === 'area'">
          <label>编码<input v-model="areaCode" maxlength="64" required placeholder="例如 hall"></label>
          <label>名称<input v-model="areaName" maxlength="128" required placeholder="例如 大厅"></label>
        </template>
        <template v-else>
          <p class="muted">选择类型后，名称和编码自动生成，例如大厅-1、包厢1、打包-1。</p>
          <div class="mode-switch kinds">
            <button type="button" class="hall" :class="{ active: tableKind === 'hall' }" @click="chooseKind('hall')">大厅</button>
            <button type="button" class="room" :class="{ active: tableKind === 'room' }" @click="chooseKind('room')">包厢</button>
            <button type="button" class="pack" :class="{ active: tableKind === 'pack' }" @click="chooseKind('pack')">打包</button>
          </div>
          <label>容纳人数<input v-model="tableCapacity" inputmode="numeric" required></label>
        </template>
        <div v-if="error" class="error-box"><AlertTriangle :size="17" />{{ error }}</div>
        <div class="modal-actions">
          <button type="button" @click="dialog = null">取消</button>
          <button class="admin-primary" :disabled="saving">保存</button>
        </div>
      </form>
    </div>
  </section>
</template>
