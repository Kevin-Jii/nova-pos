<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { AlertTriangle, ArrowRightLeft, LoaderCircle, UserRound, X } from 'lucide-vue-next'
import { desktop } from '../api/desktop'
import type { HandoverCandidateDTO, ShiftDetailDTO, ShiftDTO } from '../types/desktop'

const props = defineProps<{
  open: boolean
  shift: ShiftDTO | null
}>()
const emit = defineEmits<{
  (event: 'close'): void
  (event: 'completed', message: string): void
}>()

const mode = ref<'close' | 'handover'>('close')
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const actualCash = ref('')
const note = ref('')
const successorId = ref('')
const candidates = ref<HandoverCandidateDTO[]>([])
const detail = ref<ShiftDetailDTO | null>(null)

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
function varianceText(amount: number) {
  if (amount > 0) return `长款 ${money(amount)}`
  if (amount < 0) return `短款 ${money(-amount)}`
  return '账实相符'
}

const actualCents = computed(() => parseYuan(actualCash.value))
const expectedCents = computed(() => detail.value?.summary.expectedCashAmount ?? detail.value?.expectedCashAmount ?? props.shift?.expectedCashAmount ?? 0)
const previewVariance = computed(() => (actualCents.value === null ? null : actualCents.value - expectedCents.value))
const selectedCandidate = computed(() => candidates.value.find((item) => item.id === successorId.value) ?? null)
const canSubmit = computed(() => {
  if (saving.value || actualCents.value === null || actualCents.value < 0) return false
  if (mode.value === 'handover') return Boolean(successorId.value)
  return true
})

async function loadDetail() {
  if (!props.shift) return
  loading.value = true
  error.value = ''
  try {
    detail.value = await desktop.getShift(props.shift.id)
    const expected = detail.value.summary.expectedCashAmount ?? detail.value.expectedCashAmount ?? 0
    actualCash.value = (expected / 100).toFixed(2)
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}

async function loadCandidates() {
  if (!props.shift) return
  loading.value = true
  error.value = ''
  try {
    const items = await desktop.listHandoverCandidates(props.shift.id)
    candidates.value = items
    if (!items.some((item) => item.id === successorId.value)) successorId.value = ''
  } catch (cause) {
    error.value = messageOf(cause)
    candidates.value = []
  } finally {
    loading.value = false
  }
}

watch(() => props.open, (open) => {
  if (!open) return
  mode.value = 'close'
  note.value = ''
  successorId.value = ''
  candidates.value = []
  detail.value = null
  void loadDetail()
})

watch(mode, (value) => {
  if (props.open && value === 'handover' && !candidates.value.length && !loading.value) void loadCandidates()
})

function close() {
  if (saving.value) return
  emit('close')
}

async function submit() {
  if (!props.shift || !canSubmit.value || actualCents.value === null) return
  saving.value = true
  error.value = ''
  try {
    if (mode.value === 'close') {
      const closed = await desktop.closeShift(props.shift.id, { actualCashAmount: actualCents.value, note: note.value.trim() })
      emit('completed', `班次 ${closed.shiftNo} 已结束，${varianceText(closed.varianceAmount ?? 0)}。关班结果已保存，小票打印将在验收点 17 处理。`)
    } else {
      const candidate = selectedCandidate.value
      const result = await desktop.handoverShift(props.shift.id, {
        successorUserId: successorId.value,
        actualCashAmount: actualCents.value,
        note: note.value.trim(),
      })
      const name = candidate?.displayName || candidate?.username || '同事'
      emit('completed', `班次 ${result.closedShift.shiftNo} 已交给 ${name}，${varianceText(result.closedShift.varianceAmount ?? 0)}。请同事登录后即可自动进入该门店接班，无需强制退出当前账号。`)
    }
  } catch (cause) {
    error.value = messageOf(cause)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div v-if="open" class="modal-backdrop">
    <form class="modal admin-modal handover-modal" @submit.prevent="submit">
      <button type="button" class="modal-close" @click="close"><X :size="20"/></button>
      <div class="eyebrow">交接班</div>
      <h2>{{ mode === 'close' ? '结束当前班次' : '交班给同事' }}</h2>
      <p class="muted">先清点现金，再选择结束班次或交给可接班的同事。本项只保存核对结果，不做小票排版。</p>

      <div class="handover-modes">
        <button type="button" :class="{ active: mode === 'close' }" :disabled="saving" @click="mode = 'close'">结束班次</button>
        <button type="button" :class="{ active: mode === 'handover' }" :disabled="saving" @click="mode = 'handover'"><ArrowRightLeft :size="15"/>交班给同事</button>
      </div>

      <div v-if="error" class="error-box"><AlertTriangle :size="17"/>{{ error }}</div>
      <div v-else-if="loading" class="handover-loading"><LoaderCircle class="spin" :size="18"/>正在载入班次信息…</div>

      <dl class="close-facts">
        <div><dt>预期现金</dt><dd>{{ money(expectedCents) }}</dd></div>
        <div><dt>实盘现金</dt><dd>{{ actualCents === null ? '—' : money(actualCents) }}</dd></div>
        <div><dt>差异</dt><dd :class="{ over: (previewVariance ?? 0) > 0, short: (previewVariance ?? 0) < 0 }">{{ previewVariance === null ? '—' : varianceText(previewVariance) }}</dd></div>
      </dl>
      <label>实盘现金（元）<input v-model="actualCash" inputmode="decimal" required placeholder="0.00"></label>
      <div v-if="actualCash && actualCents === null" class="field-error">请输入最多两位小数的有效金额</div>
      <label>{{ mode === 'close' ? '关班备注' : '交班备注' }}<input v-model="note" maxlength="500" placeholder="可选"></label>

      <div v-if="mode === 'handover'" class="handover-people">
        <div class="eyebrow">选择接班同事</div>
        <div v-if="!loading && !candidates.length" class="admin-empty compact"><UserRound :size="18"/>当前门店没有可接班的同事</div>
        <label v-else>
          接班同事
          <select v-model="successorId" :disabled="saving || loading" required>
            <option value="" disabled>请选择同事</option>
            <option v-for="item in candidates" :key="item.id" :value="item.id">{{ item.displayName || item.username }}（{{ item.username }}）</option>
          </select>
        </label>
      </div>

      <div class="modal-actions">
        <button type="button" @click="close">取消</button>
        <button class="admin-primary" :disabled="!canSubmit || loading">{{ mode === 'close' ? '确认结束班次' : '确认交班' }}</button>
      </div>
    </form>
  </div>
</template>
