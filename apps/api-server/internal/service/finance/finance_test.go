package finance

import (
	"context"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeAuthorization struct{ value identity.Authorization }

func (f *fakeAuthorization) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	return f.value, nil
}

type fakeRepository struct {
	payment  model.CashPaymentCommand
	refund   model.CashRefundCommand
	decision model.CashRefundDecisionCommand
}

func (*fakeRepository) ListAuditEvents(_ context.Context, tenantID, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	return model.AuditEventPage{Items: []model.AuditEvent{{ID: "audit-1", TenantID: tenantID, StoreID: storeID, Action: in.Action}}, Page: in.Page, PageSize: in.PageSize, Total: 1}, nil
}
func (*fakeRepository) ListDrawers(context.Context, string, string) ([]model.CashDrawer, error) {
	return nil, nil
}
func (*fakeRepository) CreateDrawer(context.Context, model.CashDrawer, string, string) error {
	return nil
}
func (*fakeRepository) OpenShift(context.Context, model.Shift, string) error { return nil }
func (*fakeRepository) CloseShift(_ context.Context, tenantID, storeID, shiftID, actorID string, actual int64, note, requestID string, _ time.Time) (*model.Shift, error) {
	return &model.Shift{ID: shiftID, TenantID: tenantID, StoreID: storeID, Status: model.ShiftStatusClosed}, nil
}
func (r *fakeRepository) CreateCashPayment(_ context.Context, command model.CashPaymentCommand) (model.CashPaymentResult, error) {
	r.payment = command
	return model.CashPaymentResult{Payment: model.CashPaymentTransaction{ID: command.TransactionID, Amount: command.Amount, ReceivedAmount: command.ReceivedAmount, ChangeAmount: command.ReceivedAmount - command.Amount}}, nil
}
func (r *fakeRepository) RequestCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundResult, error) {
	r.refund = command
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, Status: model.RefundStatusPending, RequestedAmount: command.Amount}}, nil
}
func (r *fakeRepository) DecideCashRefund(_ context.Context, command model.CashRefundDecisionCommand) (model.CashRefundResult, error) {
	r.decision = command
	status := model.RefundStatusRejected
	if command.Approve {
		status = model.RefundStatusApproved
	}
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, Status: status}}, nil
}
func (r *fakeRepository) CompleteCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundCompletionResult, error) {
	return model.CashRefundCompletionResult{Refund: model.CashRefund{ID: command.RefundID, Status: model.RefundStatusCompleted}, Transaction: model.CashRefundTransaction{ID: command.TransactionID}}, nil
}

func TestFinanceAuthorizationAndValidation(t *testing.T) {
	auth := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionCashManage, PermissionShiftOpen, PermissionShiftClose, PermissionShiftRead, PermissionCashPaymentCreate, PermissionCashRefundCreate, PermissionRefundApprove, PermissionAuditRead}}}
	repository := &fakeRepository{}
	service, err := NewService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	if _, err = service.CreateDrawer(context.Background(), actor, "store-1", CreateDrawerInput{Code: "D1", Name: "Counter", RequestID: "drawer-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err = service.OpenShift(context.Background(), actor, "store-1", OpenShiftInput{DrawerID: "drawer-1", OpeningFloatAmount: 1000, RequestID: "shift-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err = service.CloseShift(context.Background(), actor, "store-1", "shift-1", CloseShiftInput{ActualCashAmount: 1000, RequestID: "close-1"}); err != nil {
		t.Fatal(err)
	}
	first, err := service.CreateCashPayment(context.Background(), actor, "store-1", CreateCashPaymentInput{OrderID: " order-1 ", ShiftID: " shift-1 ", Amount: 900, ReceivedAmount: 1000, RequestID: " pay-1 "})
	if err != nil || first.Payment.ChangeAmount != 100 || len(repository.payment.RequestSHA256) != 64 || repository.payment.OrderID != "order-1" || repository.payment.RequestID != "pay-1" {
		t.Fatalf("cash payment=%#v command=%#v err=%v", first, repository.payment, err)
	}
	firstHash := repository.payment.RequestSHA256
	requested, err := service.RequestCashRefund(context.Background(), actor, "store-1", RequestCashRefundInput{OrderID: " order-1 ", PaymentTransactionID: " payment-1 ", Amount: 400, Reason: " customer return ", RequestID: " refund-1 "})
	if err != nil || requested.Refund.Status != model.RefundStatusPending || len(repository.refund.RequestSHA256) != 64 || repository.refund.Reason != "customer return" {
		t.Fatalf("refund request=%#v command=%#v err=%v", requested, repository.refund, err)
	}
	refundHash := repository.refund.RequestSHA256
	_, err = service.RequestCashRefund(context.Background(), actor, "store-1", RequestCashRefundInput{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 400, Reason: "customer return", RequestID: "refund-1"})
	if err != nil || repository.refund.RequestSHA256 != refundHash {
		t.Fatalf("refund normalized hash changed: %v", err)
	}
	if _, err = service.DecideCashRefund(context.Background(), actor, "store-1", requested.Refund.ID, DecideCashRefundInput{Approve: true, RequestID: "approve-1"}); err != nil || len(repository.decision.RequestSHA256) != 64 {
		t.Fatalf("approve refund: %v %#v", err, repository.decision)
	}
	if _, err = service.DecideCashRefund(context.Background(), actor, "store-1", requested.Refund.ID, DecideCashRefundInput{Approve: false, RequestID: "reject-bad"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("empty rejection reason: %v", err)
	}
	if _, err = service.CompleteCashRefund(context.Background(), actor, "store-1", requested.Refund.ID, CompleteCashRefundInput{ShiftID: "shift-1", RequestID: "complete-1"}); err != nil {
		t.Fatalf("complete refund: %v", err)
	}
	audits, err := service.ListAuditEvents(context.Background(), actor, "store-1", ListAuditEventsInput{Action: " refund.cash.completed ", Page: 1, PageSize: 20})
	if err != nil || audits.Total != 1 || len(audits.Items) != 1 || audits.Items[0].Action != "refund.cash.completed" {
		t.Fatalf("audit events=%#v err=%v", audits, err)
	}
	if _, err = service.ListAuditEvents(context.Background(), actor, "store-1", ListAuditEventsInput{Page: 0, PageSize: 101}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("invalid audit pagination: %v", err)
	}
	for _, invalid := range []RequestCashRefundInput{
		{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 0, Reason: "reason", RequestID: "bad"},
		{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 1, Reason: " ", RequestID: "bad"},
	} {
		if _, err = service.RequestCashRefund(context.Background(), actor, "store-1", invalid); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
			t.Fatalf("invalid refund request: %#v %v", invalid, err)
		}
	}
	_, err = service.CreateCashPayment(context.Background(), actor, "store-1", CreateCashPaymentInput{OrderID: "order-1", ShiftID: "shift-1", Amount: 900, ReceivedAmount: 1000, RequestID: "pay-1"})
	if err != nil || repository.payment.RequestSHA256 != firstHash {
		t.Fatalf("normalized hash changed: %s != %s err=%v", repository.payment.RequestSHA256, firstHash, err)
	}
	for _, invalid := range []CreateCashPaymentInput{
		{OrderID: "order-1", ShiftID: "shift-1", Amount: 0, ReceivedAmount: 1, RequestID: "bad"},
		{OrderID: "order-1", ShiftID: "shift-1", Amount: 2, ReceivedAmount: 1, RequestID: "bad"},
	} {
		if _, err = service.CreateCashPayment(context.Background(), actor, "store-1", invalid); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
			t.Fatalf("invalid cash payment: %#v %v", invalid, err)
		}
	}
	if _, err = service.OpenShift(context.Background(), actor, "store-1", OpenShiftInput{DrawerID: "drawer-1", OpeningFloatAmount: -1, RequestID: "bad"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("negative float: %v", err)
	}
	auth.value.Permissions = []string{PermissionShiftRead}
	if _, err = service.RequestCashRefund(context.Background(), actor, "store-1", RequestCashRefundInput{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 1, Reason: "reason", RequestID: "revoked-refund"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("fresh refund permission: %v", err)
	}
	if _, err = service.DecideCashRefund(context.Background(), actor, "store-1", "refund-1", DecideCashRefundInput{Approve: true, RequestID: "revoked-approve"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("fresh approve permission: %v", err)
	}
	if _, err = service.CreateCashPayment(context.Background(), actor, "store-1", CreateCashPaymentInput{OrderID: "order-1", ShiftID: "shift-1", Amount: 1, ReceivedAmount: 1, RequestID: "revoked"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("fresh payment permission: %v", err)
	}
	if _, err = service.ListAuditEvents(context.Background(), actor, "store-1", ListAuditEventsInput{Page: 1, PageSize: 20}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("fresh audit permission: %v", err)
	}
	auth.value.Permissions = nil
	if _, err = service.ListDrawers(context.Background(), actor, "store-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("fresh permission: %v", err)
	}
	if _, err = service.ListDrawers(context.Background(), actor, "store-2"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("selected store: %v", err)
	}
}
