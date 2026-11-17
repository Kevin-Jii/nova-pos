package finance

import (
	"context"

	"api-server/api/finance/v1"
	"api-server/internal/consts"
	"api-server/internal/model"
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
	value, err := c.service.CreateDrawer(ctx, actor, req.StoreID, financeService.CreateDrawerInput{Name: req.Name, DeviceID: req.DeviceID, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.CreateCashDrawerRes(*value)
	return &response, nil
}
func (c *ControllerV1) UpdateCashDrawer(ctx context.Context, req *v1.UpdateCashDrawerReq) (*v1.UpdateCashDrawerRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateDrawer(ctx, actor, req.StoreID, req.DrawerID, financeService.UpdateDrawerInput{Name: req.Name, DeviceID: req.DeviceID, RequestID: requestID(ctx)})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateCashDrawerRes(*value)
	return &response, nil
}
func (c *ControllerV1) SetCashDrawerStatus(ctx context.Context, req *v1.SetCashDrawerStatusReq) (*v1.SetCashDrawerStatusRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetDrawerStatus(ctx, actor, req.StoreID, req.DrawerID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetCashDrawerStatusRes(*value)
	return &response, nil
}
func (c *ControllerV1) SetDefaultCashDrawer(ctx context.Context, req *v1.SetDefaultCashDrawerReq) (*v1.SetDefaultCashDrawerRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetDefaultDrawer(ctx, actor, req.StoreID, req.DrawerID, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetDefaultCashDrawerRes(*value)
	return &response, nil
}

func (c *ControllerV1) GetCurrentShift(ctx context.Context, req *v1.GetCurrentShiftReq) (*v1.GetCurrentShiftRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetCurrentShift(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "当前没有开放班次")
	}
	response := v1.GetCurrentShiftRes(*value)
	return &response, nil
}

func (c *ControllerV1) GetMyCurrentShift(ctx context.Context, _ *v1.GetMyCurrentShiftReq) (*v1.GetMyCurrentShiftRes, error) {
	actor, err := sessionActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetMyCurrentShift(ctx, actor)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "当前没有开放班次")
	}
	response := v1.GetMyCurrentShiftRes(*value)
	return &response, nil
}

func (c *ControllerV1) ListShifts(ctx context.Context, req *v1.ListShiftsReq) (*v1.ListShiftsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.ListShifts(ctx, actor, req.StoreID, financeService.ListShiftsInput{Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListShiftsRes(result)
	return &response, nil
}
func (c *ControllerV1) GetShift(ctx context.Context, req *v1.GetShiftReq) (*v1.GetShiftRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetShift(ctx, actor, req.StoreID, req.ShiftID)
	if err != nil {
		return nil, err
	}
	response := v1.GetShiftRes(*value)
	return &response, nil
}
func (c *ControllerV1) CreateShiftCashMovement(ctx context.Context, req *v1.CreateShiftCashMovementReq) (*v1.CreateShiftCashMovementRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateShiftCashMovement(ctx, actor, req.StoreID, financeService.CreateShiftCashMovementInput{
		ShiftID: req.ShiftID, MovementType: req.MovementType, Amount: req.Amount, Reason: req.Reason, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateShiftCashMovementRes(value)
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
func (c *ControllerV1) ListHandoverCandidates(ctx context.Context, req *v1.ListHandoverCandidatesReq) (*v1.ListHandoverCandidatesRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListHandoverCandidates(ctx, actor, req.StoreID, req.ShiftID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []model.HandoverCandidate{}
	}
	return &v1.ListHandoverCandidatesRes{Items: items}, nil
}
func (c *ControllerV1) HandoverShift(ctx context.Context, req *v1.HandoverShiftReq) (*v1.HandoverShiftRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.HandoverShift(ctx, actor, req.StoreID, req.ShiftID, financeService.HandoverShiftInput{
		SuccessorUserID: req.SuccessorUserID, ActualCashAmount: req.ActualCashAmount, Note: req.Note, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.HandoverShiftRes(*value)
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "approve 不能为空")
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
	actor, err := sessionActor(ctx)
	if err != nil {
		return financeService.Actor{}, err
	}
	if actor.StoreID == "" {
		return financeService.Actor{}, gerror.NewCode(consts.CodeForbidden, "必须先选择门店")
	}
	return actor, nil
}
func sessionActor(ctx context.Context) (financeService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok || claims.TenantID == "" || claims.UserID == "" {
		return financeService.Actor{}, gerror.NewCode(consts.CodeUnauthenticated)
	}
	return financeService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}
func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}
