---
title: 领域模型
description: 云端模块化单体、桌面端边界、核心聚合不变量、渠道适配与权限校验链。
---

## 1. 云端模块化单体

所有模块部署在 `apps/api-server`，但通过应用服务接口和领域事件保持边界，禁止跨模块直接修改数据表。

| 模块 | 核心职责 | 关键实体 |
|---|---|---|
| identity | 登录、会话、用户和 RBAC | User、Role、Permission、Menu、Session |
| tenant | 租户、品牌、门店和数据范围 | Tenant、Brand、Store、UserStoreScope |
| catalog | 菜品、规格、加料、套餐和菜单发布 | Product、SKU、ModifierGroup、Combo、MenuRelease |
| dining | 区域、桌台、开台和就餐过程 | DiningArea、Table、DiningSession |
| ordering | 点餐、订单、明细和履约状态 | Order、OrderItem、OrderAdjustment、OrderEvent |
| pricing | 价格、折扣、优惠试算与分摊 | PriceRule、Promotion、PriceQuote、Allocation |
| voucher | 店内券和第三方团购券编排 | VoucherVerification、VoucherRedemption、ChannelMapping |
| payment | 支付意图、交易、渠道回调 | PaymentIntent、PaymentAttempt、PaymentTransaction、WebhookInbox |
| refund | 退款申请、审批和渠道退款 | Refund、RefundItem、RefundTransaction |
| inventory | 库存余额、流水、配方和盘点 | StockBalance、StockMovement、Recipe、Stocktake |
| kitchen | 后厨任务、出品和打印路由 | KitchenTicket、KitchenItem、PrintJob |
| member | 会员、积分和储值资金账 | Member、PointsLedger、StoredValueAccount、StoredValueLedger |
| shift | 班次、钱箱和现金流水 | Shift、CashDrawer、CashMovement |
| reconciliation | 渠道账单和差异处理 | ReconciliationBatch、StatementLine、ReconciliationException |
| reporting | 经营事实表和指标查询 | SalesFact、PaymentFact、DailySummary |
| integration | 渠道授权、门店映射、网关和任务 | ChannelAccount、StoreMapping、IntegrationJob |
| audit | 敏感操作审计 | AuditEvent |

首期只实现 identity、tenant、catalog、dining、ordering、payment（现金）、refund（现金）、shift、audit 与同步基础设施；模块边界先建立，功能按阶段打开。

## 2. 桌面端边界

```text
Vue UI
  ↓ Wails bindings（DTO）
Desktop Application Services
  ├─ LocalCatalogService
  ├─ LocalOrderService
  ├─ CheckoutService
  ├─ PrinterService
  ├─ DeviceService
  └─ SyncService
       ↓
SQLite repositories / Cloud API client / Device adapters
```

Vue 只负责交互与状态展示，不访问 SQLite、支付 SDK、打印机或第三方平台。所有敏感凭据保留在云端；桌面端仅持有短期会话及设备凭证。

## 3. 核心聚合与不变量

### 订单

- 订单保存租户、门店、营业日、班次、设备、订单来源和价格快照。
- `OrderItem` 保存菜品名称、SKU、规格、加料、成交单价和优惠分摊快照。
- 已取消订单不能支付；已完成订单不可直接修改，只能执行有审计的售后操作。
- 订单应付金额 = 小计 − 优惠 + 服务费 + 打包费 + 税额 + 抹零。服务费、打包费和抹零来自门店规则，创建订单、加菜和退菜用同一公式重算；不得依赖 UI 传入的合计。退菜按原明细成交价减少小计，不是现金退款。已完成订单保留当时写入的金额。

### 桌台

- 区域可以新增、编辑、排序和停用。区域内还有开台时不能停用。
- 桌台保存桌号、名称和容纳人数，可以编辑和停用。桌台仍开台时不能停用，所属区域已停用时不能启用。
- 开台记录就餐人数。楼面状态由开台和订单推导：空闲、已开台、用餐中、待结账；区域或桌台停用时为已停用。
- 草稿、已确认、制作中或已出餐的活动订单存在时不能关台。堂食订单必须绑定已经开台的堂食桌。

### 支付

```text
CREATED → PROCESSING → SUCCEEDED
                  ├──→ FAILED
                  └──→ UNKNOWN → 查询渠道 → SUCCEEDED/FAILED
SUCCEEDED → PARTIALLY_REFUNDED → REFUNDED
```

- 渠道交易号在渠道和商户范围内唯一。
- 支付成功金额总计不得超过订单待支付金额；组合支付需显式开启。
- 超时记为 `UNKNOWN`，必须查询状态，不得直接再次扣款。

### 退款

```text
REQUESTED → APPROVED → PROCESSING → SUCCEEDED
          └→ REJECTED       ├──→ FAILED
                            └──→ UNKNOWN
```

- 退款总额不得超过对应成功支付的可退余额。现金退款把待审批、已批准和已完成的申请都计入占用，已拒绝释放额度。
- 退款申请与退款交易分开；渠道受理不等于到账。
- 审批人与申请人、权限要求由门店策略决定并写审计。现金退款是否需要审批沿用门店的 `refundApprovalRequired`。
- 完成现金退款时写入负数 `cash_refund` 流水。当班预期现金是钱箱流水的有符号合计，因此退款会减少预期现金。退菜不产生这笔流水。

### 第三方券

```text
QUERIED → VERIFIED → REDEEMING → REDEEMED
                     ├────────→ FAILED
REDEEMED → REVERSING → REVERSED / MANUAL_REVIEW
```

- `VoucherRedemption` 使用本地业务 ID 与外部核销流水号双重标识。
- 同一券同一次消费不能被两个订单占用。
- 核销成功但订单失败时必须撤销或进入人工异常处理，不允许静默丢失。

### 库存

- `StockMovement` 是库存变化事实，`StockBalance` 是可重建余额。
- 销售扣减、退菜回库、损耗和盘点差异使用不同流水类型。
- 订单确认与本地库存流水在同一 SQLite 事务中完成；云端同步使用同一业务事件幂等处理。

## 4. 外部渠道适配

业务服务只依赖统一端口：

```go
type VoucherGateway interface {
    Query(ctx context.Context, req QueryVoucherRequest) (VoucherSnapshot, error)
    Redeem(ctx context.Context, req RedeemVoucherRequest) (RedemptionResult, error)
    Reverse(ctx context.Context, req ReverseVoucherRequest) (ReversalResult, error)
}

type PaymentGateway interface {
    Create(ctx context.Context, req CreatePaymentRequest) (PaymentResult, error)
    Query(ctx context.Context, req QueryPaymentRequest) (PaymentResult, error)
    Refund(ctx context.Context, req CreateRefundRequest) (RefundResult, error)
    QueryRefund(ctx context.Context, req QueryRefundRequest) (RefundResult, error)
    VerifyWebhook(ctx context.Context, headers map[string]string, body []byte) (WebhookEvent, error)
}
```

分别提供 `meituan`、`douyin`、`wechatpay`、`alipay` 等实现。渠道 SDK 对象、签名、重试和错误码转换不得泄漏到订单领域。大众点评与美团是否共用账号、门店和券接口，必须以商户实际获得的开放平台产品能力为准，不能仅凭品牌关系假设。

## 5. 幂等和可靠消息

- 客户端命令携带 `request_id`；云端以 `tenant_id + operation + request_id` 建唯一约束。
- 第三方请求携带稳定的商户单号；网络失败后先查询再决定是否重试。
- Webhook 先验签并原样写 `webhook_inbox`，以 `provider + event_id` 去重，再异步执行业务。
- 订单事务写 `outbox_event`；消费者按事件 ID 幂等生成库存、报表、厨房任务等后续数据。
- 同步冲突、回调失败、核销撤销失败和对账差异进入可观测的重试/人工队列。

## 6. 权限校验链

```text
Access token / device credential
  → tenant identity
  → user status and session
  → selected store membership
  → permission code
  → data scope
  → optional second approval
  → audited domain command
```

菜单树是授权结果的 UI 投影，不是安全边界。云端查询必须自动附加可信租户和门店范围；任何 `tenant_id`、`store_id` 均不能直接信任请求体。
