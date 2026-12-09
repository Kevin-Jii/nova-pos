package finance

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	financeService "api-server/internal/service/finance"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// apiBase 是测试服务器挂载的接口根路径，与生产路由分组（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION）保持一致。
const apiBase = "/nova/pos/v1"

type financeAuthn struct{}

// Authenticate 测试用认证：有效令牌返回固定用户；token 为 unselected 时表示未选门店。
func (financeAuthn) Authenticate(_ context.Context, token string) (*identity.AccessClaims, error) {
	claims := &identity.AccessClaims{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	if token == "unselected" {
		claims.StoreID = ""
	}
	return claims, nil
}

type financeAuthz struct {
	allowed        bool
	paymentAllowed bool
	refundAllowed  bool
	approveAllowed bool
	users          []identity.ActiveUser
	byUser         map[string]identity.Authorization
}

// GetAuthorization 测试用授权：优先按用户返回预设授权，否则按开关组合班次、钱箱、收款和退款权限。
func (a *financeAuthz) GetAuthorization(_ context.Context, _, userID string) (identity.Authorization, error) {
	if a.byUser != nil {
		if value, ok := a.byUser[userID]; ok {
			return value, nil
		}
	}
	permissions := []string{}
	if a.allowed {
		permissions = []string{financeService.PermissionShiftRead, financeService.PermissionShiftOpen, financeService.PermissionShiftClose, financeService.PermissionCashManage, financeService.PermissionCashDrawerCreate, financeService.PermissionCashDrawerUpdate, financeService.PermissionCashDrawerDisable}
	}
	if a.paymentAllowed {
		permissions = append(permissions, financeService.PermissionCashPaymentCreate)
	}
	if a.refundAllowed {
		permissions = append(permissions, financeService.PermissionCashRefundCreate)
	}
	if a.approveAllowed {
		permissions = append(permissions, financeService.PermissionRefundApprove, financeService.PermissionAuditRead)
	}
	return identity.Authorization{Permissions: permissions, Stores: []model.StoreScope{{StoreID: "store-1"}}}, nil
}

// ListActiveUsers 测试授权：返回内存中的在职用户列表。
func (a *financeAuthz) ListActiveUsers(context.Context, string) ([]identity.ActiveUser, error) {
	return append([]identity.ActiveUser(nil), a.users...), nil
}

// FindActiveUser 测试授权：按 ID 查找内存中的在职用户。
func (a *financeAuthz) FindActiveUser(_ context.Context, _, userID string) (*identity.ActiveUser, error) {
	for _, user := range a.users {
		if user.ID == userID {
			copy := user
			return &copy, nil
		}
	}
	return nil, nil
}

type financeRepo struct {
	drawers                  []model.CashDrawer
	shifts                   map[string]model.Shift
	requestIDs               []string
	paymentCommands          []model.CashPaymentCommand
	refundCommands           []model.CashRefundCommand
	refundDecisionCommands   []model.CashRefundDecisionCommand
	refundCompletionCommands []model.CashRefundCommand
	refundContext            model.OrderCashRefundContext
	refundPage               model.CashRefundPage
}

// ListAuditEvents 测试仓储：按查询条件返回一条示例审计事件。
func (*financeRepo) ListAuditEvents(_ context.Context, tenantID, storeID string, in financeService.ListAuditEventsInput) (model.AuditEventPage, error) {
	return model.AuditEventPage{Items: []model.AuditEvent{{ID: "audit-1", TenantID: tenantID, StoreID: storeID, Action: in.Action, ResourceType: in.ResourceType, ResourceID: in.ResourceID, RequestID: in.RequestID}}, Page: in.Page, PageSize: in.PageSize, Total: 1}, nil
}

// ListDrawers 测试仓储：返回内存中的钱箱列表。
func (r *financeRepo) ListDrawers(context.Context, string, string) ([]model.CashDrawer, error) {
	return r.drawers, nil
}

// CreateDrawer 测试仓储：将新钱箱追加到内存并记录请求 ID；编号为空时使用 D01。
func (r *financeRepo) CreateDrawer(_ context.Context, v *model.CashDrawer, _, _, requestID string) error {
	if v.Code == "" {
		v.Code = "D01"
	}
	r.drawers = append(r.drawers, *v)
	r.requestIDs = append(r.requestIDs, requestID)
	return nil
}

// UpdateDrawer 测试仓储：按 ID 更新内存中的钱箱名称和设备。
func (r *financeRepo) UpdateDrawer(_ context.Context, _, _, drawerID, name, deviceID, _, _, requestID string) (*model.CashDrawer, error) {
	for i := range r.drawers {
		if r.drawers[i].ID == drawerID {
			r.drawers[i].Name = name
			r.drawers[i].DeviceID = deviceID
			r.requestIDs = append(r.requestIDs, requestID)
			copy := r.drawers[i]
			return &copy, nil
		}
	}
	return nil, nil
}

// SetDrawerStatus 测试仓储：按 ID 更新内存中的钱箱状态。
func (r *financeRepo) SetDrawerStatus(_ context.Context, _, _, drawerID, _, _ string, status uint, requestID string) (*model.CashDrawer, error) {
	for i := range r.drawers {
		if r.drawers[i].ID == drawerID {
			r.drawers[i].Status = status
			r.requestIDs = append(r.requestIDs, requestID)
			copy := r.drawers[i]
			return &copy, nil
		}
	}
	return nil, nil
}

// SetDefaultDrawer 测试仓储：将指定钱箱设为默认，并取消其他钱箱的默认标记。
func (r *financeRepo) SetDefaultDrawer(_ context.Context, _, _, drawerID, _, _, requestID string) (*model.CashDrawer, error) {
	var found *model.CashDrawer
	for i := range r.drawers {
		r.drawers[i].IsDefault = r.drawers[i].ID == drawerID
		if r.drawers[i].ID == drawerID {
			copy := r.drawers[i]
			found = &copy
		}
	}
	r.requestIDs = append(r.requestIDs, requestID)
	return found, nil
}

// ListShifts 测试仓储：按租户、门店和状态过滤内存中的班次并分页返回。
func (r *financeRepo) ListShifts(_ context.Context, tenantID, storeID string, in financeService.ListShiftsInput) (model.ShiftPage, error) {
	items := make([]model.Shift, 0)
	for _, shift := range r.shifts {
		if shift.TenantID == tenantID && shift.StoreID == storeID && (in.Status == "" || shift.Status == in.Status) {
			items = append(items, shift)
		}
	}
	return model.ShiftPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: len(items)}, nil
}

// GetShift 测试仓储：返回指定班次详情及期望现金汇总；无记录则返回空。
func (r *financeRepo) GetShift(_ context.Context, tenantID, storeID, shiftID string) (*model.ShiftDetail, error) {
	shift, ok := r.shifts[shiftID]
	if !ok || shift.TenantID != tenantID || shift.StoreID != storeID {
		return nil, nil
	}
	expected := shift.OpeningFloatAmount
	if shift.ExpectedCashAmount != nil {
		expected = *shift.ExpectedCashAmount
	} else {
		shift.ExpectedCashAmount = &expected
	}
	return &model.ShiftDetail{Shift: shift, Summary: model.ShiftCashSummary{OpeningFloatAmount: shift.OpeningFloatAmount, ExpectedCashAmount: expected}, Movements: []model.CashMovement{}}, nil
}

// CreateShiftCashMovement 测试仓储：记录请求 ID 并返回该笔现金出入；序号为空时设为 2。
func (r *financeRepo) CreateShiftCashMovement(_ context.Context, _, _, _, _ string, movement model.CashMovement) (model.CashMovement, error) {
	r.requestIDs = append(r.requestIDs, movement.RequestID)
	if movement.SequenceNo == 0 {
		movement.SequenceNo = 2
	}
	return movement, nil
}

// GetCurrentOpenShift 测试仓储：返回指定门店和开班人最近的开放班次。
func (r *financeRepo) GetCurrentOpenShift(_ context.Context, tenantID, storeID, openedBy string) (*model.Shift, error) {
	var current *model.Shift
	for _, shift := range r.shifts {
		if shift.TenantID == tenantID && shift.StoreID == storeID && shift.OpenedBy == openedBy && shift.Status == model.ShiftStatusOpen {
			item := shift
			if current == nil || item.OpenedAt.After(current.OpenedAt) {
				current = &item
			}
		}
	}
	return current, nil
}

// GetCurrentOpenShiftForUser 测试仓储：返回指定开班人在租户内最近的开放班次，不限定门店。
func (r *financeRepo) GetCurrentOpenShiftForUser(_ context.Context, tenantID, openedBy string) (*model.Shift, error) {
	var current *model.Shift
	for _, shift := range r.shifts {
		if shift.TenantID == tenantID && shift.OpenedBy == openedBy && shift.Status == model.ShiftStatusOpen {
			item := shift
			if current == nil || item.OpenedAt.After(current.OpenedAt) {
				current = &item
			}
		}
	}
	return current, nil
}

// OpenShift 测试仓储：将新开班次写入内存并记录请求 ID。
func (r *financeRepo) OpenShift(_ context.Context, v model.Shift, requestID string) error {
	r.shifts[v.ID] = v
	r.requestIDs = append(r.requestIDs, requestID)
	return nil
}

// CreateCashPayment 测试仓储：记录收款命令并按实收计算找零后返回结果。
func (r *financeRepo) CreateCashPayment(_ context.Context, command model.CashPaymentCommand) (model.CashPaymentResult, error) {
	r.paymentCommands = append(r.paymentCommands, command)
	return model.CashPaymentResult{Payment: model.CashPaymentTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, ShiftID: command.ShiftID, Amount: command.Amount, ReceivedAmount: command.ReceivedAmount, ChangeAmount: command.ReceivedAmount - command.Amount}}, nil
}

// GetOrderCashRefundContext 测试仓储：返回预设的订单现金可退结果。
func (r *financeRepo) GetOrderCashRefundContext(context.Context, string, string, string) (model.OrderCashRefundContext, error) {
	if r.refundContext.OrderID == "" {
		return model.OrderCashRefundContext{}, gerror.NewCode(consts.CodeNotFound, "未找到订单")
	}
	return r.refundContext, nil
}

// ListCashRefunds 测试仓储：返回预设的现金退款分页，并回填请求中的页码。
func (r *financeRepo) ListCashRefunds(_ context.Context, _, _ string, in financeService.ListCashRefundsInput) (model.CashRefundPage, error) {
	page := r.refundPage
	page.Page, page.PageSize = in.Page, in.PageSize
	if page.Items == nil {
		page.Items = []model.CashRefund{}
	}
	return page, nil
}

// RequestCashRefund 测试仓储：记录退款申请并返回待审批状态。
func (r *financeRepo) RequestCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundResult, error) {
	r.refundCommands = append(r.refundCommands, command)
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentTransactionID: command.PaymentTransactionID, RequestedAmount: command.Amount, Reason: command.Reason, Status: model.RefundStatusPending}}, nil
}

// DecideCashRefund 测试仓储：记录审批命令并按是否通过返回对应退款状态。
func (r *financeRepo) DecideCashRefund(_ context.Context, command model.CashRefundDecisionCommand) (model.CashRefundResult, error) {
	r.refundDecisionCommands = append(r.refundDecisionCommands, command)
	status := model.RefundStatusRejected
	if command.Approve {
		status = model.RefundStatusApproved
	}
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, Status: status, RejectionReason: command.RejectionReason}}, nil
}

// CompleteCashRefund 测试仓储：记录完成退款命令并返回成功的退款交易。
func (r *financeRepo) CompleteCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundCompletionResult, error) {
	r.refundCompletionCommands = append(r.refundCompletionCommands, command)
	return model.CashRefundCompletionResult{Refund: model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, Status: model.RefundStatusCompleted}, Transaction: model.CashRefundTransaction{ID: command.TransactionID, RefundID: command.RefundID, ShiftID: command.ShiftID, Status: "succeeded"}}, nil
}

// CloseShift 测试仓储：按实盘现金关闭班次，并计算与期望现金的差异。
func (r *financeRepo) CloseShift(_ context.Context, tenantID, storeID, shiftID, actorID, _ string, actual int64, note, requestID string, at time.Time) (*model.Shift, error) {
	v := r.shifts[shiftID]
	expected := v.OpeningFloatAmount
	if v.ExpectedCashAmount != nil {
		expected = *v.ExpectedCashAmount
	}
	variance := actual - expected
	v.Status = model.ShiftStatusClosed
	v.ClosedBy = actorID
	v.ClosedAt = &at
	v.ExpectedCashAmount = &expected
	v.ActualCashAmount = &actual
	v.VarianceAmount = &variance
	v.Note = note
	r.shifts[shiftID] = v
	r.requestIDs = append(r.requestIDs, requestID)
	return &v, nil
}

// HandoverShift 测试仓储：先关闭当前班次，再为继任者开出以实盘现金为备用金的新班次。
func (r *financeRepo) HandoverShift(_ context.Context, command financeService.HandoverShiftCommand) (*model.HandoverShiftResult, error) {
	closed, err := r.CloseShift(context.Background(), command.TenantID, command.StoreID, command.ShiftID, command.ActorID, command.PlatformActorID, command.Actual, command.Note, command.RequestID, command.At)
	if err != nil {
		return nil, err
	}
	opened := model.Shift{
		ID: command.NewShiftID, TenantID: command.TenantID, StoreID: command.StoreID, DrawerID: closed.DrawerID,
		ShiftNo: "S-" + command.NewShiftID, Status: model.ShiftStatusOpen, OpenedBy: command.SuccessorUserID,
		OpenedAt: command.At, OpeningFloatAmount: command.Actual, Note: "交班接收自班次 " + closed.ShiftNo, CreatedAt: command.At, UpdatedAt: command.At,
	}
	r.shifts[opened.ID] = opened
	return &model.HandoverShiftResult{ClosedShift: *closed, OpenedShift: opened}, nil
}

type financeEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// financeCall 测试辅助：发起收银财务 HTTP 请求，可附带令牌和请求 ID。
func financeCall(t *testing.T, method, url, token, requestID, body string) (int, financeEnvelope) {
	t.Helper()
	req, _ := http.NewRequest(method, url, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	encoded, _ := io.ReadAll(res.Body)
	var out financeEnvelope
	if err = json.Unmarshal(encoded, &out); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return res.StatusCode, out
}

// financeIdempotentCall 测试辅助：发起带幂等键的收银财务 POST 请求。
func financeIdempotentCall(t *testing.T, url, token, idempotencyKey, requestID, body string) (int, financeEnvelope) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	if requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	encoded, _ := io.ReadAll(res.Body)
	var out financeEnvelope
	if err = json.Unmarshal(encoded, &out); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return res.StatusCode, out
}

// financeCashPaymentCall 测试辅助：向指定门店发起现金收款请求。
func financeCashPaymentCall(t *testing.T, base, storeID, token, idempotencyKey, requestID, body string) (int, financeEnvelope) {
	return financeIdempotentCall(t, base+apiBase+"/stores/"+storeID+"/orders/order-1/payments/cash", token, idempotencyKey, requestID, body)
}

// TestFinanceHTTPRoutesStoreAndFreshPermissions 验证收银财务接口要求已选门店，并按最新权限判断能否操作。
func TestFinanceHTTPRoutesStoreAndFreshPermissions(t *testing.T) {
	repository := &financeRepo{shifts: map[string]model.Shift{}}
	authorization := &financeAuthz{allowed: true, paymentAllowed: true, refundAllowed: true, approveAllowed: true}
	service, err := financeService.NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("finance-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(financeAuthn{}))
			protected.Bind(NewV1(service))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	paymentBody := `{"shiftId":"shift-1","amount":600,"receivedAmount":1000}`
	if status, out := financeCashPaymentCall(t, base, "store-1", "", "cash-unauth", "", paymentBody); status != 401 || out.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCashPaymentCall(t, base, "store-1", "unselected", "cash-unselected", "", paymentBody); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCashPaymentCall(t, base, "store-2", "selected", "cash-cross-store", "", paymentBody); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCashPaymentCall(t, base, "store-1", "selected", "", "must-not-be-used", paymentBody); status != 400 || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCashPaymentCall(t, base, "store-1", "selected", "cash-invalid", "", `{"shiftId":"shift-1","amount":1000,"receivedAmount":999}`); status != 400 || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out := financeCashPaymentCall(t, base, "store-1", "selected", "cash-request", "wrong-request-id", paymentBody)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var payment model.CashPaymentResult
	if err = json.Unmarshal(out.Data, &payment); err != nil || payment.Payment.OrderID != "order-1" || payment.Payment.ShiftID != "shift-1" || payment.Payment.Amount != 600 || payment.Payment.ReceivedAmount != 1000 || payment.Payment.ChangeAmount != 400 {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	if len(repository.paymentCommands) != 1 {
		t.Fatalf("测试未通过：参数1=%#v", repository.paymentCommands)
	}
	command := repository.paymentCommands[0]
	if command.TenantID != "tenant-1" || command.StoreID != "store-1" || command.OrderID != "order-1" || command.ShiftID != "shift-1" || command.Amount != 600 || command.ReceivedAmount != 1000 || command.RequestID != "cash-request" {
		t.Fatalf("测试未通过：参数1=%#v", command)
	}
	authorization.paymentAllowed = false
	if status, out = financeCashPaymentCall(t, base, "store-1", "selected", "cash-revoked", "", paymentBody); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	authorization.paymentAllowed = true

	refundBase := base + apiBase + "/stores/store-1"
	requestURL := refundBase + "/orders/order-1/refunds/cash"
	refundBody := `{"paymentTransactionId":"payment-1","amount":400,"reason":"customer return"}`
	if status, out = financeIdempotentCall(t, requestURL, "selected", "", "must-not-be-used", refundBody); status != 400 || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out = financeIdempotentCall(t, requestURL, "selected", "refund-request", "wrong-request-id", refundBody)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var refund model.CashRefundResult
	if err = json.Unmarshal(out.Data, &refund); err != nil || refund.Refund.Status != model.RefundStatusPending || refund.Refund.OrderID != "order-1" {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	if len(repository.refundCommands) != 1 || repository.refundCommands[0].RequestID != "refund-request" || repository.refundCommands[0].PaymentTransactionID != "payment-1" || repository.refundCommands[0].Amount != 400 {
		t.Fatalf("测试未通过：参数1=%#v", repository.refundCommands)
	}
	refundID := refund.Refund.ID
	decisionURL := refundBase + "/refunds/" + refundID + "/decision"
	if status, out = financeIdempotentCall(t, decisionURL, "selected", "refund-decision-missing", "", `{}`); status != 400 || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out = financeIdempotentCall(t, decisionURL, "selected", "refund-approve", "", `{"approve":true}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if len(repository.refundDecisionCommands) != 1 || !repository.refundDecisionCommands[0].Approve || repository.refundDecisionCommands[0].RequestID != "refund-approve" {
		t.Fatalf("测试未通过：参数1=%#v", repository.refundDecisionCommands)
	}
	status, out = financeIdempotentCall(t, decisionURL, "selected", "refund-reject", "", `{"approve":false,"rejectionReason":"declined"}`)
	if status != 200 || out.Code != 0 || len(repository.refundDecisionCommands) != 2 || repository.refundDecisionCommands[1].Approve || repository.refundDecisionCommands[1].RejectionReason != "declined" {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v，参数3=%#v", status, out, repository.refundDecisionCommands)
	}
	completeURL := refundBase + "/refunds/" + refundID + "/complete"
	status, out = financeIdempotentCall(t, completeURL, "selected", "refund-complete", "", `{"shiftId":"shift-1"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var completion model.CashRefundCompletionResult
	if err = json.Unmarshal(out.Data, &completion); err != nil || completion.Refund.Status != model.RefundStatusCompleted || completion.Transaction.ShiftID != "shift-1" {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	if len(repository.refundCompletionCommands) != 1 || repository.refundCompletionCommands[0].RequestID != "refund-complete" || repository.refundCompletionCommands[0].ShiftID != "shift-1" {
		t.Fatalf("测试未通过：参数1=%#v", repository.refundCompletionCommands)
	}
	authorization.refundAllowed = false
	if status, out = financeIdempotentCall(t, requestURL, "selected", "refund-revoked", "", refundBody); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	authorization.refundAllowed = true
	authorization.approveAllowed = false
	if status, out = financeIdempotentCall(t, decisionURL, "selected", "decision-revoked", "", `{"approve":false,"rejectionReason":"declined"}`); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	authorization.approveAllowed = true

	auditURL := refundBase + "/audit-events?action=refund.cash.completed&resourceType=refund&resourceId=refund-1&requestId=request-1&page=2&pageSize=10"
	status, out = financeCall(t, "GET", auditURL, "selected", "", "")
	var auditPage model.AuditEventPage
	if status != 200 || out.Code != 0 || json.Unmarshal(out.Data, &auditPage) != nil || auditPage.Page != 2 || auditPage.PageSize != 10 || auditPage.Total != 1 || len(auditPage.Items) != 1 || auditPage.Items[0].Action != "refund.cash.completed" || auditPage.Items[0].ResourceID != "refund-1" {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v，参数3=%s", status, out, out.Data)
	}
	authorization.approveAllowed = false
	if status, out = financeCall(t, "GET", refundBase+"/audit-events", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	authorization.approveAllowed = true

	if status, out := financeCall(t, "GET", base+apiBase+"/stores/store-1/cash-drawers", "", "", ""); status != 401 || out.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCall(t, "GET", base+apiBase+"/stores/store-1/cash-drawers", "unselected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCall(t, "GET", base+apiBase+"/stores/store-2/cash-drawers", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/cash-drawers", "selected", "drawer-request", `{"name":"Counter"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var drawer model.CashDrawer
	if err = json.Unmarshal(out.Data, &drawer); err != nil {
		t.Fatal(err)
	}
	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts", "selected", "open-request", `{"drawerId":"`+drawer.ID+`","openingFloatAmount":1000}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var shift model.Shift
	if err = json.Unmarshal(out.Data, &shift); err != nil {
		t.Fatal(err)
	}
	status, out = financeCall(t, "GET", base+apiBase+"/stores/store-1/shifts/current", "selected", "", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("当前班次应可恢复：参数1=%d，参数2=%#v", status, out)
	}
	var current model.Shift
	if err = json.Unmarshal(out.Data, &current); err != nil || current.ID != shift.ID || current.Status != model.ShiftStatusOpen {
		t.Fatalf("当前班次不匹配：%+v %v", current, err)
	}
	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts/"+shift.ID+"/movements", "selected", "payout-request", `{"movementType":"cash_out","amount":80,"reason":"购买零钱"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("登记支出失败：参数1=%d，参数2=%#v", status, out)
	}
	var movement model.CashMovement
	if err = json.Unmarshal(out.Data, &movement); err != nil || movement.Amount != -80 || movement.MovementType != model.CashMovementCashOut || movement.RequestID != "payout-request" {
		t.Fatalf("支出流水不正确：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "GET", base+apiBase+"/stores/store-1/shifts?status=open&page=1&pageSize=20", "selected", "", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("班次历史失败：参数1=%d，参数2=%#v", status, out)
	}
	var shiftPage model.ShiftPage
	if err = json.Unmarshal(out.Data, &shiftPage); err != nil || shiftPage.Total != 1 || len(shiftPage.Items) != 1 || shiftPage.Items[0].ID != shift.ID {
		t.Fatalf("班次历史不匹配：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "GET", base+apiBase+"/stores/store-1/shifts/"+shift.ID, "selected", "", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("班次明细失败：参数1=%d，参数2=%#v", status, out)
	}
	var detail model.ShiftDetail
	if err = json.Unmarshal(out.Data, &detail); err != nil || detail.ID != shift.ID || detail.Summary.OpeningFloatAmount != 1000 {
		t.Fatalf("班次明细不匹配：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts/"+shift.ID+"/close", "selected", "close-request", `{"actualCashAmount":950,"note":"short"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var closed model.Shift
	if err = json.Unmarshal(out.Data, &closed); err != nil || closed.VarianceAmount == nil || *closed.VarianceAmount != -50 {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	status, out = financeCall(t, "GET", base+apiBase+"/stores/store-1/shifts/current", "selected", "", "")
	if status != 404 {
		t.Fatalf("关班后不应再有当前班次：%d %#v", status, out)
	}
	if len(repository.requestIDs) != 4 || repository.requestIDs[0] != "drawer-request" || repository.requestIDs[2] != "payout-request" || repository.requestIDs[3] != "close-request" {
		t.Fatalf("测试未通过：参数1=%v", repository.requestIDs)
	}
	authorization.allowed = false
	if status, out = financeCall(t, "GET", base+apiBase+"/stores/store-1/cash-drawers", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
}

// TestCashDrawerHTTPUpdateStatusAndDefault 验证钱箱更新、停用和设为默认的 HTTP 流程。
func TestCashDrawerHTTPUpdateStatusAndDefault(t *testing.T) {
	repository := &financeRepo{shifts: map[string]model.Shift{}}
	authorization := &financeAuthz{allowed: true}
	svc, err := financeService.NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("finance-drawer-settings-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(financeAuthn{}))
			protected.Bind(NewV1(svc))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	status, out := financeCall(t, "POST", base+apiBase+"/stores/store-1/cash-drawers", "selected", "drawer-request", `{"name":"Counter"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("创建失败：%d %#v", status, out)
	}
	var drawer model.CashDrawer
	if err = json.Unmarshal(out.Data, &drawer); err != nil {
		t.Fatal(err)
	}
	status, out = financeCall(t, "PUT", base+apiBase+"/stores/store-1/cash-drawers/"+drawer.ID, "selected", "upd-request", `{"name":"前台钱箱","deviceId":"dev-1"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("更新失败：%d %#v", status, out)
	}
	if err = json.Unmarshal(out.Data, &drawer); err != nil || drawer.Name != "前台钱箱" || drawer.DeviceID != "dev-1" {
		t.Fatalf("更新结果错误：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "PUT", base+apiBase+"/stores/store-1/cash-drawers/"+drawer.ID+"/default", "selected", "def-request", `{}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("设置默认失败：%d %#v", status, out)
	}
	if err = json.Unmarshal(out.Data, &drawer); err != nil || !drawer.IsDefault {
		t.Fatalf("默认结果错误：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "PUT", base+apiBase+"/stores/store-1/cash-drawers/"+drawer.ID+"/status", "selected", "st-request", `{"status":2}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("停用失败：%d %#v", status, out)
	}
	if err = json.Unmarshal(out.Data, &drawer); err != nil || drawer.Status != 2 {
		t.Fatalf("停用结果错误：%s %v", out.Data, err)
	}
}

// TestMyCurrentShiftHTTPAllowsUnselectedStore 验证查询我的当前班次在尚未选择门店时也可以访问。
func TestMyCurrentShiftHTTPAllowsUnselectedStore(t *testing.T) {
	repository := &financeRepo{shifts: map[string]model.Shift{
		"shift-2": {ID: "shift-2", TenantID: "tenant-1", StoreID: "store-1", DrawerID: "drawer-1", ShiftNo: "S-2", Status: model.ShiftStatusOpen, OpenedBy: "user-1", OpeningFloatAmount: 1000},
	}}
	service, err := financeService.NewService(repository, &financeAuthz{allowed: true})
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("finance-my-current-shift-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(financeAuthn{}))
			protected.Bind(NewV1(service))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	if status, out := financeCall(t, "GET", base+apiBase+"/me/shifts/current", "", "", ""); status != 401 || out.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out := financeCall(t, "GET", base+apiBase+"/me/shifts/current", "unselected", "", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var current model.Shift
	if err = json.Unmarshal(out.Data, &current); err != nil || current.ID != "shift-2" || current.StoreID != "store-1" {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	repository.shifts = map[string]model.Shift{}
	if status, out := financeCall(t, "GET", base+apiBase+"/me/shifts/current", "unselected", "", ""); status != 404 || out.Code != 10004 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
}

// TestShiftHandoverHTTP 验证班次交接接口会关闭当前班次并为继任者开出新班次。
func TestShiftHandoverHTTP(t *testing.T) {
	expected := int64(1000)
	repository := &financeRepo{shifts: map[string]model.Shift{
		"shift-1":    {ID: "shift-1", TenantID: "tenant-1", StoreID: "store-1", DrawerID: "drawer-1", ShiftNo: "S-1", Status: model.ShiftStatusOpen, OpenedBy: "user-1", OpeningFloatAmount: 1000, ExpectedCashAmount: &expected},
		"shift-busy": {ID: "shift-busy", TenantID: "tenant-1", StoreID: "store-1", DrawerID: "drawer-2", ShiftNo: "S-busy", Status: model.ShiftStatusOpen, OpenedBy: "user-5", OpeningFloatAmount: 100},
	}}
	authorization := &financeAuthz{
		allowed: true,
		users: []identity.ActiveUser{
			{ID: "user-2", Username: "cashier.b", DisplayName: "李四"},
			{ID: "user-3", Username: "cashier.c", DisplayName: "王五"},
			{ID: "user-5", Username: "cashier.e", DisplayName: "钱七"},
		},
		byUser: map[string]identity.Authorization{
			"user-2": {Permissions: []string{financeService.PermissionShiftOpen}, Stores: []model.StoreScope{{StoreID: "store-1"}}},
			"user-3": {Permissions: []string{financeService.PermissionShiftRead}, Stores: []model.StoreScope{{StoreID: "store-1"}}},
			"user-5": {Permissions: []string{financeService.PermissionShiftOpen}, Stores: []model.StoreScope{{StoreID: "store-1"}}},
		},
	}
	service, err := financeService.NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("finance-handover-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(financeAuthn{}))
			protected.Bind(NewV1(service))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.Shutdown() }()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())

	status, out := financeCall(t, "GET", base+apiBase+"/stores/store-1/shifts/shift-1/handover-candidates", "selected", "candidates", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("列出候选人失败：%d %#v", status, out)
	}
	var listed struct{ Items []model.HandoverCandidate }
	if err = json.Unmarshal(out.Data, &listed); err != nil || len(listed.Items) != 1 || listed.Items[0].ID != "user-2" {
		t.Fatalf("候选人应仅包含可接班同事：%s %v", out.Data, err)
	}

	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts/shift-1/handover", "selected", "handover-1", `{"successorUserId":"user-1","actualCashAmount":950}`)
	if status != 400 || out.Message != "不能交班给自己" {
		t.Fatalf("不能交班给自己：%d %#v", status, out)
	}
	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts/shift-1/handover", "selected", "handover-no-perm", `{"successorUserId":"user-3","actualCashAmount":950}`)
	if status != 400 || out.Message != "接班同事不可用或没有本门店开班权限" {
		t.Fatalf("无开班权限应拒绝：%d %#v", status, out)
	}
	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts/shift-1/handover", "selected", "handover-busy", `{"successorUserId":"user-5","actualCashAmount":950}`)
	if status != 409 || out.Message != "该同事已有未关闭班次" {
		t.Fatalf("已有开放班次应拒绝：%d %#v", status, out)
	}
	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts/shift-1/handover", "unselected", "handover-unselected", `{"successorUserId":"user-2","actualCashAmount":950}`)
	if status != 403 {
		t.Fatalf("未选择门店应拒绝：%d %#v", status, out)
	}

	denied := &financeAuthz{allowed: false, users: authorization.users, byUser: authorization.byUser}
	deniedService, err := financeService.NewService(repository, denied)
	if err != nil {
		t.Fatal(err)
	}
	deniedServer := ghttp.GetServer("finance-handover-denied-http-test")
	deniedServer.SetPort(0)
	deniedServer.SetDumpRouterMap(false)
	deniedServer.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	deniedServer.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(financeAuthn{}))
			protected.Bind(NewV1(deniedService))
		})
	})
	if err = deniedServer.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = deniedServer.Shutdown() }()
	deniedBase := "http://127.0.0.1:" + strconv.Itoa(deniedServer.GetListenedPort())
	status, out = financeCall(t, "POST", deniedBase+apiBase+"/stores/store-1/shifts/shift-1/handover", "selected", "handover-denied", `{"successorUserId":"user-2","actualCashAmount":950}`)
	if status != 403 {
		t.Fatalf("缺少关班权限应拒绝：%d %#v", status, out)
	}

	status, out = financeCall(t, "POST", base+apiBase+"/stores/store-1/shifts/shift-1/handover", "selected", "handover-ok", `{"successorUserId":"user-2","actualCashAmount":950,"note":"短款"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("交班失败：%d %#v", status, out)
	}
	var result model.HandoverShiftResult
	if err = json.Unmarshal(out.Data, &result); err != nil {
		t.Fatal(err)
	}
	if result.ClosedShift.Status != model.ShiftStatusClosed || result.ClosedShift.ExpectedCashAmount == nil || *result.ClosedShift.ExpectedCashAmount != 1000 || result.ClosedShift.ActualCashAmount == nil || *result.ClosedShift.ActualCashAmount != 950 || result.ClosedShift.VarianceAmount == nil || *result.ClosedShift.VarianceAmount != -50 {
		t.Fatalf("关班金额不正确：%#v", result.ClosedShift)
	}
	if result.OpenedShift.OpenedBy != "user-2" || result.OpenedShift.OpeningFloatAmount != 950 || result.OpenedShift.DrawerID != "drawer-1" || result.OpenedShift.Status != model.ShiftStatusOpen {
		t.Fatalf("接班班次不正确：%#v", result.OpenedShift)
	}
}

// TestCashRefundReadHTTPRoutes 验证订单可退金额和退款队列按各自权限暴露，且不接受客户端合计。
func TestCashRefundReadHTTPRoutes(t *testing.T) {
	repository := &financeRepo{
		refundContext: model.OrderCashRefundContext{OrderID: "order-1", OrderNo: "A-1", Status: "completed", RefundApprovalRequired: true, Payments: []model.CashRefundablePayment{{PaymentTransactionID: "payment-1", Amount: 600, ReservedAmount: 100, RefundableAmount: 500, Refunds: []model.CashRefund{}}}},
		refundPage:    model.CashRefundPage{Items: []model.CashRefund{{ID: "refund-1", OrderID: "order-1", Status: model.RefundStatusPending, RequestedAmount: 100}}, Total: 1},
	}
	authorization := &financeAuthz{refundAllowed: true}
	service, err := financeService.NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("finance-refund-read-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(financeAuthn{}))
			protected.Bind(NewV1(service))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.Shutdown() }()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort()) + apiBase + "/stores/store-1"
	status, out := financeCall(t, "GET", base+"/orders/order-1/cash-refunds", "selected", "", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("查询可退金额失败：%d %#v", status, out)
	}
	var contextResult model.OrderCashRefundContext
	if err = json.Unmarshal(out.Data, &contextResult); err != nil || contextResult.OrderID != "order-1" || len(contextResult.Payments) != 1 || contextResult.Payments[0].RefundableAmount != 500 || contextResult.RefundApprovalRequired != true {
		t.Fatalf("可退金额应来自服务端：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "GET", base+"/refunds?page=1&pageSize=20", "selected", "", "")
	var page model.CashRefundPage
	if status != 200 || out.Code != 0 || json.Unmarshal(out.Data, &page) != nil || page.Total != 1 || page.Items[0].RequestedAmount != 100 {
		t.Fatalf("退款队列不正确：%d %s", status, out.Data)
	}
	authorization.refundAllowed = false
	authorization.approveAllowed = true
	if status, out = financeCall(t, "GET", base+"/orders/order-1/cash-refunds", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("审批权限不能查询可退金额：%d %#v", status, out)
	}
	if status, out = financeCall(t, "GET", base+"/refunds?status=approved", "selected", "", ""); status != 200 || out.Code != 0 {
		t.Fatalf("审批权限应能查看队列：%d %#v", status, out)
	}
	authorization.approveAllowed = false
	if status, out = financeCall(t, "GET", base+"/refunds", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("无关权限应拒绝：%d %#v", status, out)
	}
	repository.refundContext = model.OrderCashRefundContext{}
	authorization.refundAllowed = true
	if status, out = financeCall(t, "GET", base+"/orders/missing-order/cash-refunds", "selected", "", ""); status != 404 || out.Code != 10004 {
		t.Fatalf("缺少订单应返回未找到：%d %#v", status, out)
	}
}
