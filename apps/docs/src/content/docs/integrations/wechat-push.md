---
title: 微信消息推送
description: 小程序与公众号共用消息推送接收端：验签、解密、分发与去重
---

小程序与公众号使用同一套消息推送机制。Nova 后端在 `internal/service/wechatpush` 提供统一接收端，两个应用各一条推送地址，互不影响：

| 应用 | 推送地址（填入微信后台） |
| --- | --- |
| 小程序 | `https://<后端域名>/nova/pos/v1/wechat/push/miniprogram` |
| 公众号 | `https://<后端域名>/nova/pos/v1/wechat/push/official-account` |

## 后台配置步骤

1. 在 `.env` 填写对应应用的 Token 与 EncodingAESKey（见下表），重启后端。配置不齐全的应用不注册推送地址；EncodingAESKey 格式错误会阻止启动。
2. 登录微信后台（小程序：开发管理 → 消息推送配置；公众号：设置与开发 → 基本配置 → 服务器配置），填入上表地址、同一个 Token 与 EncodingAESKey。
3. 消息加解密方式选**安全模式**（推荐），数据格式选 **JSON 或 XML 均可**（接收端按包体自动识别）。
4. 提交时微信会发 GET 验证请求，接收端验签通过后原样返回 echostr，配置即生效。

| 环境变量 | 说明 |
| --- | --- |
| `NOVA_WX_MINI_APPID` | 小程序 AppID（与小程序码共用） |
| `NOVA_WX_MINI_PUSH_TOKEN` | 小程序推送 Token（自拟，与后台填写一致） |
| `NOVA_WX_MINI_PUSH_AES_KEY` | 小程序 EncodingAESKey（43 字符，后台可随机生成） |
| `NOVA_WX_OA_APPID` | 公众号 AppID |
| `NOVA_WX_OA_PUSH_TOKEN` | 公众号推送 Token |
| `NOVA_WX_OA_PUSH_AES_KEY` | 公众号 EncodingAESKey（43 字符） |

## 接收端行为

- **验签**：明文/兼容模式校验 `signature`（token、timestamp、nonce 字典序 sha1）；安全模式校验 `msg_signature`（含密文），不要混用。
- **解密**：AES-256-CBC，密钥为 `Base64Decode(EncodingAESKey + "=")`，IV 取密钥前 16 字节，PKCS#7 块大小 32；解密后校验包内 appid 与配置一致，不一致丢弃。
- **回包**：处理器无回包时回复 `success`；有回包且请求为安全模式时自动加密回包（JSON/XML 与请求同格式）。所有失败均回 HTTP 200 空串并记日志，避免触发微信重试风暴。
- **超时与重试**：微信要求 5 秒内回包、失败重试 3 次。接收端按 `MsgId`（事件类用 FromUserName+CreateTime+类型+事件）做 15 分钟进程内去重，重复推送只处理一次。
- **分发**：业务代码通过 `Dispatcher.On(msgType, event, handler)` 注册处理器（event 空表示该类型全部，msgType 为 `*` 表示全部）；未注册的消息只记录日志（app、类型、事件、发送者）并回复 success。

加解密实现已用微信官方文档的示例向量做单元测试（URL 验证签名、回包密文与签名、解密反验）。

## 当前边界

- 本期只落接收管道与分发框架，**具体业务反应**（如公众号关注自动回复、小程序客服消息转人工/自动回复、订阅消息发送结果回执处理）尚未注册处理器，推送会记录日志后回复 success。需要哪种反应，明确后在分发器上加处理器即可。
- 去重为进程内实现，多实例部署时各实例独立去重（微信重试一般落在同一连接窗口，风险可接受）。
