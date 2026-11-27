package order

import (
	"context"

	"api-server/api/order/v1"
	"api-server/internal/model"
	financeService "api-server/internal/service/finance"
	orderService "api-server/internal/service/order"
)

func FinanceCashPayer(service *financeService.Service) orderService.CashPayer {
	return financeCashPayer{service: service}
}

type financeCashPayer struct{ service *financeService.Service }

func (p financeCashPayer) PayCash(ctx context.Context, actor orderService.Actor, storeID string, in orderService.CashPayInput) (model.CashPaymentResult, error) {
	return p.service.CreateCashPayment(ctx, financeService.Actor{TenantID: actor.TenantID, UserID: actor.UserID, PlatformAdminID: actor.PlatformAdminID, StoreID: actor.StoreID}, storeID, financeService.CreateCashPaymentInput{OrderID: in.OrderID, ShiftID: in.ShiftID, RequestID: in.RequestID, Amount: in.Amount, ReceivedAmount: in.ReceivedAmount})
}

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
