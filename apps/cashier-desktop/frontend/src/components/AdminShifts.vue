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
import { Textarea } from '@/components/ui/textarea'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, ArrowRightLeft, Clock3, LoaderCircle, RefreshCw, WalletCards, X } from '@lucide/vue'
import ShiftHandover from './ShiftHandover.vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import type { CashMovementDTO, ShiftDetailDTO, ShiftDTO, ShiftPageDTO } from '../types/desktop'

const props = defineProps<{
  permissions: string[]
  storeName?: string
  isPlatform?: boolean
  storeReady?: boolean
  currentShiftId?: string
}>()
const emit = defineEmits<{ (event: 'shift-changed'): void }>()

const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const statusFilter = ref('')
const page = ref<ShiftPageDTO>({ items: [], page: 1, pageSize: 20, total: 0 })
const detail = ref<ShiftDetailDTO | null>(null)
const dialog = ref<'payout' | 'drop' | null>(null)
const showHandover = ref(false)
const movementForm = reactive({ amount: '', reason: '' })

const { can } = usePermission()
const canManageCash = computed(() => !props.isPlatform && can('cash.manage'))
const canClose = computed(() => !props.isPlatform && can('shift.close'))
const platformMessage = '平台账号不能登记或核对门店资金。查看班次、登记支出和缴款、以及关班核对需由门店收银员或管理员在对应门店完成。'

function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
function money(cents: number | undefined | null) {
  return `¥${((cents ?? 0) / 100).toFixed(2)}`
}
function parseYuan(value: string): number | null {
  const normalized = value.trim()
  if (!normalized) return null
  const match = normalized.match(/^(\d+)(?:\.(\d{0,2}))?$/)
  if (!match) return null
  const [, yuan, fraction = ''] = match
  const cents = Number(yuan) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}
function formatTime(value?: string) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString('zh-CN', { hour12: false })
}
function statusLabel(status: string) {
  return status === 'open' ? '开放中' : status === 'closed' ? '已关班' : status
}
function movementLabel(type: string) {
  switch (type) {
    case 'opening_float': return '备用金'
    case 'cash_sale': return '现金收入'
    case 'cash_refund': return '现金退款'
    case 'cash_in': return '其他收入'
    case 'cash_out': return '支出'
    case 'cash_drop': return '缴款'
    case 'closing_adjustment': return '关班调整'
    default: return type
  }
}
function varianceText(amount: number) {
  if (amount > 0) return `长款 ${money(amount)}`
  if (amount < 0) return `短款 ${money(-amount)}`
  return '账实相符'
}
const movementAmount = computed(() => parseYuan(movementForm.amount))
const expectedCents = computed(() => detail.value?.summary.expectedCashAmount ?? detail.value?.expectedCashAmount ?? 0)
const currentOpen = computed(() => {
  if (detail.value?.status === 'open') return detail.value
  return page.value.items.find((item) => item.status === 'open' && (!props.currentShiftId || item.id === props.currentShiftId)) ?? page.value.items.find((item) => item.status === 'open') ?? null
})
const totalPages = computed(() => Math.max(1, Math.ceil(page.value.total / page.value.pageSize) || 1))

async function load(nextPage = page.value.page) {
  if (props.isPlatform || !props.storeReady) {
    page.value = { items: [], page: 1, pageSize: 20, total: 0 }
    detail.value = null
    return
  }
  loading.value = true
  error.value = ''
  try {
    const next = await desktop.listShifts({ status: statusFilter.value, page: nextPage, pageSize: page.value.pageSize || 20 })
    page.value = next
    const preferred = (detail.value && next.items.some((item) => item.id === detail.value?.id) ? detail.value.id : '')
      || props.currentShiftId
      || next.items[0]?.id
    if (preferred) await openDetail(preferred, false)
    else detail.value = null
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}
async function openDetail(shiftID: string, showError = true) {
  try {
    detail.value = await desktop.getShift(shiftID)
  } catch (cause) {
    if (showError) error.value = messageOf(cause)
  }
}
function openMovement(kind: 'payout' | 'drop') {
  if (!detail.value || detail.value.status !== 'open' || !canManageCash.value) return
  movementForm.amount = ''
  movementForm.reason = ''
  dialog.value = kind
}
function openHandover() {
  if (!detail.value || detail.value.status !== 'open' || !canClose.value) return
  showHandover.value = true
}
function closeDialog() {
  dialog.value = null
}
async function onHandoverCompleted(message: string) {
  showHandover.value = false
  notice.value = message
  error.value = ''
  if (detail.value) await openDetail(detail.value.id)
  await load(page.value.page)
  emit('shift-changed')
}
async function submitMovement() {
  if (!detail.value || movementAmount.value === null || movementAmount.value <= 0 || !movementForm.reason.trim()) return
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    const kind = dialog.value
    await desktop.createShiftCashMovement(detail.value.id, {
      movementType: kind === 'drop' ? 'cash_drop' : 'cash_out',
      amount: movementAmount.value,
      reason: movementForm.reason.trim(),
    })
    closeDialog()
    notice.value = kind === 'drop' ? '缴款已登记' : '支出已登记'
    await openDetail(detail.value.id)
    await load(page.value.page)
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
watch(() => [props.isPlatform, props.storeReady, props.currentShiftId] as const, () => { void load(1) })
onMounted(() => { void load(1) })
</script>

<template>
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <div class="flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 class="m-0 text-2xl font-semibold tracking-tight">班次与交接班</h1>
        <p v-if="storeName" class="mt-1 mb-0 text-sm text-fg-secondary">正在查看 {{ storeName }} 的当前班次、历史记录和现金核对。</p>
        <p v-else class="mt-1 mb-0 text-sm text-fg-secondary">查询当前开放班次与历史，登记支出和缴款，并在关班时核对预期现金与实盘差异。</p>
      </div>
      <Button variant="outline" :disabled="loading || isPlatform || !storeReady" @click="load(page.page)">
        <RefreshCw :size="16" :class="{ 'animate-spin': loading }"/>刷新
      </Button>
    </div>
    <Alert v-if="isPlatform" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ platformMessage }}</AlertDescription></Alert>
    <Alert v-else-if="!storeReady" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>请先选择门店后再查看班次。</AlertDescription></Alert>
    <Alert v-else-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <template v-if="!isPlatform && storeReady">
      <div v-if="currentOpen" class="flex flex-wrap items-center justify-between gap-4 rounded-ds-lg border border-primary/20 bg-primary-subtle p-5">
        <div>
          <p class="m-0 text-xs font-medium text-primary">{{ currentOpen.id === currentShiftId ? '我的当前班次' : '开放班次' }}</p>
          <h2 class="m-0 mt-1 text-xl font-semibold text-fg">{{ currentOpen.shiftNo }}</h2>
          <p class="m-0 mt-1 text-sm text-fg-secondary">开班时间 {{ formatTime(currentOpen.openedAt) }} · 备用金 {{ money(currentOpen.openingFloatAmount) }}</p>
        </div>
        <div class="text-right">
          <p class="m-0 text-amount-lg text-fg tabular-nums">{{ money(detail && detail.id === currentOpen.id ? expectedCents : (currentOpen.expectedCashAmount ?? currentOpen.openingFloatAmount)) }}</p>
          <p class="m-0 mt-1 text-xs text-fg-muted">预期现金</p>
        </div>
      </div>
      <div v-else class="flex items-center gap-3 rounded-ds-lg border border-dashed border-border bg-surface p-5 text-fg-secondary">
        <WalletCards :size="22"/>
        <div>
          <strong class="block text-fg">当前没有开放班次</strong>
          <p class="m-0 mt-1 text-sm">可在收银台开班。开班后即可在此登记支出、缴款并关班核对。</p>
        </div>
      </div>
      <div v-if="detail" class="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
        <article class="rounded-ds-md border border-border bg-surface p-3 shadow-card">
          <span class="text-xs text-fg-muted">备用金</span>
          <strong class="mt-1 block text-sm tabular-nums text-fg">{{ money(detail.summary.openingFloatAmount) }}</strong>
        </article>
        <article class="rounded-ds-md border border-border bg-surface p-3 shadow-card">
          <span class="text-xs text-fg-muted">现金收入</span>
          <strong class="mt-1 block text-sm tabular-nums text-fg">{{ money(detail.summary.cashSalesAmount + detail.summary.cashInAmount) }}</strong>
        </article>
        <article class="rounded-ds-md border border-border bg-surface p-3 shadow-card">
          <span class="text-xs text-fg-muted">现金退款</span>
          <strong class="mt-1 block text-sm tabular-nums text-fg">{{ money(detail.summary.cashRefundAmount) }}</strong>
        </article>
        <article class="rounded-ds-md border border-border bg-surface p-3 shadow-card">
          <span class="text-xs text-fg-muted">支出</span>
          <strong class="mt-1 block text-sm tabular-nums text-fg">{{ money(detail.summary.cashOutAmount) }}</strong>
        </article>
        <article class="rounded-ds-md border border-border bg-surface p-3 shadow-card">
          <span class="text-xs text-fg-muted">缴款</span>
          <strong class="mt-1 block text-sm tabular-nums text-fg">{{ money(detail.summary.cashDropAmount) }}</strong>
        </article>
        <article class="rounded-ds-md border border-border bg-surface p-3 shadow-card">
          <span class="text-xs text-fg-muted">预期现金</span>
          <strong class="mt-1 block text-amount text-fg">{{ money(detail.summary.expectedCashAmount) }}</strong>
        </article>
        <article v-if="detail.status === 'closed'" class="rounded-ds-md border border-border bg-surface p-3 shadow-card sm:col-span-2">
          <span class="text-xs text-fg-muted">实盘 / 差异</span>
          <strong class="mt-1 block text-sm tabular-nums" :class="(detail.varianceAmount ?? 0) > 0 ? 'text-warning' : (detail.varianceAmount ?? 0) < 0 ? 'text-danger' : 'text-fg'">{{ money(detail.actualCashAmount) }} · {{ varianceText(detail.varianceAmount ?? 0) }}</strong>
        </article>
      </div>
      <div class="flex flex-wrap items-end justify-between gap-3">
        <div class="grid gap-2">
          <Label>状态</Label>
          <Select :model-value="statusFilter || 'all'" :disabled="loading" @update:model-value="(v) => { statusFilter = v === 'all' ? '' : String(v ?? ''); load(1) }">
            <SelectTrigger class="w-[160px]"><SelectValue placeholder="全部班次" /></SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部班次</SelectItem>
              <SelectItem value="open">开放中</SelectItem>
              <SelectItem value="closed">已关班</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div v-if="detail?.status === 'open'" class="flex flex-wrap items-center gap-2">
          <Button v-if="canManageCash" variant="outline" :disabled="saving" @click="openMovement('payout')">登记支出</Button>
          <Button v-if="canManageCash" variant="outline" :disabled="saving" @click="openMovement('drop')">登记缴款</Button>
          <Button v-if="canClose" :disabled="saving" @click="openHandover">关班核对</Button>
          <Button v-if="canClose" variant="outline" :disabled="saving" @click="openHandover"><ArrowRightLeft :size="15"/>交班给同事</Button>
          <span v-else-if="!canClose" class="text-sm text-fg-muted">当前账号没有关班权限。</span>
        </div>
      </div>
      <div class="grid gap-4 lg:grid-cols-2">
        <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>班次</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>开班时间</TableHead>
                <TableHead>备用金</TableHead>
                <TableHead>预期现金</TableHead>
                <TableHead>差异</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="item in page.items" :key="item.id" class="cursor-pointer" :class="detail?.id === item.id ? 'bg-primary-subtle' : ''" @click="openDetail(item.id)">
                <TableCell><strong>{{ item.shiftNo }}</strong></TableCell>
                <TableCell><DsStatusTag :tone="item.status === 'open' ? 'success' : 'neutral'">{{ statusLabel(item.status) }}</DsStatusTag></TableCell>
                <TableCell>{{ formatTime(item.openedAt) }}</TableCell>
                <TableCell class="tabular-nums">{{ money(item.openingFloatAmount) }}</TableCell>
                <TableCell class="tabular-nums">{{ money(item.expectedCashAmount ?? item.openingFloatAmount) }}</TableCell>
                <TableCell class="tabular-nums">{{ item.status === 'closed' ? varianceText(item.varianceAmount ?? 0) : '—' }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <div v-if="loading && !page.items.length" class="flex items-center justify-center gap-2 px-4 py-10 text-sm text-fg-muted"><LoaderCircle class="animate-spin"/>正在载入班次…</div>
          <div v-else-if="!page.items.length" class="flex items-center justify-center gap-2 px-4 py-10 text-sm text-fg-muted"><Clock3/>暂无班次记录</div>
          <div v-if="page.total > page.pageSize" class="flex items-center justify-between border-t border-border px-3 py-2 text-sm">
            <Button variant="outline" size="sm" :disabled="page.page <= 1 || loading" @click="load(page.page - 1)">上一页</Button>
            <span class="text-fg-muted">{{ page.page }} / {{ totalPages }}</span>
            <Button variant="outline" size="sm" :disabled="page.page >= totalPages || loading" @click="load(page.page + 1)">下一页</Button>
          </div>
        </div>
        <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>时间</TableHead>
                <TableHead>类型</TableHead>
                <TableHead>金额</TableHead>
                <TableHead>说明</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="movement in detail?.movements || []" :key="movement.id">
                <TableCell>{{ formatTime(movement.occurredAt) }}</TableCell>
                <TableCell>{{ movementLabel(movement.movementType) }}</TableCell>
                <TableCell class="tabular-nums" :class="movement.amount < 0 ? 'text-danger' : 'text-fg'">{{ money(movement.amount) }}</TableCell>
                <TableCell>{{ movement.reason || '—' }}</TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <div v-if="!detail" class="flex items-center justify-center gap-2 px-4 py-10 text-sm text-fg-muted"><Clock3/>请选择一个班次查看流水</div>
          <div v-else-if="!detail.movements.length" class="px-4 py-10 text-center text-sm text-fg-muted">该班次还没有现金流水</div>
        </div>
      </div>
    </template>
    <Dialog :open="dialog === 'payout' || dialog === 'drop'" @update:open="(v: boolean) => { if (!v) closeDialog() }">
      <DialogContent class="sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="submitMovement">
          <DialogHeader>
            <DialogTitle>{{ dialog === 'drop' ? '登记缴款' : '登记支出' }}</DialogTitle>
            <DialogDescription>金额以元录入，保存为分，并计入关班时的预期现金。</DialogDescription>
          </DialogHeader>
          <div class="grid gap-2">
            <Label>金额（元）</Label>
            <Input v-model="movementForm.amount" inputmode="decimal" required placeholder="0.00" />
            <p v-if="movementForm.amount && movementAmount === null" class="text-sm text-danger">请输入最多两位小数的有效金额</p>
          </div>
          <div class="grid gap-2">
            <Label>原因</Label>
            <Textarea v-model="movementForm.reason" required maxlength="500" rows="3" placeholder="请填写原因，便于交接核对" />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="closeDialog">取消</Button>
            <Button type="submit" :disabled="saving || movementAmount === null || movementAmount <= 0 || !movementForm.reason.trim()">保存</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
    <ShiftHandover :open="showHandover" :shift="detail" @close="showHandover = false" @completed="onHandoverCompleted" />
  </section>
</template>

