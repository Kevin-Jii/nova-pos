<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { Armchair, Clock3, ShoppingBag, Users, UtensilsCrossed } from '@lucide/vue'
import { useCashierStore } from '../stores/cashier'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { DsButton, DsStatusTag } from '@/design-system/components'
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
  opened: cashier.tables.filter((table) => table.floorStatus === 'opened').length,
  dining: cashier.tables.filter((table) => table.floorStatus === 'dining').length,
  checkout: cashier.tables.filter((table) => table.floorStatus === 'checkout').length,
}))

onMounted(() => { timer = window.setInterval(() => { now.value = Date.now() }, 1000) })
onUnmounted(() => window.clearInterval(timer))

/** 按 ID 查找就餐区域。 */
function areaOf(id: string) {
  return cashier.areas.find((area) => area.id === id)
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
  if (code === 'pack' || name === '打包' || name === '外带') return 'pack'
  return ''
}
/** 返回状态对应的中文标签。 */
function statusLabel(status: string) {
  return { idle: '空闲', opened: '已开台', dining: '用餐中', checkout: '待结账', disabled: '已停用' }[status] || status
}
/** 返回就餐服务方式的中文标签。 */
function modeLabel(mode?: string) {
  return mode === 'takeaway' ? '外带' : '堂食'
}
/** 计算桌台已开台时长。 */
function elapsed(openedAt?: string) {
  const start = Date.parse(openedAt || '')
  if (!Number.isFinite(start)) return '00:00'
  const seconds = Math.max(0, Math.floor((now.value - start) / 1000))
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const rest = seconds % 60
  /** 把数字补齐为固定位数。 */
  const pad = (value: number) => String(value).padStart(2, '0')
  return hours > 0 ? `${pad(hours)}:${pad(minutes)}:${pad(rest)}` : `${pad(minutes)}:${pad(rest)}`
}
/** 把以分为单位的金额格式化为展示文本。 */
function money(cents?: number) {
  return `¥${((cents ?? 0) / 100).toFixed(2)}`
}
/** 解析并校验就餐人数。 */
function parseGuests(value: string) {
  if (!/^\d+$/.test(value.trim())) return null
  const count = Number(value)
  return count >= 1 && count <= 65535 ? count : null
}
/** 打开桌台开台确认。 */
function askOpen(table: DiningTableDTO) {
  if (table.floorStatus !== 'idle' || !cashier.canOpenTable) return
  openTarget.value = table
  serviceMode.value = 'dine_in'
  guests.value = '2'
  note.value = ''
  formError.value = ''
}
/** 提交桌台开台。 */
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
/** 判断开台会话是否还有未完成订单。 */
function hasActiveOrder(table: DiningTableDTO) {
  const session = table.openSession
  return Boolean(session && (session.cookingOrderCount || session.readyOrderCount))
}
/** 提交桌台关台。活动订单存在时不允许关台。 */
async function submitClose(table: DiningTableDTO) {
  if (!table.openSession || hasActiveOrder(table)) return
  await cashier.closeTable(table.openSession.id)
}
/** 进入指定桌台点单。 */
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
  <main class="flex min-h-0 flex-1 flex-col overflow-auto bg-background p-6 text-fg">
    <div class="flex flex-wrap items-center justify-end gap-2">
      <span class="text-sm text-fg-secondary">空闲 {{ stats.idle }}</span>
      <span class="text-sm text-fg-secondary">已开台 {{ stats.opened }}</span>
      <span class="text-sm text-fg-secondary">用餐中 {{ stats.dining }}</span>
      <span class="text-sm text-fg-secondary">待结账 {{ stats.checkout }}</span>
      <DsButton v-if="!cashier.shift" variant="secondary" class="border-warning/40 bg-warning-subtle text-warning" @click="emit('shift')">开班</DsButton>
      <DsStatusTag v-else tone="success">班次 {{ cashier.shift.shiftNo }}</DsStatusTag>
    </div>

    <div class="mt-5 flex gap-2 overflow-auto pb-1">
      <DsButton :variant="areaId === 'all' ? 'primary' : 'secondary'" @click="areaId = 'all'">全部</DsButton>
      <DsButton v-for="area in activeAreas" :key="area.id" :variant="areaId === area.id ? 'primary' : 'secondary'" @click="areaId = area.id">{{ area.name }}</DsButton>
    </div>

    <div v-if="visibleTables.length" class="mt-5 grid grid-cols-[repeat(auto-fill,minmax(220px,1fr))] gap-3">
      <article
        v-for="table in visibleTables"
        :key="table.id"
        class="rounded-ds-lg border bg-surface p-4 shadow-card transition-colors"
        :class="table.floorStatus === 'disabled'
          ? 'cursor-not-allowed border-border opacity-50'
          : table.floorStatus === 'opened' || table.floorStatus === 'busy'
            ? 'cursor-pointer border-primary/40 bg-primary-subtle/40 hover:border-primary'
            : 'cursor-pointer border-border hover:border-primary'"
        @click="enterTable(table)"
      >
        <header class="flex items-center justify-between gap-2">
          <strong class="text-base text-fg">{{ table.code }}</strong>
          <DsStatusTag :tone="table.floorStatus === 'disabled' ? 'neutral' : (table.openSession ? 'info' : 'success')">{{ statusLabel(table.floorStatus) }}</DsStatusTag>
        </header>
        <h2 v-if="table.name !== table.code" class="mt-2 m-0 text-sm font-medium text-fg">{{ table.name }}</h2>
        <p class="m-0 mt-1 text-xs text-fg-muted">{{ areaNameOf(table.areaId) }} · {{ table.capacity }} 人</p>
        <div v-if="table.openSession" class="mt-3 flex flex-wrap items-center gap-2 text-xs text-fg-secondary">
          <span class="inline-flex items-center gap-1">
            <component :is="table.openSession.serviceMode === 'takeaway' ? ShoppingBag : UtensilsCrossed" :size="14" />{{ modeLabel(table.openSession.serviceMode) }}
          </span>
          <span class="inline-flex items-center gap-1"><Users :size="14" />{{ table.openSession.guestCount }} 人</span>
          <b class="inline-flex items-center gap-1 font-medium"><Clock3 :size="14" />{{ elapsed(table.openSession.openedAt) }}</b>
        </div>
        <p v-else class="m-0 mt-3 text-xs text-fg-muted">点击开台，开台后开始计时</p>
        <p v-if="table.openSession" class="m-0 mt-1 text-xs text-fg-muted">点击进入收银台</p>
        <p v-if="table.openSession?.activeOrderTotal" class="m-0 mt-2 text-sm font-semibold tabular-nums text-fg">未结 {{ money(table.openSession.activeOrderTotal) }}</p>
        <div v-if="table.openSession" class="mt-3">
          <DsButton
            variant="secondary"
            :disabled="!cashier.canCloseTable || hasActiveOrder(table)"
            :title="hasActiveOrder(table) ? '活动订单存在时不能关台' : ''"
            @click.stop="submitClose(table)"
          >关台</DsButton>
          <p v-if="hasActiveOrder(table)" class="m-0 mt-2 text-xs text-warning">活动订单存在时不能关台</p>
        </div>
      </article>
    </div>
    <div v-else class="mt-16 flex flex-col items-center gap-2 text-center text-fg-muted">
      <Armchair :size="28" class="text-fg-placeholder" />
      <strong class="text-fg">还没有桌台</strong>
      <span class="text-sm">请到后台的桌台里新建区域和桌台。每张桌会带上一张桌码。</span>
    </div>

    <Dialog :open="Boolean(openTarget)" @update:open="(v: boolean) => { if (!v) openTarget = null }">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="submitOpen">
          <DialogHeader>
            <DialogTitle>开台 · {{ openTarget?.code }} {{ openTarget?.name }}</DialogTitle>
            <DialogDescription>选择堂食或外带。确认后开始计算用餐时间，然后再去点单。</DialogDescription>
          </DialogHeader>
          <div class="flex gap-2">
            <DsButton type="button" class="flex-1" :variant="serviceMode === 'dine_in' ? 'primary' : 'secondary'" @click="serviceMode = 'dine_in'">
              <UtensilsCrossed :size="16" />堂食
            </DsButton>
            <DsButton type="button" class="flex-1" :variant="serviceMode === 'takeaway' ? 'primary' : 'secondary'" @click="serviceMode = 'takeaway'">
              <ShoppingBag :size="16" />外带
            </DsButton>
          </div>
          <div class="grid gap-2">
            <Label for="floor-guests">就餐人数</Label>
            <Input id="floor-guests" v-model="guests" inputmode="numeric" required />
          </div>
          <div class="grid gap-2">
            <Label for="floor-note">备注</Label>
            <Input id="floor-note" v-model="note" maxlength="500" placeholder="可选" />
          </div>
          <Alert v-if="formError" variant="destructive">
            <AlertDescription>{{ formError }}</AlertDescription>
          </Alert>
          <DialogFooter>
            <DsButton type="submit" :disabled="cashier.loading" block>确认开台</DsButton>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </main>
</template>
