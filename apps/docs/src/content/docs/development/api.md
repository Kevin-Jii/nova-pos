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

## 门店计价与订单金额

金额在接口上使用分。门店设置 `GET/PUT /api/v1/stores/{storeId}/settings` 增加这些字段：

| 字段 | 含义 |
| --- | --- |
| `serviceChargeRateBasisPoints` | 服务费万分比，`1000` 表示 10%，`0` 表示不收 |
| `packagingFeeAmount` | 打包费，单位分 |
| `roundingMode` | `none` 不抹零，`round_down_to_yuan` 向下抹零到整元 |
| `refundApprovalRequired` | 现金退款是否必须审批。默认 `true` |

创建订单和加菜使用同一公式，由服务端按已发布菜单重算，不采用客户端合计：

`应付 = 小计 - 优惠 + 服务费 + 打包费 + 税额 + 抹零`

收银台选择规格、加料或套餐后，先调用 `POST /api/v1/stores/{storeId}/orders/quote` 试算。请求只包含 SKU、加料和套餐选项，没有单价或应付。新购物车需要 `order.create`；向已有订单试算需要 `order.modify`，并沿用该订单的菜单版本。试算与创建订单、加菜使用同一公式。正式下单和现金收款仍各自带幂等键。收款金额以订单上的服务端成交价为准。未开班、班次已关闭或班次不属于当前收银员时，现金收款会被拒绝。

堂食按（小计 − 优惠）计服务费；外带和快餐计固定打包费。税额沿用订单上已有的值。抹零额可以为负。规则变更写入门店审计；已完成订单不重算，保留下单时写入的金额。不需要审批时，现金退款申请直接记为已批准，完成退款仍走原接口。

收银台就餐方式只有三种，都只走云端，没有离线队列。堂食必须绑定一张已经开台、服务方式为堂食的桌台，否则创建订单返回「堂食必须绑定已开台桌台」。外带可以不绑桌，也可以绑定已开台的外带桌。快速收银不能绑定桌台，履约方式按外带计打包费、不计服务费。挂单是创建草稿后再把 `held` 设为 true，创建请求带幂等键；取单把挂起取消。取回的草稿可以加菜、确认、收款或重新挂回，不另建一单。`GET /api/v1/stores/{storeId}/orders/held` 只返回当前门店仍挂起的草稿，需要 `order.read`。

加菜调用 `POST /api/v1/stores/{storeId}/orders/{orderId}/items`，只接受草稿或已确认、且未挂起的订单，请求带幂等键。请求只有 SKU、加料和套餐，没有单价或应付。服务端按该订单保存的菜单版本和与开单相同的公式重算整单金额。

退菜调用 `POST /api/v1/stores/{storeId}/orders/{orderId}/items/{itemId}/returns`，需要 `order.return`、数量和原因，并带幂等键。只允许已确认、制作中或已出餐且未挂起的订单。退菜金额按原明细成交价分摊，然后用同一公式重算服务费、打包费和抹零。退菜只记录菜品退回，不代表现金已经退回。

## 现金退款

现金退款只走云端，没有离线队列。退菜和退款是两条流程。是否需要审批沿用门店设置 `refundApprovalRequired`，不另设开关。

| 接口 | 作用 | 权限 |
| --- | --- | --- |
| `GET /api/v1/stores/{storeId}/orders/{orderId}/cash-refunds` | 查询该订单已成功现金支付的可退余额 | `refund.cash.create` |
| `POST /api/v1/stores/{storeId}/orders/{orderId}/refunds/cash` | 从这张订单发起退款申请 | `refund.cash.create` |
| `GET /api/v1/stores/{storeId}/refunds` | 查看待审批和已批准的退款；可按状态筛选 | `refund.cash.create` 或 `refund.approve` |
| `POST /api/v1/stores/{storeId}/refunds/{refundId}/decision` | 批准或拒绝 | `refund.approve` |
| `POST /api/v1/stores/{storeId}/refunds/{refundId}/complete` | 在当前收银员的开放班次上完成退款 | `refund.cash.create` |

金额单位为分。可退余额由服务端按待审批、已批准和已完成的申请累加，已拒绝不占用。申请只提交本次金额和原因，服务端再校验累计不超过原现金支付金额。申请、审批和完成各自带幂等键。

门店要求审批时，新申请为待审批。不要求审批且操作人是租户用户时，申请直接记为已批准。完成退款仍要单独调用，并写入一笔负数 `cash_refund` 流水。当班预期现金是钱箱流水的有符号合计，因此这笔退款会减少预期现金。

收银台可以从本班刚收过的订单打开退款。这不是历史订单列表。

订单状态调用 `PATCH /api/v1/stores/{storeId}/orders/{orderId}/status`。草稿可以确认或取消；已确认可以进入制作或取消；制作中可以出餐；已出餐可以完成。挂起的草稿必须先取回。确认、制作和出餐需要 `order.confirm`，完成需要 `order.complete`，取消需要 `order.cancel`。

## 历史订单

历史订单只增加查询，不改变创建、挂单、状态、加菜、退菜、收款和退款写入。租户和门店来自已登录身份。金额在接口上仍使用分。

| 接口 | 作用 | 权限 |
| --- | --- | --- |
| `GET /api/v1/stores/{storeId}/orders` | 分页查询历史订单 | `order.read` |
| `GET /api/v1/stores/{storeId}/orders/{orderId}` | 订单详情、支付与退款汇总、退菜记录和事件时间线 | `order.read` |
| `GET /api/v1/stores/{storeId}/orders/held` | 当前仍挂起的草稿，供收银台取单 | `order.read` |

列表默认第 1 页、每页 20 条，最多 100 条，按创建时间倒序。可以按订单号前缀、下单时间、营业日、订单状态、支付状态、收银员、桌台和来源筛选。`incomplete=true` 只返回草稿、已确认、制作中和已出餐。`held=true` 只返回挂单；取单列表仍用上面的挂单接口，不另做一套。

营业日按门店时区和营业日切换时间计算，切换点属于新的一天。例如切换时间是 04:00，凌晨 03:59 的订单算前一个营业日。时间和营业日同时传入时取交集。

支付状态由服务端推导：没有已完成退款时，未收款是 `unpaid`，已收但未付清是 `partial`，收齐是 `paid`；只要有已完成退款就是 `refunded`。收银员匹配开单人或成功收款的收银员。来源当前写入 `pos`，也可以筛选 `waiter`、`qr_order`、`delivery` 和 `open_api`。

订单详情里的 `items` 仍是扣除退菜后需要结账的商品行。`returns` 是退菜记录，`payment` 和 `refund` 是收款与退款汇总，`events` 是追加的订单事件。退菜不是退款。发起现金退款时，逐笔可退金额仍以 `GET /orders/{orderId}/cash-refunds` 为准。

收银桌面的「历史订单」页只调用上面的列表和详情接口。今日传 `businessDay`，本周和跨日的自定义日期按门店营业日切换时间换成 `createdFrom`、`createdTo`。页面把退菜、支付、退款和时间线分开显示，不在这里发起退款审批。

## 区域和桌台

区域和桌台沿用已有的 `dining_areas`、`dining_tables` 和 `dining_sessions`，不另建一套桌台模型。租户和门店来自已登录身份。门店接口需要先选择门店；平台管理员走同一套服务，路径前缀是 `/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining`。

| 接口 | 作用 | 权限 |
| --- | --- | --- |
| `GET /api/v1/stores/{storeId}/dining/areas` | 按排序列出区域 | `dining.read` |
| `POST /api/v1/stores/{storeId}/dining/areas` | 新建区域，提交编码、名称和排序 | `dining.manage` |
| `PUT /api/v1/stores/{storeId}/dining/areas/{areaId}` | 编辑区域编码、名称和排序 | `dining.manage` |
| `PUT /api/v1/stores/{storeId}/dining/area-order` | 按 `areaIds` 重排当前门店的全部区域 | `dining.manage` |
| `PUT /api/v1/stores/{storeId}/dining/areas/{areaId}/status` | 启用或停用区域，`status` 为 `1` 或 `2` | `dining.manage` |
| `GET /api/v1/stores/{storeId}/dining/tables` | 列出桌台、开台会话和楼面状态，可按 `areaId` 过滤 | `dining.read` |
| `POST /api/v1/stores/{storeId}/dining/tables` | 新建桌台，提交所属区域、桌号、名称和容纳人数 | `dining.manage` |
| `PUT /api/v1/stores/{storeId}/dining/tables/{tableId}` | 编辑桌号、名称、容纳人数、所属区域和排序 | `dining.manage` |
| `PUT /api/v1/stores/{storeId}/dining/tables/{tableId}/status` | 启用或停用桌台 | `dining.manage` |
| `POST /api/v1/stores/{storeId}/dining/tables/{tableId}/sessions` | 开台，必须提交就餐人数；服务方式默认堂食 | `dining.session.open` |
| `POST /api/v1/stores/{storeId}/dining/sessions/{sessionId}/close` | 关台 | `dining.session.close` |

桌台必须有桌号、名称和容纳人数。容纳人数和开台时的就餐人数都是 1 到 65535 的整数。排序接口必须一次提交该门店当前全部区域，顺序不能重复。

楼面状态由服务端计算：没有开台是 `idle`（空闲），已开台但没有活动订单是 `opened`（已开台），有待接单扫码订单时是 `pending_accept`（待接单，优先于后面的用餐进度），存在草稿、已确认或制作中订单是 `dining`（用餐中），没有制作中订单但已出餐是 `checkout`（待结账）。区域或桌台停用时是 `disabled`（已停用）。扫码接单契约见[扫码下单与接单](/product/scan-order/)。

区域内还有开台时不能停用该区域。桌台仍开台时不能停用。所属区域已停用时不能启用桌台，也不能把桌台移进去。关台会锁定草稿、已确认、制作中和已出餐订单；只要还有这类活动订单，就返回冲突「活动订单存在时不能关台」。已完成或已取消的订单不阻止关台。堂食下单仍必须绑定一张已经开台、服务方式为堂食的桌台。

## 错误码

云端通过统一 JSON 信封把业务码返回给前端。`code` 是稳定契约，不得把已停用的码复用到其他含义。HTTP 状态只表示传输层结果，前端应以业务码为准。

| 业务码 | 含义 | 典型场景 | HTTP |
| --- | --- | --- | --- |
| 0 | 成功 | 正常响应 | 200 |
| 10001 | 请求参数不正确 | 校验失败 | 400 |
| 10002 | 请先登录 | 受保护接口缺少或格式错误的 Bearer 令牌 | 401 |
| 10003 | 无权执行此操作 | 已登录但没有权限 | 403 |
| 10004 | 资源不存在 | 目标数据不存在 | 404 |
| 10005 | 资源状态冲突 | 当前状态不允许这次操作 | 409 |
| 10006 | 请求超时 | 服务端处理超时 | 504 |
| 10007 | 用户名或密码错误 | 租户或平台登录失败，未知用户与错误密码返回同一结果 | 401 |
| 10008 | 登录已过期，请重新登录 | 访问令牌或刷新会话已过期、被撤销或版本不匹配 | 401 |
| 10500 | 系统暂时不可用 | 未预期的内部错误 | 500 |

登录接口 `/api/v1/auth/login` 在账号或密码不正确时返回 `10007`，不会返回 `10002`。受保护接口在没有带上有效 `Authorization: Bearer` 时仍返回 `10002`。失败响应还会附带 `module`、`reason` 和 `analysis`，例如登录失败的原因为 `identity.invalid_credentials`，分析为「用户名或密码不正确。」。


## 请求追踪与响应包装

每个响应都会带上 `X-Request-ID` 响应头，JSON 信封中的 `requestId` 与它相同。客户端可以在请求头传入该标识，但只有长度为 1 到 64、且仅包含字母、数字、`.`、`_`、`-` 的值会被接受；否则服务端会生成新的标识。格式校验只能过滤异常字符，不能防止伪造，生产环境更推荐由可信网关下发。

成功和失败使用同一套 JSON 字段：`code`、`message`、`data`、`requestId`。失败时还会附带 `module`、`reason` 和 `analysis`。文件下载或已经自行写入响应体的流式接口不会被再包一层信封。

服务端默认给每次请求 15 秒的 Context 超时。超时只会取消支持 Context 的下游操作，不能强制中断正在运行的 Handler，因此 Service 和 Repository 的数据库调用需要继续传递同一个 Context。超时后返回业务码 `10006` 和 HTTP 504。


