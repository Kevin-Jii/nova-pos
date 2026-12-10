package finance

import (
	"context"

	"api-server/api/finance/v1"
)

// CreateWechatMicropayPayment 校验已选门店后扫顾客付款码发起收款。
// 同步成功或顾客确认中都以结果结构返回；微信明确拒绝时结果为 failed 并带原因。
func (c *ControllerV1) CreateWechatMicropayPayment(ctx context.Context, req *v1.CreateWechatMicropayPaymentReq) (*v1.CreateWechatMicropayPaymentRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateWechatMicropayPayment(ctx, actor, req.StoreID, req.OrderID, req.AuthCode, req.Amount)
	if err != nil {
		return nil, err
	}
	response := v1.CreateWechatMicropayPaymentRes(value)
	return &response, nil
}

// QueryWechatMicropayPayment 校验已选门店后查询订单最近一笔付款码收款状态，
// 本地未决时服务端实时查单推进。
func (c *ControllerV1) QueryWechatMicropayPayment(ctx context.Context, req *v1.QueryWechatMicropayPaymentReq) (*v1.QueryWechatMicropayPaymentRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.QueryWechatMicropayPayment(ctx, actor, req.StoreID, req.OrderID)
	if err != nil {
		return nil, err
	}
	response := v1.QueryWechatMicropayPaymentRes(value)
	return &response, nil
}
