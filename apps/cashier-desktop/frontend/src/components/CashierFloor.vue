<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { gsap } from 'gsap'
import { Armchair, ArrowRight, Clock3, History, ShoppingBag, Users, UtensilsCrossed, Zap } from '@lucide/vue'
import { useCashierStore } from '../stores/cashier'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import type { DiningTableDTO } from '../types/desktop'

const emit = defineEmits<{ shift: []; held: [] }>()
const cashier = useCashierStore()
const now = ref(Date.now())
const areaId = ref('all')
const openTarget = ref<DiningTableDTO | null>(null)
const guests = ref('2')
const note = ref('')
const formError = ref('')
let timer = 0

const activeAreas = computed(() => cashier.areas.filter((area) => area.status === 1))
/** 开台服务方式由区域决定：打包区开台即外带，其余区域都是堂食，不再让收银员选择。 */
const openMode = computed<'dine_in' | 'takeaway'>(() => (openTarget.value && areaKind(openTarget.value.areaId) === 'pack' ? 'takeaway' : 'dine_in'))
const visibleTables = computed(() => cashier.tables.filter((table) => areaId.value === 'all' || table.areaId === areaId.value))
const stats = computed(() => ({
  idle: cashier.tables.filter((table) => table.floorStatus === 'idle').length,
  opened: cashier.tables.filter((table) => table.floorStatus === 'opened').length,
  dining: cashier.tables.filter((table) => table.floorStatus === 'dining').length,
  checkout: cashier.tables.filter((table) => table.floorStatus === 'checkout').length,
  paid: cashier.tables.filter((table) => table.floorStatus === 'paid').length,
}))

onMounted(() => {
  timer = window.setInterval(() => { now.value = Date.now() }, 1000)
  playCardEntrance()
})
onUnmounted(() => {
  window.clearInterval(timer)
  floorCtx?.revert()
})

/** 楼面根节点与卡片入场动画上下文（gsap-frameworks 规范：context 作用域 + 卸载 revert）。 */
const floorRoot = ref<HTMLElement | null>(null)
let floorCtx: gsap.Context | undefined

/**
 * 桌台卡片入场动画：进入楼面（及切换区域）时卡片依次淡入上浮。
 * 只动 transform 与透明度（gsap-performance 规范），整批 stagger 总时长封顶，
 * 动画结束清掉内联样式，不影响卡片原有的 hover 效果；系统开启减少动态效果时不播。
 */
function playCardEntrance() {
  if (!floorRoot.value) return
  floorCtx?.revert()
  floorCtx = gsap.context(() => {
    const mm = gsap.matchMedia()
    mm.add('(prefers-reduced-motion: no-preference)', () => {
      gsap.fromTo('.floor-table-card',
        { autoAlpha: 0, y: 16, scale: 0.97 },
        { autoAlpha: 1, y: 0, scale: 1, duration: 0.45, ease: 'power3.out', stagger: { amount: 0.4, from: 'start' }, clearProps: 'transform,opacity,visibility' })
    })
  }, floorRoot.value)
}

/** 切换区域时卡片重新入场（数据刷新不触发，避免楼面操作时反复闪动）。 */
watch(areaId, () => { void nextTick(playCardEntrance) })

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
  return { idle: '空闲', opened: '已开台', pending_accept: '待接单', dining: '用餐中', checkout: '待结账', paid: '已结账', disabled: '已停用' }[status] || status
}
/** 返回状态标签的颜色。 */
function statusTone(status: string): 'success' | 'warning' | 'danger' | 'info' | 'neutral' {
  const tones: Record<string, 'success' | 'warning' | 'danger' | 'info' | 'neutral'> = { idle: 'success', opened: 'info', pending_accept: 'warning', dining: 'warning', checkout: 'danger', paid: 'success', disabled: 'neutral' }
  return tones[status] ?? 'neutral'
}
/** 返回状态图标块的配色：空闲绿、已开台蓝、用餐中黄、待结账红、停用灰。 */
function statusIconClass(status: string) {
  return {
    idle: 'bg-success-subtle text-success',
    opened: 'bg-primary-subtle text-primary',
    pending_accept: 'bg-warning-subtle text-warning',
    dining: 'bg-warning-subtle text-warning',
    checkout: 'bg-danger-subtle text-danger',
    paid: 'bg-success-subtle text-success',
    disabled: 'bg-surface-secondary text-fg-muted',
  }[status] || 'bg-surface-secondary text-fg-muted'
}
/** 返回统计圆点的颜色，与状态标签保持一致。 */
function statusDotClass(status: string) {
  return {
    idle: 'bg-success',
    opened: 'bg-primary',
    pending_accept: 'bg-warning',
    dining: 'bg-warning',
    checkout: 'bg-danger',
    paid: 'bg-success',
    disabled: 'bg-fg-placeholder',
  }[status] || 'bg-fg-placeholder'
}
/** 返回桌台卡片的边框与背景：用餐中和待结账用状态色描边，其余保持中性，悬停时加深。 */
function cardClass(status: string) {
  if (status === 'disabled') return 'cursor-not-allowed border-border opacity-50'
  if (status === 'pending_accept' || status === 'dining') return 'cursor-pointer border-warning/40 hover:border-warning'
  if (status === 'checkout') return 'cursor-pointer border-danger/40 hover:border-danger'
  if (status === 'paid') return 'cursor-pointer border-success/40 hover:border-success'
  if (status === 'opened') return 'cursor-pointer border-primary/40 hover:border-primary'
  return 'cursor-pointer border-border hover:border-primary/60'
}
/** 班次号太长，工具栏只显示末尾短号，完整号码放在 title 里。 */
function shortShiftNo(shiftNo?: string) {
  if (!shiftNo) return ''
  return shiftNo.length > 10 ? `…${shiftNo.slice(-6)}` : shiftNo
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
  guests.value = '2'
  note.value = ''
  formError.value = ''
}
/** 刚开台成功的桌台与时间戳：关弹窗的那次点击若穿透到卡片，不能顺势进点餐页。 */
const justOpened = ref<{ id: string; at: number } | null>(null)

/** 提交桌台开台。开台只开台，停留在楼面；点餐由再次点击卡片进入。 */
async function submitOpen() {
  if (!openTarget.value) return
  const count = parseGuests(guests.value)
  if (count === null) {
    formError.value = '就餐人数需要是 1 到 65535 的整数。'
    return
  }
  formError.value = ''
  const targetId = openTarget.value.id
  const ok = await cashier.openTable(targetId, openMode.value, count, note.value)
  if (ok) {
    justOpened.value = { id: targetId, at: Date.now() }
    openTarget.value = null
  }
}
/** 判断开台会话是否还有未完成订单。 */
function hasActiveOrder(table: DiningTableDTO) {
  const session = table.openSession
  return Boolean(session && (session.cookingOrderCount || session.readyOrderCount))
}
/** 转台/并台弹窗状态：源桌台、模式、选中的目标桌台与错误提示。 */
const moveSource = ref<DiningTableDTO | null>(null)
const moveMode = ref<'transfer' | 'merge'>('transfer')
const movePick = ref('')
const moveError = ref('')

/** 可选目标桌台：转台只列空闲桌，并台只列已开台且服务方式相同的桌台。 */
const moveCandidates = computed(() => {
  const source = moveSource.value
  const session = source?.openSession
  if (!source || !session) return []
  if (moveMode.value === 'transfer') return cashier.tables.filter((table) => table.id !== source.id && table.floorStatus === 'idle')
  return cashier.tables.filter((table) => table.id !== source.id && table.openSession && table.openSession.serviceMode === session.serviceMode)
})

/** 打开转台/并台选桌弹窗。 */
function askMove(table: DiningTableDTO, mode: 'transfer' | 'merge') {
  if (!table.openSession) return
  moveSource.value = table
  moveMode.value = mode
  movePick.value = ''
  moveError.value = ''
}

/** 提交转台/并台；失败时把门店级错误提示留在弹窗内。 */
async function submitMove() {
  const source = moveSource.value
  if (!source?.openSession || !movePick.value) return
  moveError.value = ''
  const ok = moveMode.value === 'transfer'
    ? await cashier.transferTable(source.openSession.id, movePick.value)
    : await cashier.mergeTable(source.openSession.id, movePick.value)
  if (ok) {
    moveSource.value = null
  } else {
    moveError.value = cashier.error || '操作失败，请重试。'
  }
}

/** 提交桌台关台。活动订单存在时不允许关台。 */
async function submitClose(table: DiningTableDTO) {
  if (!table.openSession || hasActiveOrder(table)) return
  await cashier.closeTable(table.openSession.id)
}
/** 进入指定桌台点单。刚开台 1 秒内的卡片点击视为关弹窗的穿透点击，忽略。 */
function enterTable(table: DiningTableDTO) {
  if (cashier.loading || table.floorStatus === 'disabled') return
  if (justOpened.value && justOpened.value.id === table.id && Date.now() - justOpened.value.at < 1000) return
  if (table.floorStatus === 'idle') {
    askOpen(table)
    return
  }
  void cashier.beginOrder(table)
}
</script>

<template>
  <main ref="floorRoot" class="flex min-h-0 flex-1 flex-col overflow-auto bg-background p-6 text-fg">
    <div class="flex flex-wrap items-center gap-3">
      <div class="flex items-center gap-1 rounded-full border border-border bg-surface p-1 shadow-card">
        <DsButton :variant="areaId === 'all' ? 'primary' : 'ghost'" class="rounded-full" @click="areaId = 'all'">全部</DsButton>
        <DsButton v-for="area in activeAreas" :key="area.id" :variant="areaId === area.id ? 'primary' : 'ghost'" class="rounded-full" @click="areaId = area.id">{{ area.name }}</DsButton>
      </div>
      <div class="flex items-center gap-2">
        <DsButton variant="secondary" @click="cashier.setSaleChannel('takeaway')"><ShoppingBag :size="16" />外带下单</DsButton>
        <DsButton variant="secondary" @click="cashier.setSaleChannel('quick_sale')"><Zap :size="16" />快速收银</DsButton>
        <DsButton v-if="cashier.canRecallOrder" variant="secondary" @click="emit('held')"><History :size="16" />取单</DsButton>
      </div>
      <div class="ml-auto flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-4 rounded-full border border-border bg-surface px-4 py-2 shadow-card">
          <span v-for="item in [{ key: 'idle', label: '空闲', count: stats.idle }, { key: 'opened', label: '已开台', count: stats.opened }, { key: 'dining', label: '用餐中', count: stats.dining }, { key: 'checkout', label: '待结账', count: stats.checkout }, { key: 'paid', label: '已结账', count: stats.paid }]" :key="item.key" class="inline-flex items-center gap-1.5 text-sm text-fg-secondary">
            <span class="h-2 w-2 rounded-full" :class="statusDotClass(item.key)" />{{ item.label }}<b class="tabular-nums text-fg">{{ item.count }}</b>
          </span>
        </div>
        <DsButton v-if="!cashier.shift" variant="secondary" class="border-warning/40 bg-warning-subtle text-warning" @click="emit('shift')">开班</DsButton>
        <DsStatusTag v-else tone="success" class="border border-success/30" :title="cashier.shift.shiftNo">班次进行中 {{ shortShiftNo(cashier.shift.shiftNo) }}</DsStatusTag>
      </div>
    </div>

    <div v-if="visibleTables.length" class="mt-5 grid grid-cols-[repeat(auto-fill,minmax(230px,1fr))] gap-4">
      <article
        v-for="table in visibleTables"
        :key="table.id"
        class="floor-table-card flex min-h-[128px] flex-col rounded-ds-lg border bg-surface p-4 shadow-card transition-[border-color,box-shadow] duration-150 hover:shadow-dropdown motion-safe:hover:-translate-y-0.5"
        :class="cardClass(table.floorStatus)"
        @click="enterTable(table)"
      >
        <header class="flex items-start gap-3">
          <span class="grid h-11 w-11 shrink-0 place-items-center rounded-ds-md" :class="statusIconClass(table.floorStatus)"><Armchair :size="20" /></span>
          <div class="min-w-0 flex-1">
            <strong class="block truncate text-lg font-semibold leading-snug text-fg">{{ table.code }}</strong>
            <span class="block truncate text-xs text-fg-muted">{{ table.name !== table.code ? table.name : areaNameOf(table.areaId) }}</span>
          </div>
          <DsStatusTag :tone="statusTone(table.floorStatus)">{{ statusLabel(table.floorStatus) }}</DsStatusTag>
        </header>
        <p class="m-0 mb-3 mt-3 inline-flex items-center gap-1.5 text-xs text-fg-secondary">
          <Users :size="14" class="text-fg-muted" />可坐 {{ table.capacity }} 人<template v-if="table.name !== table.code"> · {{ areaNameOf(table.areaId) }}</template>
        </p>
        <div class="mt-auto border-t border-border pt-3">
          <div v-if="table.openSession" class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-fg-secondary">
            <span class="inline-flex items-center gap-1">
              <component :is="table.openSession.serviceMode === 'takeaway' ? ShoppingBag : UtensilsCrossed" :size="14" />{{ modeLabel(table.openSession.serviceMode) }}
            </span>
            <span class="inline-flex items-center gap-1"><Users :size="14" />{{ table.openSession.guestCount }} 人</span>
            <b class="inline-flex items-center gap-1 text-sm tabular-nums text-fg"><Clock3 :size="14" />{{ elapsed(table.openSession.openedAt) }}</b>
            <strong v-if="table.openSession.unpaidAmount" class="ml-auto text-sm tabular-nums text-danger">未结 {{ money(table.openSession.unpaidAmount) }}</strong>
            <strong v-else-if="table.openSession.orderTotal" class="ml-auto text-sm tabular-nums text-success">已结清</strong>
          </div>
          <p v-else class="m-0 inline-flex items-center gap-1 text-xs font-medium text-primary">点击开台<ArrowRight :size="14" /></p>
          <div v-if="table.openSession" class="mt-3 flex flex-wrap items-center gap-2">
            <DsButton
              variant="secondary"
              class="h-8 px-3 text-xs"
              :disabled="!cashier.canCloseTable || hasActiveOrder(table)"
              :title="hasActiveOrder(table) ? '活动订单存在时不能关台' : ''"
              @click.stop="submitClose(table)"
            >关台</DsButton>
            <DsButton variant="secondary" class="h-8 px-3 text-xs" :disabled="!cashier.canOpenTable" @click.stop="askMove(table, 'transfer')">转台</DsButton>
            <DsButton variant="secondary" class="h-8 px-3 text-xs" :disabled="!cashier.canCloseTable" @click.stop="askMove(table, 'merge')">并台</DsButton>
            <span v-if="hasActiveOrder(table)" class="text-xs text-warning">有活动订单，不能关台</span>
          </div>
        </div>
      </article>
    </div>
    <div v-else class="mt-16 flex flex-col items-center gap-2 text-center text-fg-muted">
      <Armchair :size="28" class="text-fg-placeholder" />
      <strong class="text-fg">还没有桌台</strong>
      <span class="text-sm">请到后台的桌台里新建区域和桌台。每张桌会带上一张桌码。</span>
    </div>

    <DsDialog
      :model-value="Boolean(openTarget)"
      :title="openTarget ? `开台 · ${openTarget.name || openTarget.code}` : '开台'"
      confirm-text="确认开台"
      :confirm-loading="cashier.loading"
      form="floor-open-form"
      @update:model-value="(v: boolean) => { if (!v) openTarget = null }"
    >
      <form id="floor-open-form" class="grid gap-4" @submit.prevent="submitOpen">
        <p class="m-0 text-sm text-fg-secondary">
          {{ openMode === 'takeaway' ? '打包区按外带开台。' : '堂食开台。' }}确认后开始计算用餐时间，然后再去点单。
        </p>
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
      </form>
    </DsDialog>

    <DsDialog
      :model-value="Boolean(moveSource)"
      :title="moveSource ? `${moveMode === 'transfer' ? '转台' : '并台'} · ${moveSource.name || moveSource.code}` : ''"
      :confirm-text="moveMode === 'transfer' ? '确认转台' : '确认并台'"
      :confirm-disabled="!movePick"
      :confirm-loading="cashier.loading"
      width="560px"
      @confirm="submitMove"
      @update:model-value="(v: boolean) => { if (!v) moveSource = null }"
    >
      <div class="grid gap-4">
        <p class="m-0 text-sm text-fg-secondary">
          <template v-if="moveMode === 'transfer'">把本桌的会话和全部订单整体移到所选空闲桌台，客人换桌后在新桌继续点单结账。</template>
          <template v-else>把本桌未结束的订单合并到所选桌台一起结账，就餐人数相加，本桌随即关台；已完成、已取消的订单留在本桌历史里。</template>
        </p>
        <div v-if="moveCandidates.length" class="grid max-h-[320px] grid-cols-3 gap-2 overflow-auto">
          <button
            v-for="candidate in moveCandidates"
            :key="candidate.id"
            type="button"
            class="flex flex-col items-start gap-1 rounded-ds-md border border-solid px-3 py-2.5 text-left transition-colors"
            :class="movePick === candidate.id ? 'border-primary bg-primary-subtle' : 'border-border bg-surface hover:border-primary/50'"
            @click="movePick = candidate.id"
          >
            <strong class="text-sm text-fg">{{ candidate.code }}</strong>
            <span class="text-xs text-fg-muted">{{ areaNameOf(candidate.areaId) }}</span>
            <span v-if="candidate.openSession" class="text-xs text-fg-secondary">{{ candidate.openSession.guestCount }} 人<template v-if="candidate.openSession.unpaidAmount"> · 未结 {{ money(candidate.openSession.unpaidAmount) }}</template><template v-else-if="candidate.openSession.orderTotal"> · 已结清</template></span>
            <span v-else class="text-xs text-success">空闲</span>
          </button>
        </div>
        <p v-else class="m-0 text-sm text-fg-muted">{{ moveMode === 'transfer' ? '当前没有空闲桌台可选。' : '当前没有可并入的桌台：需要已开台、且与本桌同为堂食或外带。' }}</p>
        <Alert v-if="moveError" variant="destructive">
          <AlertDescription>{{ moveError }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>
  </main>
</template>
