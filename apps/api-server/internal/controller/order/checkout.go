package order

import (
	"context"

	"api-server/api/order/v1"
	"api-server/internal/model"
	financeService "api-server/internal/service/finance"
	orderService "api-server/internal/service/order"
)

// FinanceCashPayer 把财务服务包装成订单结账所需的现金支付接口。
func FinanceCashPayer(service *financeService.Service) orderService.CashPayer {
	return financeCashPayer{service: service}
}

type financeCashPayer struct{ service *financeService.Service }

// PayCash 将订单现金支付请求转交给财务服务创建收款。
func (p financeCashPayer) PayCash(ctx context.Context, actor orderService.Actor, storeID string, in orderService.CashPayInput) (model.CashPaymentResult, error) {
	return p.service.CreateCashPayment(ctx, financeService.Actor{TenantID: actor.TenantID, UserID: actor.UserID, PlatformAdminID: actor.PlatformAdminID, StoreID: actor.StoreID}, storeID, financeService.CreateCashPaymentInput{OrderID: in.OrderID, ShiftID: in.ShiftID, RequestID: in.RequestID, Amount: in.Amount, ReceivedAmount: in.ReceivedAmount})
}

// CheckoutTable 校验已选门店后为桌台订单结账，可按请求决定是否立即现金收款。
func (c *ControllerV1) CheckoutTable(ctx context.Context, req *v1.CheckoutTableReq) (*v1.CheckoutTableRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.CheckoutTable(ctx, actor, req.StoreID, req.IdempotencyKey, orderService.CheckoutTableInput{
		OrderType: req.OrderType, SessionID: req.SessionID, PublicationID: req.PublicationID, GuestCount: req.GuestCount,
		Note: req.Note, Items: mapOrderItems(req.Items), ActiveOrderID: req.ActiveOrderID, ShiftID: req.ShiftID,
		ReceivedAmount: req.ReceivedAmount, Pay: req.Pay,
	}, c.payer)
	if err != nil {
		return nil, err
	}
	response := v1.CheckoutTableRes(result)
	return &response, nil
}
