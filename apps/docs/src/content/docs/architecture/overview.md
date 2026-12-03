---
title: 架构基线
description: Nova POS 的分层、边界规则、领域模块与第一阶段范围。
---

## 分层

- `apps/cashier-desktop`：Wails Windows 客户端；本地设备、SQLite、同步队列和 Cloud API Client。
- `apps/cashier-desktop/frontend`：Vue 3 + TypeScript UI；使用 Twind CSS runtime 与 shadcn-vue 风格组件。
- `apps/api-server`：GoFrame v2 模块化单体云端 API。
- `packages/api-contracts`：OpenAPI 唯一接口契约。
- `packages/shared-types`：跨端共享类型。

## 边界规则

桌面端 Go 与云端 Go 不共享业务 Service；共享只允许发生在协议 DTO、错误码和工具层。前端不直接连接数据库。

## 领域模块

云端按模块化单体划分身份权限、租户门店、菜单、桌台点餐、订单、计价优惠、团购券、支付、退款、库存、厨房、会员、班次、对账和报表。详细边界、状态机与不变量见 [领域模型](/architecture/domain-model/)。

桌面端负责离线订单、SQLite、设备接入、打印与同步；第三方支付和平台核销凭据只保留在云端。

## 第一阶段

第一阶段完成单门店餐饮现金闭环：用户/角色/权限/菜单、菜品与菜单发布、堂食/外带、桌台点餐、订单、现金支付与退款、班次钱箱、扫码枪、小票打印和离线同步。在线支付与美团/大众点评、抖音团购券核销在取得官方接口资质后分阶段接入。

- [完整产品需求](/product/requirements/)
- [实施路线图](/product/roadmap/)
- [MCP 集成](/architecture/mcp/)
