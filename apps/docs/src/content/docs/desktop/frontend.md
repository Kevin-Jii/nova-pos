---
title: 前端说明
description: 收银桌面端 Vue 3 前端的技术栈、目录约定，以及设计系统组件文档入口。
---

收银桌面端的界面使用 Vue 3 + TypeScript + Vite，和 Wails v3 一起运行。视觉令牌与 `Ds*` 封装在 `src/design-system/`，基础控件来自 `src/components/ui/` 的 shadcn-vue。

更多设计约定见[设计系统](/desktop/design-system/)。

## 开发

在仓库根目录同时启动文档站和桌面端：

```bash
make desktop-dev
```

只启动 Wails 开发服务：

```bash
cd apps/cashier-desktop && wails3 dev
```

只跑前端时：

```bash
cd apps/cashier-desktop/frontend && pnpm dev
```

默认开发端口是 `9245`。建议使用 VS Code 和 [Volar](https://marketplace.visualstudio.com/items?itemName=Vue.volar)。只跑前端时如需查阅文档，请另开终端执行 `make docs-dev`。

## 页面与布局约定

现有功能页仍在 `src/components/`（例如 `AdminCatalog.vue`、`CashierFloor.vue`）以及 `src/App.vue`，不把旧页面大规模搬迁到新目录。后续布局可以放在 `src/layouts/`（例如管理壳、收银壳），业务页面可按模块放在 `src/pages/`：

```text
pages/
├── cashier/
├── orders/
├── products/
├── inventory/
├── members/
└── analytics/
```

新布局和新页面请使用 `ds-root` 与 `@/design-system/components`，例如：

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

## 组件与交互说明

请按主题阅读下列页面，不要再把用法复制到各处 README：

- [Loading 与 v-loading](/desktop/loading/)
- [DsDialog 对话框](/desktop/dialog/)
- [表格与分页](/desktop/table/)（`DsDataTable`、`DsPagination`）
- [Message 消息提示](/desktop/message/)（含全局方法 `$message`）
- [路由切换过渡](/desktop/route-transition/)（左侧菜单的 GSAP 动画）
- [顶栏页面标题](/desktop/page-title/)
- [设计系统](/desktop/design-system/)与[主题](/desktop/themes/)
