<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
import { playNewOrderVoice } from '@/lib/scanOrderAlert'
import { useCashierStore } from '@/stores/cashier'

// 扫码订单自动开单并打印后厨单，收银台不再接单。楼面刷新走服务端推送（SSE）：
// 桌面桥接与云端保持长连接，扫码下单/加菜/收款/桌台变更时主动推事件过来，
// 这里语音播报并刷新楼面，不再轮询打服务器。
const cashier = useCashierStore()
let off: (() => void) | undefined

function handleStoreEvent(raw: unknown) {
  const data = (raw as { data?: unknown })?.data ?? raw
  const eventType = Array.isArray(data) ? String(data[0] ?? '') : String(data ?? '')
  if (!cashier.selectedStore || cashier.isPlatform) return
  if (eventType === 'scan_order') playNewOrderVoice()
  // 正在某桌点单时不刷楼面，避免把小票区正在处理的订单切走；回到楼面时自会加载。
  if (!cashier.orderingTable) {
    void cashier.loadFloor()
  }
}

onMounted(() => {
  off = Events.On('nova:store-event', handleStoreEvent)
})
onUnmounted(() => off?.())
</script>

<template>
  <span class="hidden" aria-hidden="true" />
</template>
