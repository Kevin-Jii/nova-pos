---
title: 项目简介
description: Nova POS 是面向中小型餐饮门店的 SaaS 收银系统，由云端 API 与 Wails 桌面客户端组成。
---

Nova POS 面向商业化的中小型餐饮门店，提供云端管理能力与 Windows 收银客户端。技术形态是 **GoFrame v2 云端模块化单体**，加上 **Wails v3 + Vue 3** 收银桌面端。

系统优先支持单门店现金营业闭环，再扩展连锁总部、多门店和开放平台。产品定位、角色和设计原则见[产品概述](/product/overview/)与[产品需求](/product/requirements/)。

## 仓库结构

```text
apps/
  api-server/               # GoFrame 云端 API
  cashier-desktop/          # Wails + Vue 3 客户端
  docs/                     # Starlight 中文文档站（本文档）
packages/
  api-contracts/            # OpenAPI 接口契约
  shared-types/             # 共享类型
```

另外，仓库根目录的 `.agents/skills/` 中有项目级 AI skills（例如 GoFrame v2），`.mcp.json` 中配置了 shadcn MCP。这些是本地工具配置，不是产品文档的维护位置。

## 分层边界

- `apps/cashier-desktop`：Wails 桌面客户端，负责本地设备、SQLite、同步队列和 Cloud API Client。
- `apps/cashier-desktop/frontend`：Vue 3 + TypeScript 界面。
- `apps/api-server`：GoFrame v2 云端 API。
- `packages/api-contracts`：OpenAPI 是唯一接口契约。

桌面端 Go 与云端 Go 不共享业务 Service；共享只允许发生在协议 DTO、错误码和工具层。前端不直接连接数据库。更完整的说明见[架构基线](/architecture/overview/)。

## 接下来

- 安装依赖并准备工具链： [开发环境](/getting-started/environment/)
- 启动 API、桌面端和本文档站： [如何运行](/getting-started/running/)
- 之后写文档只在本站点进行： [如何维护文档](/getting-started/maintain-docs/)
