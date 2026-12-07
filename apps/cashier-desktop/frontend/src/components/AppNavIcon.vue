<script setup lang="ts">
import {
  Armchair, Building, Clock3, KeyRound, LayoutGrid, Network, Package, PanelLeft,
  Store, Users, Utensils, UtensilsCrossed, Warehouse, ClipboardList, ScrollText,
  Settings, Layers, ShoppingCart, Printer, Wallet,
} from '@lucide/vue'
import { computed } from 'vue'

const props = defineProps<{ name?: string; size?: number }>()
const size = computed(() => props.size ?? 18)

const icons: Record<string, typeof LayoutGrid> = {
  armchair: Armchair,
  building: Building,
  clock: Clock3,
  'clock-3': Clock3,
  'key-round': KeyRound,
  package: Package,
  'panel-left': PanelLeft,
  store: Store,
  users: Users,
  utensils: Utensils,
  'utensils-crossed': UtensilsCrossed,
  warehouse: Warehouse,
  'clipboard-list': ClipboardList,
  'scroll-text': ScrollText,
  settings: Settings,
  layers: Layers,
  'shopping-cart': ShoppingCart,
  'layout-grid': LayoutGrid,
  printer: Printer,
  wallet: Wallet,
  network: Network,
  sitemap: Network,
}

const icon = computed(() => {
  const key = (props.name || '').trim().toLowerCase()
  return icons[key] || LayoutGrid
})
</script>

<template>
  <component :is="icon" :size="size" />
</template>
