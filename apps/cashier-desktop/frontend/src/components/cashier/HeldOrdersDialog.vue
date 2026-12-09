<script setup lang="ts">
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { orderTypeLabel } from '@/lib/orderHistory'
import type { HeldOrderDTO } from '@/types/desktop'

/** 取单弹窗：列出当前门店未结账挂单，打开时自动加载，点选即取回（自 CashierWorkspace 拆分）。 */
const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ 'update:open': [open: boolean] }>()

const cashier = useCashierStore()

watch(() => props.open, (open) => {
  if (open) void cashier.loadHeldOrders()
})

/** 取回选中的挂单并关闭列表。 */
async function pickHeld(ticket: HeldOrderDTO) {
  if (await cashier.recallTicket(ticket)) emit('update:open', false)
}
</script>

<template>
    <Dialog :open="open" @update:open="emit('update:open', $event)">
      <DialogContent class="ds-root max-w-lg">
        <DialogHeader>
          <DialogTitle>取单</DialogTitle>
          <DialogDescription>只显示当前门店还没结账的挂单。取回后可以加菜、确认、收款或重新挂回。</DialogDescription>
        </DialogHeader>
        <p v-if="!cashier.heldOrders.length" class="text-sm text-fg-muted">没有挂单</p>
        <div v-else class="grid max-h-80 gap-2 overflow-auto">
          <button v-for="ticket in cashier.heldOrders" :key="ticket.id" type="button" class="flex appearance-none items-center justify-between gap-3 rounded-ds-md border border-solid border-border bg-surface px-3 py-2 text-left hover:bg-primary-subtle" @click="pickHeld(ticket)">
            <span class="min-w-0">
              <strong class="block text-sm text-fg">{{ ticket.orderNo }} · {{ orderTypeLabel(ticket.orderType) }}</strong>
              <span class="text-xs text-fg-muted">{{ ticket.tableCode || '无桌台' }}<template v-if="ticket.note"> · {{ ticket.note }}</template></span>
            </span>
            <strong class="shrink-0 tabular-nums text-fg">{{ money(ticket.totalAmount) }}</strong>
          </button>
        </div>
      </DialogContent>
    </Dialog>
</template>
