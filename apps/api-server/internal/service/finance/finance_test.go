package finance

import (
	"context"
	"fmt"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeAuthorization struct {
	value identity.Authorization
	calls int
}

func (f *fakeAuthorization) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	f.calls++
	return f.value, nil
}

type fakeRepository struct {
	drawerActor, drawerPlatformActor string
	opened                           model.Shift
	closedActor, closedPlatformActor string
	payment                          model.CashPaymentCommand
	refund                           model.CashRefundCommand
	decision                         model.CashRefundDecisionCommand
	completion                       model.CashRefundCommand
}

func (*fakeRepository) ListAuditEvents(_ context.Context, tenantID, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	return model.AuditEventPage{Items: []model.AuditEvent{{ID: "audit-1", TenantID: tenantID, StoreID: storeID, Action: in.Action}}, Page: in.Page, PageSize: in.PageSize, Total: 1}, nil
}
func (*fakeRepository) ListDrawers(context.Context, string, string) ([]model.CashDrawer, error) {
	return nil, nil
}
func (r *fakeRepository) CreateDrawer(_ context.Context, value *model.CashDrawer, actorID, platformActorID, _ string) error {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	if value != nil && value.Code == "" {
		value.Code = "D01"
	}
	return nil
}
func (r *fakeRepository) UpdateDrawer(_ context.Context, _, _, drawerID, name, deviceID, actorID, platformActorID, _ string) (*model.CashDrawer, error) {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	return &model.CashDrawer{ID: drawerID, Name: name, DeviceID: deviceID, Status: model.CashDrawerActive}, nil
}
func (r *fakeRepository) SetDrawerStatus(_ context.Context, _, _, drawerID, actorID, platformActorID string, status uint, _ string) (*model.CashDrawer, error) {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	return &model.CashDrawer{ID: drawerID, Status: status}, nil
}
func (r *fakeRepository) SetDefaultDrawer(_ context.Context, _, _, drawerID, actorID, platformActorID, _ string) (*model.CashDrawer, error) {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	return &model.CashDrawer{ID: drawerID, IsDefault: true, Status: model.CashDrawerActive}, nil
}
func (r *fakeRepository) GetCurrentOpenShift(_ context.Context, tenantID, storeID, openedBy string) (*model.Shift, error) {
	if r.opened.ID == "" || r.opened.TenantID != tenantID || r.opened.StoreID != storeID || r.opened.OpenedBy != openedBy || r.opened.Status != model.ShiftStatusOpen {
		return nil, nil
	}
	value := r.opened
	return &value, nil
}
func (r *fakeRepository) OpenShift(_ context.Context, value model.Shift, _ string) error {
	r.opened = value
	return nil
}
func (r *fakeRepository) CloseShift(_ context.Context, tenantID, storeID, shiftID, actorID, platformActorID string, actual int64, note, requestID string, _ time.Time) (*model.Shift, error) {
	r.closedActor, r.closedPlatformActor = actorID, platformActorID
	return &model.Shift{ID: shiftID, TenantID: tenantID, StoreID: storeID, Status: model.ShiftStatusClosed, ClosedBy: actorID, PlatformClosedBy: platformActorID}, nil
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
	r.completion = command
	return model.CashRefundCompletionResult{Refund: model.CashRefund{ID: command.RefundID, Status: model.RefundStatusCompleted}, Transaction: model.CashRefundTransaction{ID: command.TransactionID}}, nil
}

func TestFinancePlatformActorPropagationAndHashSeparation(t *testing.T) {
	auth := &fakeAuthorization{}
	repository := &fakeRepository{}
	service, err := NewService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return "01JFINANCEPLATFORM00000001" }
	platformID := "01JPLATFORMADMIN0000000001"
	actor := Actor{TenantID: "tenant-1", PlatformAdminID: platformID, StoreID: "store-1"}

	if _, err = service.CreateDrawer(context.Background(), actor, "store-1", CreateDrawerInput{Name: "平台钱箱", RequestID: "drawer-platform"}); err != nil {
		t.Fatal(err)
	}
	if _, err = service.OpenShift(context.Background(), actor, "store-1", OpenShiftInput{DrawerID: "drawer-1", RequestID: "shift-platform"}); err != nil {
		t.Fatal(err)
	}
	if _, err = service.CloseShift(context.Background(), actor, "store-1", "shift-1", CloseShiftInput{ActualCashAmount: 1, RequestID: "close-platform"}); err != nil {
		t.Fatal(err)
	}
	if repository.drawerActor != "" || repository.drawerPlatformActor != platformID || repository.opened.OpenedBy != "" || repository.opened.PlatformOpenedBy != platformID || repository.closedActor != "" || repository.closedPlatformActor != platformID {
		t.Fatalf("钱箱/班次平台 actor 未传播：%#v", repository)
	}
	if _, err = service.CreateCashPayment(context.Background(), actor, "store-1", CreateCashPaymentInput{OrderID: "order-1", ShiftID: "shift-1", Amount: 1, ReceivedAmount: 1, RequestID: "pay-platform"}); err != nil {
		t.Fatal(err)
	}
	platformHash := repository.payment.RequestSHA256
	if repository.payment.ActorID != "" || repository.payment.PlatformActorID != platformID {
		t.Fatalf("平台支付 actor 未传播：%#v", repository.payment)
	}
	if _, err = service.RequestCashRefund(context.Background(), actor, "store-1", RequestCashRefundInput{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 1, Reason: "退款", RequestID: "refund-platform"}); err != nil || repository.refund.PlatformActorID != platformID {
		t.Fatalf("平台退款 actor 未传播：%#v, %v", repository.refund, err)
	}
	if _, err = service.DecideCashRefund(context.Background(), actor, "store-1", "refund-1", DecideCashRefundInput{Approve: true, RequestID: "decision-platform"}); err != nil || repository.decision.PlatformActorID != platformID {
		t.Fatalf("平台审批 actor 未传播：%#v, %v", repository.decision, err)
	}
	if _, err = service.CompleteCashRefund(context.Background(), actor, "store-1", "refund-1", CompleteCashRefundInput{ShiftID: "shift-1", RequestID: "complete-platform"}); err != nil {
		t.Fatal(err)
	}
	if repository.completion.ActorID != "" || repository.completion.PlatformActorID != platformID {
		t.Fatalf("平台退款完成 actor 未传播：%#v", repository.completion)
	}
	if auth.calls != 0 {
		t.Fatalf("平台 actor 不应查询租户授权，实际 %d 次", auth.calls)
	}

	tenantActor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	auth.value = identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionCashPaymentCreate}}
	if _, err = service.CreateCashPayment(context.Background(), tenantActor, "store-1", CreateCashPaymentInput{OrderID: "order-1", ShiftID: "shift-1", Amount: 1, ReceivedAmount: 1, RequestID: "pay-tenant"}); err != nil {
		t.Fatal(err)
	}
	if repository.payment.RequestSHA256 == platformHash {
		t.Fatal("租户用户与平台管理员不得共享相同幂等哈希")
	}

	for _, invalid := range []Actor{
		{TenantID: "tenant-1", StoreID: "store-1"},
		{TenantID: "tenant-1", UserID: "user-1", PlatformAdminID: platformID, StoreID: "store-1"},
		{TenantID: "tenant-1", PlatformAdminID: "short", StoreID: "store-1"},
	} {
		if _, err = service.ListDrawers(context.Background(), invalid, "store-1"); gerror.Code(err).Code() != consts.CodeUnauthenticated.Code() {
			t.Fatalf("非法 actor 应拒绝：%#v, %v", invalid, err)
		}
	}
	if _, err = service.ListDrawers(context.Background(), actor, "store-2"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("平台 actor 门店不匹配应拒绝：%v", err)
	}
}

func TestFinanceAuthorizationAndValidation(t *testing.T) {
	auth := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionCashManage, PermissionCashDrawerCreate, PermissionCashDrawerUpdate, PermissionCashDrawerDisable, PermissionShiftOpen, PermissionShiftClose, PermissionShiftRead, PermissionCashPaymentCreate, PermissionCashRefundCreate, PermissionRefundApprove, PermissionAuditRead}}}
	repository := &fakeRepository{}
	service, err := NewService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	if _, err = service.CreateDrawer(context.Background(), actor, "store-1", CreateDrawerInput{Name: "Counter", RequestID: "drawer-1"}); err != nil {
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
		t.Fatalf("测试未通过：参数1=%#v，参数2=%#v，参数3=%v", first, repository.payment, err)
	}
	firstHash := repository.payment.RequestSHA256
	requested, err := service.RequestCashRefund(context.Background(), actor, "store-1", RequestCashRefundInput{OrderID: " order-1 ", PaymentTransactionID: " payment-1 ", Amount: 400, Reason: " customer return ", RequestID: " refund-1 "})
	if err != nil || requested.Refund.Status != model.RefundStatusPending || len(repository.refund.RequestSHA256) != 64 || repository.refund.Reason != "customer return" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%#v，参数3=%v", requested, repository.refund, err)
	}
	refundHash := repository.refund.RequestSHA256
	_, err = service.RequestCashRefund(context.Background(), actor, "store-1", RequestCashRefundInput{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 400, Reason: "customer return", RequestID: "refund-1"})
	if err != nil || repository.refund.RequestSHA256 != refundHash {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = service.DecideCashRefund(context.Background(), actor, "store-1", requested.Refund.ID, DecideCashRefundInput{Approve: true, RequestID: "approve-1"}); err != nil || len(repository.decision.RequestSHA256) != 64 {
		t.Fatalf("测试未通过：参数1=%v，参数2=%#v", err, repository.decision)
	}
	if _, err = service.DecideCashRefund(context.Background(), actor, "store-1", requested.Refund.ID, DecideCashRefundInput{Approve: false, RequestID: "reject-bad"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = service.CompleteCashRefund(context.Background(), actor, "store-1", requested.Refund.ID, CompleteCashRefundInput{ShiftID: "shift-1", RequestID: "complete-1"}); err != nil {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	audits, err := service.ListAuditEvents(context.Background(), actor, "store-1", ListAuditEventsInput{Action: " refund.cash.completed ", Page: 1, PageSize: 20})
	if err != nil || audits.Total != 1 || len(audits.Items) != 1 || audits.Items[0].Action != "refund.cash.completed" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", audits, err)
	}
	if _, err = service.ListAuditEvents(context.Background(), actor, "store-1", ListAuditEventsInput{Page: 0, PageSize: 101}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	for _, invalid := range []RequestCashRefundInput{
		{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 0, Reason: "reason", RequestID: "bad"},
		{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 1, Reason: " ", RequestID: "bad"},
	} {
		if _, err = service.RequestCashRefund(context.Background(), actor, "store-1", invalid); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", invalid, err)
		}
	}
	_, err = service.CreateCashPayment(context.Background(), actor, "store-1", CreateCashPaymentInput{OrderID: "order-1", ShiftID: "shift-1", Amount: 900, ReceivedAmount: 1000, RequestID: "pay-1"})
	if err != nil || repository.payment.RequestSHA256 != firstHash {
		t.Fatalf("测试未通过：参数1=%s，参数2=%s，参数3=%v", repository.payment.RequestSHA256, firstHash, err)
	}
	for _, invalid := range []CreateCashPaymentInput{
		{OrderID: "order-1", ShiftID: "shift-1", Amount: 0, ReceivedAmount: 1, RequestID: "bad"},
		{OrderID: "order-1", ShiftID: "shift-1", Amount: 2, ReceivedAmount: 1, RequestID: "bad"},
	} {
		if _, err = service.CreateCashPayment(context.Background(), actor, "store-1", invalid); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", invalid, err)
		}
	}
	if _, err = service.OpenShift(context.Background(), actor, "store-1", OpenShiftInput{DrawerID: "drawer-1", OpeningFloatAmount: -1, RequestID: "bad"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	auth.value.Permissions = []string{PermissionShiftRead}
	if _, err = service.RequestCashRefund(context.Background(), actor, "store-1", RequestCashRefundInput{OrderID: "order-1", PaymentTransactionID: "payment-1", Amount: 1, Reason: "reason", RequestID: "revoked-refund"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = service.DecideCashRefund(context.Background(), actor, "store-1", "refund-1", DecideCashRefundInput{Approve: true, RequestID: "revoked-approve"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = service.CreateCashPayment(context.Background(), actor, "store-1", CreateCashPaymentInput{OrderID: "order-1", ShiftID: "shift-1", Amount: 1, ReceivedAmount: 1, RequestID: "revoked"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = service.ListAuditEvents(context.Background(), actor, "store-1", ListAuditEventsInput{Page: 1, PageSize: 20}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	auth.value.Permissions = nil
	if _, err = service.ListDrawers(context.Background(), actor, "store-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = service.ListDrawers(context.Background(), actor, "store-2"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

func TestCashDrawerUpdateStatusAndDefaultRequirePermissions(t *testing.T) {
	auth := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionCashDrawerCreate, PermissionCashDrawerUpdate, PermissionCashDrawerDisable}}}
	service, err := NewService(&fakeRepository{}, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	updated, err := service.UpdateDrawer(context.Background(), actor, "store-1", "drawer-1", UpdateDrawerInput{Name: "前台钱箱", DeviceID: "dev-1", RequestID: "upd-1"})
	if err != nil || updated.Name != "前台钱箱" || updated.DeviceID != "dev-1" {
		t.Fatalf("更新失败：%+v %v", updated, err)
	}
	disabled, err := service.SetDrawerStatus(context.Background(), actor, "store-1", "drawer-1", model.CashDrawerDisabled, "st-1")
	if err != nil || disabled.Status != model.CashDrawerDisabled {
		t.Fatalf("停用失败：%+v %v", disabled, err)
	}
	def, err := service.SetDefaultDrawer(context.Background(), actor, "store-1", "drawer-1", "def-1")
	if err != nil || !def.IsDefault {
		t.Fatalf("设置默认失败：%+v %v", def, err)
	}
	auth.value.Permissions = []string{PermissionCashDrawerCreate}
	if _, err = service.UpdateDrawer(context.Background(), actor, "store-1", "drawer-1", UpdateDrawerInput{Name: "X", RequestID: "upd-2"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺更新权限应拒绝：%v", err)
	}
	if _, err = service.SetDefaultDrawer(context.Background(), actor, "store-1", "drawer-1", "def-2"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺更新权限设置默认应拒绝：%v", err)
	}
	auth.value.Permissions = []string{PermissionCashDrawerUpdate}
	if _, err = service.SetDrawerStatus(context.Background(), actor, "store-1", "drawer-1", model.CashDrawerDisabled, "st-2"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺停用权限应拒绝：%v", err)
	}
}

func TestNextDrawerCodeIgnoresClientValuesAndSequences(t *testing.T) {
	code, err := nextDrawerCode(nil)
	if err != nil || code != "D01" {
		t.Fatalf("空列表应为 D01：%s %v", code, err)
	}
	code, err = nextDrawerCode([]string{"D01", "CUSTOM"})
	if err != nil || code != "D02" {
		t.Fatalf("应跳过已占用编码：%s %v", code, err)
	}
	used := make([]string, 0, maxDrawerSequence)
	for i := 1; i <= maxDrawerSequence; i++ {
		used = append(used, fmt.Sprintf("D%02d", i))
	}
	if _, err = nextDrawerCode(used); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("编码用尽应冲突：%v", err)
	}
}

func TestGetCurrentShiftReturnsOpenShiftForCurrentUser(t *testing.T) {
	repository := &fakeRepository{opened: model.Shift{ID: "shift-1", TenantID: "tenant-1", StoreID: "store-1", DrawerID: "drawer-1", ShiftNo: "S-1", Status: model.ShiftStatusOpen, OpenedBy: "user-1", OpeningFloatAmount: 1000}}
	service, err := NewService(repository, &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftRead, PermissionShiftOpen}}})
	if err != nil {
		t.Fatal(err)
	}
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	current, err := service.GetCurrentShift(context.Background(), actor, "store-1")
	if err != nil || current == nil || current.ID != "shift-1" {
		t.Fatalf("应返回当前开放班次：%+v %v", current, err)
	}
	other, err := service.GetCurrentShift(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-2", StoreID: "store-1"}, "store-1")
	if err != nil || other != nil {
		t.Fatalf("其他人不应拿到该班次：%+v %v", other, err)
	}
	opened, err := service.OpenShift(context.Background(), actor, "store-1", OpenShiftInput{DrawerID: "drawer-2", OpeningFloatAmount: 2000, RequestID: "shift-again"})
	if err != nil || opened == nil || opened.ID != "shift-1" || repository.opened.ID != "shift-1" {
		t.Fatalf("已开班时应返回现有班次且不再新建：%+v %+v %v", opened, repository.opened, err)
	}
}
