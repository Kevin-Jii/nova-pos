package finance

import (
	"context"

	"api-server/api/finance/v1"
	"api-server/internal/consts"
	"api-server/internal/model"
	financeService "api-server/internal/service/finance"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/net/ghttp"
)

// ListCashDrawers 校验已选门店后列出钱箱。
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

// CreateCashDrawer 校验已选门店后创建钱箱。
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

// UpdateCashDrawer 校验已选门店后更新钱箱名称和绑定设备。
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

// SetCashDrawerStatus 校验已选门店后更新钱箱启用状态。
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

// SetDefaultCashDrawer 校验已选门店后将指定钱箱设为默认钱箱。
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

// GetCurrentShift 校验已选门店后获取当前开放班次；没有开放班次时返回未找到。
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
		return nil, fail(consts.CodeNotFound, "当前没有开放班次")
	}
	response := v1.GetCurrentShiftRes(*value)
	return &response, nil
}

// GetMyCurrentShift 按当前登录用户查询其开放班次，不要求已选门店；没有开放班次时返回未找到。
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
		return nil, fail(consts.CodeNotFound, "当前没有开放班次")
	}
	response := v1.GetMyCurrentShiftRes(*value)
	return &response, nil
}

// ListShifts 校验已选门店后分页查询班次，可按状态过滤。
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

// GetShift 校验已选门店后获取指定班次详情。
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

// CreateShiftCashMovement 校验已选门店后为班次登记一笔现金出入。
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

// OpenShift 校验已选门店后在指定钱箱上开班，并记录备用金。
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

// CloseShift 校验已选门店后按实盘现金关闭指定班次。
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

// ListHandoverCandidates 校验已选门店后列出可交接该班次的人员；无候选人时返回空列表。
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

// HandoverShift 校验已选门店后将班次交接给指定继任者，并按实盘现金结转。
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

// CreateCashPayment 校验已选门店后为订单创建现金收款，幂等键作为请求 ID。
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

// ListAuditEvents 校验已选门店后分页查询收银相关审计事件。
func (c *ControllerV1) ListAuditEvents(ctx context.Context, req *v1.ListAuditEventsReq) (*v1.ListAuditEventsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.ListAuditEvents(ctx, actor, req.StoreID, financeService.ListAuditEventsInput{Action: req.Action, ResourceType: req.ResourceType, ResourceID: req.ResourceID, RequestID: req.RequestID, ActorUserID: req.ActorUserID, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListAuditEventsRes(result)
	return &response, nil
}

// GetOrderCashRefund 校验已选门店后查询订单的现金可退金额。
func (c *ControllerV1) GetOrderCashRefund(ctx context.Context, req *v1.GetOrderCashRefundReq) (*v1.GetOrderCashRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.GetOrderCashRefundContext(ctx, actor, req.StoreID, req.OrderID)
	if err != nil {
		return nil, err
	}
	response := v1.GetOrderCashRefundRes(result)
	return &response, nil
}

// ListCashRefunds 校验已选门店后分页查询现金退款。
func (c *ControllerV1) ListCashRefunds(ctx context.Context, req *v1.ListCashRefundsReq) (*v1.ListCashRefundsRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.service.ListCashRefunds(ctx, actor, req.StoreID, financeService.ListCashRefundsInput{Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListCashRefundsRes(result)
	return &response, nil
}

// RequestCashRefund 校验已选门店后按幂等键发起现金退款申请。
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

// DecideCashRefund 校验已选门店后审批现金退款；approve 为空时返回参数错误。
func (c *ControllerV1) DecideCashRefund(ctx context.Context, req *v1.DecideCashRefundReq) (*v1.DecideCashRefundRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	if req.Approve == nil {
		return nil, fail(consts.CodeInvalidRequest, "approve 不能为空")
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

// CompleteCashRefund 校验已选门店后在指定班次上完成现金退款。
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

// selectedActor 从登录声明构造已选门店的收银操作者，未选门店时拒绝。
func selectedActor(ctx context.Context) (financeService.Actor, error) {
	actor, err := sessionActor(ctx)
	if err != nil {
		return financeService.Actor{}, err
	}
	if actor.StoreID == "" {
		return financeService.Actor{}, fail(consts.CodeForbidden, "必须先选择门店")
	}
	return actor, nil
}

// sessionActor 从登录声明构造收银操作者，允许尚未选择门店。
func sessionActor(ctx context.Context) (financeService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok || claims.TenantID == "" || claims.UserID == "" {
		return financeService.Actor{}, fail(consts.CodeUnauthenticated)
	}
	return financeService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}

// requestID 从当前请求头读取 X-Request-ID。
func requestID(ctx context.Context) string {
	if request := ghttp.RequestFromCtx(ctx); request != nil {
		return request.Header.Get("X-Request-ID")
	}
	return ""
}
