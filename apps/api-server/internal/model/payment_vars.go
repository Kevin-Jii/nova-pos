package model

// 支付域的取值统一维护在本文件（模块级变量文件）：业务代码只引用变量名，不散写字面量；
// 新增渠道或状态时先在这里登记。这些变量只读使用，禁止在业务代码里对它们赋值。
var (
	// PayChannelCash 现金渠道。
	PayChannelCash = "cash"
	// PayChannelWechatJSAPI 微信 JSAPI 支付（顾客小程序内下单付款）。
	PayChannelWechatJSAPI = "wechat_jsapi"
	// PayChannelWechatMicropay 微信付款码支付（收银台扫顾客付款码）。
	PayChannelWechatMicropay = "wechat_micropay"
)

// 支付单、支付尝试与支付流水共用的状态取值。
var (
	// PayStatusPending 已创建，待支付。
	PayStatusPending = "pending"
	// PayStatusProcessing 处理中（如付款码已提交、等顾客确认）。
	PayStatusProcessing = "processing"
	// PayStatusSucceeded 已成功并入账。
	PayStatusSucceeded = "succeeded"
	// PayStatusFailed 已失败，可重新发起。
	PayStatusFailed = "failed"
	// PayStatusCanceled 已取消。
	PayStatusCanceled = "canceled"
	// PayStatusClosed 已关闭（如超时关单）。
	PayStatusClosed = "closed"
)

// 渠道退款记录（payment_refunds）的状态取值，与微信退款单状态对齐；现金退款不写渠道记录。
var (
	// RefundChannelStatusProcessing 退款已提交渠道，处理中。
	RefundChannelStatusProcessing = "processing"
	// RefundChannelStatusSuccess 渠道退款成功。
	RefundChannelStatusSuccess = "success"
	// RefundChannelStatusClosed 渠道退款关闭（提交失败或被关闭，可重试）。
	RefundChannelStatusClosed = "closed"
	// RefundChannelStatusAbnormal 渠道退款异常，需人工在渠道后台处理。
	RefundChannelStatusAbnormal = "abnormal"
)
