package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

type GetOrderRefundReq struct {
	g.Meta  `path:"/stores/{storeId}/orders/{orderId}/refund-context" tags:"订单退款" method:"get" summary:"查询订单退款上下文（全部渠道可退余额与菜品可退数量）" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
}
type GetOrderRefundRes model.OrderRefundContext

type RequestOrderRefundReq struct {
	g.Meta               `path:"/stores/{storeId}/orders/{orderId}/refunds" tags:"订单退款" method:"post" summary:"申请退款（整单或按菜品部分退款，金额由服务端计算）" security:"Bearer"`
	StoreID              string                      `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID              string                      `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey       string                      `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	PaymentTransactionID string                      `json:"paymentTransactionId" v:"required|length:1,26"`
	FullRefund           bool                        `json:"fullRefund"`
	Items                []model.RefundItemSelection `json:"items" v:"length:0,200"`
	Reason               string                      `json:"reason" v:"required|length:1,500"`
}
type RequestOrderRefundRes model.CashRefundResult

type CompleteWechatRefundReq struct {
	g.Meta         `path:"/stores/{storeId}/refunds/{refundId}/complete-wechat" tags:"订单退款" method:"post" summary:"完成已批准的微信退款（调微信退款接口原路退回）" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	RefundID       string `json:"refundId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
}
type CompleteWechatRefundRes model.WechatRefundResult
