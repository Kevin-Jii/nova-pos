<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-wordmark-dark.png">
    <img src="assets/logo-wordmark-light.png" alt="Nova POS" width="420">
  </picture>
</p>

<p align="center">面向商业化的 SaaS 餐饮收银系统：GoFrame v2 云端模块化单体 + Wails / Vue 3 桌面收银端 + 微信扫码点餐小程序。</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT"></a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/GoFrame-v2-00ADD8?logo=go&logoColor=white" alt="GoFrame">
  <img src="https://img.shields.io/badge/MySQL-4479A1?logo=mysql&logoColor=white" alt="MySQL">
  <img src="https://img.shields.io/badge/Vue.js-3-4FC08D?logo=vuedotjs&logoColor=white" alt="Vue 3">
  <img src="https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white" alt="TypeScript">
  <img src="https://img.shields.io/badge/Vite-646CFF?logo=vite&logoColor=white" alt="Vite">
  <img src="https://img.shields.io/badge/Wails-v3-DF0000" alt="Wails">
  <img src="https://img.shields.io/badge/Tailwind_CSS-06B6D4?logo=tailwindcss&logoColor=white" alt="Tailwind CSS">
  <img src="https://img.shields.io/badge/Pinia-FFD859?logo=pinia&logoColor=black" alt="Pinia">
  <img src="https://img.shields.io/badge/Astro-FF5D01?logo=astro&logoColor=white" alt="Astro">
  <img src="https://img.shields.io/badge/微信小程序-07C160?logo=wechat&logoColor=white" alt="微信小程序">
</p>

## 功能概览

- **多租户 SaaS**：平台 / 租户 / 门店三级管理，角色权限与菜单体系按租户隔离
- **收银工作台**：桌台楼面（开台 / 转台 / 并台 / 自动关台）、点单加菜按批次分组、挂单取单、班次与钱箱交接
- **商品与库存**：分类内维护商品，商品单位与 SKU 规格（「单位 * 数量」）、门店级库存与次日自动补满、固定套餐单独定价
- **支付闭环**：现金、微信支付（JSAPI 扫码点餐支付 / 付款码快速收银）、整单与按菜品退款、退菜自动原路退款
- **扫码点餐**：桌台小程序码，顾客免登录扫码 → 选人数 → 点餐 → 支付，收银机接单后自动打印后厨单与前台小票
- **云打印**：芯烨云打印机配置与自动出单；RustFS 对象存储存放图片资源

## 项目预览

收银桌面端：

| 桌台楼面 | 结账 |
| --- | --- |
| ![桌台楼面](assets/preview/cashier-floor.jpg) | ![结账](assets/preview/cashier-checkout.jpg) |

顾客点餐小程序（免登录扫码点餐）：

| 选人数 | 点餐 | 确认订单 | 订单状态 |
| --- | --- | --- | --- |
| ![选人数](assets/preview/miniapp-guest-count.png) | ![点餐](assets/preview/miniapp-menu.png) | ![确认订单](assets/preview/miniapp-checkout.png) | ![订单状态](assets/preview/miniapp-order-status.png) |

## 文档

完整文档统一维护在 Starlight 文档站（`apps/docs`），不要把新的项目说明散写到各处 README。本地预览地址是 http://localhost:4321，内容包括产品验收清单、接口与数据库说明、支付 / 打印等集成文档与代码规范。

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

云端服务使用 GoFrame 文件配置；本地开发优先加载 `apps/api-server/.env`，部署环境在该文件不存在时读取进程环境变量或部署密钥。变量说明见 `apps/api-server/.env.example`，真实 `.env` 不提交 Git。后端端口与接口前缀（默认 `12048` 与 `/nova/pos/v1`）同样在 `.env` 中配置。

## AI 工具集成

- GoFrame v2 Agent Skill 已安装到 `.agents/skills/goframe-v2`。
- shadcn MCP 配置位于项目根目录 `.mcp.json`，启动命令为 `npx shadcn@latest mcp`。
- shadcn registry 配置位于 `apps/cashier-desktop/frontend/components.json`。

## 目录

```text
apps/
  api-server/               # GoFrame 云端 API
  cashier-desktop/          # Wails + Vue 3 收银桌面端
  docs/                     # Starlight 中文文档站
assets/                     # README 品牌图与项目预览图
packages/
  api-contracts/            # OpenAPI
  shared-types/             # 共享类型
.agents/                    # 项目级 AI skills
.mcp.json                   # shadcn MCP
```

> 顾客点餐小程序是独立项目（微信原生小程序 + Skyline），不在本仓库内。

## 开源协议

本项目采用 [MIT 协议](LICENSE) 开源，可自由使用、修改与商用，保留版权声明即可。
