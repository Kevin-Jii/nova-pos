<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref } from 'vue'
import { DsButton, DsDialog } from '@/design-system/components'
import { desktop } from '@/api/desktop'

/**
 * 收款成功弹窗（全局唯一）：由 App 按 cashier.saleSuccess 条件挂载，
 * 挂载即开始 3 秒倒计时；倒计时结束或点「返回桌台」后先清成功状态销毁弹窗实例，
 * 实例销毁后才返回桌台楼面。现金与微信收款共用，数据来自 store 的 saleSuccess。
 */
const cashier = useCashierStore()
const info = cashier.saleSuccess!
const countdown = ref(3)
let finished = false
// 结账小票按需打印：先问顾客是否需要小票，选完才开始倒计时返回。
const receiptChoice = ref<'pending' | 'printing' | 'printed' | 'skipped'>(info.orderId ? 'pending' : 'skipped')
let timer: number | undefined

function startCountdown() {
  if (timer !== undefined) return
  timer = window.setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) void finish()
  }, 1000)
}
if (receiptChoice.value === 'skipped') startCountdown()

async function printReceipt() {
  if (!info.orderId || receiptChoice.value !== 'pending') return
  receiptChoice.value = 'printing'
  try {
    await desktop.printOrderReceipt(info.orderId)
    receiptChoice.value = 'printed'
  } catch {
    receiptChoice.value = 'pending'
    return
  }
  startCountdown()
}
function skipReceipt() {
  receiptChoice.value = 'skipped'
  startCountdown()
}

onBeforeUnmount(() => { if (timer !== undefined) window.clearInterval(timer) })

async function finish() {
  if (finished) return
  finished = true
  if (timer !== undefined) window.clearInterval(timer)
  // 先销毁弹窗实例，再返回桌台（收款时不清状态，就是为了等这一步）。
  cashier.clearSaleSuccess()
  await nextTick()
  await cashier.completeSaleSuccessReturn()
}
</script>

<template>
  <DsDialog
    :model-value="true"
    title="收款成功"
    :show-close="false"
    :close-on-esc="false"
    :close-on-overlay="false"
    hide-footer
    width="26rem"
    @update:model-value="(v: boolean) => { if (!v) void finish() }"
  >
    <div class="flex flex-col items-center py-2 text-center">
      <div class="success-pop grid h-20 w-20 place-items-center rounded-full bg-success-subtle text-success">
        <svg viewBox="0 0 52 52" class="success-svg" aria-hidden="true">
          <circle cx="26" cy="26" r="24" />
          <path d="M15 27l7.5 7.5L37 19" />
        </svg>
      </div>
      <p class="m-0 mt-4 text-sm text-fg-muted">{{ info.methodLabel }}<template v-if="info.orderNo || info.orderId"> · 订单 {{ info.orderNo || info.orderId }}</template></p>
      <div class="mt-4 w-full space-y-3 rounded-ds-md bg-surface-secondary p-4 text-left">
        <div class="flex justify-between text-sm"><span class="text-fg-secondary">订单金额</span><strong class="tabular-nums text-fg">{{ money(info.totalAmount) }}</strong></div>
        <div v-if="info.receivedAmount !== undefined" class="flex justify-between text-sm"><span class="text-fg-secondary">现金实收</span><strong class="tabular-nums text-fg">{{ money(info.receivedAmount) }}</strong></div>
        <div v-if="info.changeAmount !== undefined" class="flex justify-between text-sm"><span class="text-fg-secondary">找零</span><strong class="tabular-nums text-success">{{ money(info.changeAmount) }}</strong></div>
      </div>
      <p class="m-0 mt-3 text-xs text-fg-muted">桌台已自动清台。如需退款，可从历史订单或右上角菜单的「现金退款」进入。</p>
      <template v-if="receiptChoice === 'pending' || receiptChoice === 'printing'">
        <p class="m-0 mt-4 text-sm font-medium text-fg">是否需要结账小票？</p>
        <div class="mt-3 grid w-full grid-cols-2 gap-3">
          <DsButton class="h-12 text-base" :disabled="receiptChoice === 'printing'" @click="void printReceipt()">{{ receiptChoice === 'printing' ? '打印中…' : '打印小票' }}</DsButton>
          <DsButton class="h-12 text-base" variant="secondary" :disabled="receiptChoice === 'printing'" @click="skipReceipt">不需要</DsButton>
        </div>
      </template>
      <p v-else-if="receiptChoice === 'printed'" class="m-0 mt-4 text-sm text-success">小票已发送到前台打印机</p>
      <DsButton v-if="receiptChoice === 'printed' || receiptChoice === 'skipped'" class="mt-4 h-12 text-base" block @click="void finish()">返回桌台（{{ countdown }}s）</DsButton>
    </div>
  </DsDialog>
</template>

<style scoped>
.success-svg {
  width: 46px;
  height: 46px;
}
.success-svg circle {
  fill: none;
  stroke: currentColor;
  stroke-width: 2.5;
  stroke-dasharray: 151;
  stroke-dashoffset: 151;
  animation: success-draw-circle 0.5s ease-out forwards;
}
.success-svg path {
  fill: none;
  stroke: currentColor;
  stroke-width: 3.5;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-dasharray: 40;
  stroke-dashoffset: 40;
  animation: success-draw-check 0.35s 0.4s ease-out forwards;
}
.success-pop {
  animation: success-pop 0.45s cubic-bezier(0.2, 1.4, 0.4, 1) both;
}
@keyframes success-draw-circle {
  to { stroke-dashoffset: 0; }
}
@keyframes success-draw-check {
  to { stroke-dashoffset: 0; }
}
@keyframes success-pop {
  from { transform: scale(0.6); opacity: 0; }
  to { transform: scale(1); opacity: 1; }
}
@media (prefers-reduced-motion: reduce) {
  .success-svg circle,
  .success-svg path {
    animation: none;
    stroke-dashoffset: 0;
  }
  .success-pop {
    animation: none;
  }
}
</style>
