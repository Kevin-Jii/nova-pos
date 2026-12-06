package finance

import (
	"api-server/api/finance/v1"
	"context"
)

// IFinancePublicV1 是资金模块的公开接口（免登录），供小程序扫码点餐链路调用。
type IFinancePublicV1 interface {
	// CreateWechatJsapiPayment 为小程序订单创建微信 JSAPI 支付，返回调起支付参数。
	CreateWechatJsapiPayment(context.Context, *v1.CreateWechatJsapiPaymentReq) (*v1.CreateWechatJsapiPaymentRes, error)
}
