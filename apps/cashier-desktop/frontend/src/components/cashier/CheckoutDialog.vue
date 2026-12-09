<script setup lang="ts">
import { Banknote, LoaderCircle, XCircle } from '@lucide/vue'
import { parseYuan } from '@/lib/money'
import { DsButton, DsDialog } from '@/design-system/components'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import PayBrandIcon from '@/components/cashier/PayBrandIcon.vue'
import { desktop } from '@/api/desktop'
import type { WechatMicropayResultDTO } from '@/types/desktop'

/** 结账弹窗：支付方式选择、微信付款码（扫码提交 + 轮询查单）与现金收款找零（自 CashierWorkspace 拆分）。 */
const props = defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [open: boolean] }>()

const shell = useAppShell()
const cashier = useCashierStore()

/** 当前已下单订单的待付金额（整单结清口径）。 */
const placedDue = computed(() => {
  const order = cashier.placedOrder
  if (!order) return 0
  return Math.max(0, order.totalAmount - (order.payment?.paidAmount ?? 0))
})
const checkoutDue = computed(() => (cashier.openOrderId ? placedDue.value : cashier.quotedTotal ?? 0))
const checkoutOrderId = computed(() => cashier.placedOrder?.id || cashier.recalled?.id || '')

const payMethod = ref<'wechat' | 'cash' | null>(null)
const checkoutError = ref('')
const cashReceivedText = ref('')
const cashReceivedCents = computed(() => parseYuan(cashReceivedText.value))

/** 预留的支付方式（尚未对接，按钮禁用占位）。 */
const reservedMethods = [
  { key: 'alipay', brand: 'alipay', label: '支付宝支付', hint: '即将上线' },
  { key: 'meituan', brand: 'meituan', label: '美团团购', hint: '团购券核销 · 即将上线' },
  { key: 'douyin', brand: 'douyin', label: '抖音团购', hint: '团购券核销 · 即将上线' },
  { key: 'dianping', brand: 'dianping', label: '大众点评团购', hint: '团购券核销 · 即将上线' },
] as const

/** 打开时重置内部状态，现金实收默认填待付金额。 */
function resetCheckout() {
  payMethod.value = null
  checkoutError.value = ''
  wxPhase.value = 'scan'
  wxCode.value = ''
  wxFailure.value = ''
  cashReceivedText.value = checkoutDue.value > 0 ? (checkoutDue.value / 100).toFixed(2) : ''
}

watch(() => props.modelValue, (open) => {
  if (open) resetCheckout()
  else stopWxPolling()
})

/** 关闭结账弹窗时停掉微信轮询。 */
function closeCheckout() {
  stopWxPolling()
  emit('update:modelValue', false)
}

/** 选择支付方式；微信支付自动聚焦付款码输入框等扫码枪。 */
function chooseMethod(method: 'wechat' | 'cash') {
  payMethod.value = method
  checkoutError.value = ''
  if (method === 'wechat') {
    wxPhase.value = 'scan'
    wxCode.value = ''
    focusWxCode()
  }
}

/* 微信付款码（与快速收银同一套接口与轮询口径）。 */
const wxPhase = ref<'scan' | 'paying' | 'waiting' | 'failed'>('scan')
const wxCode = ref('')
const wxFailure = ref('')
const wxCodeInput = ref<unknown>(null)
let wxPollTimer: number | null = null
let wxPollCount = 0

function stopWxPolling() {
  if (wxPollTimer != null) {
    window.clearInterval(wxPollTimer)
    wxPollTimer = null
  }
}

function focusWxCode() {
  void nextTick(() => {
    const el = (wxCodeInput.value as { $el?: HTMLInputElement } | null)?.$el
    el?.focus()
  })
}

/** 提交付款码：草稿订单先确认；网络结果未知时转入轮询查单，不重复提交付款码。 */
async function submitWxCode() {
  const code = wxCode.value.trim()
  const orderId = checkoutOrderId.value
  if (!orderId || code.length < 10 || wxPhase.value === 'paying') return
  checkoutError.value = ''
  if (cashier.placedOrder?.status === 'draft') {
    const confirmed = await cashier.transitionOrder('confirmed')
    if (!confirmed) {
      checkoutError.value = cashier.error || '订单确认失败，暂时不能收款。'
      return
    }
  }
  wxPhase.value = 'paying'
  try {
    handleWxResult(await desktop.createWechatMicropayPayment(orderId, code))
  } catch {
    wxPhase.value = 'waiting'
    startWxPolling()
  }
}

function handleWxResult(result: WechatMicropayResultDTO) {
  if (result.status === 'succeeded') {
    stopWxPolling()
    const total = cashier.placedOrder?.totalAmount ?? placedDue.value
    const orderId = cashier.placedOrder?.id ?? ''
    const orderNo = cashier.placedOrder?.orderNo ?? ''
    emit('update:modelValue', false)
    cashier.showSaleSuccess({ orderId, orderNo, totalAmount: total, methodLabel: '微信支付' })
  } else if (result.status === 'failed' || result.status === 'closed') {
    stopWxPolling()
    wxFailure.value = result.failureReason || '收款失败，请重新扫码。'
    wxPhase.value = 'failed'
  } else {
    wxPhase.value = 'waiting'
    startWxPolling()
  }
}

function startWxPolling() {
  stopWxPolling()
  wxPollCount = 0
  const orderId = checkoutOrderId.value
  wxPollTimer = window.setInterval(async () => {
    wxPollCount += 1
    if (!orderId || !props.modelValue) {
      stopWxPolling()
      return
    }
    try {
      const result = await desktop.queryWechatMicropayPayment(orderId)
      if (result.status !== 'processing') {
        handleWxResult(result)
      } else if (wxPollCount >= 40) {
        stopWxPolling()
        wxFailure.value = '等待顾客付款超时。如顾客随后完成了付款，可在历史订单里查看这笔订单的支付状态。'
        wxPhase.value = 'failed'
      }
    } catch {
      if (wxPollCount >= 40) {
        stopWxPolling()
        wxFailure.value = '查询支付状态失败，请在历史订单里确认这笔订单。'
        wxPhase.value = 'failed'
      }
    }
  }, 2500)
}

function rescanWx() {
  wxPhase.value = 'scan'
  wxCode.value = ''
  wxFailure.value = ''
  focusWxCode()
}

/** 现金收款：桌台/取回订单整单结清，柜台外带创建订单并收款。 */
async function submitCashPay() {
  const due = checkoutDue.value
  if (cashReceivedCents.value === null) {
    checkoutError.value = '请输入有效的实收金额。'
    return
  }
  if (cashReceivedCents.value < due) {
    checkoutError.value = '实收金额不能少于应付金额。'
    return
  }
  checkoutError.value = ''
  const ok = cashier.openOrderId
    ? await cashier.payCurrentOrderCash(cashReceivedCents.value)
    : await cashier.checkout(cashReceivedCents.value, shell.orderNote)
  if (ok) {
    shell.orderNote = ''
    emit('update:modelValue', false)
  } else {
    checkoutError.value = cashier.error || '收款失败，请重试。'
  }
}

onBeforeUnmount(() => {
  stopWxPolling()
})
</script>

<template>
    <DsDialog
      :model-value="modelValue"
      title="结账"
      :show-confirm="false"
      :show-cancel="false"
      width="38rem"
      @update:model-value="(open) => { if (!open) closeCheckout() }"
    >
      <div class="grid gap-4">
        <div class="grid gap-1 rounded-ds-md bg-surface-secondary px-4 py-3 text-sm text-fg-secondary">
          <div class="flex justify-between"><span>订单</span><span class="text-fg">{{ cashier.placedOrder?.orderNo || '柜台外带（下单后生成）' }}</span></div>
          <div class="flex justify-between"><span>应付</span><span class="tabular-nums">{{ money(cashier.placedOrder?.totalAmount ?? checkoutDue) }}</span></div>
          <div v-if="cashier.placedOrder" class="flex justify-between"><span>已付</span><span class="tabular-nums">{{ money(cashier.placedOrder.payment?.paidAmount ?? 0) }}</span></div>
          <div class="flex items-end justify-between"><span>待付</span><strong class="text-amount text-fg tabular-nums">{{ money(checkoutDue) }}</strong></div>
        </div>

        <div class="grid grid-cols-3 gap-2">
          <button
            type="button"
            class="flex flex-col items-start gap-1 rounded-ds-md border border-solid px-3 py-3 text-left transition-colors disabled:cursor-not-allowed disabled:opacity-50"
            :class="payMethod === 'wechat' ? 'border-primary bg-primary-subtle' : 'border-border bg-surface hover:border-primary/50'"
            :disabled="!checkoutOrderId"
            :title="checkoutOrderId ? '' : '柜台外带暂不支持微信付款码，请用现金'"
            @click="chooseMethod('wechat')"
          >
            <PayBrandIcon brand="wechat" />
            <strong class="text-sm text-fg">微信支付</strong>
            <span class="text-xs text-fg-muted">{{ checkoutOrderId ? '扫顾客付款码' : '柜台外带暂不支持' }}</span>
          </button>
          <button
            type="button"
            class="flex flex-col items-start gap-1 rounded-ds-md border border-solid px-3 py-3 text-left transition-colors"
            :class="payMethod === 'cash' ? 'border-primary bg-primary-subtle' : 'border-border bg-surface hover:border-primary/50'"
            @click="chooseMethod('cash')"
          >
            <Banknote :size="18" class="text-success" />
            <strong class="text-sm text-fg">现金支付</strong>
            <span class="text-xs text-fg-muted">现金收款找零</span>
          </button>
          <button
            v-for="method in reservedMethods"
            :key="method.key"
            type="button"
            disabled
            class="flex cursor-not-allowed flex-col items-start gap-1 rounded-ds-md border border-solid border-border bg-surface px-3 py-3 text-left opacity-50"
          >
            <PayBrandIcon :brand="method.brand" />
            <strong class="text-sm text-fg">{{ method.label }}</strong>
            <span class="text-xs text-fg-muted">{{ method.hint }}</span>
          </button>
        </div>

        <div v-if="payMethod === 'wechat'" class="grid gap-3 border-t border-border pt-4">
          <template v-if="wxPhase === 'scan' || wxPhase === 'paying'">
            <p class="m-0 text-xs text-fg-muted">请让顾客打开微信「付款码」，用扫码枪扫描（扫码后自动提交），或手动输入付款码后回车。</p>
            <Input
              ref="wxCodeInput"
              v-model="wxCode"
              inputmode="numeric"
              autocomplete="off"
              placeholder="扫描或输入顾客付款码"
              :disabled="wxPhase === 'paying'"
              @keyup.enter="submitWxCode"
            />
            <DsButton class="h-11 w-full" :disabled="wxCode.trim().length < 10 || wxPhase === 'paying'" @click="submitWxCode">
              <LoaderCircle v-if="wxPhase === 'paying'" :size="16" class="animate-spin motion-reduce:animate-none" />
              {{ wxPhase === 'paying' ? '正在提交…' : `确认收款 ${money(checkoutDue)}` }}
            </DsButton>
          </template>
          <div v-else-if="wxPhase === 'waiting'" class="grid justify-items-center gap-3 py-2 text-center">
            <LoaderCircle :size="32" class="animate-spin text-primary motion-reduce:animate-none" />
            <strong class="text-fg">等待顾客在手机上确认付款…</strong>
            <p class="m-0 text-sm text-fg-muted">金额 {{ money(checkoutDue) }} · 顾客确认后会自动进入结账成功页。</p>
          </div>
          <div v-else class="grid justify-items-center gap-3 py-2 text-center">
            <XCircle :size="36" class="text-danger" />
            <strong class="text-fg">收款未完成</strong>
            <p class="m-0 text-sm text-fg-secondary">{{ wxFailure }}</p>
            <DsButton class="h-11 w-full" @click="rescanWx">重新扫码</DsButton>
          </div>
        </div>

        <div v-else-if="payMethod === 'cash'" class="grid gap-3 border-t border-border pt-4">
          <template v-if="cashier.shift">
            <div class="grid gap-2">
              <Label for="checkout-received">现金实收（元）</Label>
              <AmountKeypadInput id="checkout-received" v-model="cashReceivedText" placement="top" input-class="text-lg font-semibold" :quick-amounts="[10, 20, 50, 100]" :exact-amount="checkoutDue / 100" />
            </div>
            <div class="flex items-end justify-between text-sm">
              <span class="text-fg-secondary">实收金额</span>
              <strong class="tabular-nums text-fg">{{ money(cashReceivedCents ?? 0) }}</strong>
            </div>
            <div v-if="cashReceivedCents !== null && cashReceivedCents >= checkoutDue && checkoutDue" class="flex items-center justify-between text-sm">
              <span class="text-fg-secondary">预计找零</span>
              <strong class="tabular-nums text-success">{{ money(cashReceivedCents - checkoutDue) }}</strong>
            </div>
            <DsButton class="h-11 w-full" :disabled="cashier.loading || cashReceivedCents === null || cashReceivedCents < checkoutDue" @click="submitCashPay">
              <Banknote :size="17" />确认收款 {{ money(checkoutDue) }}
            </DsButton>
          </template>
          <div v-else class="grid justify-items-center gap-3 py-2 text-center">
            <p class="m-0 text-sm text-fg-secondary">现金支付需要先开班。</p>
            <DsButton variant="secondary" :disabled="!cashier.canOpenShift" @click="shell.prepareShift">去开班</DsButton>
          </div>
        </div>

        <p v-if="checkoutError" class="m-0 rounded-ds-md bg-danger-subtle px-3 py-2 text-sm text-danger">{{ checkoutError }}</p>
      </div>
    </DsDialog>
</template>
