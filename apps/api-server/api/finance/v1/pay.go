package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

// CreateWechatJsapiPaymentReq 是小程序公开下单接口：免登录，租户与门店由路径定位，
// 请求不接受金额，应付金额由服务端按订单计算。
type CreateWechatJsapiPaymentReq struct {
	g.Meta         `path:"/api/v1/public/tenants/{tenantId}/stores/{storeId}/orders/{orderId}/payments/wechat-jsapi" tags:"微信支付" method:"post" summary:"小程序 JSAPI 下单"`
	TenantID       string `json:"tenantId" in:"path" v:"required|length:1,26"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	OpenID         string `json:"openid" v:"required|length:1,128"`
}
type CreateWechatJsapiPaymentRes model.WechatJsapiPaymentResult
