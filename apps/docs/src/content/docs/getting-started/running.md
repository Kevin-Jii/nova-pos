---
title: 如何运行
description: 启动云端 API、收银桌面端和本文档站的命令。
---

下文命令均以仓库根目录为参照。文档站开发地址固定为 [http://localhost:4321](http://localhost:4321)，收银前端 Vite 默认端口是 `9245`，二者不会冲突。启动文档站时不会自动打开浏览器，以免抢占 Wails 窗口焦点。

## 推荐：同时启动桌面端和文档站

在仓库根目录执行：

```bash
make desktop-dev
```

该命令会：

1. 在后台启动文档站，地址为 `http://localhost:4321`
2. 在前台运行 `apps/cashier-desktop` 下的 `wails3 dev`
3. 当 `wails3 dev` 退出，或你按下 `Ctrl+C` 时，一并关闭文档站

如果 `apps/docs` 里还没有安装依赖，命令会提示你先执行 `make docs-install`，或进入 `apps/docs` 执行 `pnpm install`。

这是日常开发桌面端时的推荐入口。`cd apps/cashier-desktop && wails3 dev` 仍然可用，但不会自动启动文档站；需要文档时请另开终端执行 `make docs-dev`，或改用上面的 `make desktop-dev`。

## 只启动文档站

```bash
# 首次需要安装依赖
make docs-install

# 启动文档站（http://localhost:4321）
make docs-dev
```

也可以进入文档站目录：

```bash
cd apps/docs
pnpm install
pnpm dev
```

构建静态站点：

```bash
make docs-build
# 或
cd apps/docs && pnpm build
```

## 云端 API

```bash
cd apps/api-server
cp .env.example .env
# 按 .env.example 的说明填写本地配置，不要把真实密钥写进文档或提交到 Git
gf run main.go
```

也可以在仓库根目录使用 `make api-run`（等价于在 `apps/api-server` 执行 `go run main.go`）。数据库迁移见[云端数据库](/development/database/)。

## 只运行前端

不启动 Wails 窗口、只调试 Vue 界面时：

```bash
cd apps/cashier-desktop/frontend
pnpm dev
```

默认端口是 `9245`。这条命令不会启动文档站；请另开终端执行 `make docs-dev`。不要修改前端的 `pnpm dev` 去连带启动文档站，因为 `wails3 dev` 本身就会调用该脚本，若再叠一层会导致重复启动。

收银桌面端的构建、绑定生成和产物目录见[启动与构建](/desktop/getting-started/)。

## 常用 Make 目标

| 命令 | 作用 |
| --- | --- |
| `make desktop-dev` | 同时启动文档站和 `wails3 dev` |
| `make docs-dev` | 只启动文档站 |
| `make docs-install` | 安装 `apps/docs` 依赖 |
| `make docs-build` | 构建文档站 |
| `make desktop-build` | 在 `apps/cashier-desktop` 执行 `wails3 build` |
| `make frontend-install` | 安装收银前端依赖 |
| `make frontend-build` | 构建收银前端 |
| `make api-run` | 启动云端 API |
| `make api-test` | 运行云端测试 |
| `make api-migrate-up` | 执行云端数据库迁移 |
| `make verify` | 云端校验 + 前端构建 + 桌面端测试与构建 |
