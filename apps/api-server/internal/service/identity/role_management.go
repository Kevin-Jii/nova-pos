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
	PermissionRoleRead             = "role.read"
	PermissionRoleCreate           = "role.create"
	PermissionRoleUpdate           = "role.update"
	PermissionRoleDisable          = "role.disable"
	PermissionRolePermissionAssign = "role.permission.assign"
	PermissionRoleMemberAssign     = "role.member.assign"

	builtInSuperAdminCode = "super_admin"
	builtInStoreAdminCode = "store_admin"
	builtInCashierCode    = "cashier"
)

var (
	managedRoleCodePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	reservedRoleCodes      = map[string]struct{}{
		builtInSuperAdminCode: {},
		builtInStoreAdminCode: {},
		builtInCashierCode:    {},
	}
)

type ListManagedRolesInput struct {
	Keyword        string
	Status         uint
	Page, PageSize int
}

type ListRoleMembersInput struct {
	Keyword        string
	Page, PageSize int
}

type CreateManagedRoleInput struct {
	Code, Name, DataScope string
	PermissionIDs         []string
	MenuIDs               []string
	AutoMenus             bool
	RequestID             string
}

type UpdateManagedRoleInput struct {
	Name, DataScope, RequestID string
}

type ReplaceRoleGrantsInput struct {
	PermissionIDs []string
	MenuIDs       []string
	AutoMenus     bool
	RequestID     string
}

type RoleManagementRepository interface {
	ListManagedRoleDetails(context.Context, string, ListManagedRolesInput) (model.ManagedRolePage, error)
	GetManagedRole(context.Context, string, string) (*model.ManagedRoleDetail, error)
	CreateManagedRole(context.Context, ManagementActor, model.ManagedRole, []string, []string, bool, string) (*model.ManagedRoleDetail, error)
	UpdateManagedRole(context.Context, ManagementActor, string, string, string, string) (*model.ManagedRoleDetail, error)
	SetManagedRoleStatus(context.Context, ManagementActor, string, uint, string) (*model.ManagedRoleDetail, error)
	ReplaceManagedRoleGrants(context.Context, ManagementActor, string, []string, []string, bool, string) (*model.ManagedRoleDetail, error)
	ListManagedRoleMembers(context.Context, string, string, ListRoleMembersInput) (model.ManagedRoleMemberPage, error)
	ListManagedRoleMemberCandidates(context.Context, string, string, ListRoleMembersInput) (model.ManagedRoleMemberPage, error)
	AddManagedRoleMember(context.Context, ManagementActor, string, string, string) (*model.ManagedRoleDetail, error)
	RemoveManagedRoleMember(context.Context, ManagementActor, string, string, string) (*model.ManagedRoleDetail, error)
	GetPermissionTree(context.Context) (model.PermissionTree, error)
}

type RoleManagementService struct {
	repository    RoleManagementRepository
	authorization ManagementAuthorizationProvider
	newID         func() string
}

func NewRoleManagementService(repository RoleManagementRepository, authorization ManagementAuthorizationProvider) (*RoleManagementService, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("角色管理存储库和授权服务不能为空")
	}
	return &RoleManagementService{repository: repository, authorization: authorization, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *RoleManagementService) ListRoles(ctx context.Context, actor ManagementActor, in ListManagedRolesInput) (model.ManagedRolePage, error) {
	if _, err := s.authorize(ctx, actor, PermissionRoleRead); err != nil {
		return model.ManagedRolePage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 || (in.Status != 0 && in.Status != 1 && in.Status != 2) {
		return model.ManagedRolePage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ManagedRolePage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return s.repository.ListManagedRoleDetails(ctx, actor.TenantID, in)
}

func (s *RoleManagementService) GetRole(ctx context.Context, actor ManagementActor, roleID string) (*model.ManagedRoleDetail, error) {
	if _, err := s.authorize(ctx, actor, PermissionRoleRead); err != nil {
		return nil, err
	}
	return s.loadRole(ctx, actor.TenantID, roleID)
}

func (s *RoleManagementService) CreateRole(ctx context.Context, actor ManagementActor, in CreateManagedRoleInput) (*model.ManagedRoleDetail, error) {
	required := []string{PermissionRoleCreate}
	if len(in.PermissionIDs) > 0 || len(in.MenuIDs) > 0 {
		required = append(required, PermissionRolePermissionAssign)
	}
	auth, err := s.authorize(ctx, actor, required...)
	if err != nil {
		return nil, err
	}
	in.Code, in.Name, in.DataScope, in.RequestID = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name), strings.TrimSpace(in.DataScope), strings.TrimSpace(in.RequestID)
	if !validRoleCode(in.Code) || !validText(in.Name, 1, 128) || !validDataScope(in.DataScope) || !validRequestID(in.RequestID) || !validGrantIDList(in.PermissionIDs) || !validGrantIDList(in.MenuIDs) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if err := s.assertAssignableScope(auth, in.DataScope); err != nil {
		return nil, err
	}
	if err := s.assertAssignableGrants(ctx, auth, in.PermissionIDs, in.MenuIDs, nil, nil); err != nil {
		return nil, err
	}
	value := model.ManagedRole{ID: s.newID(), Code: in.Code, Name: in.Name, DataScope: in.DataScope, Status: activeStatus}
	return s.repository.CreateManagedRole(ctx, actor, value, dedupe(in.PermissionIDs), dedupe(in.MenuIDs), in.AutoMenus, in.RequestID)
}

func (s *RoleManagementService) UpdateRole(ctx context.Context, actor ManagementActor, roleID string, in UpdateManagedRoleInput) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleUpdate)
	if err != nil {
		return nil, err
	}
	in.Name, in.DataScope, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DataScope), strings.TrimSpace(in.RequestID)
	if !validManagedID(roleID) || !validText(in.Name, 1, 128) || !validDataScope(in.DataScope) || !validRequestID(in.RequestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	role, err := s.loadRole(ctx, actor.TenantID, roleID)
	if err != nil {
		return nil, err
	}
	if err := s.assertRoleMutationsAllowed(auth, role, mutationUpdate); err != nil {
		return nil, err
	}
	if err := s.assertAssignableScope(auth, in.DataScope); err != nil {
		return nil, err
	}
	if isBuiltInSuperAdmin(role.Code, role.BuiltIn) && in.DataScope != DataScopeTenant {
		return nil, gerror.NewCode(consts.CodeForbidden)
	}
	if isBuiltInStoreAdmin(role.Code, role.BuiltIn) && in.DataScope != DataScopeAssignedStores {
		return nil, gerror.NewCode(consts.CodeForbidden)
	}
	return s.repository.UpdateManagedRole(ctx, actor, roleID, in.Name, in.DataScope, in.RequestID)
}

func (s *RoleManagementService) SetStatus(ctx context.Context, actor ManagementActor, roleID string, status uint, requestID string) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleDisable)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(roleID) || (status != 1 && status != 2) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	role, err := s.loadRole(ctx, actor.TenantID, roleID)
	if err != nil {
		return nil, err
	}
	if err := s.assertRoleMutationsAllowed(auth, role, mutationDisable); err != nil {
		return nil, err
	}
	return s.repository.SetManagedRoleStatus(ctx, actor, roleID, status, requestID)
}

func (s *RoleManagementService) ReplaceGrants(ctx context.Context, actor ManagementActor, roleID string, in ReplaceRoleGrantsInput) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRolePermissionAssign)
	if err != nil {
		return nil, err
	}
	in.RequestID = strings.TrimSpace(in.RequestID)
	if !validManagedID(roleID) || !validGrantIDList(in.PermissionIDs) || !validGrantIDList(in.MenuIDs) || !validRequestID(in.RequestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	role, err := s.loadRole(ctx, actor.TenantID, roleID)
	if err != nil {
		return nil, err
	}
	if err := s.assertRoleMutationsAllowed(auth, role, mutationGrants); err != nil {
		return nil, err
	}
	permissionIDs, menuIDs := dedupe(in.PermissionIDs), dedupe(in.MenuIDs)
	if err := s.assertAssignableGrants(ctx, auth, permissionIDs, menuIDs, permissionIDsOf(role), menuIDsOf(role)); err != nil {
		return nil, err
	}
	if auth.DataScope != DataScopeTenant {
		permissionIDs = mergeAssignableIDs(permissionIDsOf(role), permissionIDs, s.mustAllowedPermissionIDs(ctx, auth))
		menuIDs = mergeAssignableIDs(menuIDsOf(role), menuIDs, s.mustAllowedMenuIDs(ctx, auth))
	}
	return s.repository.ReplaceManagedRoleGrants(ctx, actor, roleID, permissionIDs, menuIDs, in.AutoMenus, in.RequestID)
}

func (s *RoleManagementService) ListMembers(ctx context.Context, actor ManagementActor, roleID string, in ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	if _, err := s.authorize(ctx, actor, PermissionRoleRead); err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	if _, err := s.loadRole(ctx, actor.TenantID, roleID); err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 {
		return model.ManagedRoleMemberPage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	page, pageSize, err := normalizeMemberPage(in)
	if err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	in.Page, in.PageSize = page, pageSize
	return s.repository.ListManagedRoleMembers(ctx, actor.TenantID, roleID, in)
}

func (s *RoleManagementService) ListMemberCandidates(ctx context.Context, actor ManagementActor, roleID string, in ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleMemberAssign)
	if err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	role, err := s.loadRole(ctx, actor.TenantID, roleID)
	if err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	if err := s.assertRoleMutationsAllowed(auth, role, mutationMembers); err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 {
		return model.ManagedRoleMemberPage{}, gerror.NewCode(consts.CodeInvalidRequest)
	}
	page, pageSize, err := normalizeMemberPage(in)
	if err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	in.Page, in.PageSize = page, pageSize
	return s.repository.ListManagedRoleMemberCandidates(ctx, actor.TenantID, roleID, in)
}

func (s *RoleManagementService) AddMember(ctx context.Context, actor ManagementActor, roleID, userID, requestID string) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleMemberAssign)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(roleID) || !validManagedID(userID) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	role, err := s.loadRole(ctx, actor.TenantID, roleID)
	if err != nil {
		return nil, err
	}
	if err := s.assertRoleMutationsAllowed(auth, role, mutationMembers); err != nil {
		return nil, err
	}
	return s.repository.AddManagedRoleMember(ctx, actor, roleID, userID, requestID)
}

func (s *RoleManagementService) RemoveMember(ctx context.Context, actor ManagementActor, roleID, userID, requestID string) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleMemberAssign)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(roleID) || !validManagedID(userID) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	role, err := s.loadRole(ctx, actor.TenantID, roleID)
	if err != nil {
		return nil, err
	}
	if err := s.assertRoleMutationsAllowed(auth, role, mutationMembers); err != nil {
		return nil, err
	}
	return s.repository.RemoveManagedRoleMember(ctx, actor, roleID, userID, requestID)
}

func (s *RoleManagementService) PermissionTree(ctx context.Context, actor ManagementActor) (model.PermissionTree, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleRead)
	if err != nil {
		return model.PermissionTree{}, err
	}
	tree, err := s.repository.GetPermissionTree(ctx)
	if err != nil {
		return model.PermissionTree{}, err
	}
	if auth.DataScope != DataScopeTenant {
		tree = filterPermissionTree(tree, auth.Permissions)
	}
	return tree, nil
}

func platformRoleAuthorization(actor ManagementActor) Authorization {
	return Authorization{
		DataScope: DataScopeTenant,
		Permissions: []string{
			PermissionRoleRead,
			PermissionRoleCreate,
			PermissionRoleUpdate,
			PermissionRoleDisable,
			PermissionRolePermissionAssign,
			PermissionRoleMemberAssign,
		},
	}
}

func (s *RoleManagementService) authorize(ctx context.Context, actor ManagementActor, permissions ...string) (*Authorization, error) {
	if actor.TenantID == "" || actor.UserID == "" {
		return nil, gerror.NewCode(consts.CodeUnauthenticated)
	}
	if actor.Platform {
		authorization := platformRoleAuthorization(actor)
		granted := make(map[string]struct{}, len(authorization.Permissions))
		for _, current := range authorization.Permissions {
			granted[current] = struct{}{}
		}
		for _, permission := range permissions {
			if _, ok := granted[permission]; !ok {
				return nil, gerror.NewCode(consts.CodeForbidden)
			}
		}
		return &authorization, nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, gerror.Wrap(err, "加载角色管理授权")
	}
	if !canAdministerRoles(authorization.DataScope) {
		return nil, gerror.NewCode(consts.CodeForbidden)
	}
	granted := make(map[string]struct{}, len(authorization.Permissions))
	for _, current := range authorization.Permissions {
		granted[current] = struct{}{}
	}
	for _, permission := range permissions {
		if _, ok := granted[permission]; !ok {
			return nil, gerror.NewCode(consts.CodeForbidden)
		}
	}
	return &authorization, nil
}

func (s *RoleManagementService) loadRole(ctx context.Context, tenantID, roleID string) (*model.ManagedRoleDetail, error) {
	if !validManagedID(roleID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	role, err := s.repository.GetManagedRole(ctx, tenantID, roleID)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return role, nil
}

const (
	mutationUpdate  = "update"
	mutationDisable = "disable"
	mutationGrants  = "grants"
	mutationMembers = "members"
)

func (s *RoleManagementService) assertRoleMutationsAllowed(auth *Authorization, role *model.ManagedRoleDetail, mutation string) error {
	if !isPrivilegedBuiltInRole(role.Code, role.BuiltIn) {
		return nil
	}
	if auth.DataScope != DataScopeTenant {
		return gerror.NewCode(consts.CodeForbidden, "只有超级管理员可以配置门店管理员和超级管理员")
	}
	if isBuiltInSuperAdmin(role.Code, role.BuiltIn) && (mutation == mutationDisable || mutation == mutationGrants) {
		return gerror.NewCode(consts.CodeForbidden)
	}
	if isBuiltInStoreAdmin(role.Code, role.BuiltIn) && mutation == mutationDisable {
		return gerror.NewCode(consts.CodeForbidden)
	}
	return nil
}

func (s *RoleManagementService) assertAssignableScope(auth *Authorization, dataScope string) error {
	if auth.DataScope != DataScopeTenant && dataScope == DataScopeTenant {
		return gerror.NewCode(consts.CodeForbidden, "门店管理员不能分配全租户数据范围")
	}
	return nil
}

func (s *RoleManagementService) assertAssignableGrants(ctx context.Context, auth *Authorization, permissionIDs, menuIDs, existingPermissionIDs, existingMenuIDs []string) error {
	if auth.DataScope == DataScopeTenant {
		return nil
	}
	tree, err := s.repository.GetPermissionTree(ctx)
	if err != nil {
		return err
	}
	allowedPerms := permissionIDsForCodes(tree, auth.Permissions)
	allowedMenus := menuIDsForCodes(tree, auth.Permissions)
	if !containsOnlyAllowedOrExisting(permissionIDs, allowedPerms, existingPermissionIDs) || !containsOnlyAllowedOrExisting(menuIDs, allowedMenus, existingMenuIDs) {
		return gerror.NewCode(consts.CodeForbidden, "只能把已拥有的权限分配给下级角色")
	}
	return nil
}

func (s *RoleManagementService) mustAllowedPermissionIDs(ctx context.Context, auth *Authorization) map[string]struct{} {
	tree, err := s.repository.GetPermissionTree(ctx)
	if err != nil {
		return map[string]struct{}{}
	}
	return permissionIDsForCodes(tree, auth.Permissions)
}

func (s *RoleManagementService) mustAllowedMenuIDs(ctx context.Context, auth *Authorization) map[string]struct{} {
	tree, err := s.repository.GetPermissionTree(ctx)
	if err != nil {
		return map[string]struct{}{}
	}
	return menuIDsForCodes(tree, auth.Permissions)
}

func canAdministerRoles(scope string) bool {
	return scope == DataScopeTenant || scope == DataScopeAssignedStores
}

func validRoleCode(v string) bool {
	return validText(v, 1, 64) && managedRoleCodePattern.MatchString(v) && !isReservedRoleCode(v)
}

func isReservedRoleCode(v string) bool {
	_, ok := reservedRoleCodes[strings.ToLower(v)]
	return ok
}

func validDataScope(v string) bool {
	return v == DataScopeSelf || v == DataScopeAssignedStores || v == DataScopeTenant
}

func isBuiltInSuperAdmin(code string, builtIn bool) bool {
	return builtIn && code == builtInSuperAdminCode
}

func isBuiltInStoreAdmin(code string, builtIn bool) bool {
	return builtIn && code == builtInStoreAdminCode
}

func isPrivilegedBuiltInRole(code string, builtIn bool) bool {
	return isBuiltInSuperAdmin(code, builtIn) || isBuiltInStoreAdmin(code, builtIn)
}

func validGrantIDList(values []string) bool {
	if len(values) > 200 {
		return false
	}
	for _, v := range values {
		if !validManagedID(v) {
			return false
		}
	}
	return true
}

func normalizeMemberPage(in ListRoleMembersInput) (int, int, error) {
	page, pageSize := in.Page, in.PageSize
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return 0, 0, gerror.NewCode(consts.CodeInvalidRequest)
	}
	return page, pageSize, nil
}

func permissionIDsOf(role *model.ManagedRoleDetail) []string {
	ids := make([]string, 0, len(role.Permissions))
	for _, item := range role.Permissions {
		ids = append(ids, item.ID)
	}
	return ids
}

func menuIDsOf(role *model.ManagedRoleDetail) []string {
	ids := make([]string, 0, len(role.Menus))
	for _, item := range role.Menus {
		ids = append(ids, item.ID)
	}
	return ids
}

func permissionIDsForCodes(tree model.PermissionTree, codes []string) map[string]struct{} {
	allowed := stringSet(codes)
	ids := map[string]struct{}{}
	for _, module := range tree.Modules {
		for _, permission := range module.Permissions {
			if _, ok := allowed[permission.Code]; ok {
				ids[permission.ID] = struct{}{}
			}
		}
	}
	return ids
}

func menuIDsForCodes(tree model.PermissionTree, codes []string) map[string]struct{} {
	allowed := stringSet(codes)
	ids := map[string]struct{}{}
	for _, menu := range tree.Menus {
		if menu.PermissionCode == "" {
			ids[menu.ID] = struct{}{}
			continue
		}
		if _, ok := allowed[menu.PermissionCode]; ok {
			ids[menu.ID] = struct{}{}
		}
	}
	return ids
}

func filterPermissionTree(tree model.PermissionTree, codes []string) model.PermissionTree {
	allowed := stringSet(codes)
	modules := make([]model.PermissionModule, 0, len(tree.Modules))
	for _, module := range tree.Modules {
		permissions := make([]model.ManagedPermission, 0, len(module.Permissions))
		for _, permission := range module.Permissions {
			if _, ok := allowed[permission.Code]; ok {
				permissions = append(permissions, permission)
			}
		}
		if len(permissions) == 0 {
			continue
		}
		module.Permissions = permissions
		modules = append(modules, module)
	}
	menus := make([]model.ManagedMenu, 0, len(tree.Menus))
	for _, menu := range tree.Menus {
		if menu.PermissionCode == "" {
			menus = append(menus, menu)
			continue
		}
		if _, ok := allowed[menu.PermissionCode]; ok {
			menus = append(menus, menu)
		}
	}
	return model.PermissionTree{Modules: modules, Menus: menus}
}

func containsOnlyAllowedOrExisting(ids []string, allowed map[string]struct{}, existing []string) bool {
	existingSet := stringSet(existing)
	for _, id := range ids {
		if _, ok := allowed[id]; ok {
			continue
		}
		if _, ok := existingSet[id]; ok {
			continue
		}
		return false
	}
	return true
}

func mergeAssignableIDs(existing, requested []string, allowed map[string]struct{}) []string {
	out := make([]string, 0, len(existing)+len(requested))
	for _, id := range existing {
		if _, ok := allowed[id]; !ok {
			out = append(out, id)
		}
	}
	for _, id := range requested {
		if _, ok := allowed[id]; ok {
			out = append(out, id)
		}
	}
	return dedupe(out)
}

func stringSet(values []string) map[string]struct{} {
	out := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		out[value] = struct{}{}
	}
	return out
}
