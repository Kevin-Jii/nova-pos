# Nova POS

面向商业化的 SaaS 收银系统：GoFrame v2 云端模块化单体 + Wails/Vue 3 Windows 收银客户端。

完整文档已统一维护在 Starlight 文档站（`apps/docs`），请不要再把新的项目说明写进各处 README。本地预览地址是 http://localhost:4321。

- 启动收银桌面端开发时会一并启动文档站：在仓库根目录执行 `make desktop-dev`
- 只启动文档站：`make docs-dev`

## 开发环境

详见文档站「开发环境」。摘要如下：

- Go 1.25.5+（云端 MCP 依赖要求）
- GoFrame CLI (`gf`)
- Node.js 20+
- pnpm
- Wails 3（收银桌面端，CLI 为 `wails3`，需要 Go 1.26+）

## 运行

```bash
# 云端 API（复制并填写本地 .env，启动时会优先加载该文件）
cd apps/api-server
cp .env.example .env
gf run main.go

# 同时启动文档站（http://localhost:4321）和收银桌面端
# 在仓库根目录执行
make desktop-dev

# 也可以只启动桌面端（不会自动打开文档站）
cd apps/cashier-desktop && wails3 dev

# 只运行前端（默认端口 9245；文档站请另开终端执行 make docs-dev）
cd apps/cashier-desktop/frontend && pnpm dev

# 只启动文档站
make docs-dev
```

云端服务使用 GoFrame 文件配置；本地开发优先加载 `apps/api-server/.env`，部署环境在该文件不存在时读取进程环境变量或部署密钥。变量说明见 `apps/api-server/.env.example`，真实 `.env` 不提交 Git。

## AI 工具集成

- GoFrame v2 Agent Skill 已安装到 `.agents/skills/goframe-v2`。
- shadcn MCP 配置位于项目根目录 `.mcp.json`，启动命令为 `npx shadcn@latest mcp`。
- shadcn registry 配置位于 `apps/cashier-desktop/frontend/components.json`。

## 目录

```text
apps/
  api-server/               # GoFrame 云端 API
  cashier-desktop/          # Wails + Vue 3 客户端
  docs/                     # Starlight 中文文档站
packages/
  api-contracts/            # OpenAPI
  shared-types/             # 共享类型
.agent/                     # 项目级 AI skills
.mcp.json                   # shadcn MCP
```
