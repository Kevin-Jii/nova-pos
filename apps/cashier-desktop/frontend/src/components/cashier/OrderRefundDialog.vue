<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { desktop } from '@/api/desktop'
import { money } from '@/lib/money'
import { paymentChannelLabel, refundChannelLabel, refundChannelTone, refundStatusLabel, refundStatusTone } from '@/lib/orderHistory'
import { messageOf } from '@/lib/errors'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import type { CashRefundDTO, CashRefundablePaymentDTO, OrderRefundContextDTO, OrderRefundItemDTO } from '@/types/desktop'

const props = defineProps<{ modelValue: boolean; orderId: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; changed: [] }>()

const cashier = useCashierStore()
const context = ref<OrderRefundContextDTO | null>(null)
const selectedPaymentId = ref('')
const mode = ref<'full' | 'items'>('full')
const qtyById = ref<Record<string, number>>({})
const reason = ref('')
const busy = ref(false)
const loading = ref(false)
const localError = ref('')
const notice = ref('')
const rejectingId = ref('')
const rejectionReason = ref('')

const statusTones: Record<string, 'warning' | 'info' | 'danger' | 'success' | 'neutral'> = {
  pending: 'warning', approved: 'info', rejected: 'danger', completed: 'success',
}

const selectedPayment = computed(() => context.value?.payments.find((item) => item.paymentTransactionId === selectedPaymentId.value) ?? null)
const paymentById = computed(() => {
  const map = new Map<string, CashRefundablePaymentDTO>()
  for (const payment of context.value?.payments ?? []) map.set(payment.paymentTransactionId, payment)
  return map
})
const allRefunds = computed(() => (context.value?.payments ?? []).flatMap((payment) => payment.refunds ?? []))

/** 按服务端同口径估算一行菜品本次退款金额（剩余比例，退满取全部剩余）。 */
function lineAmount(item: OrderRefundItemDTO, qty: number) {
  const remainingQty = item.refundableQuantity
  const remainingAmount = item.totalAmount - item.refundedAmount
  if (qty <= 0 || remainingQty <= 0 || remainingAmount <= 0) return 0
  if (qty >= remainingQty) return remainingAmount
  return Math.floor((remainingAmount * qty) / remainingQty)
}

const selectedItems = computed(() =>
  (context.value?.items ?? [])
    .filter((item) => (qtyById.value[item.id] ?? 0) > 0)
    .map((item) => ({ item, qty: qtyById.value[item.id] })),
)
const itemsAmount = computed(() => selectedItems.value.reduce((sum, entry) => sum + lineAmount(entry.item, entry.qty), 0))
const totalRefundable = computed(() => (context.value?.payments ?? []).reduce((sum, p) => sum + Math.max(0, p.refundableAmount), 0))
const submitAmount = computed(() => (mode.value === 'full' ? totalRefundable.value : itemsAmount.value))
const amountTooHigh = computed(() => mode.value === 'items' && Boolean(selectedPayment.value) && submitAmount.value > (selectedPayment.value?.refundableAmount ?? 0))
const canSubmit = computed(() => Boolean(
  cashier.canRequestCashRefund && selectedPayment.value && (mode.value === 'full' ? totalRefundable.value > 0 : selectedPayment.value.refundableAmount > 0)
    && submitAmount.value >= 1 && !amountTooHigh.value && reason.value.trim() && !busy.value
    && (mode.value === 'full' || selectedItems.value.length > 0),
))


function selectPayment(payment: CashRefundablePaymentDTO) {
  selectedPaymentId.value = payment.paymentTransactionId
}

function setQty(item: OrderRefundItemDTO, qty: number) {
  const clamped = Math.max(0, Math.min(item.refundableQuantity, Math.floor(qty) || 0))
  qtyById.value = { ...qtyById.value, [item.id]: clamped }
}

async function loadContext() {
  if (!props.orderId) return
  loading.value = true
  try {
    const next = await desktop.getOrderRefundContext(props.orderId)
    context.value = { ...next, payments: next.payments ?? [], items: next.items ?? [] }
    const current = context.value.payments.find((item) => item.paymentTransactionId === selectedPaymentId.value)
      ?? context.value.payments.find((item) => item.refundableAmount > 0)
      ?? context.value.payments[0]
    selectedPaymentId.value = current?.paymentTransactionId ?? ''
  } catch (cause) {
    context.value = null
    localError.value = messageOf(cause)
  } finally {
    loading.value = false
  }
}

async function submitRequest() {
  if (!canSubmit.value || !selectedPayment.value) return
  busy.value = true
  localError.value = ''
  notice.value = ''
  try {
    const result = await desktop.requestOrderRefund({
      orderId: props.orderId,
      paymentTransactionId: selectedPayment.value.paymentTransactionId,
      fullRefund: mode.value === 'full',
      items: mode.value === 'full' ? [] : selectedItems.value.map((entry) => ({ orderItemId: entry.item.id, quantity: entry.qty })),
      reason: reason.value.trim(),
    })
    reason.value = ''
    qtyById.value = {}
    notice.value = result.refund.status === 'approved'
      ? '本店不需要审批，退款已批准。在下方点「完成退款」即可真正退钱。'
      : '退款申请已提交，等待审批。退菜不会把这笔钱退回。'
    await loadContext()
    emit('changed')
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

async function decide(refund: CashRefundDTO, approve: boolean) {
  if (!cashier.canApproveCashRefund || refund.status !== 'pending') return
  const rejection = rejectionReason.value.trim()
  if (!approve && !rejection) {
    localError.value = '请填写拒绝原因。'
    rejectingId.value = refund.id
    return
  }
  busy.value = true
  localError.value = ''
  notice.value = ''
  try {
    await desktop.decideCashRefund({ refundId: refund.id, approve, rejectionReason: approve ? '' : rejection })
    rejectingId.value = ''
    rejectionReason.value = ''
    notice.value = approve ? '已批准。可以继续完成退款。' : '已拒绝。这笔金额不再占用可退余额。'
    await loadContext()
    emit('changed')
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

async function complete(refund: CashRefundDTO) {
  if (!cashier.canRequestCashRefund || refund.status !== 'approved') return
  const payment = paymentById.value.get(refund.paymentTransactionId)
  const isWechat = payment?.channel === 'wechat_jsapi' || payment?.channel === 'wechat_micropay'
  if (!isWechat && !cashier.shift?.id) {
    localError.value = '现金退款需要先开班后再完成。'
    return
  }
  busy.value = true
  localError.value = ''
  notice.value = ''
  try {
    if (isWechat) {
      const result = await desktop.completeWechatRefund(refund.id)
      notice.value = result.channelStatus === 'success'
        ? `已通过微信原路退回 ${money(refund.requestedAmount)}。`
        : `已提交微信退款 ${money(refund.requestedAmount)}，微信处理中，到账状态会自动更新。`
    } else {
      const result = await desktop.completeCashRefund({ refundId: refund.id, shiftId: cashier.shift!.id })
      notice.value = `已退回 ${money(result.transaction.amount)}。钱箱已记一笔负数，并计入当班预期现金。`
    }
    await loadContext()
    emit('changed')
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

watch(() => props.modelValue, (open) => {
  if (!open) return
  localError.value = ''
  notice.value = ''
  reason.value = ''
  qtyById.value = {}
  mode.value = 'full'
  rejectingId.value = ''
  rejectionReason.value = ''
  void loadContext()
})
</script>

<template>
  <DsDialog
    :model-value="modelValue"
    title="订单退款"
    :show-confirm="false"
    :show-cancel="false"
    width="46rem"
    @update:model-value="(open) => emit('update:modelValue', open)"
  >
    <div class="ds-root grid gap-4 text-sm text-fg">
      <p class="m-0 text-fg-secondary">整单退款把现金与微信全部渠道一起退回（不允许只退一部分渠道）；退菜按菜品勾选单独退该菜金额，金额由服务端按行金额计算，已退过的菜不能重复退。现金沿用申请、审批、完成三段流；微信在完成时调微信退款原路退回。</p>
      <p v-if="localError" class="m-0 rounded-ds-md bg-danger-subtle px-3 py-2 text-danger">{{ localError }}</p>
      <p v-if="notice" class="m-0 rounded-ds-md bg-success-subtle px-3 py-2 text-success">{{ notice }}</p>
      <p v-if="loading" class="m-0 text-fg-muted">正在载入可退信息…</p>

      <template v-else-if="context">
        <p class="m-0 text-fg-secondary">
          订单 {{ context.orderNo || context.orderId }}。
          {{ context.refundApprovalRequired ? '本店退款需要审批。' : '本店退款不需要审批，提交后直接记为已批准。' }}
        </p>

        <section v-if="cashier.canRequestCashRefund" class="grid gap-3">
          <h3 class="m-0 text-sm font-semibold">从支付笔发起</h3>
          <p v-if="!context.payments.length" class="m-0 text-fg-muted">这张订单没有已成功的支付。</p>
          <div v-for="payment in context.payments" :key="payment.paymentTransactionId" class="rounded-ds-md border border-border p-3">
            <label class="flex cursor-pointer items-start gap-2">
              <input class="mt-1" type="radio" name="order-refund-payment" :checked="selectedPaymentId === payment.paymentTransactionId" :disabled="busy" @change="selectPayment(payment)" />
              <span>
                <strong class="block">{{ paymentChannelLabel(payment.channel) }} {{ money(payment.amount) }}</strong>
                <span class="text-xs text-fg-muted">已占用 {{ money(payment.reservedAmount) }}，还可退 {{ money(payment.refundableAmount) }}</span>
              </span>
            </label>
          </div>

          <template v-if="selectedPayment">
            <div class="flex flex-wrap gap-1">
              <DsButton :variant="mode === 'full' ? 'primary' : 'secondary'" :disabled="busy" @click="mode = 'full'">整单退款</DsButton>
              <DsButton :variant="mode === 'items' ? 'primary' : 'secondary'" :disabled="busy" @click="mode = 'items'">按菜品退款</DsButton>
            </div>
            <p v-if="mode === 'full'" class="m-0 text-fg-secondary">将退全部渠道的可退余额合计 {{ money(totalRefundable) }}（现金退现金、微信原路退），全部菜品记为已退。</p>
            <div v-else class="grid gap-2">
              <p v-if="!context.items.length" class="m-0 text-fg-muted">这张订单没有可退的菜品。</p>
              <div v-for="item in context.items" :key="item.id" class="flex items-center justify-between gap-3 rounded-ds-md border border-border px-3 py-2">
                <span class="min-w-0">
                  <span class="block truncate">{{ item.productName }}<template v-if="item.skuName"> · {{ item.skuName }}</template></span>
                  <span class="text-xs text-fg-muted">共 {{ item.quantity }} 份 · {{ money(item.totalAmount) }}<template v-if="item.refundedQuantity"> · 已退 {{ item.refundedQuantity }} 份</template></span>
                </span>
                <span class="flex shrink-0 items-center gap-1">
                  <button type="button" class="h-7 w-7 rounded-ds-md border border-solid border-border bg-surface text-fg disabled:opacity-40" :disabled="busy || (qtyById[item.id] ?? 0) <= 0" @click="setQty(item, (qtyById[item.id] ?? 0) - 1)">−</button>
                  <span class="w-8 text-center tabular-nums">{{ qtyById[item.id] ?? 0 }}</span>
                  <button type="button" class="h-7 w-7 rounded-ds-md border border-solid border-border bg-surface text-fg disabled:opacity-40" :disabled="busy || (qtyById[item.id] ?? 0) >= item.refundableQuantity" @click="setQty(item, (qtyById[item.id] ?? 0) + 1)">+</button>
                  <span class="w-16 text-right text-xs text-fg-muted">/ {{ item.refundableQuantity }} 可退</span>
                </span>
              </div>
              <p class="m-0 text-fg-secondary">所选菜品退款合计 {{ money(itemsAmount) }}<span v-if="amountTooHigh" class="text-danger">，超过该笔支付可退的 {{ money(selectedPayment.refundableAmount) }}，请减少菜品或换一笔支付。</span></p>
            </div>
            <div class="grid gap-2">
              <Label for="order-refund-reason">退款原因</Label>
              <Textarea id="order-refund-reason" v-model="reason" maxlength="500" placeholder="必填，例如客人不想要了" :disabled="busy" />
            </div>
            <DsButton :disabled="!canSubmit" @click="submitRequest">提交退款申请 · {{ money(submitAmount) }}</DsButton>
          </template>
        </section>

        <section class="grid gap-3">
          <h3 class="m-0 text-sm font-semibold">本单退款记录</h3>
          <p v-if="!allRefunds.length" class="m-0 text-fg-muted">还没有退款记录。</p>
          <div v-for="refund in allRefunds" :key="refund.id" class="grid gap-2 rounded-ds-md border border-border p-3">
            <div class="flex items-center justify-between gap-3">
              <div class="min-w-0">
                <strong class="block">{{ refund.refundNo || refund.id }} · {{ money(refund.requestedAmount) }} · {{ paymentChannelLabel(paymentById.get(refund.paymentTransactionId)?.channel || '') }}</strong>
                <span class="text-xs text-fg-muted">{{ refund.reason }}</span>
              </div>
              <div class="flex shrink-0 flex-wrap items-center gap-1">
                <DsStatusTag :tone="statusTones[refund.status] || refundStatusTone(refund.status)">{{ refundStatusLabel(refund.status) }}</DsStatusTag>
                <DsStatusTag v-if="refund.channelStatus" :tone="refundChannelTone(refund.channelStatus)">{{ refundChannelLabel(refund.channelStatus) }}</DsStatusTag>
              </div>
            </div>
            <div v-if="refund.status === 'pending' && cashier.canApproveCashRefund" class="flex flex-wrap items-center gap-2">
              <DsButton variant="secondary" :disabled="busy" @click="decide(refund, true)">批准</DsButton>
              <DsButton variant="danger" :disabled="busy" @click="rejectingId = refund.id">拒绝</DsButton>
            </div>
            <div v-if="rejectingId === refund.id" class="grid gap-2">
              <Label :for="`order-reject-${refund.id}`">拒绝原因</Label>
              <Textarea :id="`order-reject-${refund.id}`" v-model="rejectionReason" maxlength="500" placeholder="必填" :disabled="busy" />
              <DsButton variant="danger" :disabled="busy || !rejectionReason.trim()" @click="decide(refund, false)">确认拒绝</DsButton>
            </div>
            <p v-if="refund.status === 'pending' && !cashier.canApproveCashRefund" class="m-0 text-xs text-fg-muted">等待有审批权限的人处理。</p>
            <div v-if="refund.status === 'approved' && cashier.canRequestCashRefund">
              <DsButton :disabled="busy" @click="complete(refund)">完成退款</DsButton>
              <p v-if="paymentById.get(refund.paymentTransactionId)?.channel === 'cash' && !cashier.shift" class="m-0 mt-2 text-xs text-warning">现金退款请先开班后再完成。</p>
            </div>
          </div>
        </section>
      </template>
    </div>
  </DsDialog>
</template>
