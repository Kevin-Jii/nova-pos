package identity

import (
	"context"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

type ListManagedTenantsInput struct {
	Keyword        string
	Status         uint
	Page, PageSize int
}

type PlatformManagementRepository interface {
	// ListManagedTenants 按关键字和状态分页查询平台管理的租户列表。
	ListManagedTenants(context.Context, ListManagedTenantsInput) (model.ManagedTenantPage, error)
	// GetManagedTenant 按 ID 查询平台管理的租户，不存在时返回空。
	GetManagedTenant(context.Context, string) (*model.ManagedTenant, error)
	// ListManagedUsers 按条件分页查询租户下的用户。
	ListManagedUsers(context.Context, string, ListManagedUsersInput) (model.ManagedUserPage, error)
	// GetManagedUser 按 ID 查询租户用户详情。
	GetManagedUser(context.Context, string, string) (*model.ManagedUser, error)
	// ListManagedRoles 列出租户下可供分配的角色。
	ListManagedRoles(context.Context, string) ([]model.ManagedRole, error)
	// ListManagedStores 列出租户下可供分配的门店。
	ListManagedStores(context.Context, string) ([]model.ManagedStore, error)
	// GetManagedStore 按租户和门店 ID 查询平台管理的门店，不存在时返回空。
	GetManagedStore(context.Context, string, string) (*model.ManagedStore, error)
	// CreatePlatformManagedUser 由平台管理员在目标租户下创建用户。
	CreatePlatformManagedUser(context.Context, string, string, model.ManagedUser, string, []string, []string, string) (*model.ManagedUser, error)
	// UpdatePlatformManagedUser 由平台管理员更新目标租户用户。
	UpdatePlatformManagedUser(context.Context, string, string, string, string, string, string, string) (*model.ManagedUser, error)
	// SetPlatformManagedUserStatus 由平台管理员启用或停用目标租户用户。
	SetPlatformManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error)
	// ResetPlatformManagedUserPassword 由平台管理员重置目标租户用户密码。
	ResetPlatformManagedUserPassword(context.Context, string, string, string, string, string) error
	// ReplacePlatformManagedUserRoles 由平台管理员替换目标租户用户的角色。
	ReplacePlatformManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error)
	// ReplacePlatformManagedUserStores 由平台管理员替换目标租户用户的门店。
	ReplacePlatformManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error)
	// TenantCodeExists 判断指定餐厅编码是否已被占用。
	TenantCodeExists(context.Context, string) (bool, error)
	// CreatePlatformTenant 创建平台租户及其默认配置。
	CreatePlatformTenant(context.Context, string, string, model.ManagedTenant, string, string, string, *model.ManagedStore) (*model.ManagedTenant, error)
	// UpdatePlatformTenant 更新平台租户信息。
	UpdatePlatformTenant(context.Context, string, string, string, string) (*model.ManagedTenant, error)
	// SetPlatformTenantStatus 启用或停用平台租户。
	SetPlatformTenantStatus(context.Context, string, string, uint, string) (*model.ManagedTenant, error)
	// ListPlatformStores 列出指定租户下的门店。
	ListPlatformStores(context.Context, string) ([]model.ManagedStore, error)
	// CreatePlatformStore 在指定租户下创建门店。
	CreatePlatformStore(context.Context, string, string, string, model.ManagedStore) (*model.ManagedStore, error)
	// UpdatePlatformStore 更新平台门店信息。
	UpdatePlatformStore(context.Context, string, string, string, model.ManagedStore, string) (*model.ManagedStore, error)
	// SetPlatformStoreStatus 启用或停用平台门店。
	SetPlatformStoreStatus(context.Context, string, string, string, uint, string) (*model.ManagedStore, error)
}

type PlatformManagementService struct {
	repository        PlatformManagementRepository
	newID             func() string
	newRestaurantCode func() (string, error)
}

// NewPlatformManagementService 构造平台管理服务，并设置默认的 ID 与餐厅编码生成器。
func NewPlatformManagementService(repository PlatformManagementRepository) (*PlatformManagementService, error) {
	if repository == nil {
		return nil, gerror.New("平台管理存储库不能为空")
	}
	return &PlatformManagementService{repository: repository, newID: func() string { return ulid.Make().String() }, newRestaurantCode: generateRestaurantCode}, nil
}

// ListTenants 校验查询条件后分页列出平台管理的租户。
func (s *PlatformManagementService) ListTenants(ctx context.Context, in ListManagedTenantsInput) (model.ManagedTenantPage, error) {
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 || (in.Status != 0 && in.Status != 1 && in.Status != 2) {
		return model.ManagedTenantPage{}, fail(consts.CodeInvalidRequest)
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ManagedTenantPage{}, fail(consts.CodeInvalidRequest)
	}
	return s.repository.ListManagedTenants(ctx, in)
}

// GetTenant 按 ID 查询平台管理的租户，不存在时返回未找到。
func (s *PlatformManagementService) GetTenant(ctx context.Context, tenantID string) (*model.ManagedTenant, error) {
	if !validManagedID(tenantID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	tenant, err := s.repository.GetManagedTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return tenant, nil
}

// ResolveActiveTenant 查询目标租户并确认其已启用，否则拒绝后续操作。
func (s *PlatformManagementService) ResolveActiveTenant(ctx context.Context, tenantID string) (*model.ManagedTenant, error) {
	tenant, err := s.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if tenant.Status != activeStatus {
		return nil, fail(consts.CodeForbidden, "目标租户未启用")
	}
	return tenant, nil
}

// ListUsers 在目标租户启用的前提下，按条件分页列出该租户用户。
func (s *PlatformManagementService) ListUsers(ctx context.Context, tenantID string, in ListManagedUsersInput) (model.ManagedUserPage, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return model.ManagedUserPage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 || (in.Status != 0 && in.Status != 1 && in.Status != 2) {
		return model.ManagedUserPage{}, fail(consts.CodeInvalidRequest)
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ManagedUserPage{}, fail(consts.CodeInvalidRequest)
	}
	return s.repository.ListManagedUsers(ctx, tenantID, in)
}

// GetUser 在目标租户启用的前提下查询指定用户，不存在时返回未找到。
func (s *PlatformManagementService) GetUser(ctx context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	if !validManagedID(userID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	user, err := s.repository.GetManagedUser(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return user, nil
}

// CreateUser 校验平台写入权限后在目标租户下创建用户。
func (s *PlatformManagementService) CreateUser(ctx context.Context, platformAdminID, tenantID string, in CreateManagedUserInput) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	in.Username, in.DisplayName, in.Phone, in.RequestID = strings.TrimSpace(in.Username), strings.TrimSpace(in.DisplayName), strings.TrimSpace(in.Phone), strings.TrimSpace(in.RequestID)
	departmentID, err := normalizeUserDepartmentID(in.DepartmentID)
	if err != nil {
		return nil, err
	}
	if !validUsername(in.Username) || !validText(in.DisplayName, 1, 128) || !validText(in.Phone, 0, 32) || !validRequestID(in.RequestID) || !validIDList(in.RoleIDs) || !validIDList(in.StoreIDs) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, fail(consts.CodeInvalidRequest)
	}
	user := model.ManagedUser{ID: s.newID(), Username: in.Username, DisplayName: in.DisplayName, Phone: in.Phone, Status: activeStatus, DepartmentID: departmentID, Roles: []model.ManagedRole{}, Stores: []model.ManagedStore{}}
	return s.repository.CreatePlatformManagedUser(ctx, tenantID, platformAdminID, user, hash, dedupe(in.RoleIDs), dedupe(in.StoreIDs), in.RequestID)
}

// UpdateUser 校验平台写入权限后更新目标租户用户的显示名和手机号等信息。
func (s *PlatformManagementService) UpdateUser(ctx context.Context, platformAdminID, tenantID, userID string, in UpdateManagedUserInput) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	in.DisplayName, in.Phone, in.RequestID = strings.TrimSpace(in.DisplayName), strings.TrimSpace(in.Phone), strings.TrimSpace(in.RequestID)
	departmentID, err := normalizeUserDepartmentID(in.DepartmentID)
	if err != nil {
		return nil, err
	}
	if !validManagedID(userID) || !validText(in.DisplayName, 1, 128) || !validText(in.Phone, 0, 32) || !validRequestID(in.RequestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return s.repository.UpdatePlatformManagedUser(ctx, tenantID, platformAdminID, userID, in.DisplayName, in.Phone, departmentID, in.RequestID)
}

// SetUserStatus 校验平台写入权限后启用或停用目标租户用户。
func (s *PlatformManagementService) SetUserStatus(ctx context.Context, platformAdminID, tenantID, userID string, status uint, requestID string) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || (status != 1 && status != 2) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return s.repository.SetPlatformManagedUserStatus(ctx, tenantID, platformAdminID, userID, status, requestID)
}

// ResetUserPassword 校验平台写入权限后重置目标租户用户的密码。
func (s *PlatformManagementService) ResetUserPassword(ctx context.Context, platformAdminID, tenantID, userID, password, requestID string) error {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || !validRequestID(requestID) {
		return fail(consts.CodeInvalidRequest)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return fail(consts.CodeInvalidRequest)
	}
	return s.repository.ResetPlatformManagedUserPassword(ctx, tenantID, platformAdminID, userID, hash, requestID)
}

// ReplaceUserRoles 校验平台写入权限后替换目标租户用户的角色列表。
func (s *PlatformManagementService) ReplaceUserRoles(ctx context.Context, platformAdminID, tenantID, userID string, roleIDs []string, requestID string) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || !validIDList(roleIDs) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return s.repository.ReplacePlatformManagedUserRoles(ctx, tenantID, platformAdminID, userID, dedupe(roleIDs), requestID)
}

// ReplaceUserStores 校验平台写入权限后替换目标租户用户的可访问门店。
func (s *PlatformManagementService) ReplaceUserStores(ctx context.Context, platformAdminID, tenantID, userID string, storeIDs []string, requestID string) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || !validIDList(storeIDs) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return s.repository.ReplacePlatformManagedUserStores(ctx, tenantID, platformAdminID, userID, dedupe(storeIDs), requestID)
}

// validatePlatformWrite 校验平台管理员 ID 有效，并确认目标租户已启用。
func (s *PlatformManagementService) validatePlatformWrite(ctx context.Context, platformAdminID, tenantID string) error {
	if !validManagedID(platformAdminID) {
		return fail(consts.CodeUnauthenticated)
	}
	_, err := s.ResolveActiveTenant(ctx, tenantID)
	return err
}

// ListRoles 在目标租户启用的前提下列出该租户角色。
func (s *PlatformManagementService) ListRoles(ctx context.Context, tenantID string) ([]model.ManagedRole, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repository.ListManagedRoles(ctx, tenantID)
}

// ListStores 在目标租户启用的前提下列出该租户门店。
func (s *PlatformManagementService) ListStores(ctx context.Context, tenantID string) ([]model.ManagedStore, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repository.ListManagedStores(ctx, tenantID)
}

// ResolveActiveStore 只按已验证的目标租户查询门店，避免客户端提供的 storeId 跨租户逃逸。
func (s *PlatformManagementService) ResolveActiveStore(ctx context.Context, tenantID, storeID string) (*model.ManagedStore, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	if !validManagedID(storeID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	store, err := s.repository.GetManagedStore(ctx, tenantID, storeID)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if store.Status != activeStatus {
		return nil, fail(consts.CodeForbidden, "目标门店未启用")
	}
	return store, nil
}
