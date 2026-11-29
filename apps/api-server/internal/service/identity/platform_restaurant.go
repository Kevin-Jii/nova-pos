package identity

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	defaultStoreTimezone   = "Asia/Shanghai"
	restaurantCodeMin      = 10_000_000
	restaurantCodeSpan     = 90_000_000
	restaurantCodeAttempts = 8
	maxBoundStoreSuffix    = 99
)

var cashierRolePermissionCodes = []string{
	"catalog.read",
	"dining.read", "dining.session.open", "dining.session.close",
	"order.read", "order.create", "order.modify", "order.confirm",
	"order.return", "order.cancel", "order.complete",
	"shift.read", "shift.open", "shift.close", "cash.manage",
	"payment.cash.create", "payment.read",
}

var storeAdminRolePermissionCodes = append(append([]string{}, cashierRolePermissionCodes...),
	"store.read", "store.update", "store.disable",
	"cash_drawer.create", "cash_drawer.update", "cash_drawer.disable",
	"catalog.write", "catalog.publish",
	"department.read", "department.create", "department.update", "department.disable",
)

type CreateManagedTenantInput struct {
	Name      string
	Store     CreateManagedStoreInput
	RequestID string
}

type UpdateManagedTenantInput struct {
	Name      string
	RequestID string
}

type CreateManagedStoreInput struct {
	Name              string
	BusinessDayCutoff string
	RequestID         string
}

// CreateTenant 校验平台管理员身份后创建租户，并生成餐厅编码。
func (s *PlatformManagementService) CreateTenant(ctx context.Context, platformAdminID string, in CreateManagedTenantInput) (*model.ManagedTenant, error) {
	if err := requirePlatformActor(platformAdminID); err != nil {
		return nil, err
	}
	in.Name, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.RequestID)
	if !validText(in.Name, 1, 128) || !validRequestID(in.RequestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	name, cutoff, err := normalizeStoreNameAndCutoff(in.Store)
	if err != nil {
		return nil, err
	}
	code, err := s.allocateRestaurantCode(ctx)
	if err != nil {
		return nil, err
	}
	store := model.ManagedStore{
		ID:                s.newID(),
		Code:              code,
		Name:              name,
		Timezone:          defaultStoreTimezone,
		BusinessDayCutoff: cutoff,
		Status:            activeStatus,
	}
	tenant := model.ManagedTenant{ID: s.newID(), Code: code, Name: in.Name, Status: activeStatus}
	return s.repository.CreatePlatformTenant(ctx, platformAdminID, in.RequestID, tenant, s.newID(), s.newID(), s.newID(), &store)
}

// UpdateTenant 校验平台管理员身份后更新租户名称等信息。
func (s *PlatformManagementService) UpdateTenant(ctx context.Context, platformAdminID, tenantID string, in UpdateManagedTenantInput) (*model.ManagedTenant, error) {
	if err := requirePlatformActor(platformAdminID); err != nil {
		return nil, err
	}
	if _, err := s.GetTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	in.Name, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.RequestID)
	if !validText(in.Name, 1, 128) || !validRequestID(in.RequestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return s.repository.UpdatePlatformTenant(ctx, platformAdminID, tenantID, in.Name, in.RequestID)
}

// SetTenantStatus 校验平台管理员身份后启用或停用租户。
func (s *PlatformManagementService) SetTenantStatus(ctx context.Context, platformAdminID, tenantID string, status uint, requestID string) (*model.ManagedTenant, error) {
	if err := requirePlatformActor(platformAdminID); err != nil {
		return nil, err
	}
	if _, err := s.GetTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if (status != 1 && status != 2) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return s.repository.SetPlatformTenantStatus(ctx, platformAdminID, tenantID, status, requestID)
}

// ListRestaurantStores 在租户存在的前提下列出该餐厅下的门店。
func (s *PlatformManagementService) ListRestaurantStores(ctx context.Context, tenantID string) ([]model.ManagedStore, error) {
	if _, err := s.GetTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repository.ListPlatformStores(ctx, tenantID)
}

// CreateStore 校验平台管理员身份后在租户下创建门店，并分配门店编码。
func (s *PlatformManagementService) CreateStore(ctx context.Context, platformAdminID, tenantID string, in CreateManagedStoreInput) (*model.ManagedStore, error) {
	if err := requirePlatformActor(platformAdminID); err != nil {
		return nil, err
	}
	tenant, err := s.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	in.RequestID = strings.TrimSpace(in.RequestID)
	if !validRequestID(in.RequestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	name, cutoff, err := normalizeStoreNameAndCutoff(in)
	if err != nil {
		return nil, err
	}
	stores, err := s.repository.ListPlatformStores(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	code, err := nextBoundStoreCode(tenant.Code, stores)
	if err != nil {
		return nil, err
	}
	store := model.ManagedStore{
		ID:                s.newID(),
		Code:              code,
		Name:              name,
		Timezone:          defaultStoreTimezone,
		BusinessDayCutoff: cutoff,
		Status:            activeStatus,
	}
	return s.repository.CreatePlatformStore(ctx, platformAdminID, tenantID, in.RequestID, store)
}

// UpdateStore 校验平台管理员身份后更新门店名称和营业日切时间。
func (s *PlatformManagementService) UpdateStore(ctx context.Context, platformAdminID, tenantID, storeID string, in CreateManagedStoreInput) (*model.ManagedStore, error) {
	if err := requirePlatformActor(platformAdminID); err != nil {
		return nil, err
	}
	if _, err := s.GetTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	if !validManagedID(storeID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	in.RequestID = strings.TrimSpace(in.RequestID)
	if !validRequestID(in.RequestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	existing, err := s.restaurantStore(ctx, tenantID, storeID)
	if err != nil {
		return nil, err
	}
	name, cutoff, err := normalizeStoreNameAndCutoff(in)
	if err != nil {
		return nil, err
	}
	existing.Name = name
	existing.BusinessDayCutoff = cutoff
	return s.repository.UpdatePlatformStore(ctx, platformAdminID, tenantID, storeID, *existing, in.RequestID)
}

// SetStoreStatus 校验平台管理员身份后启用或停用门店。
func (s *PlatformManagementService) SetStoreStatus(ctx context.Context, platformAdminID, tenantID, storeID string, status uint, requestID string) (*model.ManagedStore, error) {
	if err := requirePlatformActor(platformAdminID); err != nil {
		return nil, err
	}
	if _, err := s.GetTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(storeID) || (status != 1 && status != 2) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return s.repository.SetPlatformStoreStatus(ctx, platformAdminID, tenantID, storeID, status, requestID)
}

// restaurantStore 按 ID 从租户门店列表中查找指定门店，找不到时返回未找到。
func (s *PlatformManagementService) restaurantStore(ctx context.Context, tenantID, storeID string) (*model.ManagedStore, error) {
	stores, err := s.repository.ListPlatformStores(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	for _, store := range stores {
		if store.ID == storeID {
			copy := store
			return &copy, nil
		}
	}
	return nil, fail(consts.CodeNotFound)
}

// allocateRestaurantCode 多次尝试生成尚未占用的 8 位餐厅编码。
func (s *PlatformManagementService) allocateRestaurantCode(ctx context.Context) (string, error) {
	generate := s.newRestaurantCode
	if generate == nil {
		generate = generateRestaurantCode
	}
	for i := 0; i < restaurantCodeAttempts; i++ {
		code, err := generate()
		if err != nil {
			return "", err
		}
		if !validRestaurantCode(code) {
			return "", fail(consts.CodeInvalidRequest)
		}
		exists, err := s.repository.TenantCodeExists(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", fail(consts.CodeConflict, "餐厅编码生成冲突，请重试")
}

// requirePlatformActor 校验平台管理员 ID 格式有效，否则视为未认证。
func requirePlatformActor(platformAdminID string) error {
	if !validManagedID(platformAdminID) {
		return fail(consts.CodeUnauthenticated)
	}
	return nil
}

// generateRestaurantCode 生成 8 位数字形式的随机餐厅编码。
func generateRestaurantCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(restaurantCodeSpan))
	if err != nil {
		return "", gerror.Wrap(err, "生成餐厅编码")
	}
	return fmt.Sprintf("%08d", n.Int64()+restaurantCodeMin), nil
}

// validRestaurantCode 判断编码是否为 8 位纯数字。
func validRestaurantCode(code string) bool {
	if len(code) != 8 {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// nextBoundStoreCode 为新门店分配编码：优先使用租户编码，冲突时追加序号。
func nextBoundStoreCode(tenantCode string, stores []model.ManagedStore) (string, error) {
	used := make(map[string]struct{}, len(stores))
	for _, store := range stores {
		used[store.Code] = struct{}{}
	}
	if _, ok := used[tenantCode]; !ok {
		return tenantCode, nil
	}
	for i := 1; i <= maxBoundStoreSuffix; i++ {
		code := fmt.Sprintf("%s%02d", tenantCode, i)
		if _, ok := used[code]; !ok {
			return code, nil
		}
	}
	return "", fail(consts.CodeConflict, "门店编码已用完")
}

// normalizeStoreNameAndCutoff 校验并规范化门店名称和营业日切时间。
func normalizeStoreNameAndCutoff(in CreateManagedStoreInput) (string, string, error) {
	name := strings.TrimSpace(in.Name)
	if !validText(name, 1, 128) {
		return "", "", fail(consts.CodeInvalidRequest)
	}
	cutoff, ok := normalizeBusinessDayCutoff(in.BusinessDayCutoff)
	if !ok {
		return "", "", fail(consts.CodeInvalidRequest, "营业时间无效")
	}
	return name, cutoff, nil
}

// normalizeBusinessDayCutoff 把营业日切时间规范为 HH:MM:SS，空值默认为 04:00:00。
func normalizeBusinessDayCutoff(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "04:00:00", true
	}
	for _, layout := range []string{"15:04:05", "15:04"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.Format("15:04:05"), true
		}
	}
	return "", false
}
