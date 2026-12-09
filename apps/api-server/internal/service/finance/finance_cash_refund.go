package finance

// 现金退款服务（班次退款）：可退上下文、退款申请、审批与完成（自 finance.go 拆分）。

import (
	"context"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// GetOrderCashRefundContext 校验退款申请权限后返回订单上的现金可退余额。申请金额仍会在写入时再次校验。
func (s *Service) GetOrderCashRefundContext(ctx context.Context, actor Actor, storeID, orderID string) (model.OrderCashRefundContext, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.OrderCashRefundContext{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if !validID(orderID) {
		return model.OrderCashRefundContext{}, fail(consts.CodeInvalidRequest, "订单编号无效")
	}
	result, err := s.repository.GetOrderCashRefundContext(ctx, actor.TenantID, storeID, orderID)
	if err != nil {
		return model.OrderCashRefundContext{}, preserveCode(err, "查询订单现金可退金额")
	}
	if result.Payments == nil {
		result.Payments = make([]model.CashRefundablePayment, 0)
	}
	for i := range result.Payments {
		if result.Payments[i].Refunds == nil {
			result.Payments[i].Refunds = make([]model.CashRefund, 0)
		}
	}
	return result, nil
}

// ListCashRefunds 校验退款申请或审批权限后分页查询现金退款。审批和完成仍分别要求各自的权限。
func (s *Service) ListCashRefunds(ctx context.Context, actor Actor, storeID string, in ListCashRefundsInput) (model.CashRefundPage, error) {
	if err := s.authorizeAny(ctx, actor, storeID, PermissionCashRefundCreate, PermissionRefundApprove); err != nil {
		return model.CashRefundPage{}, err
	}
	in.Status = strings.TrimSpace(in.Status)
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	switch in.Status {
	case "", model.RefundStatusPending, model.RefundStatusApproved, model.RefundStatusRejected, model.RefundStatusCompleted:
	default:
		return model.CashRefundPage{}, fail(consts.CodeInvalidRequest, "退款状态或分页参数无效")
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.CashRefundPage{}, fail(consts.CodeInvalidRequest, "退款状态或分页参数无效")
	}
	result, err := s.repository.ListCashRefunds(ctx, actor.TenantID, storeID, in)
	if err != nil {
		return model.CashRefundPage{}, preserveCode(err, "查询现金退款")
	}
	if result.Items == nil {
		result.Items = make([]model.CashRefund, 0)
	}
	return result, nil
}

// RequestCashRefund 校验退款申请权限后提交现金退款申请。
func (s *Service) RequestCashRefund(ctx context.Context, actor Actor, storeID string, in RequestCashRefundInput) (model.CashRefundResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.CashRefundResult{}, err
	}
	in.OrderID, in.PaymentTransactionID, in.Reason, in.RequestID = strings.TrimSpace(in.OrderID), strings.TrimSpace(in.PaymentTransactionID), strings.TrimSpace(in.Reason), strings.TrimSpace(in.RequestID)
	if !validID(in.OrderID) || !validID(in.PaymentTransactionID) || in.Amount <= 0 || in.Reason == "" || utf8.RuneCountInString(in.Reason) > 500 || !validRequestID(in.RequestID) {
		return model.CashRefundResult{}, fail(consts.CodeInvalidRequest, "现金退款请求无效")
	}
	digest, err := hashCanonical(struct {
		TenantID, StoreID, OrderID, PaymentTransactionID string
		Amount                                           int64
		Reason                                           string
		ActorID, PlatformActorID                         string
	}{actor.TenantID, storeID, in.OrderID, in.PaymentTransactionID, in.Amount, in.Reason, actor.UserID, actor.PlatformAdminID})
	if err != nil {
		return model.CashRefundResult{}, err
	}
	id := s.newID()
	result, err := s.repository.RequestCashRefund(ctx, model.CashRefundCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: in.OrderID, PaymentTransactionID: in.PaymentTransactionID, RefundID: id, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: in.RequestID, RequestSHA256: digest, Amount: in.Amount, Reason: in.Reason, At: s.now().UTC()})
	if err != nil {
		return model.CashRefundResult{}, preserveCode(err, "申请现金退款")
	}
	return result, nil
}

// DecideCashRefund 校验审批权限后批准或驳回现金退款申请。
func (s *Service) DecideCashRefund(ctx context.Context, actor Actor, storeID, refundID string, in DecideCashRefundInput) (model.CashRefundResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRefundApprove); err != nil {
		return model.CashRefundResult{}, err
	}
	refundID, in.RequestID, in.RejectionReason = strings.TrimSpace(refundID), strings.TrimSpace(in.RequestID), strings.TrimSpace(in.RejectionReason)
	if !validID(refundID) || !validRequestID(in.RequestID) || (!in.Approve && (in.RejectionReason == "" || utf8.RuneCountInString(in.RejectionReason) > 500)) || (in.Approve && in.RejectionReason != "") {
		return model.CashRefundResult{}, fail(consts.CodeInvalidRequest, "现金退款审批请求无效")
	}
	digest, err := hashCanonical(struct {
		TenantID, StoreID, RefundID string
		Approve                     bool
		RejectionReason             string
		ActorID, PlatformActorID    string
	}{actor.TenantID, storeID, refundID, in.Approve, in.RejectionReason, actor.UserID, actor.PlatformAdminID})
	if err != nil {
		return model.CashRefundResult{}, err
	}
	result, err := s.repository.DecideCashRefund(ctx, model.CashRefundDecisionCommand{TenantID: actor.TenantID, StoreID: storeID, RefundID: refundID, ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: in.RequestID, RequestSHA256: digest, Approve: in.Approve, RejectionReason: in.RejectionReason, At: s.now().UTC()})
	if err != nil {
		return model.CashRefundResult{}, preserveCode(err, "审批现金退款")
	}
	return result, nil
}

// CompleteCashRefund 校验退款权限后在指定班次完成已批准的现金退款。
func (s *Service) CompleteCashRefund(ctx context.Context, actor Actor, storeID, refundID string, in CompleteCashRefundInput) (model.CashRefundCompletionResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.CashRefundCompletionResult{}, err
	}
	return s.completeCashRefund(ctx, actor, storeID, refundID, in)
}

// completeCashRefund 是不查权限的内部版（退菜联动自动退款用，触发动作已过退菜权限校验）。
func (s *Service) completeCashRefund(ctx context.Context, actor Actor, storeID, refundID string, in CompleteCashRefundInput) (model.CashRefundCompletionResult, error) {
	refundID, in.ShiftID, in.RequestID = strings.TrimSpace(refundID), strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.RequestID)
	if !validID(refundID) || !validID(in.ShiftID) || !validRequestID(in.RequestID) {
		return model.CashRefundCompletionResult{}, fail(consts.CodeInvalidRequest, "现金退款完成请求无效")
	}
	digest, err := hashCanonical(struct{ TenantID, StoreID, RefundID, ShiftID, ActorID, PlatformActorID string }{actor.TenantID, storeID, refundID, in.ShiftID, actor.UserID, actor.PlatformAdminID})
	if err != nil {
		return model.CashRefundCompletionResult{}, err
	}
	result, err := s.repository.CompleteCashRefund(ctx, model.CashRefundCommand{TenantID: actor.TenantID, StoreID: storeID, RefundID: refundID, ShiftID: in.ShiftID, TransactionID: s.newID(), MovementID: s.newID(), ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: in.RequestID, RequestSHA256: digest, At: s.now().UTC()})
	if err != nil {
		return model.CashRefundCompletionResult{}, preserveCode(err, "完成现金退款")
	}
	return result, nil
}

// initialRefundStatus 按门店配置决定新退款的起始状态。不需要审批且存在租户操作人时直接记为已批准。
func initialRefundStatus(approvalRequired bool, actorID string) string {
	if !approvalRequired && actorID != "" {
		return model.RefundStatusApproved
	}
	return model.RefundStatusPending
}
