<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { Events } from '@wailsio/runtime'
import { desktop } from '@/api/desktop'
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
  if (eventType === 'offline') { cashier.setOffline(true); return }
  if (eventType === 'online') { cashier.setOffline(false); return }
  if (!cashier.selectedStore || cashier.isPlatform) return
  if (eventType === 'scan_order') playNewOrderVoice()
  // 正在某桌点单时不刷楼面，避免把小票区正在处理的订单切走；回到楼面时自会加载。
  if (!cashier.orderingTable) {
    void cashier.loadFloor()
  }
}

onMounted(() => {
  off = Events.On('nova:store-event', handleStoreEvent)
  // 启动初值：桥接已知的联网状态与重启前未确认交易提示。
  void desktop.isOnline().then((online) => cashier.setOffline(!online)).catch(() => undefined)
  void desktop.hasUnconfirmedPending().then((pending) => {
    if (pending) cashier.notice = '有一笔交易在重启前未确认结果，请重试同一笔操作，系统会按原单核对，不会重复下单或收款。'
  }).catch(() => undefined)
})
onUnmounted(() => off?.())
</script>

<template>
  <span class="hidden" aria-hidden="true" />
</template>
