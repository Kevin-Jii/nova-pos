---
title: 微信支付对接
description: 微信支付 APIv3 对接方案：直连商户模式、官方 wechatpay-go、在现有 finance 支付骨架上扩展 JSAPI 下单、回调、查单补偿与退款。
---

> 2026-12-07 定案。SDK 用官方 `wechatpay-go`；商户模式一期直连（租户各自商户号收款，平台不碰资金），数据模型预留服务商模式字段；实现不新建平行支付表，在现有 finance 支付骨架（`payment_intents / payment_attempts / payment_transactions`）上扩展微信通道。研读参考实现 bee-api（Go + gopay）的结论与避坑清单见第 9 节。

## 1. 决策与原则

| 决策     | 结论                     | 理由                                                                                                                    |
| -------- | ------------------------ | ----------------------------------------------------------------------------------------------------------------------- |
| 商户模式 | 直连商户，一期租户级配置 | 资金直达租户商户号，平台不需要支付牌照与进件流程；服务商模式（特约商户、分账）留后期，表里预留 `mode` 与 `wx_sub_mchid` |
| SDK      | 官方 `wechatpay-go`      | 支付是资金链路，回调验签与证书轮换以官方实现为准，长期维护成本最低                                                      |
| 金额来源 | 只信服务端               | 支付金额从订单应付生成（按已发布菜单重算），任何接口都不接受客户端传入金额                                              |
| 落点     | finance 服务内扩展       | 现金收款的 intents/attempts/transactions 与退款审批流已在 finance，微信通道与之共用状态机和审计                         |

## 2. 支付时序（扫码点餐，验收点 8）

```
顾客扫桌码 → 小程序打开（桌码解析接口，验收点 7）
  → wx.login 换 openid（服务端 code2session，顾客身份落库，与收银账号体系隔离）
  → 浏览已发布菜单 → 提交订单（服务端按菜单快照重算金额）
  → 小程序请求支付：路径带租户/门店/订单号，只传 Idempotency-Key 头与 openid，不传金额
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

新增一表：

- `tenant_pay_configs`：tenant_id 唯一；mode（direct / service_provider，默认 direct）；wx_appid、wx_mchid、wx_sub_mchid（预留）、cert_serial_no、api_v3_key_enc（APIv3 密钥加密存储）、private_key_path（私钥文件路径，文件 0600，内容不入库）、notify_base_url、status。
  退款不预建新表：审批侧复用现有 `refunds` 表（pending / approved / rejected / completed）；微信退款的执行记录（out_refund_no、微信退款单号、异步状态）随 P2 在 `refund_transactions` 上扩展通道字段时落地。00034 同时放开：intents / transactions 的 channel 约束（允许 `wechat_jsapi`）、attempts 状态机补 `closed`、intents.created_by 与 transactions.shift_id / cashier_user_id 改可空（小程序支付没有建单员工、班次与收银员，付款人身份记在 attempt 的 payer_openid 上；现金通道仍由服务层保证必填）。

迁移 00036 进一步放开 00012 的 actor 一致性约束：intents / transactions / audit_events 原本要求操作者恰为租户员工或平台管理员之一，渠道支付两类都不是。00036 按 channel 精确处理——`wechat_jsapi` 行两类 actor 必须均为空、非渠道行约束不变；审计表仅 `payment.wechat.succeeded` / `payment.wechat.anomaly` 两个系统动作允许无操作者。

## 4. 接口

| 接口                                                                                             | 说明                                                                                                                                                                                                                                                                                     |
| ------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST /nova/pos/v1/public/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/payments/wechat-jsapi` | 小程序发起支付（免登录）：只收 `Idempotency-Key` 头与 openid、不接受金额；验订单状态 → 应付金额服务端计算 → 按幂等键复用或新建 intent+attempt → JSAPI 下单 → 返回调起参数（appId / timeStamp / nonceStr / package / signType / paySign）；幂等记录保留 2 小时（与 prepay_id 有效期对齐） |
| `POST /nova/pos/v1/pay/wechat/notify/{tenantId}`                                                      | 支付回调（公开，原始报文绑定，不走统一响应信封；按微信约定回 `{code:SUCCESS/FAIL}`）                                                                                                                                                                                                     |
| `GET/PUT /nova/pos/v1/stores/{storeId}/pay-config/wechat`                                             | 租户端支付配置维护（权限 `payment.config.manage`），密钥只写不读；平台端随「平台资金写入」统一启用后补                                                                                                                                                                                   |
| 退款发起与退款回调                                                                               | P2 落地：复用现有退款审批流，执行记录在 `refund_transactions` 上扩展通道字段                                                                                                                                                                                                             |

回调按路径中的 tenantId 定位配置（Nova 是单域名多租户，不用域名定位）；下单时的回调地址由租户配置的 notify_base_url 拼该路径生成。

## 5. 回调处理与幂等

处理顺序：按路径租户定位配置（不要求配置处于启用状态，已发起的支付在停用配置后仍可结算）→ 验签 → 解密 → 校验 mchid / appid 与配置一致 → 结算事务：锁定 attempt 与 intent → 留存解密报文（notify_digest）→ 已 succeeded 直接确认（重复通知幂等）→ **金额等值校验**（实付 ≠ 应付不入账）→ 超额校验（已付 + 本次 > 订单总额不入账）→ 落 transaction、attempt / intent 置 succeeded、写系统审计 → 回 `{"code":"SUCCESS"}`。

应答口径：金额不符、超额属于确定性异常——写 `payment.wechat.anomaly` 审计后回 SUCCESS 停止无意义重试，资金后续走退款处理；找不到支付尝试等环境性异常回 5xx + FAIL 让微信重试（微信侧最长 24 小时共 15 次）。订单「已付」由 payment_transactions 汇总派生（与现金一致），回调不直接改订单表。

幂等三层：下单幂等键防重复建单；回调锁定 + 状态检查防重复入账；退款 RequestID 防重复退款（P2）。

## 6. 补偿与对账

- **查单补偿**：后台任务（仿 catalog 的 StartAutoRefillJob 模式，后端启动先跑一轮、之后每分钟一轮）扫下单满 2 分钟仍未决的 attempt（单轮上限 50 笔），调微信查单接口对齐状态：已支付走与回调相同的结算事务补入账，覆盖回调丢失与回调域名故障；单笔失败不中断整轮，关单失败（如订单刚被支付）留待下一轮查单自愈。
- **关单**：查单为未支付且下单已满 30 分钟（与下单时给微信的过期时间对齐）时调关单接口，成功后本地 attempt 置 closed、intent 置 canceled；微信侧已关闭 / 撤销 / 支付失败的直接同步关单。
- **日对账**：二期做账单下载与逐笔核对；一期以查单补偿保证闭环。

## 7. 安全清单

1. 金额只信服务端（见第 1 节）；
2. 回调必验签 + 解密，mchid / appid 双校验，金额等值校验；
3. 私钥文件路径引用 + 0600 权限，APIv3 密钥以 AES-256-GCM 加密存储（主密钥为环境变量 `NOVA_PAY_SECRET_KEY`，base64 编码的 32 字节，不落库、不写日志；未配置主密钥时拒绝保存密钥），配置接口密钥只写不读，配置变更写审计；配置维护接口为 `GET/PUT /nova/pos/v1/stores/{storeId}/pay-config/wechat`，权限 `payment.config.manage`（迁移 00035 授予内置门店管理员与超级管理员）；平台端配置接口随「平台资金写入」统一启用后再补，资金仓储当前拒绝平台写入；
4. 回调报文解密后留存于 attempt 的 notify_digest 备争议排查；公开接口限流与请求体大小限制随公开接口统一治理补强（回调已验签，伪造请求无法通过验签与解密）；
5. 租户隔离：配置、支付单、回调定位全部以 tenant_id 为界，回调路径 tenantId、报文 mchid、配置三方一致才处理。

## 8. 分期与验收

- **P1 支付闭环**：支付配置 + 迁移 00034 / 00035 / 00036 + JSAPI 下单 + 支付回调 + 查单补偿 + 关单。**代码已于 2026-12-07 完成**（配置存取与租户端 API、客户端工厂、下单、回调结算、查单关单均已落地，配套服务级测试覆盖下单幂等重放、金额与状态校验路径、回调守卫与补偿容错；结算事务的库级验证随真机联调进行）。待办：迁移执行至 00036、备齐第 10 节资料后真机联调。验收：真机小程序完成一笔小额订单支付，订单自动置已付并触发小票打印；重复回调不重复入账。
- **P2 退款闭环**：退款发起 + 退款回调 + 与日结对账衔接。验收：已付订单全额/部分退款到账，退款状态可查。**代码已于 2026-12-07 完成**（见第 10 节），待真机联调验收。
- **P3 收银台收款**：付款码支付接入收银台（与现金收款并列）、支付宝通道（channel 抽象已预留）。

P1 施工顺序：迁移与数据模型 → 支付配置存取与 API → wechatpay-go 客户端工厂（按租户缓存、自动验签）→ JSAPI 下单 → 支付回调 → 查单补偿与关单 → 配套测试（重复回调、金额不符、下单幂等）。

## 9. 开工前资料清单（先备一份测试用）

1. 微信小程序 appid + AppSecret；
2. 微信支付商户号（已开通小程序支付产品，且与小程序完成关联授权）；
3. 商户 API 证书：apiclient_key.pem + 证书序列号；
4. APIv3 密钥（32 位，商户平台设置）；
5. 公网可达的 HTTPS 回调域名（指向 api-server）。

## 10. 退款（P2，2026-12-07 落地）

入口在收银端「历史订单」详情的退款弹窗，现金与微信共用同一套退款工作流：

- **申请**：`POST /nova/pos/v1/stores/{storeId}/orders/{orderId}/refunds`（权限 `refund.cash.create`）。两种模式：整单退款 = 该笔支付的全部可退余额；按菜品退款 = 勾选菜品行与数量，金额由服务端按行金额的剩余比例计算（退满剩余数量取全部剩余金额，分多次退合计恰好等于行金额），不接受客户端金额。上下文由 `GET .../orders/{orderId}/refund-context` 提供（全部渠道支付的可退余额 + 每行菜品已退/可退数量）。
- **防重复退**：迁移 00044 新增 `refund_items`（退款单 × 菜品行 × 数量 × 金额）。未被拒绝的退款单（pending/approved/completed）都占用对应菜品数量，同一道菜跨多次、跨支付笔都不能重复退；申请事务先锁订单行，天然串行。
- **审批**：沿用既有审批接口与门店 `refund_approval_required` 配置，免审批时申请即批准。
- **完成**：现金走既有完成接口（当前班次、钱箱负数流水）；微信走 `POST .../refunds/{refundId}/complete-wechat`——先落库 `payment_refunds`（迁移 00044）并把退款单置 completed，再调微信退款接口（商户退款单号 = 退款单号，微信侧按单号去重）；接口失败时补偿回滚（渠道记录关闭、退款单退回 approved），可重新点完成。
- **结果跟踪**：退款回调 `POST /nova/pos/v1/pay/wechat/refund-notify/{tenantId}`（验签解密与支付回调同一处理器）回写渠道状态；退款查单补偿并入既有每分钟任务，扫 processing 超 2 分钟的退款逐笔查单对齐（processing → success/closed/abnormal）。退款单本身在完成提交时即 completed，渠道最终状态以 `payment_refunds.status` 为准。
- **与退菜的区别**：退菜只记录菜品退回、不动钱；退款才动钱。已退菜但已付款的菜品仍可走退款退钱。

## 11. 快速收银与付款码支付（2026-12-08 落地）

快速收银 = 收银员输入金额直接收款，不选商品。按用户定版：独立收款也生成订单（金额单），进历史订单，可见收款记录，可走第 10 节退款流程原路退回。

- **金额单**：`POST /nova/pos/v1/stores/{storeId}/quick-orders`（幂等键必填）。订单类型 `quick_sale`、无菜品明细、无就餐会话、无菜单快照，落单直接 `confirmed`；金额即总额，不走菜单定价与门店计费规则。迁移 00045 把 `orders.menu_publication_id` 放开为可空（普通订单仍由应用层保证必填）。
- **付款码支付（被扫）**：顾客出示微信付款码、收银员扫码收款。微信付款码只有 v2 XML 接口（`pay/micropay`），签名用 **APIv2 密钥**（HMAC-SHA256），与 JSAPI 的 APIv3 体系是两套：支付配置新增 `apiV2Key`（加密存储、只写不读、留空保留），须先在商户平台「API 安全」设置 APIv2 密钥再回填到支付配置页，未配置时收款接口直接报错提示。付款码只在服务层透传给微信，不落库、不进日志、不进审计。
- **接口**：发起 `POST .../orders/{orderId}/payments/wechat-micropay`（权限 `payment.cash.create`，金额由服务端按订单应付计算，不接受客户端金额）；查单 `GET` 同路径，返回订单最近一笔付款码尝试，本地仍处理中时实时向微信查单推进。渠道标识 `wechat_micropay`（与 `wechat_jsapi` 分开记账，退款按交易通道分流，两者都走微信退款接口原路退）。
- **状态流转**：微信同步返回成功即按 JSAPI 同一结算路径入账并触发前台小票；返回 `USERPAYING` 时前端轮询查单（顾客在手机上输密码确认）；明确拒绝时该次尝试失败、订单可重新扫码（新尝试新商户单号）；同一订单已有处理中的付款码尝试时拒绝并发提交，防止重复扣款。
- **补偿**：付款码尝试并入每分钟查单补偿——微信侧成功则结算、已关闭则同步关单、处理中超过 30 分钟本地关单（付款码本身 1 分钟过期；v2 撤销接口需要商户证书文件，本期未接）。
- **支付宝**：后续接入，通道抽象与界面已按多渠道预留。

## 12. 订单完成规则：结清后自动完成（2026-12-08 落地）

- **未结清不能完成**：订单流转到 `completed` 前，后端校验已付金额（成功支付流水合计）必须 >= 订单总额，未结清直接拒绝（「订单尚未结清，不能完成订单」）；前端对未结清的已出餐订单不显示「完成」按钮。
- **结清自动完成**：现金收款、微信结算（含 JSAPI 与付款码，共用结算路径）在同一事务内判断——订单已出餐（`ready`）且本次入账后结清，立即自动完成（写 `order.status_changed` 事件，微信侧为系统操作者、现金侧为收款收银员）。
- **先付后出餐**：订单在 `confirmed`/`preparing` 阶段先结清的，出餐流转到 `ready` 时由订单服务在同一事务内顺带完成，不需要再点「完成」。
- **金额单**：无菜品、没有出餐环节，`confirmed` 状态下结清即自动完成。
- 手动「完成订单」保留为兜底入口（权限 `order.complete`），只对已结清的 `ready` 订单出现。
