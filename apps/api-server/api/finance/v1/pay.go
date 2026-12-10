package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

// CreateWechatJsapiPaymentReq 是小程序公开下单接口：免登录，租户与门店由路径定位，
// 请求不接受金额，应付金额由服务端按订单计算。
type CreateWechatJsapiPaymentReq struct {
	g.Meta         `path:"/public/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/payments/wechat-jsapi" tags:"微信支付" method:"post" summary:"小程序 JSAPI 下单"`
	TenantID       string `json:"tenantId" in:"path" v:"required|length:1,26"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	OpenID         string `json:"openid" v:"required|length:1,128"`
}
type CreateWechatJsapiPaymentRes model.WechatJsapiPaymentResult

// CreateWechatMicropayPaymentReq 是收银台付款码收款接口：收银员扫顾客微信付款码
// 发起收款。Amount 为本次收款金额（分），0 或不传表示收全部待付；混合支付时
// 可传小于待付的金额先收一部分，服务端校验不得超过待付。付款码是一次性凭证，
// 只透传给微信接口，不落库、不进日志。
type CreateWechatMicropayPaymentReq struct {
	g.Meta   `path:"/stores/{storeId}/orders/{orderId}/payments/wechat-micropay" tags:"微信支付" method:"post" summary:"付款码收款（扫顾客付款码）" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID  string `json:"orderId" in:"path" v:"required|length:1,26"`
	AuthCode string `json:"authCode" v:"required|regex:^\\d{10,32}$#付款码格式不正确"`
	Amount   int64  `json:"amount" v:"min:0#收款金额无效"`
}
type CreateWechatMicropayPaymentRes model.WechatMicropayResult

// QueryWechatMicropayPaymentReq 查询订单最近一笔付款码收款状态；本地仍未决时
// 服务端会实时向微信查单推进（顾客在手机上确认付款后靠它感知成功）。
type QueryWechatMicropayPaymentReq struct {
	g.Meta  `path:"/stores/{storeId}/orders/{orderId}/payments/wechat-micropay" tags:"微信支付" method:"get" summary:"查询付款码收款状态" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
}
type QueryWechatMicropayPaymentRes model.WechatMicropayResult
