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

	"api-server/internal/model"
	financeService "api-server/internal/service/finance"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	"github.com/gogf/gf/v2/net/ghttp"
)

type financeAuthn struct{}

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
}

func (a *financeAuthz) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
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

type financeRepo struct {
	drawers                  []model.CashDrawer
	shifts                   map[string]model.Shift
	requestIDs               []string
	paymentCommands          []model.CashPaymentCommand
	refundCommands           []model.CashRefundCommand
	refundDecisionCommands   []model.CashRefundDecisionCommand
	refundCompletionCommands []model.CashRefundCommand
}

func (*financeRepo) ListAuditEvents(_ context.Context, tenantID, storeID string, in financeService.ListAuditEventsInput) (model.AuditEventPage, error) {
	return model.AuditEventPage{Items: []model.AuditEvent{{ID: "audit-1", TenantID: tenantID, StoreID: storeID, Action: in.Action, ResourceType: in.ResourceType, ResourceID: in.ResourceID, RequestID: in.RequestID}}, Page: in.Page, PageSize: in.PageSize, Total: 1}, nil
}
func (r *financeRepo) ListDrawers(context.Context, string, string) ([]model.CashDrawer, error) {
	return r.drawers, nil
}
func (r *financeRepo) CreateDrawer(_ context.Context, v *model.CashDrawer, _, _, requestID string) error {
	if v.Code == "" {
		v.Code = "D01"
	}
	r.drawers = append(r.drawers, *v)
	r.requestIDs = append(r.requestIDs, requestID)
	return nil
}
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
func (r *financeRepo) OpenShift(_ context.Context, v model.Shift, requestID string) error {
	r.shifts[v.ID] = v
	r.requestIDs = append(r.requestIDs, requestID)
	return nil
}
func (r *financeRepo) CreateCashPayment(_ context.Context, command model.CashPaymentCommand) (model.CashPaymentResult, error) {
	r.paymentCommands = append(r.paymentCommands, command)
	return model.CashPaymentResult{Payment: model.CashPaymentTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, ShiftID: command.ShiftID, Amount: command.Amount, ReceivedAmount: command.ReceivedAmount, ChangeAmount: command.ReceivedAmount - command.Amount}}, nil
}
func (r *financeRepo) RequestCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundResult, error) {
	r.refundCommands = append(r.refundCommands, command)
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentTransactionID: command.PaymentTransactionID, RequestedAmount: command.Amount, Reason: command.Reason, Status: model.RefundStatusPending}}, nil
}
func (r *financeRepo) DecideCashRefund(_ context.Context, command model.CashRefundDecisionCommand) (model.CashRefundResult, error) {
	r.refundDecisionCommands = append(r.refundDecisionCommands, command)
	status := model.RefundStatusRejected
	if command.Approve {
		status = model.RefundStatusApproved
	}
	return model.CashRefundResult{Refund: model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, Status: status, RejectionReason: command.RejectionReason}}, nil
}
func (r *financeRepo) CompleteCashRefund(_ context.Context, command model.CashRefundCommand) (model.CashRefundCompletionResult, error) {
	r.refundCompletionCommands = append(r.refundCompletionCommands, command)
	return model.CashRefundCompletionResult{Refund: model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, Status: model.RefundStatusCompleted}, Transaction: model.CashRefundTransaction{ID: command.TransactionID, RefundID: command.RefundID, ShiftID: command.ShiftID, Status: "succeeded"}}, nil
}
func (r *financeRepo) CloseShift(_ context.Context, tenantID, storeID, shiftID, actorID, _ string, actual int64, note, requestID string, at time.Time) (*model.Shift, error) {
	v := r.shifts[shiftID]
	expected := v.OpeningFloatAmount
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

type financeEnvelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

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
func financeCashPaymentCall(t *testing.T, base, storeID, token, idempotencyKey, requestID, body string) (int, financeEnvelope) {
	return financeIdempotentCall(t, base+"/api/v1/stores/"+storeID+"/orders/order-1/payments/cash", token, idempotencyKey, requestID, body)
}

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
	server.Group("/", func(group *ghttp.RouterGroup) {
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

	refundBase := base + "/api/v1/stores/store-1"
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

	if status, out := financeCall(t, "GET", base+"/api/v1/stores/store-1/cash-drawers", "", "", ""); status != 401 || out.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCall(t, "GET", base+"/api/v1/stores/store-1/cash-drawers", "unselected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := financeCall(t, "GET", base+"/api/v1/stores/store-2/cash-drawers", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out = financeCall(t, "POST", base+"/api/v1/stores/store-1/cash-drawers", "selected", "drawer-request", `{"name":"Counter"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var drawer model.CashDrawer
	if err = json.Unmarshal(out.Data, &drawer); err != nil {
		t.Fatal(err)
	}
	status, out = financeCall(t, "POST", base+"/api/v1/stores/store-1/shifts", "selected", "open-request", `{"drawerId":"`+drawer.ID+`","openingFloatAmount":1000}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var shift model.Shift
	if err = json.Unmarshal(out.Data, &shift); err != nil {
		t.Fatal(err)
	}
	status, out = financeCall(t, "GET", base+"/api/v1/stores/store-1/shifts/current", "selected", "", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("当前班次应可恢复：参数1=%d，参数2=%#v", status, out)
	}
	var current model.Shift
	if err = json.Unmarshal(out.Data, &current); err != nil || current.ID != shift.ID || current.Status != model.ShiftStatusOpen {
		t.Fatalf("当前班次不匹配：%+v %v", current, err)
	}
	status, out = financeCall(t, "POST", base+"/api/v1/stores/store-1/shifts/"+shift.ID+"/close", "selected", "close-request", `{"actualCashAmount":950,"note":"short"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var closed model.Shift
	if err = json.Unmarshal(out.Data, &closed); err != nil || closed.VarianceAmount == nil || *closed.VarianceAmount != -50 {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	status, out = financeCall(t, "GET", base+"/api/v1/stores/store-1/shifts/current", "selected", "", "")
	if status != 404 {
		t.Fatalf("关班后不应再有当前班次：%d %#v", status, out)
	}
	if len(repository.requestIDs) != 3 || repository.requestIDs[0] != "drawer-request" || repository.requestIDs[2] != "close-request" {
		t.Fatalf("测试未通过：参数1=%v", repository.requestIDs)
	}
	authorization.allowed = false
	if status, out = financeCall(t, "GET", base+"/api/v1/stores/store-1/cash-drawers", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
}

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
	server.Group("/", func(group *ghttp.RouterGroup) {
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
	status, out := financeCall(t, "POST", base+"/api/v1/stores/store-1/cash-drawers", "selected", "drawer-request", `{"name":"Counter"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("创建失败：%d %#v", status, out)
	}
	var drawer model.CashDrawer
	if err = json.Unmarshal(out.Data, &drawer); err != nil {
		t.Fatal(err)
	}
	status, out = financeCall(t, "PUT", base+"/api/v1/stores/store-1/cash-drawers/"+drawer.ID, "selected", "upd-request", `{"name":"前台钱箱","deviceId":"dev-1"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("更新失败：%d %#v", status, out)
	}
	if err = json.Unmarshal(out.Data, &drawer); err != nil || drawer.Name != "前台钱箱" || drawer.DeviceID != "dev-1" {
		t.Fatalf("更新结果错误：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "PUT", base+"/api/v1/stores/store-1/cash-drawers/"+drawer.ID+"/default", "selected", "def-request", `{}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("设置默认失败：%d %#v", status, out)
	}
	if err = json.Unmarshal(out.Data, &drawer); err != nil || !drawer.IsDefault {
		t.Fatalf("默认结果错误：%s %v", out.Data, err)
	}
	status, out = financeCall(t, "PUT", base+"/api/v1/stores/store-1/cash-drawers/"+drawer.ID+"/status", "selected", "st-request", `{"status":2}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("停用失败：%d %#v", status, out)
	}
	if err = json.Unmarshal(out.Data, &drawer); err != nil || drawer.Status != 2 {
		t.Fatalf("停用结果错误：%s %v", out.Data, err)
	}
}
