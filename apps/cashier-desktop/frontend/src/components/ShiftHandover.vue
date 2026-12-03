<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { computed, ref, watch } from 'vue'
import { AlertTriangle, ArrowRightLeft, LoaderCircle, UserRound, X } from '@lucide/vue'
import { desktop } from '../api/desktop'
import type { HandoverCandidateDTO, ShiftDetailDTO, ShiftDTO } from '../types/desktop'
import { DsButton } from '@/design-system/components'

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

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
/** 把以分为单位的金额格式化为展示文本。 */
function money(cents: number | undefined | null) {
  return `¥${((cents ?? 0) / 100).toFixed(2)}`
}
/** 把元为单位的输入解析为分。 */
function parseYuan(value: string): number | null {
  const normalized = value.trim()
  if (!normalized) return null
  const match = normalized.match(/^(\d+)(?:\.(\d{0,2}))?$/)
  if (!match) return null
  const [, yuan, fraction = ''] = match
  const cents = Number(yuan) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}
/** 生成现金差异的展示文案。 */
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

/** 加载班次详情。 */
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

/** 加载可加入角色的用户列表。 */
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

/** 关闭交班面板。 */
function close() {
  if (saving.value) return
  emit('close')
}

/** 提交交班。 */
async function submit() {
  if (!props.shift || !canSubmit.value || actualCents.value === null) return
  saving.value = true
  error.value = ''
  try {
    if (mode.value === 'close') {
      const closed = await desktop.closeShift(props.shift.id, { actualCashAmount: actualCents.value, note: note.value.trim() })
      emit('completed', `班次 ${closed.shiftNo} 已结束，${varianceText(closed.varianceAmount ?? 0)}。关班结果已保存。`)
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
  <Dialog :open="open" @update:open="(v: boolean) => { if (!v) close() }">
    <DialogContent class="sm:max-w-lg">
      <form class="grid gap-4" @submit.prevent="submit">
        <DialogHeader>
          <DialogTitle>{{ mode === 'close' ? '结束当前班次' : '交班给同事' }}</DialogTitle>
          <DialogDescription>先清点现金，再选择结束班次或交给可接班的同事。</DialogDescription>
        </DialogHeader>
        <div class="flex gap-2">
          <DsButton type="button" class="flex-1" :variant="mode === 'close' ? 'primary' : 'secondary'" :disabled="saving" @click="mode = 'close'">结束班次</DsButton>
          <DsButton type="button" class="flex-1" :variant="mode === 'handover' ? 'primary' : 'secondary'" :disabled="saving" @click="mode = 'handover'">
            <ArrowRightLeft :size="15"/>交班给同事
          </DsButton>
        </div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
        <div v-else-if="loading" class="flex items-center gap-2 text-sm text-fg-muted">
          <LoaderCircle class="animate-spin motion-reduce:animate-none" :size="18"/>正在载入班次信息…
        </div>
        <div class="grid grid-cols-3 gap-3 rounded-ds-md bg-surface-secondary p-4">
          <div>
            <p class="m-0 text-xs text-fg-muted">预期现金</p>
            <p class="m-0 mt-1 text-sm font-semibold tabular-nums text-fg">{{ money(expectedCents) }}</p>
          </div>
          <div>
            <p class="m-0 text-xs text-fg-muted">实盘现金</p>
            <p class="m-0 mt-1 text-sm font-semibold tabular-nums text-fg">{{ actualCents === null ? '—' : money(actualCents) }}</p>
          </div>
          <div>
            <p class="m-0 text-xs text-fg-muted">差异</p>
            <p class="m-0 mt-1 text-sm font-semibold tabular-nums" :class="(previewVariance ?? 0) > 0 ? 'text-warning' : (previewVariance ?? 0) < 0 ? 'text-danger' : 'text-fg'">{{ previewVariance === null ? '—' : varianceText(previewVariance) }}</p>
          </div>
        </div>
        <div class="grid gap-2">
          <Label for="handover-cash">实盘现金（元）</Label>
          <Input id="handover-cash" v-model="actualCash" inputmode="decimal" required placeholder="0.00" />
          <p v-if="actualCash && actualCents === null" class="text-sm text-danger">请输入最多两位小数的有效金额</p>
        </div>
        <div class="grid gap-2">
          <Label for="handover-note">{{ mode === 'close' ? '关班备注' : '交班备注' }}</Label>
          <Input id="handover-note" v-model="note" maxlength="500" placeholder="可选" />
        </div>
        <div v-if="mode === 'handover'" class="grid gap-2">
          <div v-if="!loading && !candidates.length" class="flex items-center gap-2 rounded-ds-md bg-surface-secondary px-3 py-3 text-sm text-fg-muted">
            <UserRound :size="18"/>当前门店没有可接班的同事
          </div>
          <template v-else>
            <Label>接班同事</Label>
            <Select v-model="successorId" :disabled="saving || loading">
              <SelectTrigger class="w-full">
                <SelectValue placeholder="请选择同事" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="item in candidates" :key="item.id" :value="item.id">{{ item.displayName || item.username }}（{{ item.username }}）</SelectItem>
              </SelectContent>
            </Select>
          </template>
        </div>
        <DialogFooter>
          <DsButton type="button" variant="secondary" @click="close">取消</DsButton>
          <DsButton type="submit" :disabled="!canSubmit || loading">{{ mode === 'close' ? '确认结束班次' : '确认交班' }}</DsButton>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
