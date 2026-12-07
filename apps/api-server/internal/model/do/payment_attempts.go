// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// PaymentAttempts is the golang structure of table payment_attempts for DAO operations like Where/Data.
type PaymentAttempts struct {
	g.Meta                `orm:"table:payment_attempts, do:true"`
	Id                    any         //
	TenantId              any         //
	StoreId               any         //
	PaymentIntentId       any         //
	Channel               any         // cash, wechat_jsapi
	OutTradeNo            any         // 商户订单号（通道侧），现金为空
	PrepayId              any         //
	ExternalTransactionId any         // 微信交易号
	PayerOpenid           any         //
	AmountCents           any         // 本次尝试金额（分），现金为空、取 intent 金额
	NotifyDigest          any         // 最近一次支付回调解密报文（审计留存）
	AttemptNo             any         //
	Status                any         // processing, succeeded, failed, closed
	FailureReason         any         //
	StartedAt             *gtime.Time //
	FinishedAt            *gtime.Time //
	CreatedAt             *gtime.Time //
}
