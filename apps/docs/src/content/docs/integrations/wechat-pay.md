---
title: 微信支付对接
description: 微信支付 APIv3 对接方案：直连商户模式、官方 wechatpay-go、在现有 finance 支付骨架上扩展 JSAPI 下单、回调、查单补偿与退款。
---

> 2026-12-07 定案。SDK 用官方 `wechatpay-go`；商户模式一期直连（租户各自商户号收款，平台不碰资金），数据模型预留服务商模式字段；实现不新建平行支付表，在现有 finance 支付骨架（`payment_intents / payment_attempts / payment_transactions`）上扩展微信通道。研读参考实现 bee-api（Go + gopay）的结论与避坑清单见第 9 节。

## 1. 决策与原则

| 决策 | 结论 | 理由 |
| --- | --- | --- |
| 商户模式 | 直连商户，一期租户级配置 | 资金直达租户商户号，平台不需要支付牌照与进件流程；服务商模式（特约商户、分账）留后期，表里预留 `mode` 与 `wx_sub_mchid` |
| SDK | 官方 `wechatpay-go` | 支付是资金链路，回调验签与证书轮换以官方实现为准，长期维护成本最低 |
| 金额来源 | 只信服务端 | 支付金额从订单应付生成（按已发布菜单重算），任何接口都不接受客户端传入金额 |
| 落点 | finance 服务内扩展 | 现金收款的 intents/attempts/transactions 与退款审批流已在 finance，微信通道与之共用状态机和审计 |

## 2. 支付时序（扫码点餐，验收点 8）

```
顾客扫桌码 → 小程序打开（桌码解析接口，验收点 7）
  → wx.login 换 openid（服务端 code2session，顾客身份落库，与收银账号体系隔离）
  → 浏览已发布菜单 → 提交订单（服务端按菜单快照重算金额）
  → 小程序请求支付：只传订单号 + 幂等键（RequestID）
  → 服务端校验订单归属与状态 → 建 intent + attempt → 调微信 JSAPI 下单 → 返回五参
  → 小程序 wx.requestPayment 调起收银台
  → 微信异步回调（验签/解密/等值校验/幂等）→ intent 置 succeeded、落 transaction → 订单置已支付
  → 触发出餐打印（芯烨云）→ 小程序轮询订单状态确认结果（不以 requestPayment 成功回调为准）
```

收银台付款码支付（二期）与 JSAPI 共用 intent/attempt、回调与对账基础设施，只是 attempt 的通道与发起方式不同。

## 3. 数据模型（迁移 00034，00033 留给验收点 7 桌码）

复用现有三表（00005 已建，金额均为 int64 分）：

- `payment_intents`：channel 扩展取值 `wechat_jsapi`（后续 `wechat_micro`、`alipay_*`）；status 沿用 pending / succeeded / canceled。
- `payment_transactions`：落账记录，channel 同步扩展；微信场景 received/change 不适用。
- `payment_attempts`：新增通道列（仅微信 attempt 使用）——`channel`、`out_trade_no`（唯一索引，每次 attempt 一个，格式 `NP` + ULID）、`prepay_id`、`external_transaction_id`（微信交易号）、`payer_openid`、`notify_digest`（最后一次回调报文摘要与原文留存）、`amount_cents`。

新增两表：

- `tenant_pay_configs`：tenant_id 唯一；mode（direct / service_provider，默认 direct）；wx_appid、wx_mchid、wx_sub_mchid（预留）、cert_serial_no、api_v3_key_enc（APIv3 密钥加密存储）、private_key_path（私钥文件路径，文件 0600，内容不入库）、notify_base_url、status。
- `payment_refunds`（通道退款单，区别于现金退款）：payment_intent_id、transaction_id、out_refund_no（唯一）、amount_cents、status（processing / success / closed / failed）、refund_id（微信退款单号）、request_id（幂等，唯一索引）。退款审批入口复用现金退款的权限与审计习惯，执行走微信退款 API + 退款回调。

## 4. 接口

| 接口 | 说明 |
| --- | --- |
| `POST /api/v1/mini/orders/{orderId}/pay` | 小程序发起支付：验订单归属/状态 → 按幂等键复用或新建 intent+attempt → JSAPI 下单 → 返回五参（timeStamp / nonceStr / package / signType / paySign） |
| `POST /api/v1/public/payments/wechat/notify/{tenantId}` | 支付回调（公开，限流 + 审计，复用验收点 7 的公开接口治理） |
| `POST /api/v1/public/payments/wechat/refund-notify/{tenantId}` | 退款回调（公开，同上） |
| `POST /api/v1/orders/{orderId}/refund` | 发起微信退款（已认证，走现有退款权限；退款与退菜分离的既有规则不变） |
| 租户/平台端支付配置 CRUD | 商户配置维护，密钥字段只写不读 |

回调按路径中的 tenantId 定位配置（Nova 是单域名多租户，不用域名定位）。

## 5. 回调处理与幂等

处理顺序：验签 → 解密 → 校验 mchid / appid 与配置一致 → **金额等值校验**（实付 ≠ 应付直接告警、不入账）→ 状态条件更新（attempt 仅当状态为 processing 时可推进，影响行数 ≠ 1 视为重复通知、直接回 SUCCESS）→ 同事务内落 transaction、intent 置 succeeded、推进订单状态 → 回 `{"code":"SUCCESS"}`；任何异常回 5xx 让微信重试（微信侧最长 24 小时共 15 次）。

幂等三层：下单 RequestID 防重复建单；回调状态条件更新防重复入账；退款 RequestID 防重复退款。

## 6. 补偿与对账

- **查单补偿**：定时任务（仿 catalog 的 StartAutoRefillJob 模式）扫 processing 超过 5 分钟的 attempt，调微信查单接口对齐状态，覆盖回调丢失与回调域名故障。
- **关单**：订单取消或超时（30 分钟）时对未支付 attempt 调关单接口。
- **日对账**：二期做账单下载与逐笔核对；一期以查单补偿保证闭环。

## 7. 安全清单

1. 金额只信服务端（见第 1 节）；
2. 回调必验签 + 解密，mchid / appid 双校验，金额等值校验；
3. 私钥文件路径引用 + 0600 权限，APIv3 密钥加密存储，配置接口密钥只写不读，配置变更写审计；
4. 公开回调接口限流、限制请求体大小、脱敏留存原始报文备争议排查；
5. 租户隔离：配置、支付单、回调定位全部以 tenant_id 为界，回调路径 tenantId、报文 mchid、配置三方一致才处理。

## 8. 分期与验收

- **P1 支付闭环**：支付配置 + 迁移 00034 + JSAPI 下单 + 支付回调 + 查单补偿 + 关单。验收：真机小程序完成一笔小额订单支付，订单自动置已付并触发小票打印；重复回调不重复入账。
- **P2 退款闭环**：退款发起 + 退款回调 + 与日结对账衔接。验收：已付订单全额/部分退款到账，退款状态可查。
- **P3 收银台收款**：付款码支付接入收银台（与现金收款并列）、支付宝通道（channel 抽象已预留）。

P1 施工顺序：迁移与数据模型 → 支付配置存取与 API → wechatpay-go 客户端工厂（按租户缓存、自动验签）→ JSAPI 下单 → 支付回调 → 查单补偿与关单 → 配套测试（重复回调、金额不符、下单幂等）。

## 9. 参考实现研读（bee-api）

bee-api（`cocktail18/bee-api`，Go + gopay，APIv3 + JSAPI）是少有的 Go 成套实现，研读结论：

**做对的（已借鉴）**：APIv3 + 平台证书自动验签轮换；回调「验签 → 解密 → 校验商户号/状态/币种」齐全；支付流水独立成表、靠状态幂等；支付成功后的动作与支付本身解耦；前端不自认支付成功。

**必须避开的缺陷**：

| 缺陷 | Nova 对策 |
| --- | --- |
| 下单金额由客户端传入，付订单只验状态不复核金额 | 金额只由服务端按订单生成 |
| 回调金额只判「实付不小于应付」，允许超付 | 等值校验 |
| 先调微信后落流水，落库失败产生孤儿预支付单 | 先落 intent/attempt 再调微信下单 |
| 商户订单号是随机数，无业务语义、可预测 | `NP` + ULID，挂在 attempt 上 |
| 没有退款、查单、关单 | 本方案 P1/P2 补齐 |
| 私钥等密钥明文存库 | 私钥文件路径 + APIv3 密钥加密存储 |

注意：bee-api 的 README 声明「商用请联系作者授权」，与其标注的 Apache-2.0 不一致，本方案只借鉴设计、不复制其代码。

## 10. 开工前资料清单（先备一份测试用）

1. 微信小程序 appid + AppSecret；
2. 微信支付商户号（已开通小程序支付产品，且与小程序完成关联授权）；
3. 商户 API 证书：apiclient_key.pem + 证书序列号；
4. APIv3 密钥（32 位，商户平台设置）；
5. 公网可达的 HTTPS 回调域名（指向 api-server）。
