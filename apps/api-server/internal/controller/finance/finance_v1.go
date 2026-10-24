package finance

import (
	"context"

	"api-server/api/finance/v1"
	"api-server/internal/consts"
	financeService "api-server/internal/service/finance"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

func (c *ControllerV1) ListCashDrawers(ctx context.Context, req *v1.ListCashDrawersReq) (*v1.ListCashDrawersRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListDrawers(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	return &v1.ListCashDrawersRes{Items: items}, nil
}
func (c *ControllerV1) CreateCashDrawer(ctx context.Context, req *v1.CreateCashDrawerReq) (*v1.CreateCashDrawerRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateDrawer(ctx, actor, req.StoreID, financeService.CreateDrawerInput{Code: req.Code, Name: req.Name, DeviceID: req.DeviceID, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.CreateCashDrawerRes(*value)
	return &response, nil
}
func (c *ControllerV1) OpenShift(ctx context.Context, req *v1.OpenShiftReq) (*v1.OpenShiftRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.OpenShift(ctx, actor, req.StoreID, financeService.OpenShiftInput{DrawerID: req.DrawerID, OpeningFloatAmount: req.OpeningFloatAmount, Note: req.Note, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.OpenShiftRes(*value)
	return &response, nil
}
func (c *ControllerV1) CloseShift(ctx context.Context, req *v1.CloseShiftReq) (*v1.CloseShiftRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CloseShift(ctx, actor, req.StoreID, req.ShiftID, financeService.CloseShiftInput{ActualCashAmount: req.ActualCashAmount, Note: req.Note, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.CloseShiftRes(*value)
	return &response, nil
}
func (c *ControllerV1) CreateCashPayment(ctx context.Context, req *v1.CreateCashPaymentReq) (*v1.CreateCashPaymentRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.CreateCashPayment(ctx, actor, req.StoreID, financeService.CreateCashPaymentInput{
		OrderID: req.OrderID, ShiftID: req.ShiftID, Amount: req.Amount, ReceivedAmount: req.ReceivedAmount, RequestID: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateCashPaymentRes(result)
	return &response, nil
}
func (c *ControllerV1) ListAuditEvents(ctx context.Context, req *v1.ListAuditEventsReq) (*v1.ListAuditEventsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.ListAuditEvents(ctx, actor, req.StoreID, financeService.ListAuditEventsInput{Action: req.Action, ResourceType: req.ResourceType, ResourceID: req.ResourceID, RequestID: req.RequestID, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListAuditEventsRes(result)
	return &response, nil
}

func (c *ControllerV1) RequestCashRefund(ctx context.Context, req *v1.RequestCashRefundReq) (*v1.RequestCashRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.RequestCashRefund(ctx, actor, req.StoreID, financeService.RequestCashRefundInput{
		OrderID: req.OrderID, PaymentTransactionID: req.PaymentTransactionID, Amount: req.Amount, Reason: req.Reason, RequestID: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	response := v1.RequestCashRefundRes(result)
	return &response, nil
}
func (c *ControllerV1) DecideCashRefund(ctx context.Context, req *v1.DecideCashRefundReq) (*v1.DecideCashRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	if req.Approve == nil {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "approve is required")
	}
	result, err := c.service.DecideCashRefund(ctx, actor, req.StoreID, req.RefundID, financeService.DecideCashRefundInput{
		Approve: *req.Approve, RejectionReason: req.RejectionReason, RequestID: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	response := v1.DecideCashRefundRes(result)
	return &response, nil
}
func (c *ControllerV1) CompleteCashRefund(ctx context.Context, req *v1.CompleteCashRefundReq) (*v1.CompleteCashRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.CompleteCashRefund(ctx, actor, req.StoreID, req.RefundID, financeService.CompleteCashRefundInput{
		ShiftID: req.ShiftID, RequestID: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	response := v1.CompleteCashRefundRes(result)
	return &response, nil
}
func selectedActor(ctx context.Context) (financeService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return financeService.Actor{}, gerror.NewCode(consts.CodeUnauthenticated)
	}
	if claims.StoreID == "" {
		return financeService.Actor{}, gerror.NewCode(consts.CodeForbidden, "selected store is required")
	}
	return financeService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}
func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}
