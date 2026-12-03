---
title: 启动与构建
description: 收银桌面端（Wails v3 + Vue 3）的开发启动、生产构建与绑定生成。
---

收银桌面端是 Wails v3 + Vue 3 应用，位于 `apps/cashier-desktop`。项目配置在 `build/config.yml` 和该目录的 `Taskfile.yml`。

日常开发推荐在仓库根目录使用 `make desktop-dev`，它会同时启动本文档站（[http://localhost:4321](http://localhost:4321)）和 `wails3 dev`。完整命令说明见[如何运行](/getting-started/running/)。

## 实时开发

只启动桌面端、不连带文档站时，在 `apps/cashier-desktop` 目录运行：

```bash
wails3 dev
```

这会启动 Vite 开发服务器（默认端口 `9245`），并对前端和 Go 代码提供热重载。`Taskfile.yml` 里的 `dev` 任务是 Wails 自己的入口，不要改成再包一层 `wails3 dev`，以免递归调用。

## 构建

生产包构建：

```bash
wails3 build
```

在仓库根目录也可以执行 `make desktop-build`。构建产物在 `bin/`。如需打包安装包，使用 `wails3 package`。

## 绑定生成

```bash
wails3 generate bindings
```

生成结果在 `frontend/bindings/`。

前端界面、设计系统与全局组件用法见[前端说明](/desktop/frontend/)。
