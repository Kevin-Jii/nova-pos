<script setup lang="ts">
import { AlertTriangle, ChevronLeft, Plus, Search } from '@lucide/vue'
import { Input } from '@/components/ui/input'
import { DsButton } from '@/design-system/components'
import type { SaleProduct } from '@/types/desktop'

/** 工作台右侧商品区：返回/搜索/开班行、分类与商品网格（自 CashierWorkspace 拆分）。 */
const emit = defineEmits<{ choose: [product: SaleProduct] }>()

const shell = useAppShell()
const cashier = useCashierStore()

/** 商品卡副标题：固定套餐展示打包内容，跟踪库存的 SKU 展示剩余数量，其余沿用原有提示。 */
function productHint(product: SaleProduct) {
  if (!product.enabled) return product.unavailableReason
  const items = product.menuProduct.combo?.items ?? []
  if (items.length) return items.map((item) => `${item.productName || item.name}×${item.quantity}`).join(' · ')
  if (product.needsConfiguration) return '选择规格 / 加料 / 套餐'
  const sku = product.sku
  if (sku?.trackStock && sku.stockQty != null) return `${sku.name} · 剩 ${sku.stockQty}`
  return sku?.name
}
</script>

<template>
      <main class="min-w-0 overflow-auto p-6">
        <div class="flex items-center gap-3">
          <DsButton v-if="cashier.orderingTable" variant="secondary" class="shrink-0" @click="cashier.leaveOrder()"><ChevronLeft :size="16" />返回桌台</DsButton>
          <DsButton v-else-if="!cashier.recalled && cashier.saleChannel !== 'dine_in'" variant="secondary" class="shrink-0" @click="cashier.setSaleChannel('dine_in')"><ChevronLeft :size="16" />返回桌台</DsButton>
          <div class="relative min-w-0 max-w-xl flex-1">
            <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
            <Input v-model="shell.query" class="pl-9" placeholder="搜索商品、商品编码或 SKU" />
          </div>
          <DsButton v-if="!cashier.shift" variant="secondary" class="shrink-0 border-warning/40 bg-warning-subtle text-warning" @click="shell.prepareShift">
            <AlertTriangle :size="16" />开班
          </DsButton>
        </div>
        <div class="mt-4 flex gap-2 overflow-auto pb-1">
          <DsButton :variant="shell.activeCategory === 'all' ? 'primary' : 'secondary'" @click="shell.activeCategory = 'all'">全部</DsButton>
          <DsButton v-for="category in shell.categories" :key="category.id" :variant="shell.activeCategory === category.id ? 'primary' : 'secondary'" @click="shell.activeCategory = category.id">{{ category.name }}</DsButton>
        </div>
        <div v-if="shell.filteredProducts.length" class="mt-5 grid grid-cols-[repeat(auto-fill,minmax(180px,1fr))] gap-3">
          <button
            v-for="product in shell.filteredProducts"
            :key="product.id"
            type="button"
            class="flex appearance-none flex-col gap-3 rounded-ds-lg border border-solid border-border bg-surface p-4 text-left shadow-card transition-colors hover:border-primary hover:bg-primary-subtle disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="!product.enabled || cashier.blocksNewItems"
            :title="product.unavailableReason"
            @click="emit('choose', product)"
          >
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-fg-muted">{{ product.code }}</span>
              <Plus v-if="product.enabled" :size="16" class="text-primary" />
            </div>
            <div>
              <small class="text-xs text-fg-muted">{{ product.categoryName }}</small>
              <h3 class="m-0 mt-0.5 text-sm font-semibold text-fg">{{ product.name }}</h3>
              <p class="m-0 mt-1 text-xs text-fg-secondary">{{ productHint(product) }}</p>
            </div>
            <strong class="mt-auto text-base text-fg">{{ product.sku ? money(product.sku.finalPriceAmount) : '不可售' }}<span v-if="product.sku && product.menuProduct.unitName" class="text-xs font-normal text-fg-muted"> /{{ product.menuProduct.unitName }}</span></strong>
          </button>
        </div>
        <div v-else class="mt-16 flex flex-col items-center gap-2 text-center text-fg-muted">
          <Search :size="28" class="text-fg-placeholder" />
          <strong class="text-fg">{{ cashier.cashierData?.menu.id ? '没有匹配的商品' : '门店尚未发布菜单' }}</strong>
          <span class="text-sm">{{ cashier.cashierData?.menu.id ? '请尝试其他关键词或分类。' : '这张桌还没有可售商品。请先在后台发布菜单后再刷新。' }}</span>
        </div>
      </main>
</template>
