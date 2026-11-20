<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { Armchair, Clock3, ShoppingBag, Users, UtensilsCrossed } from 'lucide-vue-next'
import { useCashierStore } from '../stores/cashier'
import type { DiningTableDTO } from '../types/desktop'

const emit = defineEmits<{ shift: [] }>()
const cashier = useCashierStore()
const now = ref(Date.now())
const areaId = ref('all')
const openTarget = ref<DiningTableDTO | null>(null)
const serviceMode = ref<'dine_in' | 'takeaway'>('dine_in')
const guests = ref('2')
const note = ref('')
const formError = ref('')
let timer = 0

const activeAreas = computed(() => cashier.areas.filter((area) => area.status === 1))
const visibleTables = computed(() => cashier.tables.filter((table) => areaId.value === 'all' || table.areaId === areaId.value))
const stats = computed(() => ({
  idle: cashier.tables.filter((table) => table.floorStatus === 'idle').length,
  opened: cashier.tables.filter((table) => table.floorStatus !== 'idle' && table.floorStatus !== 'disabled').length,
}))

onMounted(() => { timer = window.setInterval(() => { now.value = Date.now() }, 1000) })
onUnmounted(() => window.clearInterval(timer))

function areaOf(id: string) {
  return cashier.areas.find((area) => area.id === id)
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
function statusLabel(status: string) {
  return { idle: '空闲', opened: '已开台', dining: '用餐中', checkout: '待结账', disabled: '已停用' }[status] || status
}
function modeLabel(mode?: string) {
  return mode === 'takeaway' ? '打包' : '堂食'
}
function elapsed(openedAt?: string) {
  const start = Date.parse(openedAt || '')
  if (!Number.isFinite(start)) return '00:00'
  const seconds = Math.max(0, Math.floor((now.value - start) / 1000))
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const rest = seconds % 60
  const pad = (value: number) => String(value).padStart(2, '0')
  return hours > 0 ? `${pad(hours)}:${pad(minutes)}:${pad(rest)}` : `${pad(minutes)}:${pad(rest)}`
}
function money(cents?: number) {
  return `¥${((cents ?? 0) / 100).toFixed(2)}`
}
function parseGuests(value: string) {
  if (!/^\d+$/.test(value.trim())) return null
  const count = Number(value)
  return count >= 1 && count <= 65535 ? count : null
}
function askOpen(table: DiningTableDTO) {
  if (table.floorStatus !== 'idle' || !cashier.canOpenTable) return
  openTarget.value = table
  serviceMode.value = 'dine_in'
  guests.value = '2'
  note.value = ''
  formError.value = ''
}
async function submitOpen() {
  if (!openTarget.value) return
  const count = parseGuests(guests.value)
  if (count === null) {
    formError.value = '就餐人数需要是 1 到 65535 的整数。'
    return
  }
  formError.value = ''
  const ok = await cashier.openTable(openTarget.value.id, serviceMode.value, count, note.value)
  if (ok) openTarget.value = null
}
async function submitClose(table: DiningTableDTO) {
  if (!table.openSession) return
  await cashier.closeTable(table.openSession.id)
}
function enterTable(table: DiningTableDTO) {
  if (cashier.loading || table.floorStatus === 'disabled') return
  if (table.floorStatus === 'idle') {
    askOpen(table)
    return
  }
  void cashier.beginOrder(table)
}
</script>

<template>
  <main class="floor">
    <div class="catalog-title">
      <div>
        <div class="eyebrow">点击已开台的桌进入收银台</div>
        <h1>桌台</h1>
      </div>
      <div class="floor-actions">
        <span class="floor-stat">空闲 {{ stats.idle }}</span>
        <span class="floor-stat busy">使用中 {{ stats.opened }}</span>
        <button v-if="!cashier.shift" class="shift-warning" @click="emit('shift')">尚未开班</button>
        <span v-else class="shift-ok">班次 {{ cashier.shift.shiftNo }}</span>
      </div>
    </div>

    <div class="category-tabs">
      <button :class="{ active: areaId === 'all' }" @click="areaId = 'all'">全部</button>
      <button v-for="area in activeAreas" :key="area.id" :class="[areaKind(area.id), { active: areaId === area.id }]" @click="areaId = area.id">{{ area.name }}</button>
    </div>

    <div v-if="visibleTables.length" class="table-grid">
      <article v-for="table in visibleTables" :key="table.id" class="table-card" :class="[table.floorStatus, areaKind(table.areaId), { clickable: table.floorStatus !== 'disabled' }]" @click="enterTable(table)">
        <header>
          <strong>{{ table.code }}</strong>
          <span>{{ statusLabel(table.floorStatus) }}</span>
        </header>
        <h2 v-if="table.name !== table.code">{{ table.name }}</h2>
        <p>{{ areaNameOf(table.areaId) }} · {{ table.capacity }} 人</p>
        <div v-if="table.openSession" class="table-session">
          <span :class="table.openSession.serviceMode"><component :is="table.openSession.serviceMode === 'takeaway' ? ShoppingBag : UtensilsCrossed" :size="14" />{{ modeLabel(table.openSession.serviceMode) }}</span>
          <span><Users :size="14" />{{ table.openSession.guestCount }} 人</span>
          <b><Clock3 :size="14" />{{ elapsed(table.openSession.openedAt) }}</b>
        </div>
        <p v-else class="table-idle">点击开台，开台后开始计时</p>
        <p v-if="table.openSession" class="table-hint">点击进入收银台</p>
        <p v-if="table.openSession?.activeOrderTotal" class="table-due">未结 {{ money(table.openSession.activeOrderTotal) }}</p>
        <div v-if="table.openSession" class="table-buttons">
          <button class="secondary-button" :disabled="!cashier.canCloseTable || Boolean(table.openSession.cookingOrderCount || table.openSession.readyOrderCount)" @click.stop="submitClose(table)">关台</button>
        </div>
      </article>
    </div>
    <div v-else class="catalog-empty"><Armchair :size="28" /><strong>还没有桌台</strong><span>请到后台的桌台里新建区域和桌台。每张桌会带上一张桌码。</span></div>

    <div v-if="openTarget" class="modal-backdrop">
      <form class="modal" @submit.prevent="submitOpen">
        <button class="modal-close" type="button" @click="openTarget = null">×</button>
        <div class="eyebrow">开台</div>
        <h2>{{ openTarget.code }} · {{ openTarget.name }}</h2>
        <p class="muted">选择堂食或打包。确认后开始计算用餐时间，然后再去点单。</p>
        <div class="mode-switch">
          <button type="button" :class="{ active: serviceMode === 'dine_in' }" @click="serviceMode = 'dine_in'"><UtensilsCrossed :size="16" />堂食</button>
          <button type="button" :class="{ active: serviceMode === 'takeaway' }" @click="serviceMode = 'takeaway'"><ShoppingBag :size="16" />打包</button>
        </div>
        <label>人数<input v-model="guests" inputmode="numeric" required></label>
        <label>备注<input v-model="note" maxlength="500" placeholder="可选"></label>
        <div v-if="formError" class="error-box">{{ formError }}</div>
        <button class="primary-button" :disabled="cashier.loading">确认开台</button>
      </form>
    </div>

  </main>
</template>
