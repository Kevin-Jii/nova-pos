package finance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	PermissionCashDrawerCreate  = "cash_drawer.create"
	PermissionCashDrawerUpdate  = "cash_drawer.update"
	PermissionCashDrawerDisable = "cash_drawer.disable"
	PermissionCashPaymentCreate = "payment.cash.create"
	PermissionCashRefundCreate  = "refund.cash.create"
	PermissionRefundApprove     = "refund.approve"
	PermissionAuditRead         = "audit.read"
)

type Actor struct {
	TenantID        string
	UserID          string
	PlatformAdminID string
	StoreID         string
}
type CreateDrawerInput struct{ Name, DeviceID, RequestID string }
type UpdateDrawerInput struct{ Name, DeviceID, RequestID string }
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
	UpdateDrawer(context.Context, Actor, string, string, UpdateDrawerInput) (*model.CashDrawer, error)
	SetDrawerStatus(context.Context, Actor, string, string, uint, string) (*model.CashDrawer, error)
	SetDefaultDrawer(context.Context, Actor, string, string, string) (*model.CashDrawer, error)
	GetCurrentShift(context.Context, Actor, string) (*model.Shift, error)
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
	CreateDrawer(context.Context, *model.CashDrawer, string, string, string) error
	UpdateDrawer(context.Context, string, string, string, string, string, string, string, string) (*model.CashDrawer, error)
	SetDrawerStatus(context.Context, string, string, string, string, string, uint, string) (*model.CashDrawer, error)
	SetDefaultDrawer(context.Context, string, string, string, string, string, string) (*model.CashDrawer, error)
	GetCurrentOpenShift(context.Context, string, string, string) (*model.Shift, error)
	OpenShift(context.Context, model.Shift, string) error
	CloseShift(context.Context, string, string, string, string, string, int64, string, string, time.Time) (*model.Shift, error)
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
		return nil, gerror.New("资金存储库和授权提供方不能为空")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}
func (s *Service) ListDrawers(ctx context.Context, actor Actor, storeID string) ([]model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return nil, err
	}
	values, err := s.repository.ListDrawers(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "查询钱箱")
	}
	if values == nil {
		values = make([]model.CashDrawer, 0)
	}
	return values, nil
}
func (s *Service) CreateDrawer(ctx context.Context, actor Actor, storeID string, in CreateDrawerInput) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerCreate); err != nil {
		return nil, err
	}
	in.Name, in.DeviceID, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DeviceID), strings.TrimSpace(in.RequestID)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || utf8.RuneCountInString(in.DeviceID) > 128 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "钱箱字段和 requestId 必须符合限制")
	}
	now := s.now().UTC()
	value := model.CashDrawer{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, Name: in.Name, DeviceID: in.DeviceID, Status: model.CashDrawerActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateDrawer(ctx, &value, actor.UserID, actor.PlatformAdminID, in.RequestID); err != nil {
		return nil, preserveCode(err, "创建钱箱")
	}
	return &value, nil
}
func (s *Service) UpdateDrawer(ctx context.Context, actor Actor, storeID, drawerID string, in UpdateDrawerInput) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerUpdate); err != nil {
		return nil, err
	}
	in.Name, in.DeviceID, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DeviceID), strings.TrimSpace(in.RequestID)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || utf8.RuneCountInString(in.DeviceID) > 128 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "钱箱字段和 requestId 必须符合限制")
	}
	value, err := s.repository.UpdateDrawer(ctx, actor.TenantID, storeID, drawerID, in.Name, in.DeviceID, actor.UserID, actor.PlatformAdminID, in.RequestID)
	if err != nil {
		return nil, preserveCode(err, "更新钱箱")
	}
	return value, nil
}
func (s *Service) SetDrawerStatus(ctx context.Context, actor Actor, storeID, drawerID string, status uint, requestID string) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 || (status != model.CashDrawerActive && status != model.CashDrawerDisabled) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "钱箱状态和 requestId 必须符合限制")
	}
	value, err := s.repository.SetDrawerStatus(ctx, actor.TenantID, storeID, drawerID, actor.UserID, actor.PlatformAdminID, status, requestID)
	if err != nil {
		return nil, preserveCode(err, "更新钱箱状态")
	}
	return value, nil
}
func (s *Service) SetDefaultDrawer(ctx context.Context, actor Actor, storeID, drawerID, requestID string) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerUpdate); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "requestId 必须符合限制")
	}
	value, err := s.repository.SetDefaultDrawer(ctx, actor.TenantID, storeID, drawerID, actor.UserID, actor.PlatformAdminID, requestID)
	if err != nil {
		return nil, preserveCode(err, "设置默认钱箱")
	}
	return value, nil
}
func (s *Service) GetCurrentShift(ctx context.Context, actor Actor, storeID string) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return nil, err
	}
	if actor.UserID == "" {
		return nil, nil
	}
	value, err := s.repository.GetCurrentOpenShift(ctx, actor.TenantID, storeID, actor.UserID)
	if err != nil {
		return nil, preserveCode(err, "查询当前班次")
	}
	return value, nil
}
func (s *Service) OpenShift(ctx context.Context, actor Actor, storeID string, in OpenShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftOpen); err != nil {
		return nil, err
	}
	in.DrawerID, in.Note, in.RequestID = strings.TrimSpace(in.DrawerID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if in.DrawerID == "" || utf8.RuneCountInString(in.DrawerID) > 26 || in.OpeningFloatAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "drawerId、openingFloatAmount、备注和 requestId 必须符合限制")
	}
	if existing, err := s.repository.GetCurrentOpenShift(ctx, actor.TenantID, storeID, actor.UserID); err != nil {
		return nil, preserveCode(err, "查询当前班次")
	} else if existing != nil {
		return existing, nil
	}
	now, id := s.now().UTC(), s.newID()
	value := model.Shift{ID: id, TenantID: actor.TenantID, StoreID: storeID, DrawerID: in.DrawerID, ShiftNo: "S-" + id, Status: model.ShiftStatusOpen, OpenedBy: actor.UserID, PlatformOpenedBy: actor.PlatformAdminID, OpenedAt: now, OpeningFloatAmount: in.OpeningFloatAmount, Note: in.Note, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.OpenShift(ctx, value, in.RequestID); err != nil {
		return nil, preserveCode(err, "开启班次")
	}
	return &value, nil
}
func (s *Service) CloseShift(ctx context.Context, actor Actor, storeID, shiftID string, in CloseShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	shiftID, in.Note, in.RequestID = strings.TrimSpace(shiftID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 || in.ActualCashAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "shiftId、actualCashAmount、备注和 requestId 必须符合限制")
	}
	value, err := s.repository.CloseShift(ctx, actor.TenantID, storeID, shiftID, actor.UserID, actor.PlatformAdminID, in.ActualCashAmount, in.Note, in.RequestID, s.now().UTC())
	if err != nil {
		return nil, preserveCode(err, "关闭班次")
	}
	return value, nil
}
func (s *Service) CreateCashPayment(ctx context.Context, actor Actor, storeID string, in CreateCashPaymentInput) (model.CashPaymentResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashPaymentCreate); err != nil {
		return model.CashPaymentResult{}, err
	}
	in.OrderID, in.ShiftID, in.RequestID = strings.TrimSpace(in.OrderID), strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.RequestID)
	if in.OrderID == "" || utf8.RuneCountInString(in.OrderID) > 26 || in.ShiftID == "" || utf8.RuneCountInString(in.ShiftID) > 26 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 || in.Amount <= 0 || in.ReceivedAmount < in.Amount {
		return model.CashPaymentResult{}, gerror.NewCode(consts.CodeInvalidRequest, "orderId、shiftId、requestId 或现金金额无效")
	}
	canonical := struct {
		TenantID        string `json:"tenantId"`
		StoreID         string `json:"storeId"`
		OrderID         string `json:"orderId"`
		ShiftID         string `json:"shiftId"`
		Amount          int64  `json:"amount"`
		ReceivedAmount  int64  `json:"receivedAmount"`
		ActorID         string `json:"actorId,omitempty"`
		PlatformActorID string `json:"platformActorId,omitempty"`
	}{actor.TenantID, storeID, in.OrderID, in.ShiftID, in.Amount, in.ReceivedAmount, actor.UserID, actor.PlatformAdminID}
	encoded, err := json.Marshal(canonical)
	if err != nil {
		return model.CashPaymentResult{}, gerror.WrapCode(consts.CodeInternal, err, "计算哈希规范化现金支付请求")
	}
	digest := sha256.Sum256(encoded)
	command := model.CashPaymentCommand{
		TenantID: actor.TenantID, StoreID: storeID, OrderID: in.OrderID, ShiftID: in.ShiftID,
		IntentID: s.newID(), AttemptID: s.newID(), TransactionID: s.newID(), MovementID: s.newID(),
		ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID, RequestID: in.RequestID, RequestSHA256: hex.EncodeToString(digest[:]),
		Amount: in.Amount, ReceivedAmount: in.ReceivedAmount, PaidAt: s.now().UTC(),
	}
	result, err := s.repository.CreateCashPayment(ctx, command)
	if err != nil {
		return model.CashPaymentResult{}, preserveCode(err, "创建现金支付")
	}
	return result, nil
}

func (s *Service) ListAuditEvents(ctx context.Context, actor Actor, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionAuditRead); err != nil {
		return model.AuditEventPage{}, err
	}
	in.Action, in.ResourceType, in.ResourceID, in.RequestID = strings.TrimSpace(in.Action), strings.TrimSpace(in.ResourceType), strings.TrimSpace(in.ResourceID), strings.TrimSpace(in.RequestID)
	if utf8.RuneCountInString(in.Action) > 128 || utf8.RuneCountInString(in.ResourceType) > 64 || utf8.RuneCountInString(in.ResourceID) > 64 || utf8.RuneCountInString(in.RequestID) > 128 || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.AuditEventPage{}, gerror.NewCode(consts.CodeInvalidRequest, "审计筛选条件或分页参数无效")
	}
	result, err := s.repository.ListAuditEvents(ctx, actor.TenantID, storeID, in)
	if err != nil {
		return model.AuditEventPage{}, preserveCode(err, "查询审计事件")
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
		return model.CashRefundResult{}, gerror.NewCode(consts.CodeInvalidRequest, "现金退款请求无效")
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

func (s *Service) DecideCashRefund(ctx context.Context, actor Actor, storeID, refundID string, in DecideCashRefundInput) (model.CashRefundResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRefundApprove); err != nil {
		return model.CashRefundResult{}, err
	}
	refundID, in.RequestID, in.RejectionReason = strings.TrimSpace(refundID), strings.TrimSpace(in.RequestID), strings.TrimSpace(in.RejectionReason)
	if !validID(refundID) || !validRequestID(in.RequestID) || (!in.Approve && (in.RejectionReason == "" || utf8.RuneCountInString(in.RejectionReason) > 500)) || (in.Approve && in.RejectionReason != "") {
		return model.CashRefundResult{}, gerror.NewCode(consts.CodeInvalidRequest, "现金退款审批请求无效")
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

func (s *Service) CompleteCashRefund(ctx context.Context, actor Actor, storeID, refundID string, in CompleteCashRefundInput) (model.CashRefundCompletionResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashRefundCreate); err != nil {
		return model.CashRefundCompletionResult{}, err
	}
	refundID, in.ShiftID, in.RequestID = strings.TrimSpace(refundID), strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.RequestID)
	if !validID(refundID) || !validID(in.ShiftID) || !validRequestID(in.RequestID) {
		return model.CashRefundCompletionResult{}, gerror.NewCode(consts.CodeInvalidRequest, "现金退款完成请求无效")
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

func validID(value string) bool        { return value != "" && utf8.RuneCountInString(value) <= 26 }
func validRequestID(value string) bool { return value != "" && utf8.RuneCountInString(value) <= 128 }
func hashCanonical(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", gerror.WrapCode(consts.CodeInternal, err, "计算哈希规范化请求")
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if actor.TenantID == "" || (!isTenantUser && !isPlatformAdmin) {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return gerror.NewCode(consts.CodeForbidden, "当前选择的门店与请求门店不一致")
	}
	if isPlatformAdmin {
		return nil
	}
	a, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "加载最新授权信息")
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

const maxDrawerSequence = 99

func nextDrawerCode(existing []string) (string, error) {
	used := make(map[string]struct{}, len(existing))
	for _, code := range existing {
		used[code] = struct{}{}
	}
	for i := 1; i <= maxDrawerSequence; i++ {
		code := fmt.Sprintf("D%02d", i)
		if _, ok := used[code]; !ok {
			return code, nil
		}
	}
	return "", gerror.NewCode(consts.CodeConflict, "钱箱编码已用完")
}
