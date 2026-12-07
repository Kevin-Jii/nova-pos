package model

import "time"

// WechatJsapiPaymentCommand 是微信 JSAPI 下单第一阶段（落单）的仓储命令，
// 金额不在命令中：应付金额由仓储在事务内按订单总额减已付金额计算。
type WechatJsapiPaymentCommand struct {
	TenantID      string
	StoreID       string
	OrderID       string
	OpenID        string
	IntentID      string
	AttemptID     string
	OutTradeNo    string
	RequestID     string
	RequestSHA256 string
	RequestedAt   time.Time
}

// PreparedWechatPayment 是落单阶段的产物，服务层据此调微信下单接口。
type PreparedWechatPayment struct {
	IntentID   string
	AttemptID  string
	OutTradeNo string
	Amount     int64 // 应付金额（分），服务端计算
}

// 微信支付结算结果，由回调结算阶段产生，服务层据此决定给微信的应答。
const (
	// WechatSettleSettled 本次通知已完成入账。
	WechatSettleSettled = "settled"
	// WechatSettleAlreadySettled 重复通知，此前已入账。
	WechatSettleAlreadySettled = "already_settled"
	// WechatSettleAmountMismatch 回调金额与应付不一致，未入账并已写异常审计。
	WechatSettleAmountMismatch = "amount_mismatch"
	// WechatSettleOverpaid 入账将超过订单总额，未入账并已写异常审计，待退款处理。
	WechatSettleOverpaid = "overpaid"
	// WechatSettleAttemptNotFound 按商户订单号找不到支付尝试。
	WechatSettleAttemptNotFound = "attempt_not_found"
)

// WechatSettleCommand 是支付成功通知的结算命令，金额与时间均来自验签后的通知报文。
type WechatSettleCommand struct {
	TenantID            string
	OutTradeNo          string
	WechatTransactionID string
	PayerOpenID         string
	Amount              int64 // 实付金额（分）
	PaidAt              time.Time
	NotifyID            string
	Digest              string // 解密后的通知报文 JSON，留存审计
	TransactionRecordID string
}

// PendingWechatAttempt 是一条待对账的微信支付尝试（查单补偿的扫描结果）。
type PendingWechatAttempt struct {
	AttemptID  string
	TenantID   string
	StoreID    string
	IntentID   string
	Channel    string // wechat_jsapi / wechat_micropay，查单补偿按通道选查询接口
	OutTradeNo string
	Amount     int64 // 应付金额（分）
	StartedAt  time.Time
}

// WechatJsapiPaymentResult 是返回给小程序的调起支付参数集合，
// 同时作为幂等响应体落库，重放时原样返回。
type WechatJsapiPaymentResult struct {
	PaymentIntentID  string `json:"paymentIntentId"`
	PaymentAttemptID string `json:"paymentAttemptId"`
	OutTradeNo       string `json:"outTradeNo"`
	Amount           int64  `json:"amount"`
	AppID            string `json:"appId"`
	TimeStamp        string `json:"timeStamp"`
	NonceStr         string `json:"nonceStr"`
	Package          string `json:"package"`
	SignType         string `json:"signType"`
	PaySign          string `json:"paySign"`
	Idempotent       bool   `json:"idempotent"`
}
