---
title: 第三方平台接入
description: 美团、大众点评、抖音团购核销以及微信支付、支付宝的接入边界与阻塞项。
---

> 调研日期：2026-04-14。平台文档、准入和产品权限会变化，上线前必须以真实主体的控制台和最新协议复核。以下是技术设计输入，不代表平台已向 Nova POS 授权。

## 1. 统一规则

- 美团、抖音需要开发者/应用能力审核和商户授权；微信支付、支付宝需要实际收款主体进件、签约并绑定应用。
- 同步接口返回“受理”不等于最终成功。必须结合主动查询、异步回调和账单对账确认终态。
- 商户单号、退款单号、核销 token/幂等键必须持久化；超时后先查原交易，禁止生成新单号盲目重试。
- 回调先验签，再校验商户、应用、订单、金额与收款方；原始事件写入 inbox 并去重。
- 平台授权密钥、支付私钥和证书仅保存在云端密钥系统，不下发 Wails 客户端。

## 2. 美团与大众点评团购券

官方迁移说明和授权文档表明，新接入方需要在美团技术服务合作中心入驻，申请业务/API 权限；读取商家数据还要完成 OAuth 商家授权：

- [开放平台迁移入口](https://open.dianping.com/)
- [第三方业务授权](https://developer.meituan.com/docs/biz/comm-dev-isv-auth)

官方团购接口目录给出的典型流程是：验券准备 → 执行验券 → 查询确认；误核销按渠道能力申请撤销。新版执行验券支持幂等键：

- [团购 API 列表](https://developer.meituan.com/docs/biz/biz_tuangoung_e9e35039-f3f8-4fae-8950-c9f6c96a604c)
- [执行验券（新）](https://developer.meituan.com/docs/api/tuangou-ng-coupon-msconsume)
- [撤销验券](https://developer.meituan.com/docs/api/tuangou-coupon-cancel)

必须把美团和点评作为同一适配器下的不同平台能力处理。官方旧撤销接口文档明确：可核销合并后的美团和点评餐饮券，但撤销仅支持美团券，不支持点评券。此限制应进入能力矩阵，点评误核销需要人工/平台客服流程，不能假设能调用同一撤销接口。

## 3. 抖音生活服务团购券

系统服务商和应用需要申请生活服务相应权限；实际商家还需在抖音来客完成第三方应用授权：

- [开发者类型与权限](https://open.douyin.com/platform/resource/docs/accession-guide/type-and-permission)
- [团购核销能力](https://developer.open-douyin.com/docs/resource/zh-CN/local-life/develop/capability/basic/verify-introduce)
- [验券接口](https://developer.open-douyin.com/docs/resource/zh-CN/local-life/develop/OpenAPI/general-capabilities/life.capacity.fulfilment/certificate.verify)

典型流程：验券准备获得加密券码 → 带 `verify_token`、POI 和券码执行核销 → 查询券状态确认异常结果。官方文档说明撤销时限为核销后 1 小时，并给出特定重试节奏；实现时必须按接口错误类别调度，不能通用无限重试：

- [券状态查询](https://developer.open-douyin.com/docs/resource/zh-CN/local-life/develop/OpenAPI/general-capabilities/life.capacity.fulfilment/certificate.get)
- [撤销核销](https://developer.open-douyin.com/docs/resource/zh-CN/local-life/develop/OpenAPI/general-capabilities/life.capacity.fulfilment/certificate.cancel)

## 4. 微信支付

先确定接入模式：普通商户自行收款，或服务商替已入驻的特约商户发起交易。若 Nova POS 服务多个独立餐饮商户，应由支付机构审核合适的服务商模式，不能为了开发方便让平台统一代收。

- [接入模式](https://pay.weixin.qq.com/doc/v3/merchant/4012068443)
- [商户号与 AppID](https://pay.weixin.qq.com/doc/v3/merchant/4012071573)
- [API v3 签名验签](https://pay.weixin.qq.com/doc/v3/merchant/4012365342)

支付闭环需要下单、调起/扫码、回调、主动查单、超时关单和账单对账。退款支持全额或部分原路退款；申请成功只是受理，终态依赖通知或查询。失败重试复用原退款单号：

- [JSAPI 支付开发指引](https://pay.weixin.qq.com/doc/v3/merchant/4012791870)
- [退款申请](https://pay.weixin.qq.com/doc/v3/merchant/4013421148)
- [服务商退款授权](https://pay.weixin.qq.com/doc/v3/partner/4013080630)

收银客户端优先评估付款码/Native 等适合线下 POS 的产品，最终以商户实际签约能力为准，不能直接把 JSAPI 示例当桌面收银方案。

## 5. 支付宝

开发者应用、商家账号和支付产品是不同层级；服务商代调用需要商家授权并携带授权令牌：

- [创建应用](https://opendocs.alipay.com/open/009yp4)
- [绑定应用](https://opendocs.alipay.com/open/0128wr)
- [当面付接入准备](https://opendocs.alipay.com/open/01csp3)

线下 POS 扫用户付款码通常使用当面付付款码支付，用户扫描商家码使用预创建；Web、App、小程序应分别选择对应产品，不能统一称为一个“在线支付 API”。付款码支付遇到处理中/未知结果需查询，仍不明确时按官方流程撤销，并结合异步通知和账单对账：

- [支付接口与场景](https://opendocs.alipay.com/open-v3/05w66j)
- [付款码支付快速接入](https://opendocs.alipay.com/open/00f7ns)
- [异步通知](https://opendocs.alipay.com/open/00f7nu)

退款累计金额不得超过原交易，多次部分退款使用不同请求号，失败重试保持原请求号。接口受理码本身不能证明退款到账，应检查资金变化字段或调用退款查询：

- [退款接口](https://opendocs.alipay.com/open/02ekfs)
- [退款查询](https://opendocs.alipay.com/open/02ekft)

## 6. 项目阻塞项

编码真实渠道适配器前，项目方需提供：

1. 接入主体：Nova POS 是商户自研系统、ISV/系统服务商，还是只服务单一收款主体。
2. 美团技术服务合作中心与抖音生活服务的已审核应用、能力权限、测试账号和商家授权。
3. 微信支付普通商户/服务商模式、商户号、绑定 AppID、产品权限和测试配置。
4. 支付宝应用、PID、签约产品、应用密钥/证书和商家授权模式。
5. 每个平台的测试门店映射、退款审批策略和财务对账责任人。

公开资料不能确认固定费率、结算周期、统一资质清单或申请必然通过；这些以合同和平台审核为准。
