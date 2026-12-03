package finance

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeAuthorization struct {
	value  identity.Authorization
	byUser map[string]identity.Authorization
	users  []identity.ActiveUser
	calls  int
}

// GetAuthorization 测试用授权：按用户返回预设授权，否则返回默认值，并记录调用次数。
func (f *fakeAuthorization) GetAuthorization(_ context.Context, _, userID string) (identity.Authorization, error) {
	f.calls++
	if f.byUser != nil {
		if value, ok := f.byUser[userID]; ok {
			return value, nil
		}
	}
	return f.value, nil
}

// ListActiveUsers 测试用授权：返回内存中的在职用户列表。
func (f *fakeAuthorization) ListActiveUsers(context.Context, string) ([]identity.ActiveUser, error) {
	return append([]identity.ActiveUser(nil), f.users...), nil
}

// FindActiveUser 测试用授权：按 ID 查找在职用户，找不到时返回空。
func (f *fakeAuthorization) FindActiveUser(_ context.Context, _, userID string) (*identity.ActiveUser, error) {
	for _, user := range f.users {
		if user.ID == userID {
			copy := user
			return &copy, nil
		}
	}
	return nil, nil
}

type fakeRepository struct {
	drawerActor, drawerPlatformActor string
	opened                           model.Shift
	closedActor, closedPlatformActor string
	payment                          model.CashPaymentCommand
	refund                           model.CashRefundCommand
	decision                         model.CashRefundDecisionCommand
	completion                       model.CashRefundCommand
	refundContext                    model.OrderCashRefundContext
	refundPage                       model.CashRefundPage
	shifts                           []model.Shift
	details                          map[string]model.ShiftDetail
	movement                         model.CashMovement
	movementActor, movementPlatform  string
}

// ListShifts 测试仓储：按租户、门店和状态过滤后返回班次分页。
func (r *fakeRepository) ListShifts(_ context.Context, tenantID, storeID string, in ListShiftsInput) (model.ShiftPage, error) {
	items := make([]model.Shift, 0)
	for _, shift := range r.shifts {
		if shift.TenantID == tenantID && shift.StoreID == storeID && (in.Status == "" || shift.Status == in.Status) {
			items = append(items, shift)
		}
	}
	return model.ShiftPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: len(items)}, nil
}

// GetShift 测试仓储：按 ID 返回班次详情，优先使用预设详情表。
func (r *fakeRepository) GetShift(_ context.Context, tenantID, storeID, shiftID string) (*model.ShiftDetail, error) {
	if r.details != nil {
		if detail, ok := r.details[shiftID]; ok && detail.TenantID == tenantID && detail.StoreID == storeID {
			copy := detail
			return &copy, nil
		}
	}
	for _, shift := range r.shifts {
		if shift.ID == shiftID && shift.TenantID == tenantID && shift.StoreID == storeID {
			return &model.ShiftDetail{Shift: shift, Movements: []model.CashMovement{}}, nil
		}
	}
	if r.opened.ID == shiftID && r.opened.TenantID == tenantID && r.opened.StoreID == storeID {
		return &model.ShiftDetail{Shift: r.opened, Movements: []model.CashMovement{}}, nil
	}
	return nil, nil
}

// CreateShiftCashMovement 测试仓储：记录操作者并保存现金出入，序号为空时设为 2。
func (r *fakeRepository) CreateShiftCashMovement(_ context.Context, _, _, actorID, platformActorID string, movement model.CashMovement) (model.CashMovement, error) {
	r.movementActor, r.movementPlatform, r.movement = actorID, platformActorID, movement
	if movement.SequenceNo == 0 {
		movement.SequenceNo = 2
	}
	return movement, nil
}

// ListAuditEvents 测试仓储：返回一条与查询条件对应的审计事件。
func (*fakeRepository) ListAuditEvents(_ context.Context, tenantID, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	return model.AuditEventPage{Items: []model.AuditEvent{{ID: "audit-1", TenantID: tenantID, StoreID: storeID, Action: in.Action}}, Page: in.Page, PageSize: in.PageSize, Total: 1}, nil
}

// ListDrawers 测试仓储：返回空的钱箱列表。
func (*fakeRepository) ListDrawers(context.Context, string, string) ([]model.CashDrawer, error) {
	return nil, nil
}

// CreateDrawer 测试仓储：记录操作者；编码为空时自动设为 D01。
func (r *fakeRepository) CreateDrawer(_ context.Context, value *model.CashDrawer, actorID, platformActorID, _ string) error {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	if value != nil && value.Code == "" {
		value.Code = "D01"
	}
	return nil
}

// UpdateDrawer 测试仓储：记录操作者并返回更新后的钱箱。
func (r *fakeRepository) UpdateDrawer(_ context.Context, _, _, drawerID, name, deviceID, actorID, platformActorID, _ string) (*model.CashDrawer, error) {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	return &model.CashDrawer{ID: drawerID, Name: name, DeviceID: deviceID, Status: model.CashDrawerActive}, nil
}

// SetDrawerStatus 测试仓储：记录操作者并返回更新状态后的钱箱。
func (r *fakeRepository) SetDrawerStatus(_ context.Context, _, _, drawerID, actorID, platformActorID string, status uint, _ string) (*model.CashDrawer, error) {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	return &model.CashDrawer{ID: drawerID, Status: status}, nil
}

// SetDefaultDrawer 测试仓储：记录操作者并把指定钱箱标为默认。
func (r *fakeRepository) SetDefaultDrawer(_ context.Context, _, _, drawerID, actorID, platformActorID, _ string) (*model.CashDrawer, error) {
	r.drawerActor, r.drawerPlatformActor = actorID, platformActorID
	return &model.CashDrawer{ID: drawerID, IsDefault: true, Status: model.CashDrawerActive}, nil
}

// GetCurrentOpenShift 测试仓储：返回指定用户在该门店的开放班次。
func (r *fakeRepository) GetCurrentOpenShift(_ context.Context, tenantID, storeID, openedBy string) (*model.Shift, error) {
	var current *model.Shift
	if r.opened.ID != "" && r.opened.TenantID == tenantID && r.opened.StoreID == storeID && r.opened.OpenedBy == openedBy && r.opened.Status == model.ShiftStatusOpen {
		value := r.opened
		current = &value
	}
	for _, shift := range r.shifts {
		if shift.TenantID == tenantID && shift.StoreID == storeID && shift.OpenedBy == openedBy && shift.Status == model.ShiftStatusOpen {
			item := shift
			if current == nil || item.OpenedAt.After(current.OpenedAt) || (item.OpenedAt.Equal(current.OpenedAt) && item.ID > current.ID) {
				current = &item
			}
		}
	}
	return current, nil
}

// GetCurrentOpenShiftForUser 测试仓储：返回指定用户最新的开放班次，不限定门店。
func (r *fakeRepository) GetCurrentOpenShiftForUser(_ context.Context, tenantID, openedBy string) (*model.Shift, error) {
	var current *model.Shift
	if r.opened.ID != "" && r.opened.TenantID == tenantID && r.opened.OpenedBy == openedBy && r.opened.Status == model.ShiftStatusOpen {
		value := r.opened
		current = &value
	}
	for _, shift := range r.shifts {
		if shift.TenantID == tenantID && shift.OpenedBy == openedBy && shift.Status == model.ShiftStatusOpen {
			item := shift
			if current == nil || item.OpenedAt.After(current.OpenedAt) || (item.OpenedAt.Equal(current.OpenedAt) && item.ID > current.ID) {
				current = &item
			}
		}
	}
	return current, nil
}

// OpenShift 测试仓储：保存新开启的班次。
func (r *fakeRepository) OpenShift(_ context.Context, value model.Shift, _ string) error {
	r.opened = value
	return nil
}

// CloseShift 测试仓储：记录关班操作者并返回已关闭班次。
func (r *fakeRepository) CloseShift(_ context.Context, tenantID, storeID, shiftID, actorID, platformActorID string, actual int64, note, requestID string, _ time.Time) (*model.Shift, error) {
	r.closedActor, r.closedPlatformActor = actorID, platformActorID
	return &model.Shift{ID: shiftID, TenantID: tenantID, StoreID: storeID, Status: model.ShiftStatusClosed, ClosedBy: actorID, PlatformClosedBy: platformActorID}, nil
}

// HandoverShift 测试仓储：关闭当前班次并为继任者开启新班次；平台写入会被拒绝。
func (r *fakeRepository) HandoverShift(_ context.Context, command HandoverShiftCommand) (*model.HandoverShiftResult, error) {
	if command.PlatformActorID != "" {
		return nil, gerror.NewCode(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	r.closedActor, r.closedPlatformActor = command.ActorID, command.PlatformActorID
	expected := int64(0)
	drawerID := "drawer-1"
	shiftNo := "S-" + command.ShiftID
	openedAt := command.At
	for _, shift := range r.shifts {
		if shift.ID == command.ShiftID {
			if shift.ExpectedCashAmount != nil {
				expected = *shift.ExpectedCashAmount
			} else {
				expected = shift.OpeningFloatAmount
			}
			drawerID = shift.DrawerID
			shiftNo = shift.ShiftNo
			openedAt = shift.OpenedAt
			break
		}
	}
	if r.opened.ID == command.ShiftID {
		expected = r.opened.OpeningFloatAmount
		if r.opened.DrawerID != "" {
			drawerID = r.opened.DrawerID
		}
		if r.opened.ShiftNo != "" {
			shiftNo = r.opened.ShiftNo
		}
		if !r.opened.OpenedAt.IsZero() {
			openedAt = r.opened.OpenedAt
		}
	}
	variance := command.Actual - expected
	closed := model.Shift{
		ID: command.ShiftID, TenantID: command.TenantID, StoreID: command.StoreID, DrawerID: drawerID, ShiftNo: shiftNo,
		Status: model.ShiftStatusClosed, ClosedBy: command.ActorID, ClosedAt: &command.At,
		ExpectedCashAmount: &expected, ActualCashAmount: &command.Actual, VarianceAmount: &variance, Note: command.Note,
		OpenedAt: openedAt, OpeningFloatAmount: expected, UpdatedAt: command.At,
	}
	opened := model.Shift{
		ID: command.NewShiftID, TenantID: command.TenantID, StoreID: command.StoreID, DrawerID: drawerID,
		ShiftNo: "S-" + command.NewShiftID, Status: model.ShiftStatusOpen, OpenedBy: command.SuccessorUserID,
		OpenedAt: command.At, OpeningFloatAmount: command.Actual, Note: "交班接收自班次 " + shiftNo, CreatedAt: command.At, UpdatedAt: command.At,
	}
	if command.Note != "" {
		opened.Note += "：" + command.Note
	}
	r.opened = opened
	r.shifts = append(r.shifts, closed, opened)
	return &model.HandoverShiftResult{ClosedShift: closed, OpenedShift: opened}, nil
}

// CreateCashPayment 测试仓储：记录收款命令并返回对应支付结果。
func (r *fakeRepository) CreateCashPayment(_ context.Context, command model.CashPaymentCommand) (model.CashPaymentResult, error) {
	r.payment = command
	return model.CashPaymentResult{Payment: model.CashPaymentTransaction{ID: command.TransactionID, Amount: command.Amount, ReceivedAmount: command.ReceivedAmount, ChangeAmount: command.ReceivedAmount - command.Amount}}, nil
}

// GetOrderCashRefundContext 测试仓储：返回预设的订单现金可退结果。
func (r *fakeRepository) GetOrderCashRefundContext(context.Context, string, string, string) (model.OrderCashRefundContext, error) {
	if r.refundContext.Payments == nil {
		r.refundContext.Payments = []model.CashRefundablePayment{}
	}
	return r.refundContext, nil
}

// ListCashRefunds 测试仓储：返回预设的现金退款分页。
func (r *fakeRepository) ListCashRefunds(_ context.Context, _, _ string, in ListCashRefundsInput) (model.CashRefundPage, error) {
	page := r.refundPage
	page.Page, page.PageSize = in.Page, in.PageSize
	if page.Items == nil {
		page.Items = []model.CashRefund{}
	}
	return page, nil
}

// RequestCashRefund 测试仓储：记录退款申请命令并返回待审批结果。
func (r *fakeRepository) RequestCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundResult, error) {
	r.refund = command
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, Status: model.RefundStatusPending, RequestedAmount: command.Amount}}, nil
}

// DecideCashRefund 测试仓储：记录审批命令并返回批准或驳回后的退款。
func (r *fakeRepository) DecideCashRefund(_ context.Context, command model.CashRefundDecisionCommand) (model.CashRefundResult, error) {
	r.decision = command
	status := model.RefundStatusRejected
	if command.Approve {
		status = model.RefundStatusApproved
	}
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, Status: status}}, nil
}

// CompleteCashRefund 测试仓储：记录完成退款命令并返回已完成结果。
func (r *fakeRepository) CompleteCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundCompletionResult, error) {
	r.completion = command
	return model.CashRefundCompletionResult{Refund: model.CashRefund{ID: command.RefundID, Status: model.RefundStatusCompleted}, Transaction: model.CashRefundTransaction{ID: command.TransactionID}}, nil
}

// TestFinancePlatformActorPropagationAndHashSeparation 验证平台管理员身份会传递到资金写入，且与租户操作使用不同的幂等哈希。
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

// TestFinanceAuthorizationAndValidation 验证资金操作的权限校验与入参校验，缺少权限或参数非法时拒绝。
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
		{OrderID: "order-1", ShiftID: "", Amount: 1, ReceivedAmount: 1, RequestID: "no-shift"},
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

// TestCashDrawerUpdateStatusAndDefaultRequirePermissions 验证更新、停用和设置默认钱箱都必须具备对应权限。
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

// TestNextDrawerCodeIgnoresClientValuesAndSequences 验证钱箱编码由系统按序生成，会跳过已占用编码并忽略自定义值。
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

// TestGetCurrentShiftReturnsOpenShiftForCurrentUser 验证 GetCurrentShift 只返回当前用户在所选门店的开放班次。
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

// TestGetMyCurrentShiftReturnsLatestOpenShiftWithoutSelectedStore 验证 GetMyCurrentShift 不依赖已选门店，返回用户最新开放班次。
func TestGetMyCurrentShiftReturnsLatestOpenShiftWithoutSelectedStore(t *testing.T) {
	repository := &fakeRepository{opened: model.Shift{ID: "shift-2", TenantID: "tenant-1", StoreID: "store-2", DrawerID: "drawer-1", ShiftNo: "S-2", Status: model.ShiftStatusOpen, OpenedBy: "user-1"}}
	service, err := NewService(repository, &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}, {StoreID: "store-2"}}, Permissions: []string{PermissionShiftOpen}}})
	if err != nil {
		t.Fatal(err)
	}
	current, err := service.GetMyCurrentShift(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1"})
	if err != nil || current == nil || current.ID != "shift-2" || current.StoreID != "store-2" {
		t.Fatalf("未选门店时也应返回当前开放班次：%+v %v", current, err)
	}
	foreign, err := service.GetMyCurrentShift(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-2"})
	if err != nil || foreign != nil {
		t.Fatalf("其他人不应拿到该班次：%+v %v", foreign, err)
	}
	service, err = NewService(repository, &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftOpen}}})
	if err != nil {
		t.Fatal(err)
	}
	lost, err := service.GetMyCurrentShift(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1"})
	if err != nil || lost != nil {
		t.Fatalf("失去门店授权时不应返回班次：%+v %v", lost, err)
	}
}

// TestShiftHistoryAndCashMovements 验证班次历史查询和现金出入登记的权限与结果汇总。
func TestShiftHistoryAndCashMovements(t *testing.T) {
	expected := int64(700)
	repository := &fakeRepository{
		shifts: []model.Shift{
			{ID: "shift-open", TenantID: "tenant-1", StoreID: "store-1", Status: model.ShiftStatusOpen, OpeningFloatAmount: 1000, ExpectedCashAmount: &expected},
			{ID: "shift-closed", TenantID: "tenant-1", StoreID: "store-1", Status: model.ShiftStatusClosed, OpeningFloatAmount: 500},
		},
		details: map[string]model.ShiftDetail{
			"shift-open": {Shift: model.Shift{ID: "shift-open", TenantID: "tenant-1", StoreID: "store-1", Status: model.ShiftStatusOpen, OpeningFloatAmount: 1000, ExpectedCashAmount: &expected}, Summary: model.ShiftCashSummary{OpeningFloatAmount: 1000, CashSalesAmount: 200, CashOutAmount: 300, CashDropAmount: 200, ExpectedCashAmount: 700}, Movements: []model.CashMovement{{ID: "m1", MovementType: model.CashMovementOpeningFloat, Amount: 1000}}},
		},
	}
	auth := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftRead, PermissionCashManage}}}
	service, err := NewService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	page, err := service.ListShifts(context.Background(), actor, "store-1", ListShiftsInput{Page: 1, PageSize: 20})
	if err != nil || page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("应返回门店班次历史：%#v %v", page, err)
	}
	openOnly, err := service.ListShifts(context.Background(), actor, "store-1", ListShiftsInput{Status: model.ShiftStatusOpen, Page: 1, PageSize: 20})
	if err != nil || openOnly.Total != 1 || openOnly.Items[0].ID != "shift-open" {
		t.Fatalf("应按状态筛选：%#v %v", openOnly, err)
	}
	if _, err = service.ListShifts(context.Background(), actor, "store-1", ListShiftsInput{Status: "unknown", Page: 1, PageSize: 20}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("无效状态应拒绝：%v", err)
	}
	detail, err := service.GetShift(context.Background(), actor, "store-1", "shift-open")
	if err != nil || detail == nil || detail.Summary.ExpectedCashAmount != 700 || len(detail.Movements) != 1 {
		t.Fatalf("应返回班次明细：%#v %v", detail, err)
	}
	if _, err = service.GetShift(context.Background(), actor, "store-1", "missing"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("缺失班次应404：%v", err)
	}
	out, err := service.CreateShiftCashMovement(context.Background(), actor, "store-1", CreateShiftCashMovementInput{ShiftID: "shift-open", MovementType: model.CashMovementCashOut, Amount: 150, Reason: "买零钱", RequestID: "move-1"})
	if err != nil || out.Amount != -150 || out.MovementType != model.CashMovementCashOut || repository.movementActor != "user-1" || repository.movementPlatform != "" {
		t.Fatalf("支出应按负数入账：%#v %#v %v", out, repository.movement, err)
	}
	drop, err := service.CreateShiftCashMovement(context.Background(), actor, "store-1", CreateShiftCashMovementInput{ShiftID: "shift-open", MovementType: model.CashMovementCashDrop, Amount: 200, Reason: "缴款", RequestID: "drop-1"})
	if err != nil || drop.Amount != -200 || drop.MovementType != model.CashMovementCashDrop {
		t.Fatalf("缴款应按负数入账：%#v %v", drop, err)
	}
	if _, err = service.CreateShiftCashMovement(context.Background(), actor, "store-1", CreateShiftCashMovementInput{ShiftID: "shift-open", MovementType: model.CashMovementCashSale, Amount: 1, Reason: "x", RequestID: "bad"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("不允许直接登记销售收入：%v", err)
	}
	auth.value.Permissions = []string{PermissionShiftRead}
	if _, err = service.CreateShiftCashMovement(context.Background(), actor, "store-1", CreateShiftCashMovementInput{ShiftID: "shift-open", MovementType: model.CashMovementCashOut, Amount: 1, Reason: "x", RequestID: "no-perm"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺少 cash.manage 应拒绝：%v", err)
	}
	platform := Actor{TenantID: "tenant-1", PlatformAdminID: "01JPLATFORMADMIN0000000001", StoreID: "store-1"}
	if _, err = service.CreateShiftCashMovement(context.Background(), platform, "store-1", CreateShiftCashMovementInput{ShiftID: "shift-open", MovementType: model.CashMovementCashOut, Amount: 1, Reason: "x", RequestID: "plat"}); err != nil || repository.movementPlatform != platform.PlatformAdminID || repository.movementActor != "" {
		t.Fatalf("平台 actor 应向下传播并交由仓储拒绝写入：%#v %v", repository, err)
	}
}

// TestHandoverCandidatesAndShift 验证交班候选人过滤规则，以及将班次交接给继任者的流程。
func TestHandoverCandidatesAndShift(t *testing.T) {
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	successor := identity.ActiveUser{ID: "user-2", Username: "cashier.b", DisplayName: "李四"}
	otherStoreOnly := identity.ActiveUser{ID: "user-3", Username: "cashier.c", DisplayName: "王五"}
	noPermission := identity.ActiveUser{ID: "user-4", Username: "cashier.d", DisplayName: "赵六"}
	busy := identity.ActiveUser{ID: "user-5", Username: "cashier.e", DisplayName: "钱七"}
	self := identity.ActiveUser{ID: "user-1", Username: "cashier.a", DisplayName: "张三"}
	laterName := identity.ActiveUser{ID: "user-6", Username: "cashier.f", DisplayName: "aaa"}
	auth := &fakeAuthorization{
		value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftClose, PermissionShiftOpen, PermissionShiftRead}},
		users: []identity.ActiveUser{successor, otherStoreOnly, noPermission, busy, self, laterName},
		byUser: map[string]identity.Authorization{
			"user-1": {Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftClose, PermissionShiftOpen}},
			"user-2": {Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftOpen}},
			"user-3": {Stores: []model.StoreScope{{StoreID: "store-2"}}, Permissions: []string{PermissionShiftOpen}},
			"user-4": {Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftRead}},
			"user-5": {Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftOpen}},
			"user-6": {Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftOpen}},
		},
	}
	expected := int64(1000)
	openShift := model.Shift{ID: "shift-1", TenantID: "tenant-1", StoreID: "store-1", DrawerID: "drawer-1", ShiftNo: "S-shift-1", Status: model.ShiftStatusOpen, OpenedBy: "user-1", OpeningFloatAmount: 1000, ExpectedCashAmount: &expected}
	busyShift := model.Shift{ID: "shift-busy", TenantID: "tenant-1", StoreID: "store-2", DrawerID: "drawer-2", Status: model.ShiftStatusOpen, OpenedBy: "user-5"}
	repository := &fakeRepository{shifts: []model.Shift{openShift, busyShift}, details: map[string]model.ShiftDetail{"shift-1": {Shift: openShift}}}
	service, err := NewService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return "shift-2" }
	service.now = func() time.Time { return time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC) }

	candidates, err := service.ListHandoverCandidates(context.Background(), actor, "store-1", "shift-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 2 || candidates[0].ID != "user-6" || candidates[1].ID != "user-2" {
		t.Fatalf("候选人应排除自己、无权限、无门店权限和已有开放班次的同事，并按姓名排序：%#v", candidates)
	}

	result, err := service.HandoverShift(context.Background(), actor, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-2", ActualCashAmount: 950, Note: "短款", RequestID: "handover-1"})
	if err != nil {
		t.Fatal(err)
	}
	if result.ClosedShift.Status != model.ShiftStatusClosed || result.ClosedShift.ClosedBy != "user-1" || result.ClosedShift.ExpectedCashAmount == nil || *result.ClosedShift.ExpectedCashAmount != 1000 || result.ClosedShift.ActualCashAmount == nil || *result.ClosedShift.ActualCashAmount != 950 || result.ClosedShift.VarianceAmount == nil || *result.ClosedShift.VarianceAmount != -50 {
		t.Fatalf("关班金额与差异不正确：%#v", result.ClosedShift)
	}
	if result.OpenedShift.OpenedBy != "user-2" || result.OpenedShift.OpeningFloatAmount != 950 || result.OpenedShift.DrawerID != "drawer-1" || result.OpenedShift.ShiftNo != "S-shift-2" {
		t.Fatalf("接班班次备用金或钱箱不正确：%#v", result.OpenedShift)
	}

	if _, err = service.HandoverShift(context.Background(), actor, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-1", ActualCashAmount: 950, RequestID: "self"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || err.Error() != "不能交班给自己" {
		t.Fatalf("不能交班给自己：%v", err)
	}
	if _, err = service.HandoverShift(context.Background(), actor, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-3", ActualCashAmount: 950, RequestID: "no-store"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || err.Error() != "接班同事不可用或没有本门店开班权限" {
		t.Fatalf("无门店权限应拒绝：%v", err)
	}
	if _, err = service.HandoverShift(context.Background(), actor, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-4", ActualCashAmount: 950, RequestID: "no-open"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || err.Error() != "接班同事不可用或没有本门店开班权限" {
		t.Fatalf("无开班权限应拒绝：%v", err)
	}
	if _, err = service.HandoverShift(context.Background(), actor, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-5", ActualCashAmount: 950, RequestID: "busy"}); gerror.Code(err).Code() != consts.CodeConflict.Code() || err.Error() != "该同事已有未关闭班次" {
		t.Fatalf("已有开放班次应拒绝：%v", err)
	}
	if _, err = service.HandoverShift(context.Background(), actor, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "missing", ActualCashAmount: 950, RequestID: "missing"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("不存在的同事应拒绝：%v", err)
	}

	platform := Actor{TenantID: "tenant-1", PlatformAdminID: "01JPLATFORMADMIN0000000001", StoreID: "store-1"}
	empty, err := service.ListHandoverCandidates(context.Background(), platform, "store-1", "shift-1")
	if err != nil || len(empty) != 0 {
		t.Fatalf("平台查询候选人应为空：%#v %v", empty, err)
	}
	if _, err = service.HandoverShift(context.Background(), platform, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-2", ActualCashAmount: 950, RequestID: "platform"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("平台交班应拒绝：%v", err)
	}

	denied := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionShiftRead}}}
	deniedService, err := NewService(repository, denied)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = deniedService.ListHandoverCandidates(context.Background(), actor, "store-1", "shift-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺少关班权限应拒绝：%v", err)
	}
	if _, err = deniedService.HandoverShift(context.Background(), actor, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-2", ActualCashAmount: 950, RequestID: "denied"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺少关班权限交班应拒绝：%v", err)
	}
	if _, err = service.HandoverShift(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-2"}, "store-1", "shift-1", HandoverShiftInput{SuccessorUserID: "user-2", ActualCashAmount: 950, RequestID: "store"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("未选择对应门店应拒绝：%v", err)
	}
}

// TestInitialRefundStatusFollowsStoreSetting 验证退款起始状态由门店是否要求审批决定。
func TestInitialRefundStatusFollowsStoreSetting(t *testing.T) {
	if initialRefundStatus(true, "user-1") != model.RefundStatusPending {
		t.Fatal("需要审批时应保持待审批")
	}
	if initialRefundStatus(false, "user-1") != model.RefundStatusApproved {
		t.Fatal("不需要审批时应直接批准")
	}
	if initialRefundStatus(false, "") != model.RefundStatusPending {
		t.Fatal("没有租户操作人时不能自动批准")
	}
}

// TestCashRefundReadsSplitPermissions 验证查询可退金额只给退款申请权限，退款队列则申请或审批任一权限可读。
func TestCashRefundReadsSplitPermissions(t *testing.T) {
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository := &fakeRepository{
		refundContext: model.OrderCashRefundContext{OrderID: "order-1", RefundApprovalRequired: true, Payments: []model.CashRefundablePayment{{PaymentTransactionID: "payment-1", Amount: 600, ReservedAmount: 100, RefundableAmount: 500}}},
		refundPage:    model.CashRefundPage{Items: []model.CashRefund{{ID: "refund-1", Status: model.RefundStatusPending, RequestedAmount: 100}}, Total: 1},
	}
	auth := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionCashRefundCreate}}}
	service, err := NewService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	contextResult, err := service.GetOrderCashRefundContext(context.Background(), actor, "store-1", " order-1 ")
	if err != nil || contextResult.Payments[0].RefundableAmount != 500 || contextResult.Payments[0].Amount != 600 {
		t.Fatalf("可退上下文不正确：%#v %v", contextResult, err)
	}
	page, err := service.ListCashRefunds(context.Background(), actor, "store-1", ListCashRefundsInput{})
	if err != nil || page.Total != 1 || page.Page != 1 || page.PageSize != 20 || page.Items[0].Status != model.RefundStatusPending {
		t.Fatalf("申请权限应能查看待处理退款：%#v %v", page, err)
	}
	auth.value.Permissions = []string{PermissionRefundApprove}
	if _, err = service.GetOrderCashRefundContext(context.Background(), actor, "store-1", "order-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("只有审批权限不能发起查询可退金额：%v", err)
	}
	approvedPage, err := service.ListCashRefunds(context.Background(), actor, "store-1", ListCashRefundsInput{Status: "approved", Page: 2, PageSize: 10})
	if err != nil || approvedPage.Page != 2 || approvedPage.PageSize != 10 {
		t.Fatalf("审批权限应能查看退款队列：%#v %v", approvedPage, err)
	}
	auth.value.Permissions = []string{PermissionShiftRead}
	if _, err = service.ListCashRefunds(context.Background(), actor, "store-1", ListCashRefundsInput{}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("无关权限不能查看退款：%v", err)
	}
	if _, err = service.GetOrderCashRefundContext(context.Background(), actor, "store-1", " "); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("先拒绝无权限，而不是先报参数错误：%v", err)
	}
	auth.value.Permissions = []string{PermissionCashRefundCreate}
	if _, err = service.ListCashRefunds(context.Background(), actor, "store-1", ListCashRefundsInput{Status: "void"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("非法状态应拒绝：%v", err)
	}
	if _, err = service.GetOrderCashRefundContext(context.Background(), actor, "store-1", " "); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("空订单号应拒绝：%v", err)
	}
}

// TestCashRefundReducesExpectedCash 验证完成退款的负数流水会计入当班预期现金，退菜不会产生这笔流水。
func TestCashRefundReducesExpectedCash(t *testing.T) {
	summary := summarizeMovements(model.Shift{OpeningFloatAmount: 1000}, []model.CashMovement{
		{MovementType: model.CashMovementOpeningFloat, Amount: 1000},
		{MovementType: model.CashMovementCashSale, Amount: 600},
		{MovementType: model.CashMovementCashRefund, Amount: -400},
	})
	if summary.OpeningFloatAmount != 1000 || summary.CashSalesAmount != 600 || summary.CashRefundAmount != 400 || summary.ExpectedCashAmount != 1200 {
		t.Fatalf("预期现金应等于备用金加销售再减去退款：%#v", summary)
	}
	if next, err := addReservedAmount(200, 400); err != nil || next != 600 {
		t.Fatalf("占用金额应累加：%d %v", next, err)
	}
	if _, err := addReservedAmount(math.MaxInt64, 1); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("占用金额溢出应拒绝：%v", err)
	}
}
