# Nova POS 架构基线

## 分层

- `apps/cashier-desktop`：Wails Windows 客户端；本地设备、SQLite、同步队列和 Cloud API Client。
- `apps/cashier-desktop/frontend`：Vue 3 + TypeScript UI；使用 Twind CSS runtime 与 shadcn-vue 风格组件。
- `apps/api-server`：GoFrame v2 模块化单体云端 API。
- `packages/api-contracts`：OpenAPI 唯一接口契约。
- `packages/shared-types`：跨端共享类型。

## 边界规则

桌面端 Go 与云端 Go 不共享业务 Service；共享只允许发生在协议 DTO、错误码和工具层。前端不直接连接数据库。

## 第一阶段

单门店、Windows、商品/条码、购物车、现金收银、挂单、扫码枪、小票打印和基础同步。
