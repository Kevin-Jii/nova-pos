完整的前端与设计系统说明见文档站 http://localhost:4321/desktop/frontend/ （在仓库根目录执行 `make docs-dev` 或 `make desktop-dev`）。

# pages

后续业务页面按模块放在这里：

```
pages/
├── cashier/
├── orders/
├── products/
├── inventory/
├── members/
└── analytics/
```

现有功能页仍在 `src/components/`（如 `AdminCatalog.vue`、`CashierFloor.vue`），本次不搬迁。新页面使用设计系统，例如：

```vue
<script setup lang="ts">
import { DsButton, DsStatusTag } from '@/design-system/components'
</script>

<template>
  <div class="ds-root min-h-full bg-background text-fg p-6">
    <section class="bg-surface rounded-ds-lg shadow-card p-5">
      <p class="text-sm text-fg-secondary">应收金额</p>
      <p class="text-amount text-fg tabular-nums">¥128.00</p>
      <p class="ds-amount-discount">优惠 -¥8.00</p>
      <p class="text-sm text-fg-secondary mt-4">实收金额</p>
      <p class="text-amount-lg text-fg tabular-nums">¥120.00</p>
      <DsButton class="mt-6" variant="primary" size="emphasis" block>确认支付</DsButton>
    </section>
  </div>
</template>
```
