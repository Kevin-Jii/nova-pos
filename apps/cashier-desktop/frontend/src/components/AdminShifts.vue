<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, ArrowRightLeft, Clock3, LoaderCircle, RefreshCw, WalletCards, X } from 'lucide-vue-next'
import ShiftHandover from './ShiftHandover.vue'
import { desktop } from '../api/desktop'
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

const can = (permission: string) => props.permissions.includes(permission)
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
  <section class="admin-page shift-page">
    <div class="admin-heading">
      <div>
        <div class="eyebrow">门店管理 / 班次</div>
        <h1>班次与交接班</h1>
        <p v-if="storeName">正在查看 {{ storeName }} 的当前班次、历史记录和现金核对。</p>
        <p v-else>查询当前开放班次与历史，登记支出和缴款，并在关班时核对预期现金与实盘差异。</p>
      </div>
      <button class="admin-primary ghost" :disabled="loading || isPlatform || !storeReady" @click="load(page.page)"><RefreshCw :size="16" :class="{ spin: loading }"/>刷新</button>
    </div>

    <div v-if="isPlatform" class="error-box"><AlertTriangle :size="17"/>{{ platformMessage }}</div>
    <div v-else-if="!storeReady" class="error-box"><AlertTriangle :size="17"/>请先选择门店后再查看班次。</div>
    <div v-else-if="error" class="error-box"><AlertTriangle :size="17"/>{{ error }}</div>
    <div v-if="notice" class="notice-box">{{ notice }}</div>

    <template v-if="!isPlatform && storeReady">
      <div v-if="currentOpen" class="shift-hero">
        <div>
          <div class="eyebrow">{{ currentOpen.id === currentShiftId ? '我的当前班次' : '开放班次' }}</div>
          <h2>{{ currentOpen.shiftNo }}</h2>
          <p>开班时间 {{ formatTime(currentOpen.openedAt) }} · 备用金 {{ money(currentOpen.openingFloatAmount) }}</p>
        </div>
        <strong>{{ money(detail && detail.id === currentOpen.id ? expectedCents : (currentOpen.expectedCashAmount ?? currentOpen.openingFloatAmount)) }}<small>预期现金</small></strong>
      </div>
      <div v-else class="shift-hero empty">
        <WalletCards :size="22"/>
        <div><strong>当前没有开放班次</strong><p>可在收银台开班。开班后即可在此登记支出、缴款并关班核对。</p></div>
      </div>

      <div v-if="detail" class="shift-summary">
        <article><span>备用金</span><strong>{{ money(detail.summary.openingFloatAmount) }}</strong></article>
        <article><span>现金收入</span><strong>{{ money(detail.summary.cashSalesAmount + detail.summary.cashInAmount) }}</strong></article>
        <article><span>现金退款</span><strong>{{ money(detail.summary.cashRefundAmount) }}</strong></article>
        <article><span>支出</span><strong>{{ money(detail.summary.cashOutAmount) }}</strong></article>
        <article><span>缴款</span><strong>{{ money(detail.summary.cashDropAmount) }}</strong></article>
        <article><span>预期现金</span><strong>{{ money(detail.summary.expectedCashAmount) }}</strong></article>
        <article v-if="detail.status === 'closed'">
          <span>实盘 / 差异</span>
          <strong :class="{ over: (detail.varianceAmount ?? 0) > 0, short: (detail.varianceAmount ?? 0) < 0 }">{{ money(detail.actualCashAmount) }} · {{ varianceText(detail.varianceAmount ?? 0) }}</strong>
        </article>
      </div>

      <div class="admin-toolbar compact">
        <label>状态
          <select v-model="statusFilter" :disabled="loading" @change="load(1)">
            <option value="">全部班次</option>
            <option value="open">开放中</option>
            <option value="closed">已关班</option>
          </select>
        </label>
        <div class="row-actions" v-if="detail?.status === 'open'">
          <button v-if="canManageCash" :disabled="saving" @click="openMovement('payout')">登记支出</button>
          <button v-if="canManageCash" :disabled="saving" @click="openMovement('drop')">登记缴款</button>
          <button v-if="canClose" class="admin-primary" :disabled="saving" @click="openHandover">关班核对</button>
          <button v-if="canClose" :disabled="saving" @click="openHandover"><ArrowRightLeft :size="15"/>交班给同事</button>
          <span v-else-if="!canClose" class="muted">当前账号没有关班权限。</span>
        </div>
      </div>

      <div class="shift-columns">
        <div class="admin-table-wrap compact">
          <table class="admin-table">
            <thead><tr><th>班次</th><th>状态</th><th>开班时间</th><th>备用金</th><th>预期现金</th><th>差异</th></tr></thead>
            <tbody>
              <tr v-for="item in page.items" :key="item.id" :class="{ active: detail?.id === item.id }" @click="openDetail(item.id)">
                <td><strong>{{ item.shiftNo }}</strong></td>
                <td><span class="status-pill" :class="{ off: item.status !== 'open' }">{{ statusLabel(item.status) }}</span></td>
                <td>{{ formatTime(item.openedAt) }}</td>
                <td>{{ money(item.openingFloatAmount) }}</td>
                <td>{{ money(item.expectedCashAmount ?? item.openingFloatAmount) }}</td>
                <td>{{ item.status === 'closed' ? varianceText(item.varianceAmount ?? 0) : '—' }}</td>
              </tr>
            </tbody>
          </table>
          <div v-if="loading && !page.items.length" class="admin-empty"><LoaderCircle class="spin"/>正在载入班次…</div>
          <div v-else-if="!page.items.length" class="admin-empty"><Clock3/>暂无班次记录</div>
          <div v-if="page.total > page.pageSize" class="pager">
            <button :disabled="page.page <= 1 || loading" @click="load(page.page - 1)">上一页</button>
            <span>{{ page.page }} / {{ totalPages }}</span>
            <button :disabled="page.page >= totalPages || loading" @click="load(page.page + 1)">下一页</button>
          </div>
        </div>

        <div class="admin-table-wrap compact">
          <table class="admin-table">
            <thead><tr><th>时间</th><th>类型</th><th>金额</th><th>说明</th></tr></thead>
            <tbody>
              <tr v-for="movement in detail?.movements || []" :key="movement.id">
                <td>{{ formatTime(movement.occurredAt) }}</td>
                <td>{{ movementLabel(movement.movementType) }}</td>
                <td :class="{ short: movement.amount < 0 }">{{ money(movement.amount) }}</td>
                <td>{{ movement.reason || '—' }}</td>
              </tr>
            </tbody>
          </table>
          <div v-if="!detail" class="admin-empty"><Clock3/>请选择一个班次查看流水</div>
          <div v-else-if="!detail.movements.length" class="admin-empty">该班次还没有现金流水</div>
        </div>
      </div>
    </template>

    <div v-if="dialog === 'payout' || dialog === 'drop'" class="modal-backdrop">
      <form class="modal admin-modal" @submit.prevent="submitMovement">
        <button type="button" class="modal-close" @click="closeDialog"><X :size="20"/></button>
        <div class="eyebrow">当班现金</div>
        <h2>{{ dialog === 'drop' ? '登记缴款' : '登记支出' }}</h2>
        <p class="muted">金额以元录入，保存为分，并计入关班时的预期现金。</p>
        <label>金额（元）<input v-model="movementForm.amount" inputmode="decimal" required placeholder="0.00"></label>
        <div v-if="movementForm.amount && movementAmount === null" class="field-error">请输入最多两位小数的有效金额</div>
        <label>原因<textarea v-model="movementForm.reason" required maxlength="500" rows="3" placeholder="请填写原因，便于交接核对"></textarea></label>
        <div class="modal-actions"><button type="button" @click="closeDialog">取消</button><button class="admin-primary" :disabled="saving || movementAmount === null || movementAmount <= 0 || !movementForm.reason.trim()">保存</button></div>
      </form>
    </div>

    <ShiftHandover :open="showHandover" :shift="detail" @close="showHandover = false" @completed="onHandoverCompleted" />
  </section>
</template>
