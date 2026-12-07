package model

import "time"

// RefundItemSelection 是部分退款时选中的一行菜品：退几份由入参给出，
// 退多少钱由服务端按行金额比例计算，不接受客户端金额。
type RefundItemSelection struct {
	OrderItemID string `json:"orderItemId"`
	Quantity    uint   `json:"quantity"`
}

// RefundItemLine 是退款单上的一行菜品明细（refund_items 落库行）。
type RefundItemLine struct {
	OrderItemID string `json:"orderItemId"`
	Quantity    uint   `json:"quantity"`
	Amount      int64  `json:"amount"`
}

// OrderRefundItem 是订单菜品行在退款视角下的可退情况：已退数量汇总自
// 未被拒绝的退款单（pending/approved/completed 均占用），可退数量为剩余。
type OrderRefundItem struct {
	ID               string `json:"id"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Status           string `json:"status"`
	Quantity         uint   `json:"quantity"`
	TotalAmount      int64  `json:"totalAmount"`
	RefundedQuantity uint   `json:"refundedQuantity"`
	RefundedAmount   int64  `json:"refundedAmount"`
	RefundableQty    uint   `json:"refundableQuantity"`
}

// OrderRefundContext 是从历史订单发起退款需要的只读结果：全部渠道的已成功
// 支付（含各自可退余额与退款记录）和菜品行的可退数量。可退金额不接受客户端合计。
type OrderRefundContext struct {
	OrderID                string                  `json:"orderId"`
	OrderNo                string                  `json:"orderNo"`
	Status                 string                  `json:"status"`
	RefundApprovalRequired bool                    `json:"refundApprovalRequired"`
	Payments               []CashRefundablePayment `json:"payments"`
	Items                  []OrderRefundItem       `json:"items"`
}

// OrderRefundCommand 是统一退款申请的仓储命令（现金/微信共用 refunds 工作流）。
// FullRefund 为 true 时金额取该笔支付的全部可退余额，并把全部菜品剩余数量记入明细；
// 否则金额为所选菜品行按比例计算的合计。Items 是最终落库的明细行（金额已由仓储算定）。
type OrderRefundCommand struct {
	TenantID, StoreID, OrderID, RefundID, PaymentTransactionID string
	ActorID, PlatformActorID, RequestID, RequestSHA256         string
	Amount                                                     int64
	Reason                                                     string
	FullRefund                                                 bool
	Items                                                      []RefundItemSelection
	At                                                         time.Time
}

// WechatRefundPrepared 是微信退款「完成」第一阶段（落库）的产物，服务层据此调微信退款接口。
// AlreadyDone 为 true 表示该退款此前已提交过微信（幂等重放或重复点击），不再重复调用。
type WechatRefundPrepared struct {
	Refund                CashRefund
	RecordID              string
	RefundID              string
	OutRefundNo           string
	OutTradeNo            string
	ExternalTransactionID string
	RefundAmount          int64
	TotalAmount           int64
	WxRefundID            string
	ChannelStatus         string // payment_refunds 当前状态：processing / success / closed / abnormal
	AlreadyDone           bool
}

// WechatRefundResult 是返回给桌面端的微信退款完成结果：退款单本身 + 微信侧状态。
type WechatRefundResult struct {
	Refund        CashRefund `json:"refund"`
	OutRefundNo   string     `json:"outRefundNo"`
	WxRefundID    string     `json:"wxRefundId,omitempty"`
	ChannelStatus string     `json:"channelStatus"`
	Idempotent    bool       `json:"idempotent"`
}

// PendingWechatRefund 是一条待对账的微信退款（查单补偿的扫描结果）。
type PendingWechatRefund struct {
	RecordID    string
	TenantID    string
	OutRefundNo string
}
