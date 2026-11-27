package identity

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	PermissionUserRead          = "user.read"
	PermissionUserCreate        = "user.create"
	PermissionUserUpdate        = "user.update"
	PermissionUserDisable       = "user.disable"
	PermissionUserPasswordReset = "user.password.reset"
	PermissionUserRoleAssign    = "user.role.assign"
	PermissionUserStoreAssign   = "user.store.assign"
)

var managedUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

type ManagementActor struct {
	TenantID string
	UserID   string
	Platform bool
}

type ListManagedUsersInput struct {
	Keyword        string
	Status         uint
	Page, PageSize int
}

type CreateManagedUserInput struct {
	Username, DisplayName, Phone, Password string
	RoleIDs, StoreIDs                      []string
	DepartmentID                           string
	RequestID                              string
}

type UpdateManagedUserInput struct{ DisplayName, Phone, DepartmentID, RequestID string }

type ManagementRepository interface {
	ListManagedUsers(context.Context, string, ListManagedUsersInput) (model.ManagedUserPage, error)
	GetManagedUser(context.Context, string, string) (*model.ManagedUser, error)
	CreateManagedUser(context.Context, string, string, model.ManagedUser, string, []string, []string, string) (*model.ManagedUser, error)
	UpdateManagedUser(context.Context, string, string, string, string, string, string, string) (*model.ManagedUser, error)
	SetManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error)
	ResetManagedUserPassword(context.Context, string, string, string, string, string) error
	ReplaceManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error)
	ReplaceManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error)
	ListManagedRoles(context.Context, string) ([]model.ManagedRole, error)
	ListManagedStores(context.Context, string) ([]model.ManagedStore, error)
}

type ManagementAuthorizationProvider interface {
	GetAuthorization(context.Context, string, string) (Authorization, error)
}

type UserManagementService struct {
	repository    ManagementRepository
	authorization ManagementAuthorizationProvider
	newID         func() string
}

func NewUserManagementService(repository ManagementRepository, authorization ManagementAuthorizationProvider) (*UserManagementService, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("用户管理存储库和授权服务不能为空")
	}
	return &UserManagementService{repository: repository, authorization: authorization, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *UserManagementService) ListUsers(ctx context.Context, actor ManagementActor, in ListManagedUsersInput) (model.ManagedUserPage, error) {
	if err := s.authorize(ctx, actor, PermissionUserRead); err != nil {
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
	return s.repository.ListManagedUsers(ctx, actor.TenantID, in)
}

func (s *UserManagementService) GetUser(ctx context.Context, actor ManagementActor, userID string) (*model.ManagedUser, error) {
	if err := s.authorize(ctx, actor, PermissionUserRead); err != nil {
		return nil, err
	}
	if !validManagedID(userID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.requireUser(ctx, actor.TenantID, userID)
}

func (s *UserManagementService) CreateUser(ctx context.Context, actor ManagementActor, in CreateManagedUserInput) (*model.ManagedUser, error) {
	requiredPermissions := []string{PermissionUserCreate}
	if len(in.RoleIDs) > 0 {
		requiredPermissions = append(requiredPermissions, PermissionUserRoleAssign)
	}
	if len(in.StoreIDs) > 0 {
		requiredPermissions = append(requiredPermissions, PermissionUserStoreAssign)
	}
	if err := s.authorize(ctx, actor, requiredPermissions...); err != nil {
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
	value := model.ManagedUser{ID: s.newID(), Username: in.Username, DisplayName: in.DisplayName, Phone: in.Phone, Status: activeStatus, DepartmentID: departmentID, Roles: []model.ManagedRole{}, Stores: []model.ManagedStore{}}
	return s.repository.CreateManagedUser(ctx, actor.TenantID, actor.UserID, value, hash, dedupe(in.RoleIDs), dedupe(in.StoreIDs), in.RequestID)
}

func (s *UserManagementService) UpdateUser(ctx context.Context, actor ManagementActor, userID string, in UpdateManagedUserInput) (*model.ManagedUser, error) {
	if err := s.authorize(ctx, actor, PermissionUserUpdate); err != nil {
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
	return s.repository.UpdateManagedUser(ctx, actor.TenantID, actor.UserID, userID, in.DisplayName, in.Phone, departmentID, in.RequestID)
}

func (s *UserManagementService) SetStatus(ctx context.Context, actor ManagementActor, userID string, status uint, requestID string) (*model.ManagedUser, error) {
	if err := s.authorize(ctx, actor, PermissionUserDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(userID) || (status != 1 && status != 2) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if actor.UserID == userID && status == 2 {
		return nil, gerror.NewCode(consts.CodeConflict, "不能禁用当前用户")
	}
	return s.repository.SetManagedUserStatus(ctx, actor.TenantID, actor.UserID, userID, status, requestID)
}

func (s *UserManagementService) ResetPassword(ctx context.Context, actor ManagementActor, userID, password, requestID string) error {
	if err := s.authorize(ctx, actor, PermissionUserPasswordReset); err != nil {
		return err
	}
	if !validManagedID(userID) || !validRequestID(strings.TrimSpace(requestID)) {
		return gerror.NewCode(consts.CodeInvalidRequest)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ResetManagedUserPassword(ctx, actor.TenantID, actor.UserID, userID, hash, strings.TrimSpace(requestID))
}

func (s *UserManagementService) ReplaceRoles(ctx context.Context, actor ManagementActor, userID string, roleIDs []string, requestID string) (*model.ManagedUser, error) {
	if err := s.authorize(ctx, actor, PermissionUserRoleAssign); err != nil {
		return nil, err
	}
	if !validManagedID(userID) || !validIDList(roleIDs) || !validRequestID(strings.TrimSpace(requestID)) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ReplaceManagedUserRoles(ctx, actor.TenantID, actor.UserID, userID, dedupe(roleIDs), strings.TrimSpace(requestID))
}

func (s *UserManagementService) ReplaceStores(ctx context.Context, actor ManagementActor, userID string, storeIDs []string, requestID string) (*model.ManagedUser, error) {
	if err := s.authorize(ctx, actor, PermissionUserStoreAssign); err != nil {
		return nil, err
	}
	if !validManagedID(userID) || !validIDList(storeIDs) || !validRequestID(strings.TrimSpace(requestID)) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ReplaceManagedUserStores(ctx, actor.TenantID, actor.UserID, userID, dedupe(storeIDs), strings.TrimSpace(requestID))
}

func (s *UserManagementService) ListRoles(ctx context.Context, actor ManagementActor) ([]model.ManagedRole, error) {
	if err := s.authorize(ctx, actor, PermissionUserRead); err != nil {
		return nil, err
	}
	return s.repository.ListManagedRoles(ctx, actor.TenantID)
}
func (s *UserManagementService) ListStores(ctx context.Context, actor ManagementActor) ([]model.ManagedStore, error) {
	if err := s.authorize(ctx, actor, PermissionUserRead); err != nil {
		return nil, err
	}
	return s.repository.ListManagedStores(ctx, actor.TenantID)
}

func (s *UserManagementService) authorize(ctx context.Context, actor ManagementActor, permissions ...string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return gerror.Wrap(err, "加载用户管理授权")
	}
	if authorization.DataScope != DataScopeTenant {
		return gerror.NewCode(consts.CodeForbidden)
	}
	granted := make(map[string]struct{}, len(authorization.Permissions))
	for _, current := range authorization.Permissions {
		granted[current] = struct{}{}
	}
	for _, permission := range permissions {
		if _, ok := granted[permission]; !ok {
			return gerror.NewCode(consts.CodeForbidden)
		}
	}
	return nil
}
func (s *UserManagementService) requireUser(ctx context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	user, err := s.repository.GetManagedUser(ctx, tenantID, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return user, nil
}
func validUsername(v string) bool {
	return validText(v, 1, 64) && managedUsernamePattern.MatchString(v)
}
func validText(v string, min, max int) bool {
	n := utf8.RuneCountInString(v)
	return n >= min && n <= max
}
func validManagedID(v string) bool { return len(strings.TrimSpace(v)) == 26 }
func validRequestID(v string) bool { return validText(strings.TrimSpace(v), 1, 64) }
func validIDList(values []string) bool {
	if len(values) > 100 {
		return false
	}
	for _, v := range values {
		if !validManagedID(v) {
			return false
		}
	}
	return true
}
func dedupe(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
