---
title: MCP 集成
description: Nova POS 的 GoFrame MCP 与 shadcn MCP 能力说明。
---

Nova POS 同时提供两个 MCP 能力：

## GoFrame MCP

GoFrame 云端 API 使用官方 GoFrame HTTP MCP 示例中的 Streamable HTTP 模式，通过 `mark3labs/mcp-go` 挂载到同一个 GoFrame 服务：

```text
POST http://localhost:8000/mcp
```

启动：

```bash
cd apps/api-server
gf run main.go
```

当前工具：

- `health_check`：验证 Nova POS GoFrame API 是否在线。
- `add`：验证 MCP 调用链路。

后续将增加只读的商品、门店和订单查询工具；涉及订单写入、退款和库存变更的工具必须增加认证和审批保护。

## shadcn MCP

shadcn MCP 通过 `.mcp.json` 启动：

```json
{
  "command": "npx",
  "args": ["shadcn@latest", "mcp"]
}
```

它用于查询和安装 Vue UI 组件及 registry 资源。
