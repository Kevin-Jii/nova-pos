package finance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	PermissionShiftRead         = "shift.read"
	PermissionShiftOpen         = "shift.open"
	PermissionShiftClose        = "shift.close"
	PermissionCashManage        = "cash.manage"
	PermissionCashPaymentCreate = "payment.cash.create"
	PermissionCashRefundCreate  = "refund.cash.create"
	PermissionRefundApprove     = "refund.approve"
	PermissionAuditRead         = "audit.read"
)

type Actor struct{ TenantID, UserID, StoreID string }
type CreateDrawerInput struct{ Code, Name, DeviceID, RequestID string }
type OpenShiftInput struct {
	DrawerID, Note, RequestID string
	OpeningFloatAmount        int64
}
type CloseShiftInput struct {
	ActualCashAmount int64
	Note, RequestID  string
}
type CreateCashPaymentInput struct {
	OrderID, ShiftID, RequestID string
	Amount, ReceivedAmount      int64
}
type RequestCashRefundInput struct {
	OrderID, PaymentTransactionID, Reason, RequestID string
	Amount                                           int64
}
type DecideCashRefundInput struct {
	RequestID, RejectionReason string
	Approve                    bool
}
type CompleteCashRefundInput struct{ ShiftID, RequestID string }
type ListAuditEventsInput struct {
	Action, ResourceType, ResourceID, RequestID string
	Page, PageSize                              int
}

type Port interface {
	ListDrawers(context.Context, Actor, string) ([]model.CashDrawer, error)
	CreateDrawer(context.Context, Actor, string, CreateDrawerInput) (*model.CashDrawer, error)
	OpenShift(context.Context, Actor, string, OpenShiftInput) (*model.Shift, error)
	CloseShift(context.Context, Actor, string, string, CloseShiftInput) (*model.Shift, error)
	CreateCashPayment(context.Context, Actor, string, CreateCashPaymentInput) (model.CashPaymentResult, error)
	RequestCashRefund(context.Context, Actor, string, RequestCashRefundInput) (model.CashRefundResult, error)
	DecideCashRefund(context.Context, Actor, string, string, DecideCashRefundInput) (model.CashRefundResult, error)
	CompleteCashRefund(context.Context, Actor, string, string, CompleteCashRefundInput) (model.CashRefundCompletionResult, error)
	ListAuditEvents(context.Context, Actor, string, ListAuditEventsInput) (model.AuditEventPage, error)
}
type AuthorizationProvider interface {
	GetAuthorization(context.Context, string, string) (identity.Authorization, error)
}
type Repository interface {
	ListDrawers(context.Context, string, string) ([]model.CashDrawer, error)
	CreateDrawer(context.Context, model.CashDrawer, string, string) error
	OpenShift(context.Context, model.Shift, string) error
	CloseShift(context.Context, string, string, string, string, int64, string, string, time.Time) (*model.Shift, error)
	CreateCashPayment(context.Context, model.CashPaymentCommand) (model.CashPaymentResult, error)
	RequestCashRefund(context.Context, model.CashRefundCommand) (model.CashRefundResult, error)
	DecideCashRefund(context.Context, model.CashRefundDecisionCommand) (model.CashRefundResult, error)
	CompleteCashRefund(context.Context, model.CashRefundCommand) (model.CashRefundCompletionResult, error)
	ListAuditEvents(context.Context, string, string, ListAuditEventsInput) (model.AuditEventPage, error)
}
type Service struct {
	repository    Repository
	authorization AuthorizationProvider
	now           func() time.Time
	newID         func() string
}

var _ Port = (*Service)(nil)

func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("finance repository and authorization provider are required")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}
func (s *Service) ListDrawers(ctx context.Context, actor Actor, storeID string) ([]model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return nil, err
	}
	values, err := s.repository.ListDrawers(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "list cash drawers")
	}
	if values == nil {
		values = make([]model.CashDrawer, 0)
	}
	return values, nil
}
func (s *Service) CreateDrawer(ctx context.Context, actor Actor, storeID string, in CreateDrawerInput) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashManage); err != nil {
		return nil, err
	}
	in.Code, in.Name, in.DeviceID, in.RequestID = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name), strings.TrimSpace(in.DeviceID), strings.TrimSpace(in.RequestID)
	if in.Code == "" || utf8.RuneCountInString(in.Code) > 64 || in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || utf8.RuneCountInString(in.DeviceID) > 128 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "drawer fields and requestId must fit their limits")
	}
	now := s.now().UTC()
	value := model.CashDrawer{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, Code: in.Code, Name: in.Name, DeviceID: in.DeviceID, Status: model.CashDrawerActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateDrawer(ctx, value, actor.UserID, in.RequestID); err != nil {
		return nil, preserveCode(err, "create cash drawer")
	}
	return &value, nil
}
func (s *Service) OpenShift(ctx context.Context, actor Actor, storeID string, in OpenShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftOpen); err != nil {
		return nil, err
	}
	in.DrawerID, in.Note, in.RequestID = strings.TrimSpace(in.DrawerID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if in.DrawerID == "" || utf8.RuneCountInString(in.DrawerID) > 26 || in.OpeningFloatAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "drawerId, openingFloatAmount, note and requestId must fit their limits")
	}
	now, id := s.now().UTC(), s.newID()
	value := model.Shift{ID: id, TenantID: actor.TenantID, StoreID: storeID, DrawerID: in.DrawerID, ShiftNo: "S-" + id, Status: model.ShiftStatusOpen, OpenedBy: actor.UserID, OpenedAt: now, OpeningFloatAmount: in.OpeningFloatAmount, Note: in.Note, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.OpenShift(ctx, value, in.RequestID); err != nil {
		return nil, preserveCode(err, "open shift")
	}
	return &value, nil
}
func (s *Service) CloseShift(ctx context.Context, actor Actor, storeID, shiftID string, in CloseShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	shiftID, in.Note, in.RequestID = strings.TrimSpace(shiftID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 || in.ActualCashAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "shiftId, actualCashAmount, note and requestId must fit their limits")
	}
	value, err := s.repository.CloseShift(ctx, actor.TenantID, storeID, shiftID, actor.UserID, in.ActualCashAmount, in.Note, in.RequestID, s.now().UTC())
	if err != nil {
		return nil, preserveCode(err, "close shift")
	}
	return value, nil
}
func (s *Service) CreateCashPayment(ctx context.Context, actor Actor, storeID string, in CreateCashPaymentInput) (model.CashPaymentResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashPaymentCreate); err != nil {
		return model.CashPaymentResult{}, err
	}
	in.OrderID, in.ShiftID, in.RequestID = strings.TrimSpace(in.OrderID), strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.RequestID)
	if in.OrderID == "" || utf8.RuneCountInString(in.OrderID) > 26 || in.ShiftID == "" || utf8.RuneCountInString(in.ShiftID) > 26 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 || in.Amount <= 0 || in.ReceivedAmount < in.Amount {
		return model.CashPaymentResult{}, gerror.NewCode(consts.CodeInvalidRequest, "orderId, shiftId, requestId and cash amounts are invalid")
	}
	canonical := struct {
		TenantID       string `json:"tenantId"`
		StoreID        string `json:"storeId"`
		OrderID        string `json:"orderId"`
		ShiftID        string `json:"shiftId"`
		Amount         int64  `json:"amount"`
		ReceivedAmount int64  `json:"receivedAmount"`
	}{actor.TenantID, storeID, in.OrderID, in.ShiftID, in.Amount, in.ReceivedAmount}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return model.CashPaymentResult{}, gerror.WrapCode(consts.CodeInternal, err, "hash normalized cash payment")
	}
	digest := sha256.Sum256(encoded)
	command := model.CashPaymentCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: in.OrderID, ShiftID: in.ShiftID,
		IntentID: s.newID(), AttemptID: s.newID(), TransactionID: s.newID(), MovementID: s.newID(),
		ActorID: actor.UserID, RequestID: in.RequestID, RequestSHA256: hex.EncodeToString(digest[:]),
		Amount: in.Amount, ReceivedAmount: in.ReceivedAmount, PaidAt: s.now().UTC(),
	}
	result, err := s.repository.CreateCashPayment(ctx, command)
	if err != nil {
		return model.CashPaymentResult{}, preserveCode(err, "create cash payment")
	}
	return result, nil
}

func (s *Service) ListAuditEvents(ctx context.Context, actor Actor, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionAuditRead); err != nil {
		return model.AuditEventPage{}, err
	}
	in.Action, in.ResourceType, in.ResourceID, in.RequestID = strings.TrimSpace(in.Action), strings.TrimSpace(in.ResourceType), strings.TrimSpace(in.ResourceID), strings.TrimSpace(in.RequestID)
	if utf8.RuneCountInString(in.Action) > 128 || utf8.RuneCountInString(in.ResourceType) > 64 || utf8.RuneCountInString(in.ResourceID) > 64 || utf8.RuneCountInString(in.RequestID) > 128 || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.AuditEventPage{}, gerror.NewCode(consts.CodeInvalidRequest, "audit filters and pagination are invalid")
	}
	result, err := s.repository.ListAuditEvents(ctx, actor.TenantID, storeID, in)
	if err != nil {
		return model.AuditEventPage{}, preserveCode(err, "list audit events")
	}
	if result.Items == nil {
		result.Items = make([]model.AuditEvent, 0)
	}
	return result, nil
}

func (s *Service) RequestCashRefund(ctx context.Context, actor Actor, storeID string, in RequestCashRefundInput) (model.CashRefundResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.CashRefundResult{}, err
	}
	in.OrderID, in.PaymentTransactionID, in.Reason, in.RequestID = strings.TrimSpace(in.OrderID), strings.TrimSpace(in.PaymentTransactionID), strings.TrimSpace(in.Reason), strings.TrimSpace(in.RequestID)
	if !validID(in.OrderID) || !validID(in.PaymentTransactionID) || in.Amount <= 0 || in.Reason == "" || utf8.RuneCountInString(in.Reason) > 500 || !validRequestID(in.RequestID) {
		return model.CashRefundResult{}, gerror.NewCode(consts.CodeInvalidRequest, "cash refund request is invalid")
	}
	digest, err := hashCanonical(struct {
		TenantID, StoreID, OrderID, PaymentTransactionID string
		Amount                                           int64
		Reason                                           string
	}{actor.TenantID, storeID, in.OrderID, in.PaymentTransactionID, in.Amount, in.Reason})
	if err != nil {
		return model.CashRefundResult{}, err
	}
	id := s.newID()
	result, err := s.repository.RequestCashRefund(ctx, model.CashRefundCommand{TenantID: actor.TenantID, StoreID: storeID, OrderID: in.OrderID, PaymentTransactionID: in.PaymentTransactionID, RefundID: id, ActorID: actor.UserID, RequestID: in.RequestID, RequestSHA256: digest, Amount: in.Amount, Reason: in.Reason, At: s.now().UTC()})
	if err != nil {
		return model.CashRefundResult{}, preserveCode(err, "request cash refund")
	}
	return result, nil
}

func (s *Service) DecideCashRefund(ctx context.Context, actor Actor, storeID, refundID string, in DecideCashRefundInput) (model.CashRefundResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRefundApprove); err != nil {
		return model.CashRefundResult{}, err
	}
	refundID, in.RequestID, in.RejectionReason = strings.TrimSpace(refundID), strings.TrimSpace(in.RequestID), strings.TrimSpace(in.RejectionReason)
	if !validID(refundID) || !validRequestID(in.RequestID) || (!in.Approve && (in.RejectionReason == "" || utf8.RuneCountInString(in.RejectionReason) > 500)) || (in.Approve && in.RejectionReason != "") {
		return model.CashRefundResult{}, gerror.NewCode(consts.CodeInvalidRequest, "cash refund decision is invalid")
	}
	digest, err := hashCanonical(struct {
		TenantID, StoreID, RefundID string
		Approve                     bool
		RejectionReason             string
	}{actor.TenantID, storeID, refundID, in.Approve, in.RejectionReason})
	if err != nil {
		return model.CashRefundResult{}, err
	}
	result, err := s.repository.DecideCashRefund(ctx, model.CashRefundDecisionCommand{TenantID: actor.TenantID, StoreID: storeID, RefundID: refundID, ActorID: actor.UserID, RequestID: in.RequestID, RequestSHA256: digest, Approve: in.Approve, RejectionReason: in.RejectionReason, At: s.now().UTC()})
	if err != nil {
		return model.CashRefundResult{}, preserveCode(err, "decide cash refund")
	}
	return result, nil
}

func (s *Service) CompleteCashRefund(ctx context.Context, actor Actor, storeID, refundID string, in CompleteCashRefundInput) (model.CashRefundCompletionResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.CashRefundCompletionResult{}, err
	}
	refundID, in.ShiftID, in.RequestID = strings.TrimSpace(refundID), strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.RequestID)
	if !validID(refundID) || !validID(in.ShiftID) || !validRequestID(in.RequestID) {
		return model.CashRefundCompletionResult{}, gerror.NewCode(consts.CodeInvalidRequest, "cash refund completion is invalid")
	}
	digest, err := hashCanonical(struct{ TenantID, StoreID, RefundID, ShiftID string }{actor.TenantID, storeID, refundID, in.ShiftID})
	if err != nil {
		return model.CashRefundCompletionResult{}, err
	}
	result, err := s.repository.CompleteCashRefund(ctx, model.CashRefundCommand{TenantID: actor.TenantID, StoreID: storeID, RefundID: refundID, ShiftID: in.ShiftID, TransactionID: s.newID(), MovementID: s.newID(), ActorID: actor.UserID, RequestID: in.RequestID, RequestSHA256: digest, At: s.now().UTC()})
	if err != nil {
		return model.CashRefundCompletionResult{}, preserveCode(err, "complete cash refund")
	}
	return result, nil
}

func validID(value string) bool        { return value != "" && utf8.RuneCountInString(value) <= 26 }
func validRequestID(value string) bool { return value != "" && utf8.RuneCountInString(value) <= 128 }
func hashCanonical(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", gerror.WrapCode(consts.CodeInternal, err, "hash normalized request")
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return gerror.NewCode(consts.CodeForbidden, "selected store does not match request store")
	}
	a, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "load fresh authorization")
	}
	storeOK, permissionOK := false, false
	for _, st := range a.Stores {
		if st.StoreID == storeID {
			storeOK = true
			break
		}
	}
	for _, p := range a.Permissions {
		if p == permission {
			permissionOK = true
			break
		}
	}
	if !storeOK || !permissionOK {
		return gerror.NewCode(consts.CodeForbidden)
	}
	return nil
}
func preserveCode(err error, message string) error {
	if err == nil {
		return nil
	}
	code := gerror.Code(err)
	switch code.Code() {
	case consts.CodeInvalidRequest.Code(), consts.CodeUnauthenticated.Code(), consts.CodeForbidden.Code(), consts.CodeNotFound.Code(), consts.CodeConflict.Code():
		return gerror.WrapCode(code, err, message)
	}
	return gerror.WrapCode(consts.CodeInternal, err, message)
}
