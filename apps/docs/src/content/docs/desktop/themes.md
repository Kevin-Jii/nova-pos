---
title: 主题
description: 设计系统中浅色、深色主题的组织方式，以及如何新增一套主题。
---

每个主题一份独立 TypeScript 配置，不要把多套色板堆进同一个 CSS 文件。主题目录位于 `apps/cashier-desktop/frontend/src/design-system/themes/`。

```text
themes/
├── types.ts        # ThemeTokens
├── css-vars.ts     # 语义字段 → CSS 变量名（与 Tailwind 对齐，新增主题不必改 tailwind.config.ts）
├── light.ts        # 浅色（默认）
├── dark.ts         # 深色（品牌蓝，不是薄荷绿）
├── index.ts        # 注册表、切换、生成样式
└── README.md
```

运行时仍使用 CSS 变量，并可通过 `data-theme="{id}"` 或 `.theme-{id}` 切换。默认主题同时写在 `:root` 上。

## 新增一套主题

1. 复制 `light.ts` 或 `dark.ts`，例如新建 `themes/festival.ts`，修改 `meta.id`（如 `festival`）、`label` 和全部语义色、遮罩、阴影。
2. 在 `index.ts` 中 `import { festivalTheme } from './festival'`，然后 `registerTheme(festivalTheme)`。
3. 不必改 `tailwind.config.ts` 里的语义色名；页面继续使用 `bg-background`、`text-fg`、`bg-primary` 等。
4. 切换：`applyTheme('festival')`，或在根节点写 `data-theme="festival"` / `class="theme-festival"`。

共享的品牌色阶、字号、间距、圆角仍在 `../tokens/`。当前产品界面默认浅色，尚未提供主题开关；暗色令牌已就绪，详见[设计系统](/desktop/design-system/)。
