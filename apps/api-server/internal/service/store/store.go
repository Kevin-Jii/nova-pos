package store

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	PermissionStoreRead       = "store.read"
	PermissionStoreUpdate     = "store.update"
	PermissionStoreDisable    = "store.disable"
	defaultStoreTimezone      = "Asia/Shanghai"
	defaultBusinessHoursOpen  = "10:00:00"
	defaultBusinessHoursClose = "22:00:00"
	defaultBusinessDayCutoff  = "04:00:00"
)

type Actor struct {
	TenantID string
	UserID   string
	StoreID  string
}

// UpdateStoreSettingsInput 是更新门店营业与计价规则的入参。
type UpdateStoreSettingsInput struct {
	Name                         string
	Timezone                     string
	BusinessDayCutoff            string
	BusinessHoursStart           string
	BusinessHoursEnd             string
	ServiceChargeRateBasisPoints int
	PackagingFeeAmount           int64
	RoundingMode                 string
	RefundApprovalRequired       bool
	RequestID                    string
}

type AuthorizationProvider interface {
	// GetAuthorization 查询指定用户在租户下的授权结果。
	GetAuthorization(context.Context, string, string) (identity.Authorization, error)
}

type Repository interface {
	// GetStore 按租户和门店 ID 查询门店设置。
	GetStore(context.Context, string, string) (*model.StoreSettings, error)
	// UpdateStore 更新门店名称、时区和营业设置。
	UpdateStore(context.Context, string, string, string, model.StoreSettings, string) (*model.StoreSettings, error)
	// SetStoreStatus 设置门店的启用或停用状态。
	SetStoreStatus(context.Context, string, string, string, uint, string) (*model.StoreSettings, error)
}

type Service struct {
	repository    Repository
	authorization AuthorizationProvider
}

// NewService 构造门店设置服务；仓储或授权提供方为空时返回错误。
func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("门店设置存储库和授权提供方不能为空")
	}
	return &Service{repository: repository, authorization: authorization}, nil
}

// GetStoreSettings 校验读权限后查询门店设置，门店不存在时返回未找到。
func (s *Service) GetStoreSettings(ctx context.Context, actor Actor, storeID string) (*model.StoreSettings, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionStoreRead); err != nil {
		return nil, err
	}
	store, err := s.repository.GetStore(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "查询门店设置")
	}
	if store == nil {
		return nil, fail(consts.CodeNotFound, "未找到门店")
	}
	return store, nil
}

// UpdateStoreSettings 校验写权限后规范化并更新门店名称、时区和营业时间。
func (s *Service) UpdateStoreSettings(ctx context.Context, actor Actor, storeID string, in UpdateStoreSettingsInput) (*model.StoreSettings, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionStoreUpdate); err != nil {
		return nil, err
	}
	name, timezone, cutoff, start, end, roundingMode, requestID, err := normalizeStoreSettings(in)
	if err != nil {
		return nil, err
	}
	updated, err := s.repository.UpdateStore(ctx, actor.TenantID, storeID, actor.UserID, model.StoreSettings{
		Name:                         name,
		Timezone:                     timezone,
		BusinessDayCutoff:            cutoff,
		BusinessHoursStart:           start,
		BusinessHoursEnd:             end,
		ServiceChargeRateBasisPoints: in.ServiceChargeRateBasisPoints,
		PackagingFeeAmount:           in.PackagingFeeAmount,
		RoundingMode:                 roundingMode,
		RefundApprovalRequired:       in.RefundApprovalRequired,
	}, requestID)
	if err != nil {
		return nil, preserveCode(err, "更新门店设置")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到门店")
	}
	return updated, nil
}

// SetStoreStatus 校验停用权限后更新门店启用状态；状态或请求 ID 非法时拒绝。
func (s *Service) SetStoreStatus(ctx context.Context, actor Actor, storeID string, status uint, requestID string) (*model.StoreSettings, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionStoreDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if (status != model.StoreActive && status != model.StoreDisabled) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	updated, err := s.repository.SetStoreStatus(ctx, actor.TenantID, storeID, actor.UserID, status, requestID)
	if err != nil {
		return nil, preserveCode(err, "更新门店状态")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到门店")
	}
	return updated, nil
}

// authorize 校验操作者已登录、已选同一门店，并具备指定权限。
func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return fail(consts.CodeUnauthenticated)
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return fail(consts.CodeForbidden, "必须先选择要维护的门店")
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
		return fail(consts.CodeForbidden)
	}
	return nil
}

// normalizeStoreSettings 校验并规范化门店名称、时区、营业日切换点、营业时段和抹零规则，同时校验请求 ID。
func normalizeStoreSettings(in UpdateStoreSettingsInput) (name, timezone, cutoff, start, end, roundingMode, requestID string, err error) {
	name, requestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.RequestID)
	if !validText(name, 1, 128) || !validRequestID(requestID) {
		return "", "", "", "", "", "", "", fail(consts.CodeInvalidRequest)
	}
	timezone, err = normalizeTimezone(in.Timezone)
	if err != nil {
		return "", "", "", "", "", "", "", err
	}
	cutoff, err = normalizeClock(in.BusinessDayCutoff, defaultBusinessDayCutoff)
	if err != nil {
		return "", "", "", "", "", "", "", fail(consts.CodeInvalidRequest, "营业日切换时间无效")
	}
	start, err = normalizeClock(in.BusinessHoursStart, defaultBusinessHoursOpen)
	if err != nil {
		return "", "", "", "", "", "", "", fail(consts.CodeInvalidRequest, "营业开始时间无效")
	}
	end, err = normalizeClock(in.BusinessHoursEnd, defaultBusinessHoursClose)
	if err != nil {
		return "", "", "", "", "", "", "", fail(consts.CodeInvalidRequest, "营业结束时间无效")
	}
	roundingMode = strings.TrimSpace(in.RoundingMode)
	if roundingMode != model.StoreRoundingModeNone && roundingMode != model.StoreRoundingModeRoundDownToYuan {
		return "", "", "", "", "", "", "", fail(consts.CodeInvalidRequest, "抹零规则无效")
	}
	if in.ServiceChargeRateBasisPoints < 0 || in.ServiceChargeRateBasisPoints > 10000 || in.PackagingFeeAmount < 0 {
		return "", "", "", "", "", "", "", fail(consts.CodeInvalidRequest, "服务费或打包费无效")
	}
	return name, timezone, cutoff, start, end, roundingMode, requestID, nil
}

// normalizeTimezone 校验时区标识，空白时使用默认时区，无法加载时返回参数错误。
func normalizeTimezone(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = defaultStoreTimezone
	}
	if _, err := time.LoadLocation(value); err != nil {
		return "", fail(consts.CodeInvalidRequest, "时区无效")
	}
	return value, nil
}

// normalizeClock 把时间规范化为 HH:MM:SS，空白时使用默认值，格式非法时返回错误。
func normalizeClock(value, fallback string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = fallback
	}
	for _, layout := range []string{"15:04:05", "15:04"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.Format("15:04:05"), nil
		}
	}
	return "", fail(consts.CodeInvalidRequest, "时间格式无效")
}

// validText 判断文本长度（按 rune）是否落在给定区间内。
func validText(value string, min, max int) bool {
	n := utf8.RuneCountInString(value)
	return n >= min && n <= max
}

// validRequestID 判断请求 ID 非空且不超过 128 个字符。
func validRequestID(value string) bool { return value != "" && utf8.RuneCountInString(value) <= 128 }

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
