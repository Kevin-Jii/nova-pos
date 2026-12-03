<script setup lang="ts">
import { Check } from '@lucide/vue'
import { DsButton } from '@/design-system/components'

const cashier = useCashierStore()
</script>

<template>
  <Dialog :open="Boolean(cashier.lastSale)" @update:open="(v: boolean) => { if (!v) cashier.lastSale = null }">
    <DialogContent class="sm:max-w-md">
      <DialogHeader class="items-center text-center">
        <div class="mb-2 grid h-14 w-14 place-items-center rounded-full bg-success-subtle text-success">
          <Check :size="28" />
        </div>
        <DialogTitle>收款成功</DialogTitle>
        <DialogDescription>订单 {{ cashier.lastSale?.order.id }}</DialogDescription>
      </DialogHeader>
      <div class="space-y-3 rounded-ds-md bg-surface-secondary p-4">
        <div class="flex justify-between text-sm"><span class="text-fg-secondary">订单金额</span><strong class="tabular-nums text-fg">{{ money(cashier.lastSale?.order.totalAmount) }}</strong></div>
        <div class="flex justify-between text-sm"><span class="text-fg-secondary">现金实收</span><strong class="tabular-nums text-fg">{{ money(cashier.lastSale?.payment.receivedAmount) }}</strong></div>
        <div class="flex justify-between text-sm"><span class="text-fg-secondary">找零</span><strong class="tabular-nums text-success">{{ money(cashier.lastSale?.payment.changeAmount) }}</strong></div>
      </div>
      <DialogFooter class="gap-2 sm:flex-col">
        <DsButton v-if="cashier.canRequestCashRefund" variant="secondary" block @click="cashier.openCashRefund(cashier.lastSale?.order.id || '')">申请现金退款</DsButton>
        <DsButton block @click="cashier.lastSale = null">开始下一单</DsButton>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
