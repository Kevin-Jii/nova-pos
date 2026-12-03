---
title: API 契约
description: Nova POS 以 OpenAPI 作为唯一接口契约，由云端 API 对桌面端提供服务。
---

云端与客户端之间的接口以 OpenAPI 为唯一契约，文件位于：

```text
packages/api-contracts/openapi.yaml
```

跨端共享类型在 `packages/shared-types`。新增或变更接口时，应先更新这份契约，再实现云端与桌面端调用，避免两端各自发明字段。

## 调用关系

- 云端实现位于 `apps/api-server`（GoFrame v2）。
- 桌面端通过 Cloud API Client 访问云端，不由 Vue 直接连接数据库。
- 桌面端 Go 与云端 Go 不共享业务 Service；共享只允许发生在协议 DTO、错误码和工具层。

分层与模块边界见[架构基线](/architecture/overview/)和[领域模型](/architecture/domain-model/)。

## 本地启动

启动方式见[如何运行](/getting-started/running/)。常见入口：

```bash
cd apps/api-server
cp .env.example .env
gf run main.go
```

仓库根目录也可以使用 `make api-run`。本地配置优先读取 `apps/api-server/.env`，变量说明见同目录的 `.env.example`。不要把真实密钥、密码或 DSN 写进文档或提交到 Git。

数据库迁移和 DAO 生成见[云端数据库](/development/database/)。

## 相关能力

GoFrame 服务还挂载了 MCP 端点，用于健康检查等工具调用，说明见 [MCP 集成](/architecture/mcp/)。
