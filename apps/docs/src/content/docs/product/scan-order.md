---
title: 扫码下单与接单
description: 顾客扫码提交订单后，收银机如何接单、拒单，以及小程序应读取的状态字段。
---

顾客端是仓库外的微信小程序。本页描述云端和收银机已经实现的契约，小程序按这里对接即可，本仓库没有改动小程序代码。

接口根路径是 `/nova/pos/v1`。金额在接口里都是分。

## 和支付状态怎么共存

顾客提交后，订单履约状态会立刻从草稿变成 `confirmed`。微信支付、现金和付款码只接受 `confirmed`、`preparing`、`ready`，所以待接单不能改成一个支付不认识的订单状态。

接单进度单独放在 `acceptanceStatus`：

| 值 | 含义 |
| --- | --- |
| `none` | 收银台订单，不走接单 |
| `pending` | 等待接单，或同桌加菜后有新批次等待接单 |
| `accepted` | 已接单 |
| `rejected` | 已拒单，未收款时订单同时变为 `canceled` |

顾客在等待接单时仍然可以支付。已经成功收款的订单不能拒单，收银机应走已有退款。

## 顾客提交

`POST /nova/pos/v1/public/tenants/{tenantId}/stores/{storeId}/orders`

请求头 `Idempotency-Key`。请求体带 `tableId`、`qrToken`、`guestCount`、`remark` 和 `items`。价格由服务端按最新已发布菜单计算，请求里不要带金额。

同一幂等键重放时返回原来的订单，不会再开一单，也不会把已接单打回待接单。

同一桌如果已有来源为 `qr_order`、未挂起、状态为草稿或已确认的订单，再次提交会追加到这张订单的下一个批次，并把该批次标为待接单。已经在制作中或已出餐的订单不能追加，会另开一张扫码订单，仍挂在同一就餐会话。收银台自己开的草稿不会被扫码加菜改掉。

`GET /nova/pos/v1/public/tenants/{tenantId}/stores/{storeId}/orders/{orderId}` 用请求头 `X-Table-Token` 确认这张订单属于这张桌。

## 顾客看到的状态

`status` 仍是原来的支付向状态，方便现有支付按钮继续工作：

`pending_payment`、`paid`、`preparing`、`served`、`completed`、`cancelled`

新增字段才表示接单和出餐进度：

| 字段 | 说明 |
| --- | --- |
| `fulfillmentStatus` | `pending_accept` 等待接单，`accepted` 已接单，`preparing` 制作中，`served` 已上菜，`completed` 已完成，`cancelled` 已取消，`rejected` 已拒单 |
| `acceptanceStatus` | 同上表的接单状态 |
| `rejectReason` | 拒单原因 |
| `pendingBatchNo` | 当前待接单批次，没有时为 0 |
| `latestBatchNo` | 订单里最新一批 |
| `payStatus` | `unpaid`、`partial`、`paid` |
| `items[].batchNo` | 这一行属于第几批 |

小程序应读取 `fulfillmentStatus` 展示等待接单、已接单、制作中和已上菜。不要只用 `status` 判断有没有接单：等待接单时 `status` 仍可能是 `pending_payment`。

## 收银机

员工接口的租户和门店来自登录身份。

`GET /nova/pos/v1/stores/{storeId}/orders?source=qr_order&acceptance=pending` 查询待接单。收银机大约每 8 秒拉一次。第一次只记住当前订单，之后出现新订单或新加菜批次才播放提示音。

`POST /nova/pos/v1/stores/{storeId}/orders/{orderId}/acceptance`

请求头 `Idempotency-Key`。请求体：

```json
{ "decision": "accept", "reason": "" }
```

`decision` 为 `accept` 或 `reject`。拒单时 `reason` 必填，最长 500 字。接单需要 `order.confirm`，拒单需要 `order.cancel`。

待接单时不能把订单推进到制作中、已出餐或已完成，取消仍然允许。接单后订单保持 `confirmed`，收银员再开始制作；扫码订单出餐在收银机上显示为上菜。

楼面状态在有待接单订单时为 `pending_accept`（待接单），优先于用餐中、待结账和已结账。订单来源是 `qr_order`，收银机显示为扫码点餐。

历史扫码订单不会补写成待接单。只有这次上线之后新提交或新加菜的订单会进入接单流程。
