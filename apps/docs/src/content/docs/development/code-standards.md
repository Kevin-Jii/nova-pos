---
title: 代码规范
description: Nova POS 前后端统一代码规范：取值归置、设计模式、SDK 隔离、工具封装与重构纪律。
---

# 代码规范

本规范是 Nova POS 全部代码（Go 后端、收银桌面端、小程序）的统一书写标准，自 2026-12-10 起执行。
规范随「代码健壮性优化」各批次落地逐步补全细则；已落地的条目即为验收标尺，新代码必须遵守，存量代码在所属批次迁移。

## 1. 取值归置（变量文件）

- 业务代码**不散写字面量**：渠道名、状态值、类型码、审计动作、权限码、魔法数字等取值，必须引用集中维护的变量名。
- 每个模块在**同级目录**维护自己的变量文件：后端为 `vars.go`（跨模块共享的取值放 `internal/model/` 对应域文件，如支付域的 `internal/model/payment_vars.go`）；前端为模块同级的 `vars.ts` / `lib/` 映射文件。
- 变量文件里的值**只读使用**：禁止在业务代码里对这些变量赋值；新增取值先在变量文件登记，再在业务代码引用。
- 例外一：必须用在 `switch case` 上的枚举保留 `const`（Go 语言限制，case 标签只能是常量）；但分发逻辑优先改成**注册表/映射表分发**（见第 3 节），从根本上消除这类 switch。
- 例外二：SQL 文本、数据库存储值、协议报文里的字面量不属于代码取值，不做替换；测试断言里的期望值可以写字面量。
- 金额一律以「分」为单位用整数传递与存储，展示层才格式化；时间统一用服务端时间类型，营业日切分走后端 `BusinessDay` 口径。

## 2. 分层与职责

- 后端沿用 GoFrame 分层：`api`（Req/Res 与参数校验标签）→ `controller`（只做参数接收与响应）→ `service`（业务逻辑、事务边界）→ 仓储实现。校验写在 Req 的 `v` 标签，服务层不重复写参数合法性判断（见 GoFrame 规范）。
- 一个文件只承载一个领域的职责：单文件超过约 1500 行必须按子域拆分（同包多文件，不改包结构与对外签名）。
- 跨服务的共用能力（分页、时间、金额、ID、审计写入等）抽到 `internal/shared/`，各服务只保留自己的业务规则，不再各写一份样板。

## 3. 设计模式选用

- **注册表分发**替代按类型/渠道的 `if/switch` 长链：支付渠道、团购核销、打印用途、消息推送分发等「按 key 选实现」的场景，统一用接口 + 注册表（map 登记、启动时注册），新增实现只加文件和一行注册，不改分发主流程。
- **策略函数表**替代前端页面里的深层三元与 `v-if` 长链：状态到文案/色调/图标/可用动作的映射，用一张映射表驱动（见第 5 节），页面只查表不判断。
- **状态机**集中定义合法流转：订单、退款、班次等状态流转只在一处定义转移表，业务代码调用流转函数，不在各处手写「当前状态 + 目标状态」的判断组合。
- 不为了模式而模式：没有第二种实现、也没有明确扩展计划的场景，不预先抽象。

## 4. 第三方 SDK 隔离

- 第三方 SDK（微信支付、芯烨云、RustFS、后续的支付宝等）只允许出现在**通道/适配层**：后端在 `internal/pkg/` 或服务内的 `channel/` 子包，前端在 `api/` 适配层。
- 服务层只依赖自己定义的语义接口（如支付通道接口的下单/查单/退款/验签），不直接引用 SDK 的类型、错误码与协议字段；SDK 的错误码在适配层统一映射为业务错误（`internal/consts` 的错误码体系）。
- 协议细节（签名、时间戳、金额单位换算、状态枚举翻译）全部收敛在适配层内部，并配适配层自己的单元测试。

## 5. 前端规范

- 通用函数进 `src/lib/`（金额、日期时间、状态映射、分页计算等），通用组合逻辑进 `src/composables/`（分页、确认弹窗、列表加载等），页面里不重复实现。
- 状态展示一律**单表驱动**：同一状态的文案、色调、图标维护在一张映射表里，禁止在多个页面/组件各写一份平行映射。
- 动态组件与弹窗走设计系统组件（DsDialog/DsDrawer/DsDataTable 等）；后台 CRUD 页面用通用列表+表单组合，不逐页复制样板。
- 组件超过约 800 行按区块拆子组件；`store` 按域拆分，跨域状态通过明确的 action 调用，不互相直改内部状态。
- 原生 `<button>` 的边框约定继续有效（见项目 AGENTS.md：加边框必须配 `border-solid`，无边框必须显式 `border-none`）。

## 6. 错误与日志

- 后端错误统一 `gerror` 包装并带业务错误码；不吞异常，仓储层错误向服务层透传时补上下文。
- 异步/旁路能力（自动打印、消息推送、自动退款）失败只记日志不回滚主流程，日志必须带可检索的业务键（订单号、退款单号、商户单号）。
- 敏感值（密钥、付款码、token）不进日志、不进审计 payload、不进错误信息。

## 7. 重构纪律

- 重构只动结构不动行为：接口签名、数据库结构、对外响应格式保持不变；每批重构给出回归验证清单并单独验证后再进下一批。
- 每批一个主题（变量收敛、通道抽象、文件拆分等），不跨批混改；改动前先盘点现状与影响面，改完逐项核对。
- 生成文件（dao/do/entity、Wails bindings）不手改；结构变更走迁移与代码生成流程。

## 落地进度

- 第 0 批（本页框架）与第 1 批（支付域变量收敛：`internal/model/payment_vars.go`，finance 服务渠道/支付状态字面量已替换）于 2026-12-10 落地，finance 与 model 测试通过。
- 第 2 批（退款渠道注册表）于 2026-12-10 落地：`internal/service/finance/refund_channel.go` 集中维护可退渠道集合、微信渠道判定与自动退款的渠道完成注册表（`autoRefundFinishers`），退菜自动退款的分发与退款仓储的渠道门都改为查表；新增退款渠道（如支付宝）只需新增完成函数、登记一行并把渠道加入集合。支付的下单/回调/查单目前各渠道形态差异大（预下单+回调、同步付款码、现金即时入账），按第 3 节「没有第二种同构实现不预先抽象」的原则不强行套统一接口，各渠道保持独立实现文件与一致的命名（Prepare/Settle/Reconcile），分发点只出现在注册表里。
- 第 3 批（SDK 隔离）分两半推进：3a 芯烨云已于 2026-12-10 落地——printer 服务的 Gateway 改为语义接口（只返回 Go error 与语义值），新增 `internal/service/printer/gateway_xpyun.go` 适配层统一做协议响应码→error 的映射与状态字段解析，服务层不再接触 `xpyun/model` 类型；移植来的 SDK 包保持原样以便与上游同步。明确约定：打印类调用不做自动重试（提交结果未知时重试会重复出单）。诊断用的打印机状态接口是已知例外，仍透传原始响应。3b 微信支付已于 2026-12-10 落地：新增 `internal/service/finance/wechat_gateway.go` 语义网关，集中全部 APIv3 的 SDK 请求构造与响应解引用——预下单（`wechatPrepayJSAPI`）、查单（`wechatQueryOrder`）、关单（`wechatCloseOrder`）、支付通知解析（`wechatParsePaymentNotify`）、退款申请/查单（`wechatCreateRefund`/`wechatQueryRefund`）都只返回语义类型；查单与通知共用 `wechatPaymentSnapshot` 语义快照（结算 Digest 仍取 SDK 响应结构的 JSON 原文，与历史口径一致）。自此 finance 包内 SDK 类型只出现在 `wechat_client.go`（客户端工厂）与 `wechat_gateway.go` 两个文件（付款码 v2 协议另在 `wechat_micropay_client.go`），下单、查单补偿、回调、退款四个服务文件不再引用 SDK。后续接支付宝时按同一模式新增其网关文件，服务层不感知协议差异。
- 第 4 批（巨型文件拆分）于 2026-12-10 落地，全部为同包内按域拆文件、不动签名与行为：finance 仓储 `repository_mysql.go`（71KB）拆为核心（类型/审计/共用 helper）+ `repository_mysql_drawer.go`（钱箱）+ `repository_mysql_shift.go`（班次/交班/现金流水）+ `repository_mysql_cash_payment.go`（现金收款）+ `repository_mysql_cash_refund.go`（现金退款三段流）；finance 服务 `finance.go`（44KB）拆为核心（类型/接口/授权/共用 helper）+ `finance_drawer.go` + `finance_shift.go` + `finance_cash_payment.go` + `finance_cash_refund.go`；桌面桥接 `cloud_client.go`（4654 行）拆为 `cloud_client.go`（核心：会话/请求管线）+ `cloud_auth.go` + `cloud_platform.go` + `cloud_admin.go` + `cloud_finance.go` + `cloud_dining.go` + `cloud_orders.go`。约定：单文件以约 1000 行为上限，新增代码按域归入对应文件，不再往核心文件堆积。
- 第 5 批（前端 lib 与状态映射）第一部分于 2026-12-10 落地：新增 `frontend/src/lib/datetime.ts`（`formatDateTime`/`formatElapsedDuration` 为全前端唯一时间格式化实现，历史订单页、本桌订单窗口、商品页各自的本地 `formatTime` 已删除并统一引用）；新增 `frontend/src/lib/floorStatus.ts` 楼面状态单表（标签/色调/图标块/圆点/卡片边框一张表维护），楼面页原先五份平行映射（label/tone/icon/dot/card 的 if 与 Record）已改为查表单行委托。订单/支付/退款状态映射此前已集中在 `lib/orderHistory.ts`，保持不变。工作台拆分已于同日落地：`CashierWorkspace.vue`（755 行）拆为壳（顶栏/提示条/布局/退菜与取消弹窗）+ `WorkspaceTicketPanel.vue`（左侧小票面板）+ `WorkspaceProductArea.vue`（商品区）+ `CheckoutDialog.vue`（结账弹窗，微信轮询与现金找零状态自持）+ `HeldOrdersDialog.vue`（取单弹窗），子组件直读 cashier/shell 两个 store、跨界动作走少量 props/emits，壳文件降至 280 行。后台样板收敛已于同日落地：盘点发现 17 个页面/弹窗各有一份本地 `messageOf` 错误文案提取（两种写法并存），已统一为 `frontend/src/lib/errors.ts` 的 `messageOf(cause, fallback?)` 并逐页替换（历史订单页的专属兜底文案改为传参保留）；约定新增页面直接引 lib，不再本地复制此类工具函数。各后台页的列表加载/分页/弹窗表单因数据形态差异较大，不强行套统一 CRUD 框架，按第 3 节原则保持各页实现、共用 lib 与设计系统组件即可。

第 6 批（顾客点餐小程序）已于同日落地：小程序请求层（core/request 适配器分层）、金额（utils/money）、错误（core/request/errors）与类型（api/types）本就单点维护，本批只收敛了唯一一处重复——订单状态文案与步骤映射从 order-status、orders 两页抽到 `utils/order-status.ts`（ORDER_STATUS_TEXT / ORDER_STATUS_STEP / orderStatusText / isOrderFinished），页面统一引用。至此第 0–6 批计划全部落地；后续新增代码按本文档执行，新增重复样板先抽共用再落页面。
- 后续批次：小程序规范同步（可选）。每批落地后在本页补对应细则。

## 8. 防重复提交（全接口幂等）

- 每个写请求必须唯一：网络卡顿连点、客户端重试、断线重发不得产生第二次业务执行。三层防线缺一不可：
  1. 前端 `api/desktop.ts` 调用去重：相同方法+相同参数的并发调用只执行一次、共享同一 Promise，结束后下一次点击正常执行。
  2. 桌面桥接 `request()` 为每个写请求自动生成唯一 `Idempotency-Key`（调用方已有 pending 键时沿用），401 刷新重试复用同键。
  3. 后端幂等中间件（`internal/service/middleware/idempotency.go`，表 `api_idempotency_keys`）：带键写请求先占位再执行，同键同请求体重试重放原响应（`X-Idempotent-Replay: true`），处理中重复提交与同键异请求体返回 409，5xx 与 401/403 不落记录允许同键重试，记录保留 24 小时；作用域只绑方法+路径+键、不绑令牌（令牌轮换后 pending 重试仍命中）；auth 接口不参与（防令牌重放），无键请求透传兼容旧客户端。
- 领域级幂等（下单/收款/退款的 pending 键落盘、服务端去重）继续保留，与通用中间件叠加：通用层防「同一次请求被发多次」，领域层防「同一笔业务被重复创建」。
- 新增写接口默认即受保护，无需逐个声明；不得绕过桥接 `request()` 直连 HTTP 发写请求。
