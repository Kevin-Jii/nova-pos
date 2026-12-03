<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { desktop } from '@/api/desktop'
import { money, parseYuan } from '@/lib/money'
import { DsButton, DsDialog, DsStatusTag } from '@/design-system/components'
import type { CashRefundDTO, CashRefundablePaymentDTO, OrderCashRefundContextDTO } from '@/types/desktop'

const cashier = useCashierStore()
const context = ref<OrderCashRefundContextDTO | null>(null)
const queue = ref<CashRefundDTO[]>([])
const selectedOrderId = ref('')
const selectedPaymentId = ref('')
const amountYuan = ref('')
const reason = ref('')
const busy = ref(false)
const localError = ref('')
const notice = ref('')
const rejectingId = ref('')
const rejectionReason = ref('')

const statusLabels: Record<string, string> = { pending: '待审批', approved: '已批准', rejected: '已拒绝', completed: '已完成' }
const statusTones: Record<string, 'warning' | 'info' | 'danger' | 'success' | 'neutral'> = {
  pending: 'warning', approved: 'info', rejected: 'danger', completed: 'success',
}

const selectedPayment = computed(() => context.value?.payments.find((item) => item.paymentTransactionId === selectedPaymentId.value) ?? null)
const requestedCents = computed(() => parseYuan(amountYuan.value))
const amountTooHigh = computed(() => requestedCents.value !== null && selectedPayment.value !== null && requestedCents.value > selectedPayment.value.refundableAmount)
const canSubmit = computed(() => Boolean(
  cashier.canRequestCashRefund && selectedOrderId.value && selectedPayment.value && selectedPayment.value.refundableAmount > 0
    && requestedCents.value !== null && requestedCents.value >= 1 && !amountTooHigh.value && reason.value.trim() && !busy.value,
))

/** 本班订单按钮优先显示服务端订单号。 */
function ticketLabel(orderId: string, amount: number) {
  const orderNo = context.value?.orderId === orderId ? context.value.orderNo : ''
  return `${orderNo || orderId} · ${money(amount)}`
}

/** 把错误对象转成对话框里的提示。 */
function messageOf(cause: unknown) {
  if (cause instanceof Error && cause.message) return cause.message
  return '操作失败，请稍后重试。'
}

/** 选中一笔现金支付，并把金额填成服务端给出的可退余额。 */
function selectPayment(payment: CashRefundablePaymentDTO) {
  selectedPaymentId.value = payment.paymentTransactionId
  amountYuan.value = (payment.refundableAmount / 100).toFixed(2)
}

/** 读取这张订单的可退现金。金额以服务端结果为准。 */
async function loadContext(orderId: string) {
  if (!cashier.canRequestCashRefund || !orderId) {
    context.value = null
    return
  }
  const next = await desktop.getOrderCashRefund(orderId)
  context.value = { ...next, payments: next.payments ?? [] }
  const current = context.value.payments.find((item) => item.paymentTransactionId === selectedPaymentId.value) ?? context.value.payments[0]
  if (current) selectPayment(current)
  else {
    selectedPaymentId.value = ''
    amountYuan.value = ''
  }
}

/** 读取待审批和已批准的退款。 */
async function loadQueue() {
  const page = await desktop.listCashRefunds({ page: 1, pageSize: 50 })
  queue.value = page.items ?? []
}

/** 打开对话框时加载队列，并尽量定位到刚收的订单。 */
async function reload() {
  busy.value = true
  localError.value = ''
  try {
    await loadQueue()
    if (selectedOrderId.value) await loadContext(selectedOrderId.value)
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

/** 选择本班已收订单。 */
async function chooseOrder(orderId: string) {
  selectedOrderId.value = orderId
  notice.value = ''
  localError.value = ''
  busy.value = true
  try {
    await loadContext(orderId)
  } catch (cause) {
    context.value = null
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

/** 提交本次退款申请。只发送申请金额，不发送客户端计算的可退合计。 */
async function submitRequest() {
  if (!canSubmit.value || !selectedPayment.value || requestedCents.value === null) return
  busy.value = true
  localError.value = ''
  notice.value = ''
  try {
    const result = await desktop.requestCashRefund({
      orderId: selectedOrderId.value,
      paymentTransactionId: selectedPayment.value.paymentTransactionId,
      amount: requestedCents.value,
      reason: reason.value.trim(),
    })
    reason.value = ''
    notice.value = result.refund.status === 'approved'
      ? '本店不需要审批，退款已批准。完成退款后，钱箱会记一笔负数，并计入当班预期现金。'
      : '退款申请已提交，等待审批。退菜不会把这笔钱退回。'
    await loadQueue()
    await loadContext(selectedOrderId.value)
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

/** 批准或拒绝待审批退款。拒绝必须填写原因。 */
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
    notice.value = approve ? '已批准。有退款权限的收银员可以在本班完成退款。' : '已拒绝。这笔金额不再占用可退余额。'
    await loadQueue()
    if (selectedOrderId.value) await loadContext(selectedOrderId.value)
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

/** 在当前班次完成已批准的退款。 */
async function complete(refund: CashRefundDTO) {
  if (!cashier.canRequestCashRefund || refund.status !== 'approved') return
  if (!cashier.shift?.id) {
    localError.value = '请先开班后再完成退款。'
    return
  }
  busy.value = true
  localError.value = ''
  notice.value = ''
  try {
    const result = await desktop.completeCashRefund({ refundId: refund.id, shiftId: cashier.shift.id })
    notice.value = `已退回 ${money(result.transaction.amount)}。钱箱已记一笔负数，并计入当班预期现金。`
    await loadQueue()
    if (selectedOrderId.value) await loadContext(selectedOrderId.value)
  } catch (cause) {
    localError.value = messageOf(cause)
  } finally {
    busy.value = false
  }
}

watch(() => cashier.showCashRefund, (open) => {
  if (!open) return
  notice.value = ''
  localError.value = ''
  reason.value = ''
  rejectingId.value = ''
  rejectionReason.value = ''
  selectedOrderId.value = cashier.refundFocusOrderId || cashier.paidTickets[0]?.orderId || ''
  void reload()
})
</script>

<template>
  <DsDialog
    :model-value="cashier.showCashRefund"
    title="现金退款"
    :show-confirm="false"
    :show-cancel="false"
    width="44rem"
    @update:model-value="(open) => { if (!open) cashier.showCashRefund = false }"
  >
    <div class="ds-root grid gap-4 text-sm text-fg">
      <p class="m-0 text-fg-secondary">从已现金收款的订单申请退款。退菜只记录菜品退回，不会把钱退回。完成退款才会写入钱箱负数流水，并计入当班预期现金。</p>
      <p v-if="localError" class="m-0 rounded-ds-md bg-danger-subtle px-3 py-2 text-danger">{{ localError }}</p>
      <p v-if="notice" class="m-0 rounded-ds-md bg-success-subtle px-3 py-2 text-success">{{ notice }}</p>

      <section v-if="cashier.canRequestCashRefund" class="grid gap-3">
        <h3 class="m-0 text-sm font-semibold">从订单申请</h3>
        <p v-if="!cashier.paidTickets.length" class="m-0 text-fg-muted">本班还没有在这台收银机上收过现金。收完一单后可以从那张订单发起退款。</p>
        <div v-else class="flex flex-wrap gap-2">
          <DsButton v-for="ticket in cashier.paidTickets" :key="ticket.orderId" :variant="selectedOrderId === ticket.orderId ? 'primary' : 'secondary'" :disabled="busy" @click="chooseOrder(ticket.orderId)">
            {{ ticketLabel(ticket.orderId, ticket.amount) }}
          </DsButton>
        </div>
        <p v-if="context" class="m-0 text-fg-secondary">
          订单 {{ context.orderNo || context.orderId }}。
          {{ context.refundApprovalRequired ? '本店现金退款需要审批，使用门店设置里的同一条规则。' : '本店现金退款不需要审批，提交后直接记为已批准。' }}
        </p>
        <p v-if="context && !context.payments.length" class="m-0 text-fg-muted">这张订单没有可退的现金收款。</p>
        <div v-for="payment in context?.payments ?? []" :key="payment.paymentTransactionId" class="rounded-ds-md border border-border p-3">
          <label class="flex cursor-pointer items-start gap-2">
            <input class="mt-1" type="radio" name="cash-refund-payment" :checked="selectedPaymentId === payment.paymentTransactionId" :disabled="busy" @change="selectPayment(payment)" />
            <span>
              <strong class="block">现金 {{ money(payment.amount) }}</strong>
              <span class="text-xs text-fg-muted">已占用 {{ money(payment.reservedAmount) }}，还可退 {{ money(payment.refundableAmount) }}</span>
            </span>
          </label>
        </div>
        <div v-if="selectedPayment" class="grid gap-3">
          <div class="grid gap-2">
            <Label for="refund-amount">退款金额（元）</Label>
            <Input id="refund-amount" v-model="amountYuan" inputmode="decimal" :disabled="busy || selectedPayment.refundableAmount < 1" />
            <p v-if="amountTooHigh" class="m-0 text-xs text-danger">不能超过这笔现金还可退的 {{ money(selectedPayment.refundableAmount) }}。</p>
          </div>
          <div class="grid gap-2">
            <Label for="refund-reason">退款原因</Label>
            <Textarea id="refund-reason" v-model="reason" maxlength="500" placeholder="必填，例如客人不想要了" :disabled="busy" />
          </div>
          <DsButton :disabled="!canSubmit" @click="submitRequest">提交退款申请</DsButton>
        </div>
      </section>

      <section class="grid gap-3">
        <h3 class="m-0 text-sm font-semibold">待处理退款</h3>
        <p v-if="!queue.length" class="m-0 text-fg-muted">没有待审批或已批准的退款。</p>
        <div v-for="refund in queue" :key="refund.id" class="grid gap-2 rounded-ds-md border border-border p-3">
          <div class="flex items-center justify-between gap-3">
            <div class="min-w-0">
              <strong class="block">{{ refund.refundNo || refund.id }} · {{ money(refund.requestedAmount) }}</strong>
              <span class="text-xs text-fg-muted">订单 {{ refund.orderId }} · {{ refund.reason }}</span>
            </div>
            <DsStatusTag :tone="statusTones[refund.status] || 'neutral'">{{ statusLabels[refund.status] || refund.status }}</DsStatusTag>
          </div>
          <div v-if="refund.status === 'pending' && cashier.canApproveCashRefund" class="flex flex-wrap items-center gap-2">
            <DsButton variant="secondary" :disabled="busy" @click="decide(refund, true)">批准</DsButton>
            <DsButton variant="danger" :disabled="busy" @click="rejectingId = refund.id">拒绝</DsButton>
          </div>
          <div v-if="rejectingId === refund.id" class="grid gap-2">
            <Label :for="`reject-${refund.id}`">拒绝原因</Label>
            <Textarea :id="`reject-${refund.id}`" v-model="rejectionReason" maxlength="500" placeholder="必填" :disabled="busy" />
            <DsButton variant="danger" :disabled="busy || !rejectionReason.trim()" @click="decide(refund, false)">确认拒绝</DsButton>
          </div>
          <p v-if="refund.status === 'pending' && !cashier.canApproveCashRefund" class="m-0 text-xs text-fg-muted">等待有审批权限的人处理。申请和审批是分开的权限。</p>
          <div v-if="refund.status === 'approved' && cashier.canRequestCashRefund">
            <DsButton :disabled="busy || !cashier.shift" @click="complete(refund)">完成退款</DsButton>
            <p v-if="!cashier.shift" class="m-0 mt-2 text-xs text-warning">请先开班后再把钱退出钱箱。</p>
          </div>
          <p v-else-if="refund.status === 'approved'" class="m-0 text-xs text-fg-muted">已批准。完成退款需要现金退款权限，和审批权限分开。</p>
        </div>
      </section>
    </div>
  </DsDialog>
</template>
