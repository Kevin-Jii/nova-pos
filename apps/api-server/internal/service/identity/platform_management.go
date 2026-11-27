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
	ListManagedTenants(context.Context, ListManagedTenantsInput) (model.ManagedTenantPage, error)
	GetManagedTenant(context.Context, string) (*model.ManagedTenant, error)
	ListManagedUsers(context.Context, string, ListManagedUsersInput) (model.ManagedUserPage, error)
	GetManagedUser(context.Context, string, string) (*model.ManagedUser, error)
	ListManagedRoles(context.Context, string) ([]model.ManagedRole, error)
	ListManagedStores(context.Context, string) ([]model.ManagedStore, error)
	GetManagedStore(context.Context, string, string) (*model.ManagedStore, error)
	CreatePlatformManagedUser(context.Context, string, string, model.ManagedUser, string, []string, []string, string) (*model.ManagedUser, error)
	UpdatePlatformManagedUser(context.Context, string, string, string, string, string, string, string) (*model.ManagedUser, error)
	SetPlatformManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error)
	ResetPlatformManagedUserPassword(context.Context, string, string, string, string, string) error
	ReplacePlatformManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error)
	ReplacePlatformManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error)
	TenantCodeExists(context.Context, string) (bool, error)
	CreatePlatformTenant(context.Context, string, string, model.ManagedTenant, string, string, string, *model.ManagedStore) (*model.ManagedTenant, error)
	UpdatePlatformTenant(context.Context, string, string, string, string) (*model.ManagedTenant, error)
	SetPlatformTenantStatus(context.Context, string, string, uint, string) (*model.ManagedTenant, error)
	ListPlatformStores(context.Context, string) ([]model.ManagedStore, error)
	CreatePlatformStore(context.Context, string, string, string, model.ManagedStore) (*model.ManagedStore, error)
	UpdatePlatformStore(context.Context, string, string, string, model.ManagedStore, string) (*model.ManagedStore, error)
	SetPlatformStoreStatus(context.Context, string, string, string, uint, string) (*model.ManagedStore, error)
}

type PlatformManagementService struct {
	repository        PlatformManagementRepository
	newID             func() string
	newRestaurantCode func() (string, error)
}

func NewPlatformManagementService(repository PlatformManagementRepository) (*PlatformManagementService, error) {
	if repository == nil {
		return nil, gerror.New("平台管理存储库不能为空")
	}
	return &PlatformManagementService{repository: repository, newID: func() string { return ulid.Make().String() }, newRestaurantCode: generateRestaurantCode}, nil
}

func (s *PlatformManagementService) ListTenants(ctx context.Context, in ListManagedTenantsInput) (model.ManagedTenantPage, error) {
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 || (in.Status != 0 && in.Status != 1 && in.Status != 2) {
		return model.ManagedTenantPage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ManagedTenantPage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ListManagedTenants(ctx, in)
}

func (s *PlatformManagementService) GetTenant(ctx context.Context, tenantID string) (*model.ManagedTenant, error) {
	if !validManagedID(tenantID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	tenant, err := s.repository.GetManagedTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return tenant, nil
}

func (s *PlatformManagementService) ResolveActiveTenant(ctx context.Context, tenantID string) (*model.ManagedTenant, error) {
	tenant, err := s.GetTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if tenant.Status != activeStatus {
		return nil, gerror.NewCode(consts.CodeForbidden, "目标租户未启用")
	}
	return tenant, nil
}

func (s *PlatformManagementService) ListUsers(ctx context.Context, tenantID string, in ListManagedUsersInput) (model.ManagedUserPage, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return model.ManagedUserPage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 || (in.Status != 0 && in.Status != 1 && in.Status != 2) {
		return model.ManagedUserPage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ManagedUserPage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ListManagedUsers(ctx, tenantID, in)
}

func (s *PlatformManagementService) GetUser(ctx context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	if !validManagedID(userID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	user, err := s.repository.GetManagedUser(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return user, nil
}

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
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	user := model.ManagedUser{ID: s.newID(), Username: in.Username, DisplayName: in.DisplayName, Phone: in.Phone, Status: activeStatus, DepartmentID: departmentID, Roles: []model.ManagedRole{}, Stores: []model.ManagedStore{}}
	return s.repository.CreatePlatformManagedUser(ctx, tenantID, platformAdminID, user, hash, dedupe(in.RoleIDs), dedupe(in.StoreIDs), in.RequestID)
}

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
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.UpdatePlatformManagedUser(ctx, tenantID, platformAdminID, userID, in.DisplayName, in.Phone, departmentID, in.RequestID)
}

func (s *PlatformManagementService) SetUserStatus(ctx context.Context, platformAdminID, tenantID, userID string, status uint, requestID string) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || (status != 1 && status != 2) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.SetPlatformManagedUserStatus(ctx, tenantID, platformAdminID, userID, status, requestID)
}

func (s *PlatformManagementService) ResetUserPassword(ctx context.Context, platformAdminID, tenantID, userID, password, requestID string) error {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || !validRequestID(requestID) {
		return gerror.NewCode(consts.CodeInvalidRequest)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ResetPlatformManagedUserPassword(ctx, tenantID, platformAdminID, userID, hash, requestID)
}

func (s *PlatformManagementService) ReplaceUserRoles(ctx context.Context, platformAdminID, tenantID, userID string, roleIDs []string, requestID string) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || !validIDList(roleIDs) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ReplacePlatformManagedUserRoles(ctx, tenantID, platformAdminID, userID, dedupe(roleIDs), requestID)
}

func (s *PlatformManagementService) ReplaceUserStores(ctx context.Context, platformAdminID, tenantID, userID string, storeIDs []string, requestID string) (*model.ManagedUser, error) {
	if err := s.validatePlatformWrite(ctx, platformAdminID, tenantID); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || !validIDList(storeIDs) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ReplacePlatformManagedUserStores(ctx, tenantID, platformAdminID, userID, dedupe(storeIDs), requestID)
}

func (s *PlatformManagementService) validatePlatformWrite(ctx context.Context, platformAdminID, tenantID string) error {
	if !validManagedID(platformAdminID) {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	_, err := s.ResolveActiveTenant(ctx, tenantID)
	return err
}

func (s *PlatformManagementService) ListRoles(ctx context.Context, tenantID string) ([]model.ManagedRole, error) {
	if _, err := s.ResolveActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	return s.repository.ListManagedRoles(ctx, tenantID)
}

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
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	store, err := s.repository.GetManagedStore(ctx, tenantID, storeID)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	if store.Status != activeStatus {
		return nil, gerror.NewCode(consts.CodeForbidden, "目标门店未启用")
	}
	return store, nil
}
