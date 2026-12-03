---
title: 如何维护文档
description: 项目文档只在 apps/docs 的 Starlight 站点中维护，不再分散写在各处 README。
---

从本次整理开始，**Nova POS 的项目文档只在本 Starlight 站点维护**，也就是仓库里的 `apps/docs`。

请不要再把新的说明、接口约定、组件用法或计划更新写进根目录 README、`docs/` 下的旧 Markdown，或各个应用自己的长篇 README。那些位置现在只保留简短跳转，避免两份正文互相分叉。

## 在哪里写

页面源文件在：

```text
apps/docs/src/content/docs/
```

按现有分组新增 Markdown 或 MDX 即可，例如：

- 入门：`getting-started/`
- 产品：`product/`
- 架构：`architecture/`
- 开发：`development/`
- 收银桌面端：`desktop/`
- 集成：`integrations/`

每个页面需要 Starlight frontmatter，至少包含 `title` 和 `description`：

```md
---
title: 页面标题
description: 一句话说明这个页面是做什么的。
---

正文写在这里。
```

如果是新的侧栏条目，还要在 `apps/docs/astro.config.mjs` 的 `sidebar` 中登记。路径、命令、组件名请保持原样，例如 `wails3 dev`、`DsDialog`、端口 `9245`。正文使用简体中文。

## 如何预览

```bash
# 仓库根目录，推荐日常用法（会连带启动桌面端）
make desktop-dev

# 只看文档
make docs-dev
```

浏览器打开 [http://localhost:4321](http://localhost:4321)。修改保存后，开发服务器会自动刷新。

提交前建议在 `apps/docs` 执行 `pnpm build`，确认页面能构建通过，并检查本次改动引入的链接。

## 不要写进文档的内容

- `apps/api-server/.env` 或其他环境文件里的真实密钥、密码、DSN
- 第三方字体许可证、Wails 官方构建目录说明、以及 `.ralph/`、`.agents/` 这类工具文件
- 把同一份手册同时更新到旧的 `docs/*.md` 和文档站——旧文件只保留跳转

仓库根目录的 README 可以保留很短的运行入口，但详细说明以文档站为准。
