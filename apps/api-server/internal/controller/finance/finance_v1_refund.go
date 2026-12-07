package finance

import (
	"context"

	"api-server/api/finance/v1"
	financeService "api-server/internal/service/finance"
)

// GetOrderRefund 校验已选门店后查询订单退款上下文（全部渠道支付 + 菜品可退数量）。
func (c *ControllerV1) GetOrderRefund(ctx context.Context, req *v1.GetOrderRefundReq) (*v1.GetOrderRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.GetOrderRefundContext(ctx, actor, req.StoreID, req.OrderID)
	if err != nil {
		return nil, err
	}
	response := v1.GetOrderRefundRes(result)
	return &response, nil
}

// RequestOrderRefund 校验已选门店后按幂等键发起统一退款申请（整单或按菜品，金额服务端计算）。
func (c *ControllerV1) RequestOrderRefund(ctx context.Context, req *v1.RequestOrderRefundReq) (*v1.RequestOrderRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.RequestOrderRefund(ctx, actor, req.StoreID, financeService.RequestOrderRefundInput{
		OrderID: req.OrderID, PaymentTransactionID: req.PaymentTransactionID, Reason: req.Reason, RequestID: req.IdempotencyKey,
		FullRefund: req.FullRefund, Items: req.Items,
	})
	if err != nil {
		return nil, err
	}
	response := v1.RequestOrderRefundRes(result)
	return &response, nil
}

// CompleteWechatRefund 校验已选门店后完成已批准的微信退款（调微信退款接口原路退回）。
func (c *ControllerV1) CompleteWechatRefund(ctx context.Context, req *v1.CompleteWechatRefundReq) (*v1.CompleteWechatRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.CompleteWechatRefund(ctx, actor, req.StoreID, req.RefundID, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	response := v1.CompleteWechatRefundRes(result)
	return &response, nil
}
