package model

import "time"

// WechatMicropayCommand 是付款码收款的落单命令。Amount 为本次收款金额（分），
// 0 表示收全部待付（订单总额减已付，与 JSAPI、现金同一口径）；混合支付时可传
// 小于待付的金额，仓储在事务内校验不得超过待付。付款码是一次性凭证，只在
// 服务层透传给微信接口，不进入命令与仓储。
type WechatMicropayCommand struct {
	TenantID    string
	StoreID     string
	OrderID     string
	IntentID    string
	AttemptID   string
	OutTradeNo  string
	Amount      int64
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
