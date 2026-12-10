<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { CheckCircle2, ChevronLeft, LoaderCircle, ScanBarcode, XCircle } from '@lucide/vue'
import { DsButton, DsDialog } from '@/design-system/components'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import AmountKeypadInput from '@/components/cashier/AmountKeypadInput.vue'
import { desktop } from '@/api/desktop'
import { money, parseYuan } from '@/lib/money'
import type { QuickOrderDTO, WechatMicropayResultDTO } from '@/types/desktop'

const cashier = useCashierStore()

const amountText = ref('')
const note = ref('')
const creating = ref(false)
const createError = ref('')
const amountCents = computed(() => parseYuan(amountText.value) ?? 0)
const canCollect = computed(() => amountCents.value > 0 && !creating.value && !cashier.offline)

/** 扫码弹窗阶段：扫码 → 提交中 → 等待顾客确认 → 成功 / 失败。 */
type Phase = 'scan' | 'paying' | 'waiting' | 'succeeded' | 'failed'
const scanOpen = ref(false)
const phase = ref<Phase>('scan')
const order = ref<QuickOrderDTO | null>(null)
const authCode = ref('')
const codeInput = ref<InstanceType<typeof Input> | null>(null)
const failureReason = ref('')
let pollTimer: number | null = null
let pollCount = 0

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}

/** 停止状态轮询。 */
function stopPolling() {
  if (pollTimer != null) {
    window.clearInterval(pollTimer)
    pollTimer = null
  }
}

/** 聚焦付款码输入框（扫码枪直接往里打字回车）。 */
function focusCode() {
  void nextTick(() => {
    const el = (codeInput.value as unknown as { $el?: HTMLInputElement } | null)?.$el
    el?.focus()
  })
}

/** 输完金额点「微信收款」：先生成金额单，再打开扫码弹窗。 */
async function startCollect() {
  if (!canCollect.value) return
  creating.value = true
  createError.value = ''
  try {
    order.value = await desktop.createQuickOrder({ amount: amountCents.value, note: note.value.trim() })
    phase.value = 'scan'
    authCode.value = ''
    failureReason.value = ''
    scanOpen.value = true
    focusCode()
  } catch (value) {
    createError.value = messageOf(value)
  } finally {
    creating.value = false
  }
}

/** 提交付款码。网络结果未知时不判失败，转入等待查单确认（付款码不可重复提交）。 */
async function submitCode() {
  const code = authCode.value.trim()
  if (!order.value || code.length < 10 || phase.value === 'paying') return
  phase.value = 'paying'
  try {
    handleResult(await desktop.createWechatMicropayPayment(order.value.id, code))
  } catch {
    phase.value = 'waiting'
    startPolling()
  }
}

/** 按服务端返回的收款状态推进弹窗阶段。 */
function handleResult(result: WechatMicropayResultDTO) {
  if (result.status === 'succeeded') {
    stopPolling()
    phase.value = 'succeeded'
  } else if (result.status === 'failed' || result.status === 'closed') {
    stopPolling()
    failureReason.value = result.failureReason || '收款失败，请重新扫码。'
    phase.value = 'failed'
  } else {
    phase.value = 'waiting'
    startPolling()
  }
}

/** 轮询收款状态（顾客在手机上确认付款后靠它感知成功），最多约 100 秒。 */
function startPolling() {
  stopPolling()
  pollCount = 0
  pollTimer = window.setInterval(async () => {
    pollCount += 1
    if (!order.value || !scanOpen.value) {
      stopPolling()
      return
    }
    try {
      const result = await desktop.queryWechatMicropayPayment(order.value.id)
      if (result.status !== 'processing') {
        handleResult(result)
      } else if (pollCount >= 40) {
        stopPolling()
        failureReason.value = '等待顾客付款超时。如顾客随后完成了付款，可在历史订单里查看这笔订单的支付状态。'
        phase.value = 'failed'
      }
    } catch {
      if (pollCount >= 40) {
        stopPolling()
        failureReason.value = '查询支付状态失败，请在历史订单里确认这笔订单。'
        phase.value = 'failed'
      }
    }
  }, 2500)
}

/** 失败后重新扫码：同一订单生成新的收款尝试。 */
function rescan() {
  phase.value = 'scan'
  authCode.value = ''
  failureReason.value = ''
  focusCode()
}

/** 关闭扫码弹窗并停轮询。 */
function closeScan() {
  stopPolling()
  scanOpen.value = false
}

/** 收款完成：关弹窗并清空金额，准备下一笔。 */
function finish() {
  closeScan()
  amountText.value = ''
  note.value = ''
  order.value = null
}

watch(scanOpen, (open) => {
  if (!open) stopPolling()
})
onBeforeUnmount(stopPolling)
</script>

<template>
  <section class="flex min-h-0 flex-1 flex-col overflow-auto">
    <div class="mx-auto flex w-full max-w-xl flex-1 flex-col px-6 py-6">
      <div class="flex items-center justify-between">
        <p class="m-0 text-sm text-fg-muted">快速收银 · 输入金额直接收款，不用选商品</p>
        <DsButton variant="secondary" @click="cashier.setSaleChannel('dine_in')"><ChevronLeft :size="16" />返回桌台</DsButton>
      </div>

      <div class="mt-6 rounded-ds-lg border border-border bg-surface p-6 shadow-card">
        <div class="grid gap-2">
          <Label for="quick-amount">收款金额</Label>
          <AmountKeypadInput
            id="quick-amount"
            v-model="amountText"
            :quick-amounts="[10, 20, 50, 100, 200]"
            input-class="h-14 text-2xl font-semibold"
            placeholder="0.00"
          />
        </div>
        <div class="mt-4 grid gap-2">
          <Label for="quick-note">备注（可选）</Label>
          <Input id="quick-note" v-model="note" maxlength="200" placeholder="如：打包费、订金" />
        </div>
        <p v-if="createError" class="mt-3 text-sm text-danger">{{ createError }}</p>
        <DsButton class="mt-6 h-12 w-full text-base" :disabled="!canCollect" @click="startCollect">
          <LoaderCircle v-if="creating" :size="18" class="animate-spin motion-reduce:animate-none" />
          <ScanBarcode v-else :size="18" />
          微信收款{{ amountCents > 0 ? ` ${money(amountCents)}` : '' }}
        </DsButton>
        <p v-if="cashier.offline" class="m-0 mt-3 text-center text-xs text-warning">网络已断开，微信收款暂不可用，恢复联网后可继续。</p>
        <p class="m-0 mt-3 text-center text-xs text-fg-muted">点微信收款后扫描顾客的付款码。收款会生成一笔快速收银订单，可在历史订单查看与退款。</p>
      </div>
    </div>

    <DsDialog v-model="scanOpen" title="微信收款" :show-confirm="false" :show-cancel="false" width="26rem" @close="stopPolling">
      <div v-if="phase === 'scan' || phase === 'paying'" class="grid gap-4">
        <div class="flex items-end justify-between">
          <span class="text-sm text-fg-muted">应收金额</span>
          <strong class="text-amount text-fg tabular-nums">{{ money(order?.totalAmount) }}</strong>
        </div>
        <p class="m-0 text-xs text-fg-muted">订单 {{ order?.orderNo }} · 请让顾客打开微信「付款码」，用扫码枪扫描（扫码后自动提交），或手动输入付款码后回车。</p>
        <Input
          ref="codeInput"
          v-model="authCode"
          inputmode="numeric"
          autocomplete="off"
          placeholder="扫描或输入顾客付款码"
          :disabled="phase === 'paying'"
          @keyup.enter="submitCode"
        />
        <DsButton class="h-11 w-full" :disabled="authCode.trim().length < 10 || phase === 'paying'" @click="submitCode">
          <LoaderCircle v-if="phase === 'paying'" :size="16" class="animate-spin motion-reduce:animate-none" />
          {{ phase === 'paying' ? '正在提交…' : '确认收款' }}
        </DsButton>
      </div>

      <div v-else-if="phase === 'waiting'" class="grid justify-items-center gap-3 py-4 text-center">
        <LoaderCircle :size="36" class="animate-spin text-primary motion-reduce:animate-none" />
        <strong class="text-fg">等待顾客在手机上确认付款…</strong>
        <p class="m-0 text-sm text-fg-muted">金额 {{ money(order?.totalAmount) }} · 顾客输入密码确认后这里会自动跳转。</p>
        <DsButton variant="secondary" @click="closeScan">取消等待</DsButton>
      </div>

      <div v-else-if="phase === 'succeeded'" class="grid justify-items-center gap-3 py-4 text-center">
        <CheckCircle2 :size="44" class="text-success" />
        <strong class="text-lg text-fg">收款成功 {{ money(order?.totalAmount) }}</strong>
        <p class="m-0 text-sm text-fg-muted">订单 {{ order?.orderNo }} 已支付，可在历史订单查看与退款。</p>
        <DsButton class="mt-2 h-11 w-full" @click="finish">完成</DsButton>
      </div>

      <div v-else class="grid justify-items-center gap-3 py-4 text-center">
        <XCircle :size="44" class="text-danger" />
        <strong class="text-lg text-fg">收款未完成</strong>
        <p class="m-0 text-sm text-fg-secondary">{{ failureReason }}</p>
        <div class="mt-2 flex w-full gap-2">
          <DsButton variant="secondary" class="h-11 flex-1" @click="closeScan">关闭</DsButton>
          <DsButton class="h-11 flex-1" @click="rescan">重新扫码</DsButton>
        </div>
      </div>
    </DsDialog>
  </section>
</template>
