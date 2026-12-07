package finance

import (
	"context"
	"net/http"

	financeAPI "api-server/api/finance"
	"api-server/api/finance/v1"
	financeService "api-server/internal/service/finance"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// PublicControllerV1 是资金模块的公开控制器（免登录），供小程序扫码点餐链路调用；
// 租户与门店由路径定位，金额由服务端按订单计算，不接受外部传入。
type PublicControllerV1 struct{ service *financeService.Service }

// NewPublicV1 构造资金模块公开 v1 控制器。
func NewPublicV1(service *financeService.Service) *PublicControllerV1 {
	return &PublicControllerV1{service: service}
}

var _ financeAPI.IFinancePublicV1 = (*PublicControllerV1)(nil)

// CreateWechatJsapiPayment 为小程序订单创建微信 JSAPI 支付并返回调起支付参数。
func (c *PublicControllerV1) CreateWechatJsapiPayment(ctx context.Context, req *v1.CreateWechatJsapiPaymentReq) (*v1.CreateWechatJsapiPaymentRes, error) {
	value, err := c.service.CreateWechatJsapiPayment(ctx, financeService.CreateWechatJsapiPaymentInput{
		TenantID:  req.TenantID,
		StoreID:   req.StoreID,
		OrderID:   req.OrderID,
		OpenID:    req.OpenID,
		RequestID: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateWechatJsapiPaymentRes(value)
	return &response, nil
}

// WechatRefundNotifyHandler 返回微信退款结果通知的原始 HTTP 处理器，与支付通知同理：
// 需要 SDK 验签解密、应答为微信约定的 {code:SUCCESS/FAIL} 结构，不走统一响应信封。
// 同样必须是包级函数，避免公开组 Bind 的规范化处理器校验误判。
func WechatRefundNotifyHandler(service *financeService.Service) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		tenantID := r.GetRouter("tenantId").String()
		if err := service.HandleWechatRefundNotify(r.Context(), tenantID, r.Request); err != nil {
			g.Log().Warningf(r.Context(), "处理微信退款通知失败 tenant=%s err=%v", tenantID, err)
			r.Response.WriteStatus(http.StatusInternalServerError)
			r.Response.WriteJson(g.Map{"code": "FAIL", "message": "通知处理失败"})
			return
		}
		r.Response.WriteJson(g.Map{"code": "SUCCESS", "message": "成功"})
	}
}

// WechatNotifyHandler 返回微信支付结果通知的原始 HTTP 处理器：通知报文需要
// SDK 验签解密、应答必须是微信约定的 {code:SUCCESS/FAIL} 结构，不走统一响应信封。
// 处理失败回 500 + FAIL 让微信重试；业务侧已确认（含重复通知与异常审计）回 SUCCESS。
// 注意：本函数是包级函数而非控制器方法——公开组 Bind 会扫描控制器全部导出方法
// 并按规范化处理器校验签名，返回处理器的工厂方法会被误判为非法处理器。
func WechatNotifyHandler(service *financeService.Service) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		tenantID := r.GetRouter("tenantId").String()
		if err := service.HandleWechatPayNotify(r.Context(), tenantID, r.Request); err != nil {
			g.Log().Warningf(r.Context(), "处理微信支付通知失败 tenant=%s err=%v", tenantID, err)
			r.Response.WriteStatus(http.StatusInternalServerError)
			r.Response.WriteJson(g.Map{"code": "FAIL", "message": "通知处理失败"})
			return
		}
		r.Response.WriteJson(g.Map{"code": "SUCCESS", "message": "成功"})
	}
}
