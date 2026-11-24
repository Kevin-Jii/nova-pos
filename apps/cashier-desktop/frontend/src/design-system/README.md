# Nova POS 设计系统

品牌色与基础组件，供后续新建页面使用。现有收银台与管理页仍走 `style.css`，不要整页换肤。

本软件使用 HarmonyOS Sans Fonts（Copyright 2021 Huawei Device Co., Ltd.），遵循 HarmonyOS Sans Fonts License Agreement。字体与许可证在 `src/assets/fonts/harmonyos-sans-sc/`。

- 共享令牌：`tokens/`（品牌色阶、字体栈与字号、间距、圆角）
- 主题：`themes/`，每个主题一份独立配置（`light.ts`、`dark.ts`）。默认浅色；切换用 `applyTheme('dark')`，或根节点 `data-theme="dark"` / `theme-dark`
- 组件：`components/`，从 `@/design-system/components` 引入
- 新页面根节点加 `ds-root`，并用 Tailwind 类名排版

暗色主题仍使用品牌蓝 `#2563EB`，不会回到旧的薄荷绿体系。新增主题的步骤见 `themes/README.md`。

## shadcn-vue

本项目使用官方 Tailwind v3 套件 `shadcn-vue@radix`（https://radix.shadcn-vue.com / https://v3.shadcn-vue.com）。组件在 `src/components/ui/<name>/`，与本目录的 `Ds*` 组件并存。

新增组件：

```bash
pnpm dlx shadcn-vue@radix add <component> -y
```

然后把生成文件里的 `lucide-vue-next` 改成 `@lucide/vue`。不要运行会覆盖 `tailwind.config.ts` 或 CSS 令牌的 `init`。不要打开 Tailwind preflight。
