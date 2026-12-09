package model

import "time"

// WechatMicropayCommand 是付款码收款的落单命令。金额不在命令中：应付金额
// 由仓储在事务内按订单总额减已付金额计算（与 JSAPI、现金同一口径）。
// 付款码是一次性凭证，只在服务层透传给微信接口，不进入命令与仓储。
type WechatMicropayCommand struct {
	TenantID    string
	StoreID     string
	OrderID     string
	IntentID    string
	AttemptID   string
	OutTradeNo  string
	RequestedAt time.Time
}

// MicropayAttemptState 是订单最近一笔付款码支付尝试的状态快照（查单接口用）。
type MicropayAttemptState struct {
	IntentID      string
	AttemptID     string
	OutTradeNo    string
	Amount        int64  // 应付金额（分）
	Status        string // processing / succeeded / failed / closed
	FailureReason string
}

// WechatMicropayResult 是付款码收款的对外结果：发起收款与查询状态共用同一契约。
// Status 取值：processing（顾客尚未在手机上确认/完成付款）、succeeded（已入账）、
// failed（微信明确拒绝，FailureReason 为可读原因，可重新扫码）、closed（已关单）。
type WechatMicropayResult struct {
	PaymentIntentID  string `json:"paymentIntentId"`
	PaymentAttemptID string `json:"paymentAttemptId"`
	OutTradeNo       string `json:"outTradeNo"`
	Amount           int64  `json:"amount"`
	Status           string `json:"status"`
	FailureReason    string `json:"failureReason,omitempty"`
}
