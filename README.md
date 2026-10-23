# Nova POS

面向商业化的 SaaS 收银系统：GoFrame v2 云端模块化单体 + Wails/Vue 3 Windows 收银客户端。

## 开发环境

- Go 1.25.5+（云端 MCP 依赖要求）
- GoFrame CLI (`gf`)
- Node.js 20+
- pnpm
- Wails 2

## 运行

```bash
# 云端 API（先配置 Apollo，详见 docs/architecture/apollo.md）
cd apps/api-server
export APOLLO_APP_ID=nova-pos-api
export APOLLO_META_ADDR=http://127.0.0.1:8080
gf run main.go

# 桌面端开发模式
cd apps/cashier-desktop && wails dev

# 只运行前端
cd apps/cashier-desktop/frontend && pnpm dev
```

云端配置中心使用 Apollo，连接参数见 `apps/api-server/.env.example`，发布模板见 `apps/api-server/manifest/config/apollo.properties.example`。本地文件配置可通过 `CONFIG_PROVIDER=file` 显式启用，完整说明见 [Apollo 接入文档](docs/architecture/apollo.md)。

## AI 工具集成

- GoFrame v2 Agent Skill 已安装到 `.agents/skills/goframe-v2`。
- shadcn MCP 配置位于项目根目录 `.mcp.json`，启动命令为 `npx shadcn@latest mcp`。
- shadcn registry 配置位于 `apps/cashier-desktop/frontend/components.json`。

## 目录

```text
apps/
  api-server/               # GoFrame 云端 API
  cashier-desktop/          # Wails + Vue 3 客户端
packages/
  api-contracts/            # OpenAPI
  shared-types/             # 共享类型
.agent/                     # 项目级 AI skills
.mcp.json                   # shadcn MCP
```
