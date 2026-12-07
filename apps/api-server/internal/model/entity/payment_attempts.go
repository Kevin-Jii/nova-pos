// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentAttempts is the golang structure for table payment_attempts.
type PaymentAttempts struct {
	Id                    string      `json:"id"              orm:"id"                `             //
	TenantId              string      `json:"tenantId"        orm:"tenant_id"         `             //
	StoreId               string      `json:"storeId"         orm:"store_id"          `             //
	PaymentIntentId       string      `json:"paymentIntentId" orm:"payment_intent_id" `             //
	Channel               string      `json:"channel"         orm:"channel"           `             // cash, wechat_jsapi
	OutTradeNo            string      `json:"outTradeNo"      orm:"out_trade_no"      `             // 商户订单号（通道侧），现金为空
	PrepayId              string      `json:"prepayId"        orm:"prepay_id"       `               //
	ExternalTransactionId string      `json:"externalTransactionId" orm:"external_transaction_id" ` // 微信交易号
	PayerOpenid           string      `json:"payerOpenid"     orm:"payer_openid"     `              //
	AmountCents           int64       `json:"amountCents"     orm:"amount_cents"     `              // 本次尝试金额（分），现金为空、取 intent 金额
	NotifyDigest          string      `json:"notifyDigest"    orm:"notify_digest"    `              // 最近一次支付回调解密报文（审计留存）
	AttemptNo             uint        `json:"attemptNo"       orm:"attempt_no"        `             //
	Status                string      `json:"status"          orm:"status"            `             // processing, succeeded, failed, closed
	FailureReason         string      `json:"failureReason"   orm:"failure_reason"    `             //
	StartedAt             *gtime.Time `json:"startedAt"       orm:"started_at"        `             //
	FinishedAt            *gtime.Time `json:"finishedAt"      orm:"finished_at"       `             //
	CreatedAt             *gtime.Time `json:"createdAt"       orm:"created_at"        `             //
}
