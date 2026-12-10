---
title: 扫码下单自动开单
description: 顾客扫码提交订单后自动开单并打印后厨小票，以及小程序应读取的状态字段。
---

顾客端是仓库外的微信小程序。本页描述云端和收银机已经实现的契约，小程序按这里对接即可。

接口根路径是 `/nova/pos/v1`。金额在接口里都是分。

## 自动开单，不接单

2026-12-10 定版：扫码订单自动开单，不需要收银员接单、开单或点制作。

顾客提交后，订单履约状态立刻从草稿变成 `confirmed`，同时自动打印后厨菜品小票（门店开启自动打印后厨单时）。同桌加菜追加新批次时，打印该批次的后厨单（标题带「加菜·第N批」）。收银机只做新单/加菜声音提醒并刷新楼面，不弹接单操作。

顾客在任何时点都可以支付。微信支付、现金和付款码接受 `confirmed`、`preparing`、`ready`。

历史上的接单维度 `acceptanceStatus` 已退役：新订单恒为 `none`，不再产生待接单，也不再拦截制作、出餐、完成流转。接单接口保留兼容存量订单，前端不再调用。

## 顾客提交

`POST /nova/pos/v1/public/tenants/{tenantId}/stores/{storeId}/orders`

请求头 `Idempotency-Key`。请求体带 `tableId`、`qrToken`、`guestCount`、`remark` 和 `items`。价格由服务端按最新已发布菜单计算，请求里不要带金额。

同一幂等键重放时返回原来的订单，不会再开一单，也不会重复打印后厨单。

同一桌如果已有来源为 `qr_order`、未挂起、状态为草稿或已确认的订单，再次提交会追加到这张订单的下一个批次并打印该批次后厨单。已经在制作中或已出餐的订单不能追加，会另开一张扫码订单，仍挂在同一就餐会话。收银台自己开的草稿不会被扫码加菜改掉。

`GET /nova/pos/v1/public/tenants/{tenantId}/stores/{storeId}/orders/{orderId}` 用请求头 `X-Table-Token` 确认这张订单属于这张桌。

## 顾客看到的状态

`status` 是支付向状态：

`pending_payment`、`paid`、`preparing`、`served`、`completed`、`cancelled`

| 字段 | 说明 |
| --- | --- |
| `fulfillmentStatus` | `pending_payment` 待支付，`paid` 已支付，`preparing` 制作中，`served` 已上菜，`completed` 已完成，`cancelled` 已取消 |
| `payStatus` | `unpaid`、`partial`、`paid` |
| `latestBatchNo` | 订单里最新一批 |
| `items[].batchNo` | 这一行属于第几批 |

## 收银机

员工接口的租户和门店来自登录身份。

收银机大约每 8 秒拉一次未完成扫码订单（`GET /nova/pos/v1/stores/{storeId}/orders?source=qr_order&incomplete=true`）。第一次只记住当前订单，之后出现新订单或加菜（总额变化）才播放提示音并刷新楼面。订单来源是 `qr_order`，收银机显示为扫码点餐；楼面不再有待接单状态。
