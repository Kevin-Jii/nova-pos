# Nova POS 设计系统

品牌色、字体、间距、圆角与基础组件，供收银台与管理页共用。

页面根节点使用 `.ds-root`（见 `App.vue` 的 `app-shell`），并用 Tailwind 工具类排版。视觉令牌在本目录的 CSS 变量里；`style.css` 只负责窗口撑满、最小宽度和全局加载条，不再承载页面皮肤。

本软件使用 HarmonyOS Sans Fonts（Copyright 2021 Huawei Device Co., Ltd.），遵循 HarmonyOS Sans Fonts License Agreement。字体与许可证在 `src/assets/fonts/harmonyos-sans-sc/`。

- 共享令牌：`tokens/`（品牌色阶、字体栈与字号、间距、圆角）
- 主题：`themes/`，每个主题一份独立配置（`light.ts`、`dark.ts`）。默认浅色；切换用 `applyTheme('dark')`，或根节点 `data-theme="dark"` / `theme-dark`。暗色令牌已就绪，当前产品界面未提供主题开关。
- 组件：`components/`，从 `@/design-system/components` 引入
- Tailwind 字号 `text-xs` … `text-2xl` 已映射到 `tokens/typography.css`。页面标题使用 `text-xl`（20px）。圆角使用 `rounded-ds-*`。

暗色主题仍使用品牌蓝 `#2563EB`，不会回到旧的薄荷绿体系。新增主题的步骤见 `themes/README.md`。

## 业务页组件约定

业务页面使用 shadcn-vue（`src/components/ui/`）+ 本目录令牌 + `DsStatusTag`（启用/停用、班次、桌态等状态）。

以下组件已冻结，不要在新的业务页引入：

- `DsButton`、`DsInput`、`DsDialog`、`DsDataTable`（仅设计系统内部或遗留引用）
- `src/components/StatCard.vue`（不要把它当作经营指标卡默认语言）

归属类标签（角色名、门店名、规格值、区域）使用 shadcn `Badge`，不要用 `Badge` 表示启用/停用状态。

## shadcn-vue

本项目使用官方 Tailwind v3 套件 `shadcn-vue@radix`（https://radix.shadcn-vue.com / https://v3.shadcn-vue.com）。组件在 `src/components/ui/<name>/`，与本目录的 `Ds*` 组件并存。

新增组件：

```bash
pnpm dlx shadcn-vue@radix add <component> -y
```

然后把生成文件里的 `lucide-vue-next` 改成 `@lucide/vue`。不要运行会覆盖 `tailwind.config.ts` 或 CSS 令牌的 `init`。不要打开 Tailwind preflight。
