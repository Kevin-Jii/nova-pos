package finance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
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
	PermissionPayConfigManage   = "payment.config.manage"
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
type HandoverShiftInput struct {
	SuccessorUserID  string
	ActualCashAmount int64
	Note, RequestID  string
}
type HandoverShiftCommand struct {
	TenantID, StoreID, ShiftID  string
	ActorID, PlatformActorID    string
	SuccessorUserID, NewShiftID string
	Note, RequestID             string
	Actual                      int64
	At                          time.Time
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
type ListCashRefundsInput struct {
	Status         string
	Page, PageSize int
}
type ListAuditEventsInput struct {
	Action, ResourceType, ResourceID, RequestID string
	Page, PageSize                              int
}
type ListShiftsInput struct {
	Status         string
	Page, PageSize int
}
type CreateShiftCashMovementInput struct {
	ShiftID, MovementType, Reason, RequestID string
	Amount                                   int64
}

type Port interface {
	// ListDrawers 列出当前门店的钱箱。
	ListDrawers(context.Context, Actor, string) ([]model.CashDrawer, error)
	// CreateDrawer 创建钱箱。
	CreateDrawer(context.Context, Actor, string, CreateDrawerInput) (*model.CashDrawer, error)
	// UpdateDrawer 更新钱箱名称和设备。
	UpdateDrawer(context.Context, Actor, string, string, UpdateDrawerInput) (*model.CashDrawer, error)
	// SetDrawerStatus 启用或停用钱箱。
	SetDrawerStatus(context.Context, Actor, string, string, uint, string) (*model.CashDrawer, error)
	// SetDefaultDrawer 将指定钱箱设为默认钱箱。
	SetDefaultDrawer(context.Context, Actor, string, string, string) (*model.CashDrawer, error)
	// GetCurrentShift 查询指定用户在该门店的当前开放班次。
	GetCurrentShift(context.Context, Actor, string) (*model.Shift, error)
	// GetMyCurrentShift 查询指定用户最新的开放班次。
	GetMyCurrentShift(context.Context, Actor) (*model.Shift, error)
	// ListShifts 按条件分页列出班次。
	ListShifts(context.Context, Actor, string, ListShiftsInput) (model.ShiftPage, error)
	// GetShift 查询班次详情。
	GetShift(context.Context, Actor, string, string) (*model.ShiftDetail, error)
	// OpenShift 开启新的收银班次。
	OpenShift(context.Context, Actor, string, OpenShiftInput) (*model.Shift, error)
	// CloseShift 关闭指定开放班次。
	CloseShift(context.Context, Actor, string, string, CloseShiftInput) (*model.Shift, error)
	// ListHandoverCandidates 列出可接收该班次的候选人。
	ListHandoverCandidates(context.Context, Actor, string, string) ([]model.HandoverCandidate, error)
	// HandoverShift 将班次交接给继任者。
	HandoverShift(context.Context, Actor, string, string, HandoverShiftInput) (*model.HandoverShiftResult, error)
	// CreateShiftCashMovement 为开放班次登记现金出入。
	CreateShiftCashMovement(context.Context, Actor, string, CreateShiftCashMovementInput) (model.CashMovement, error)
	// CreateCashPayment 校验已选门店后为订单创建现金收款，幂等键作为请求 ID。
	CreateCashPayment(context.Context, Actor, string, CreateCashPaymentInput) (model.CashPaymentResult, error)
	// GetOrderCashRefundContext 查询一张订单上已成功现金支付的可退余额。可退金额由服务端计算。
	GetOrderCashRefundContext(context.Context, Actor, string, string) (model.OrderCashRefundContext, error)
	// ListCashRefunds 分页查询当前门店的现金退款。未指定状态时只返回待审批和已批准。
	ListCashRefunds(context.Context, Actor, string, ListCashRefundsInput) (model.CashRefundPage, error)
	// RequestCashRefund 校验已选门店后按幂等键发起现金退款申请。
	RequestCashRefund(context.Context, Actor, string, RequestCashRefundInput) (model.CashRefundResult, error)
	// DecideCashRefund 校验已选门店后审批现金退款；approve 为空时返回参数错误。
	DecideCashRefund(context.Context, Actor, string, string, DecideCashRefundInput) (model.CashRefundResult, error)
	// CompleteCashRefund 校验已选门店后在指定班次上完成现金退款。
	CompleteCashRefund(context.Context, Actor, string, string, CompleteCashRefundInput) (model.CashRefundCompletionResult, error)
	// ListAuditEvents 校验已选门店后分页查询收银相关审计事件。
	ListAuditEvents(context.Context, Actor, string, ListAuditEventsInput) (model.AuditEventPage, error)
	// GetPayConfig 查询当前租户的微信支付配置（密钥只暴露是否已设置）。
	GetPayConfig(context.Context, Actor, string) (*model.TenantPayConfig, error)
	// SavePayConfig 保存当前租户的微信支付配置，APIv3 密钥加密落库且只写不读。
	SavePayConfig(context.Context, Actor, string, SavePayConfigInput) (*model.TenantPayConfig, error)
}
type AuthorizationProvider interface {
	// GetAuthorization 查询指定用户在租户下的授权结果。
	GetAuthorization(context.Context, string, string) (identity.Authorization, error)
	// ListActiveUsers 列出租户下的在职用户，没有数据时返回空列表。
	ListActiveUsers(context.Context, string) ([]identity.ActiveUser, error)
	// FindActiveUser 按 ID 查找租户下的在职用户。
	FindActiveUser(context.Context, string, string) (*identity.ActiveUser, error)
}
type Repository interface {
	// ListDrawers 列出当前门店的钱箱。
	ListDrawers(context.Context, string, string) ([]model.CashDrawer, error)
	// CreateDrawer 创建钱箱。
	CreateDrawer(context.Context, *model.CashDrawer, string, string, string) error
	// UpdateDrawer 更新钱箱名称和设备。
	UpdateDrawer(context.Context, string, string, string, string, string, string, string, string) (*model.CashDrawer, error)
	// SetDrawerStatus 启用或停用钱箱。
	SetDrawerStatus(context.Context, string, string, string, string, string, uint, string) (*model.CashDrawer, error)
	// SetDefaultDrawer 将指定钱箱设为默认钱箱。
	SetDefaultDrawer(context.Context, string, string, string, string, string, string) (*model.CashDrawer, error)
	// GetCurrentOpenShift 查询指定用户在该门店的当前开放班次。
	GetCurrentOpenShift(context.Context, string, string, string) (*model.Shift, error)
	// GetCurrentOpenShiftForUser 查询指定用户最新的开放班次，不限定门店。
	GetCurrentOpenShiftForUser(context.Context, string, string) (*model.Shift, error)
	// ListShifts 按条件分页列出班次。
	ListShifts(context.Context, string, string, ListShiftsInput) (model.ShiftPage, error)
	// GetShift 查询班次详情。
	GetShift(context.Context, string, string, string) (*model.ShiftDetail, error)
	// OpenShift 开启新的收银班次。
	OpenShift(context.Context, model.Shift, string) error
	// CloseShift 关闭指定开放班次。
	CloseShift(context.Context, string, string, string, string, string, int64, string, string, time.Time) (*model.Shift, error)
	// HandoverShift 将班次交接给继任者。
	HandoverShift(context.Context, HandoverShiftCommand) (*model.HandoverShiftResult, error)
	// CreateShiftCashMovement 为开放班次登记现金出入。
	CreateShiftCashMovement(context.Context, string, string, string, string, model.CashMovement) (model.CashMovement, error)
	// CreateCashPayment 校验已选门店后为订单创建现金收款，幂等键作为请求 ID。
	CreateCashPayment(context.Context, model.CashPaymentCommand) (model.CashPaymentResult, error)
	// GetOrderCashRefundContext 查询一张订单上已成功现金支付的可退余额。可退金额由服务端计算。
	GetOrderCashRefundContext(context.Context, string, string, string) (model.OrderCashRefundContext, error)
	// ListCashRefunds 分页查询当前门店的现金退款。未指定状态时只返回待审批和已批准。
	ListCashRefunds(context.Context, string, string, ListCashRefundsInput) (model.CashRefundPage, error)
	// RequestCashRefund 校验已选门店后按幂等键发起现金退款申请。
	RequestCashRefund(context.Context, model.CashRefundCommand) (model.CashRefundResult, error)
	// DecideCashRefund 校验已选门店后审批现金退款；approve 为空时返回参数错误。
	DecideCashRefund(context.Context, model.CashRefundDecisionCommand) (model.CashRefundResult, error)
	// CompleteCashRefund 校验已选门店后在指定班次上完成现金退款。
	CompleteCashRefund(context.Context, model.CashRefundCommand) (model.CashRefundCompletionResult, error)
	// ListAuditEvents 校验已选门店后分页查询收银相关审计事件。
	ListAuditEvents(context.Context, string, string, ListAuditEventsInput) (model.AuditEventPage, error)
}
type Service struct {
	repository    Repository
	authorization AuthorizationProvider
	printNotifier PrintNotifier
	secretBox     *SecretBox
	apiBasePath   string
	wechatMu      sync.Mutex
	wechatClients map[string]wechatClientEntry
	now           func() time.Time
	newID         func() string
}

// PrintNotifier 是支付自动打印通知（入账后出前台小票）；由打印机服务实现，
// 未注入时不打印。通知内部异步吞错，调用方无需处理打印失败。
type PrintNotifier interface {
	NotifyOrderPaid(ctx context.Context, tenantID, storeID, orderID string)
	NotifyWechatOrderPaid(ctx context.Context, tenantID, outTradeNo string)
}

// SetPrintNotifier 注入自动打印通知（cmd 装配时由打印机服务实现）。
func (s *Service) SetPrintNotifier(notifier PrintNotifier) { s.printNotifier = notifier }

// SetSecretBox 注入支付配置加密器；未注入时无法保存租户的 APIv3 密钥。
func (s *Service) SetSecretBox(box *SecretBox) { s.secretBox = box }

// SetAPIBasePath 注入接口根路径（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION，
// 由 cmd 启动时按 bootstrap.LoadAPIConfig 的结果设置），用于拼接微信支付回调地址。
func (s *Service) SetAPIBasePath(path string) { s.apiBasePath = path }

var _ Port = (*Service)(nil)

// NewService 构造资金服务，注入仓储与授权，并设置默认的当前时间和 ID 生成器。
func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("资金存储库和授权提供方不能为空")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}

// ListDrawers 校验班次读权限后列出当前门店的钱箱，没有数据时返回空列表。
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

// CreateDrawer 校验钱箱创建权限并校验名称后创建钱箱，编码由系统自动分配。
func (s *Service) CreateDrawer(ctx context.Context, actor Actor, storeID string, in CreateDrawerInput) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerCreate); err != nil {
		return nil, err
	}
	in.Name, in.DeviceID, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DeviceID), strings.TrimSpace(in.RequestID)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || utf8.RuneCountInString(in.DeviceID) > 128 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "钱箱字段和 requestId 必须符合限制")
	}
	now := s.now().UTC()
	value := model.CashDrawer{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, Name: in.Name, DeviceID: in.DeviceID, Status: model.CashDrawerActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateDrawer(ctx, &value, actor.UserID, actor.PlatformAdminID, in.RequestID); err != nil {
		return nil, preserveCode(err, "创建钱箱")
	}
	return &value, nil
}

// UpdateDrawer 校验钱箱更新权限后修改钱箱名称和绑定设备。
func (s *Service) UpdateDrawer(ctx context.Context, actor Actor, storeID, drawerID string, in UpdateDrawerInput) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerUpdate); err != nil {
		return nil, err
	}
	in.Name, in.DeviceID, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DeviceID), strings.TrimSpace(in.RequestID)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || utf8.RuneCountInString(in.DeviceID) > 128 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "钱箱字段和 requestId 必须符合限制")
	}
	value, err := s.repository.UpdateDrawer(ctx, actor.TenantID, storeID, drawerID, in.Name, in.DeviceID, actor.UserID, actor.PlatformAdminID, in.RequestID)
	if err != nil {
		return nil, preserveCode(err, "更新钱箱")
	}
	return value, nil
}

// SetDrawerStatus 校验停用权限后将钱箱设置为启用或停用。
func (s *Service) SetDrawerStatus(ctx context.Context, actor Actor, storeID, drawerID string, status uint, requestID string) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 || (status != model.CashDrawerActive && status != model.CashDrawerDisabled) {
		return nil, fail(consts.CodeInvalidRequest, "钱箱状态和 requestId 必须符合限制")
	}
	value, err := s.repository.SetDrawerStatus(ctx, actor.TenantID, storeID, drawerID, actor.UserID, actor.PlatformAdminID, status, requestID)
	if err != nil {
		return nil, preserveCode(err, "更新钱箱状态")
	}
	return value, nil
}

// SetDefaultDrawer 校验更新权限后将指定钱箱设为门店默认钱箱。
func (s *Service) SetDefaultDrawer(ctx context.Context, actor Actor, storeID, drawerID, requestID string) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerUpdate); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "requestId 必须符合限制")
	}
	value, err := s.repository.SetDefaultDrawer(ctx, actor.TenantID, storeID, drawerID, actor.UserID, actor.PlatformAdminID, requestID)
	if err != nil {
		return nil, preserveCode(err, "设置默认钱箱")
	}
	return value, nil
}

// GetCurrentShift 校验班次读权限后返回当前用户在该门店的开放班次；非租户用户返回空。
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

// GetMyCurrentShift 返回当前用户最新的开放班次，不要求已选择门店；平台管理员不查询。
func (s *Service) GetMyCurrentShift(ctx context.Context, actor Actor) (*model.Shift, error) {
	if actor.TenantID == "" || actor.UserID == "" {
		return nil, fail(consts.CodeUnauthenticated)
	}
	if actor.PlatformAdminID != "" {
		return nil, nil
	}
	value, err := s.repository.GetCurrentOpenShiftForUser(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, preserveCode(err, "查询当前班次")
	}
	if value == nil {
		return nil, nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, preserveCode(err, "加载最新授权信息")
	}
	for _, store := range authorization.Stores {
		if store.StoreID == value.StoreID {
			return value, nil
		}
	}
	return nil, nil
}

// OpenShift 校验开班权限并校验钱箱与备用金后开启新班次。
func (s *Service) OpenShift(ctx context.Context, actor Actor, storeID string, in OpenShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftOpen); err != nil {
		return nil, err
	}
	in.DrawerID, in.Note, in.RequestID = strings.TrimSpace(in.DrawerID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if in.DrawerID == "" || utf8.RuneCountInString(in.DrawerID) > 26 || in.OpeningFloatAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "drawerId、openingFloatAmount、备注和 requestId 必须符合限制")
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

// CloseShift 校验交班权限后关闭指定开放班次。
func (s *Service) CloseShift(ctx context.Context, actor Actor, storeID, shiftID string, in CloseShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	shiftID, in.Note, in.RequestID = strings.TrimSpace(shiftID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 || in.ActualCashAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId、actualCashAmount、备注和 requestId 必须符合限制")
	}
	value, err := s.repository.CloseShift(ctx, actor.TenantID, storeID, shiftID, actor.UserID, actor.PlatformAdminID, in.ActualCashAmount, in.Note, in.RequestID, s.now().UTC())
	if err != nil {
		return nil, preserveCode(err, "关闭班次")
	}
	return value, nil
}

// ListHandoverCandidates 校验交班权限后列出可接收该班次的在职同事；平台管理员返回空列表。
func (s *Service) ListHandoverCandidates(ctx context.Context, actor Actor, storeID, shiftID string) ([]model.HandoverCandidate, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	if actor.UserID == "" || actor.PlatformAdminID != "" {
		return []model.HandoverCandidate{}, nil
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId 必须符合限制")
	}
	detail, err := s.repository.GetShift(ctx, actor.TenantID, storeID, shiftID)
	if err != nil {
		return nil, preserveCode(err, "查询班次")
	}
	if detail == nil {
		return nil, fail(consts.CodeNotFound, "未找到班次")
	}
	if detail.Status != model.ShiftStatusOpen {
		return nil, fail(consts.CodeConflict, "班次未处于开启状态")
	}
	users, err := s.authorization.ListActiveUsers(ctx, actor.TenantID)
	if err != nil {
		return nil, preserveCode(err, "列出可接班同事")
	}
	candidates := make([]model.HandoverCandidate, 0)
	for _, user := range users {
		if user.ID == "" || user.ID == actor.UserID {
			continue
		}
		authorization, authErr := s.authorization.GetAuthorization(ctx, actor.TenantID, user.ID)
		if authErr != nil {
			return nil, preserveCode(authErr, "加载接班同事授权信息")
		}
		if !authorizationHasPermission(authorization, PermissionShiftOpen) || !authorizationHasStore(authorization, storeID) {
			continue
		}
		existing, openErr := s.repository.GetCurrentOpenShiftForUser(ctx, actor.TenantID, user.ID)
		if openErr != nil {
			return nil, preserveCode(openErr, "查询接班同事当前班次")
		}
		if existing != nil {
			continue
		}
		candidates = append(candidates, model.HandoverCandidate{ID: user.ID, Username: user.Username, DisplayName: user.DisplayName})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].DisplayName != candidates[j].DisplayName {
			return candidates[i].DisplayName < candidates[j].DisplayName
		}
		if candidates[i].Username != candidates[j].Username {
			return candidates[i].Username < candidates[j].Username
		}
		return candidates[i].ID < candidates[j].ID
	})
	return candidates, nil
}

// HandoverShift 校验交班权限后将班次交接给指定继任者；平台管理员不可执行写入。
func (s *Service) HandoverShift(ctx context.Context, actor Actor, storeID, shiftID string, in HandoverShiftInput) (*model.HandoverShiftResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	if actor.PlatformAdminID != "" || actor.UserID == "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	shiftID, in.SuccessorUserID, in.Note, in.RequestID = strings.TrimSpace(shiftID), strings.TrimSpace(in.SuccessorUserID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 || in.SuccessorUserID == "" || utf8.RuneCountInString(in.SuccessorUserID) > 26 || in.ActualCashAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId、successorUserId、actualCashAmount、备注和 requestId 必须符合限制")
	}
	if in.SuccessorUserID == actor.UserID {
		return nil, fail(consts.CodeInvalidRequest, "不能交班给自己")
	}
	successor, err := s.authorization.FindActiveUser(ctx, actor.TenantID, in.SuccessorUserID)
	if err != nil {
		return nil, preserveCode(err, "查找接班同事")
	}
	if successor == nil {
		return nil, fail(consts.CodeInvalidRequest, "接班同事不可用或没有本门店开班权限")
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, successor.ID)
	if err != nil {
		return nil, preserveCode(err, "加载接班同事授权信息")
	}
	if !authorizationHasPermission(authorization, PermissionShiftOpen) || !authorizationHasStore(authorization, storeID) {
		return nil, fail(consts.CodeInvalidRequest, "接班同事不可用或没有本门店开班权限")
	}
	existing, err := s.repository.GetCurrentOpenShiftForUser(ctx, actor.TenantID, successor.ID)
	if err != nil {
		return nil, preserveCode(err, "查询接班同事当前班次")
	}
	if existing != nil {
		return nil, fail(consts.CodeConflict, "该同事已有未关闭班次")
	}
	detail, err := s.repository.GetShift(ctx, actor.TenantID, storeID, shiftID)
	if err != nil {
		return nil, preserveCode(err, "查询班次")
	}
	if detail == nil {
		return nil, fail(consts.CodeNotFound, "未找到班次")
	}
	if detail.Status != model.ShiftStatusOpen {
		return nil, fail(consts.CodeConflict, "班次未处于开启状态")
	}
	result, err := s.repository.HandoverShift(ctx, HandoverShiftCommand{
		TenantID: actor.TenantID, StoreID: storeID, ShiftID: shiftID,
		ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		SuccessorUserID: successor.ID, NewShiftID: s.newID(),
		Note: in.Note, RequestID: in.RequestID, Actual: in.ActualCashAmount, At: s.now().UTC(),
	})
	if err != nil {
		return nil, preserveCode(err, "交班")
	}
	return result, nil
}

// CreateCashPayment 校验收款权限并校验金额后为订单登记现金支付。
func (s *Service) CreateCashPayment(ctx context.Context, actor Actor, storeID string, in CreateCashPaymentInput) (model.CashPaymentResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashPaymentCreate); err != nil {
		return model.CashPaymentResult{}, err
	}
	in.OrderID, in.ShiftID, in.RequestID = strings.TrimSpace(in.OrderID), strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.RequestID)
	if in.OrderID == "" || utf8.RuneCountInString(in.OrderID) > 26 || in.ShiftID == "" || utf8.RuneCountInString(in.ShiftID) > 26 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 || in.Amount <= 0 || in.ReceivedAmount < in.Amount {
		return model.CashPaymentResult{}, fail(consts.CodeInvalidRequest, "orderId、shiftId、requestId 或现金金额无效")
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
	if !result.Idempotent && s.printNotifier != nil {
		s.printNotifier.NotifyOrderPaid(ctx, actor.TenantID, storeID, in.OrderID)
	}
	return result, nil
}

// ListAuditEvents 校验审计读权限后按条件分页查询资金审计事件。
func (s *Service) ListAuditEvents(ctx context.Context, actor Actor, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionAuditRead); err != nil {
		return model.AuditEventPage{}, err
	}
	in.Action, in.ResourceType, in.ResourceID, in.RequestID = strings.TrimSpace(in.Action), strings.TrimSpace(in.ResourceType), strings.TrimSpace(in.ResourceID), strings.TrimSpace(in.RequestID)
	if utf8.RuneCountInString(in.Action) > 128 || utf8.RuneCountInString(in.ResourceType) > 64 || utf8.RuneCountInString(in.ResourceID) > 64 || utf8.RuneCountInString(in.RequestID) > 128 || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.AuditEventPage{}, fail(consts.CodeInvalidRequest, "审计筛选条件或分页参数无效")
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

// validID 判断 ID 是否非空且不超过 26 个字符。
func validID(value string) bool { return value != "" && utf8.RuneCountInString(value) <= 26 }

// validRequestID 判断请求 ID 是否非空且不超过 128 个字符。
func validRequestID(value string) bool { return value != "" && utf8.RuneCountInString(value) <= 128 }

// hashCanonical 把规范化后的请求编码为 SHA-256，用于幂等比对。
func hashCanonical(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", gerror.WrapCode(consts.CodeInternal, err, "计算哈希规范化请求")
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

// ListShifts 校验班次读权限后按状态分页列出班次。
func (s *Service) ListShifts(ctx context.Context, actor Actor, storeID string, in ListShiftsInput) (model.ShiftPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return model.ShiftPage{}, err
	}
	in.Status = strings.TrimSpace(in.Status)
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if (in.Status != "" && in.Status != model.ShiftStatusOpen && in.Status != model.ShiftStatusClosed) || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ShiftPage{}, fail(consts.CodeInvalidRequest, "班次状态或分页参数无效")
	}
	result, err := s.repository.ListShifts(ctx, actor.TenantID, storeID, in)
	if err != nil {
		return model.ShiftPage{}, preserveCode(err, "查询班次历史")
	}
	if result.Items == nil {
		result.Items = make([]model.Shift, 0)
	}
	return result, nil
}

// GetShift 校验班次读权限后查询班次详情，不存在时返回空。
func (s *Service) GetShift(ctx context.Context, actor Actor, storeID, shiftID string) (*model.ShiftDetail, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return nil, err
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId 必须符合限制")
	}
	value, err := s.repository.GetShift(ctx, actor.TenantID, storeID, shiftID)
	if err != nil {
		return nil, preserveCode(err, "查询班次明细")
	}
	if value == nil {
		return nil, fail(consts.CodeNotFound, "未找到班次")
	}
	if value.Movements == nil {
		value.Movements = make([]model.CashMovement, 0)
	}
	return value, nil
}

// CreateShiftCashMovement 校验现金管理权限后为开放班次登记现金出入记录。
func (s *Service) CreateShiftCashMovement(ctx context.Context, actor Actor, storeID string, in CreateShiftCashMovementInput) (model.CashMovement, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashManage); err != nil {
		return model.CashMovement{}, err
	}
	in.ShiftID, in.MovementType, in.Reason, in.RequestID = strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.MovementType), strings.TrimSpace(in.Reason), strings.TrimSpace(in.RequestID)
	if in.ShiftID == "" || utf8.RuneCountInString(in.ShiftID) > 26 || in.Amount <= 0 || utf8.RuneCountInString(in.Reason) == 0 || utf8.RuneCountInString(in.Reason) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return model.CashMovement{}, fail(consts.CodeInvalidRequest, "shiftId、金额、原因和 requestId 必须符合限制")
	}
	signed := in.Amount
	switch in.MovementType {
	case model.CashMovementCashOut, model.CashMovementCashDrop:
		signed = -in.Amount
	default:
		return model.CashMovement{}, fail(consts.CodeInvalidRequest, "仅支持登记现金支出或缴款")
	}
	now, id := s.now().UTC(), s.newID()
	movement := model.CashMovement{
		ID: id, TenantID: actor.TenantID, StoreID: storeID, ShiftID: in.ShiftID,
		MovementType: in.MovementType, Amount: signed, Reason: in.Reason,
		ActorUserID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		RequestID: in.RequestID, OccurredAt: now,
	}
	saved, err := s.repository.CreateShiftCashMovement(ctx, actor.TenantID, storeID, actor.UserID, actor.PlatformAdminID, movement)
	if err != nil {
		return model.CashMovement{}, preserveCode(err, "登记现金流水")
	}
	return saved, nil
}

// authorize 校验请求门店与当前选择一致，且当前身份具备指定权限；平台管理员直接通过。
func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	return s.authorizeAny(ctx, actor, storeID, permission)
}

// authorizeAny 校验请求门店与当前选择一致，且当前身份至少具备其中一个权限。
func (s *Service) authorizeAny(ctx context.Context, actor Actor, storeID string, permissions ...string) error {
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if actor.TenantID == "" || (!isTenantUser && !isPlatformAdmin) {
		return fail(consts.CodeUnauthenticated)
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return fail(consts.CodeForbidden, "当前选择的门店与请求门店不一致")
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
	for _, granted := range a.Permissions {
		for _, required := range permissions {
			if granted == required {
				permissionOK = true
				break
			}
		}
		if permissionOK {
			break
		}
	}
	if !storeOK || !permissionOK {
		return fail(consts.CodeForbidden)
	}
	return nil
}

// authorizationHasPermission 判断授权结果是否包含指定权限。
func authorizationHasPermission(authorization identity.Authorization, permission string) bool {
	for _, value := range authorization.Permissions {
		if value == permission {
			return true
		}
	}
	return false
}

// authorizationHasStore 判断授权结果是否包含指定门店。
func authorizationHasStore(authorization identity.Authorization, storeID string) bool {
	for _, store := range authorization.Stores {
		if store.StoreID == storeID {
			return true
		}
	}
	return false
}

// preserveCode 包装错误时保留已有业务错误码，其余视为内部错误。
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

// nextDrawerCode 在已占用编码中生成下一个 D01 形式的钱箱编码，超出上限时返回冲突。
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
	return "", fail(consts.CodeConflict, "钱箱编码已用完")
}
