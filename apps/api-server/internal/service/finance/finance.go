package finance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"api-server/internal/service/notify"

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
	Action, ResourceType, ResourceID, RequestID, ActorUserID string
	Page, PageSize                                            int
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
	events        *notify.Hub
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

// SetEventHub 注入事件中心（cmd 装配），收款入账时推送给收银台刷新楼面。
func (s *Service) SetEventHub(hub *notify.Hub) { s.events = hub }

// publishEvent 发布门店事件，未注入事件中心时静默跳过。storeID 为空时广播该租户。
func (s *Service) publishEvent(eventType, tenantID, storeID, orderID string) {
	if s.events != nil {
		s.events.Publish(notify.Event{Type: eventType, TenantID: tenantID, StoreID: storeID, OrderID: orderID})
	}
}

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

// ListAuditEvents 校验审计读权限后按条件分页查询资金审计事件。
func (s *Service) ListAuditEvents(ctx context.Context, actor Actor, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionAuditRead); err != nil {
		return model.AuditEventPage{}, err
	}
	in.Action, in.ResourceType, in.ResourceID, in.RequestID = strings.TrimSpace(in.Action), strings.TrimSpace(in.ResourceType), strings.TrimSpace(in.ResourceID), strings.TrimSpace(in.RequestID)
	in.ActorUserID = strings.TrimSpace(in.ActorUserID)
	if utf8.RuneCountInString(in.Action) > 128 || utf8.RuneCountInString(in.ResourceType) > 64 || utf8.RuneCountInString(in.ResourceID) > 64 || utf8.RuneCountInString(in.RequestID) > 128 || utf8.RuneCountInString(in.ActorUserID) > 26 || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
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
