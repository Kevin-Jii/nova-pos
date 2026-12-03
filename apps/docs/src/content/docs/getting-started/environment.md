---
title: 开发环境
description: 开发 Nova POS 所需的语言、工具和本地配置约定。
---

开始开发前，请在本机准备以下工具：

- Go 1.25.5+（云端 MCP 依赖要求）
- GoFrame CLI（`gf`）
- Node.js 20+
- pnpm
- Wails 3（收银桌面端，CLI 为 `wails3`，需要 Go 1.26+）

文档站本身只需要 Node.js 和 pnpm，位于 `apps/docs`，与收银前端是相互独立的包（仓库根目录没有 pnpm workspace）。

## 配置约定

云端服务使用 GoFrame 文件配置。本地开发优先加载 `apps/api-server/.env`；该文件不存在时，部署环境会读取进程环境变量或部署密钥。

变量说明见 `apps/api-server/.env.example`。真实 `.env` 不提交 Git，文档中也不应粘贴其中的密钥、密码或连接串。

数据库迁移、DAO 生成和测试库相关说明见[云端数据库](/development/database/)。

## 前端与设计系统

收银前端在 `apps/cashier-desktop/frontend`，使用 Vue 3、Vite 和 pnpm。视觉令牌与 `Ds*` 组件在设计系统中维护，基础控件来自 shadcn-vue。详见[前端说明](/desktop/frontend/)和[设计系统](/desktop/design-system/)。

## AI 工具（可选）

这些配置方便在编辑器里使用项目技能和组件查询，不是运行业务系统的前提：

- GoFrame v2 Agent Skill 安装在 `.agents/skills/goframe-v2`
- shadcn MCP 配置在项目根目录 `.mcp.json`，启动命令为 `npx shadcn@latest mcp`
- shadcn registry 配置在 `apps/cashier-desktop/frontend/components.json`
