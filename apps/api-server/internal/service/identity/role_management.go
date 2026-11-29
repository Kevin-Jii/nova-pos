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
	// ListManagedRoleDetails 按条件分页查询角色详情。
	ListManagedRoleDetails(context.Context, string, ListManagedRolesInput) (model.ManagedRolePage, error)
	// GetManagedRole 按 ID 查询角色详情。
	GetManagedRole(context.Context, string, string) (*model.ManagedRoleDetail, error)
	// CreateManagedRole 创建角色并可绑定权限和菜单。
	CreateManagedRole(context.Context, ManagementActor, model.ManagedRole, []string, []string, bool, string) (*model.ManagedRoleDetail, error)
	// UpdateManagedRole 更新角色信息。
	UpdateManagedRole(context.Context, ManagementActor, string, string, string, string) (*model.ManagedRoleDetail, error)
	// SetManagedRoleStatus 启用或停用角色。
	SetManagedRoleStatus(context.Context, ManagementActor, string, uint, string) (*model.ManagedRoleDetail, error)
	// ReplaceManagedRoleGrants 替换角色的权限和菜单绑定。
	ReplaceManagedRoleGrants(context.Context, ManagementActor, string, []string, []string, bool, string) (*model.ManagedRoleDetail, error)
	// ListManagedRoleMembers 分页列出角色成员。
	ListManagedRoleMembers(context.Context, string, string, ListRoleMembersInput) (model.ManagedRoleMemberPage, error)
	// ListManagedRoleMemberCandidates 分页列出可加入角色的用户。
	ListManagedRoleMemberCandidates(context.Context, string, string, ListRoleMembersInput) (model.ManagedRoleMemberPage, error)
	// AddManagedRoleMember 把用户加入指定角色。
	AddManagedRoleMember(context.Context, ManagementActor, string, string, string) (*model.ManagedRoleDetail, error)
	// RemoveManagedRoleMember 把用户从指定角色移除。
	RemoveManagedRoleMember(context.Context, ManagementActor, string, string, string) (*model.ManagedRoleDetail, error)
	// GetPermissionTree 查询权限和菜单组成的权限树。
	GetPermissionTree(context.Context) (model.PermissionTree, error)
}

type RoleManagementService struct {
	repository    RoleManagementRepository
	authorization ManagementAuthorizationProvider
	newID         func() string
}

// NewRoleManagementService 构造角色管理服务，注入仓储与授权，并设置默认的 ID 生成器。
func NewRoleManagementService(repository RoleManagementRepository, authorization ManagementAuthorizationProvider) (*RoleManagementService, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("角色管理存储库和授权服务不能为空")
	}
	return &RoleManagementService{repository: repository, authorization: authorization, newID: func() string { return ulid.Make().String() }}, nil
}

// ListRoles 校验读权限后按关键字和状态分页列出本租户角色。
func (s *RoleManagementService) ListRoles(ctx context.Context, actor ManagementActor, in ListManagedRolesInput) (model.ManagedRolePage, error) {
	if _, err := s.authorize(ctx, actor, PermissionRoleRead); err != nil {
		return model.ManagedRolePage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 || (in.Status != 0 && in.Status != 1 && in.Status != 2) {
		return model.ManagedRolePage{}, fail(consts.CodeInvalidRequest)
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ManagedRolePage{}, fail(consts.CodeInvalidRequest)
	}
	return s.repository.ListManagedRoleDetails(ctx, actor.TenantID, in)
}

// GetRole 校验读权限后加载指定角色详情。
func (s *RoleManagementService) GetRole(ctx context.Context, actor ManagementActor, roleID string) (*model.ManagedRoleDetail, error) {
	if _, err := s.authorize(ctx, actor, PermissionRoleRead); err != nil {
		return nil, err
	}
	return s.loadRole(ctx, actor.TenantID, roleID)
}

// CreateRole 校验创建权限（按需含授权分配权限）后创建角色并可同时绑定权限和菜单。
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
		return nil, fail(consts.CodeInvalidRequest)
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

// UpdateRole 校验更新权限后修改角色名称和数据范围等，并校验内置角色限制。
func (s *RoleManagementService) UpdateRole(ctx context.Context, actor ManagementActor, roleID string, in UpdateManagedRoleInput) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleUpdate)
	if err != nil {
		return nil, err
	}
	in.Name, in.DataScope, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DataScope), strings.TrimSpace(in.RequestID)
	if !validManagedID(roleID) || !validText(in.Name, 1, 128) || !validDataScope(in.DataScope) || !validRequestID(in.RequestID) {
		return nil, fail(consts.CodeInvalidRequest)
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
		return nil, fail(consts.CodeForbidden)
	}
	if isBuiltInStoreAdmin(role.Code, role.BuiltIn) && in.DataScope != DataScopeAssignedStores {
		return nil, fail(consts.CodeForbidden)
	}
	return s.repository.UpdateManagedRole(ctx, actor, roleID, in.Name, in.DataScope, in.RequestID)
}

// SetStatus 校验停用权限后启用或停用指定角色，内置特权角色有额外限制。
func (s *RoleManagementService) SetStatus(ctx context.Context, actor ManagementActor, roleID string, status uint, requestID string) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleDisable)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(roleID) || (status != 1 && status != 2) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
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

// ReplaceGrants 校验分配权限后替换角色的权限和菜单，且不能超出当前身份可分配范围。
func (s *RoleManagementService) ReplaceGrants(ctx context.Context, actor ManagementActor, roleID string, in ReplaceRoleGrantsInput) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRolePermissionAssign)
	if err != nil {
		return nil, err
	}
	in.RequestID = strings.TrimSpace(in.RequestID)
	if !validManagedID(roleID) || !validGrantIDList(in.PermissionIDs) || !validGrantIDList(in.MenuIDs) || !validRequestID(in.RequestID) {
		return nil, fail(consts.CodeInvalidRequest)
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

// ListMembers 校验读权限后分页列出角色成员。
func (s *RoleManagementService) ListMembers(ctx context.Context, actor ManagementActor, roleID string, in ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	if _, err := s.authorize(ctx, actor, PermissionRoleRead); err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	if _, err := s.loadRole(ctx, actor.TenantID, roleID); err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if utf8.RuneCountInString(in.Keyword) > 128 {
		return model.ManagedRoleMemberPage{}, fail(consts.CodeInvalidRequest)
	}
	page, pageSize, err := normalizeMemberPage(in)
	if err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	in.Page, in.PageSize = page, pageSize
	return s.repository.ListManagedRoleMembers(ctx, actor.TenantID, roleID, in)
}

// ListMemberCandidates 校验成员分配权限后分页列出可加入该角色的用户。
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
		return model.ManagedRoleMemberPage{}, fail(consts.CodeInvalidRequest)
	}
	page, pageSize, err := normalizeMemberPage(in)
	if err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	in.Page, in.PageSize = page, pageSize
	return s.repository.ListManagedRoleMemberCandidates(ctx, actor.TenantID, roleID, in)
}

// AddMember 校验成员分配权限后把用户加入指定角色。
func (s *RoleManagementService) AddMember(ctx context.Context, actor ManagementActor, roleID, userID, requestID string) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleMemberAssign)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(roleID) || !validManagedID(userID) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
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

// RemoveMember 校验成员分配权限后把用户从指定角色移除。
func (s *RoleManagementService) RemoveMember(ctx context.Context, actor ManagementActor, roleID, userID, requestID string) (*model.ManagedRoleDetail, error) {
	auth, err := s.authorize(ctx, actor, PermissionRoleMemberAssign)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(roleID) || !validManagedID(userID) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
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

// PermissionTree 校验读权限后返回权限树，并按当前身份可管理范围过滤。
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

// platformRoleAuthorization 返回平台管理员在角色管理中使用的全套权限和租户数据范围。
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

// authorize 校验当前身份具备指定角色管理权限；平台管理员使用平台授权。
func (s *RoleManagementService) authorize(ctx context.Context, actor ManagementActor, permissions ...string) (*Authorization, error) {
	if actor.TenantID == "" || actor.UserID == "" {
		return nil, fail(consts.CodeUnauthenticated)
	}
	if actor.Platform {
		authorization := platformRoleAuthorization(actor)
		granted := make(map[string]struct{}, len(authorization.Permissions))
		for _, current := range authorization.Permissions {
			granted[current] = struct{}{}
		}
		for _, permission := range permissions {
			if _, ok := granted[permission]; !ok {
				return nil, fail(consts.CodeForbidden)
			}
		}
		return &authorization, nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, gerror.Wrap(err, "加载角色管理授权")
	}
	if !canAdministerRoles(authorization.DataScope) {
		return nil, fail(consts.CodeForbidden)
	}
	granted := make(map[string]struct{}, len(authorization.Permissions))
	for _, current := range authorization.Permissions {
		granted[current] = struct{}{}
	}
	for _, permission := range permissions {
		if _, ok := granted[permission]; !ok {
			return nil, fail(consts.CodeForbidden)
		}
	}
	return &authorization, nil
}

// loadRole 按 ID 加载角色，不存在时返回未找到。
func (s *RoleManagementService) loadRole(ctx context.Context, tenantID, roleID string) (*model.ManagedRoleDetail, error) {
	if !validManagedID(roleID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	role, err := s.repository.GetManagedRole(ctx, tenantID, roleID)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return role, nil
}

const (
	mutationUpdate  = "update"
	mutationDisable = "disable"
	mutationGrants  = "grants"
	mutationMembers = "members"
)

// assertRoleMutationsAllowed 限制只有超级管理员才能配置内置的门店管理员和超级管理员角色。
func (s *RoleManagementService) assertRoleMutationsAllowed(auth *Authorization, role *model.ManagedRoleDetail, mutation string) error {
	if !isPrivilegedBuiltInRole(role.Code, role.BuiltIn) {
		return nil
	}
	if auth.DataScope != DataScopeTenant {
		return fail(consts.CodeForbidden, "只有超级管理员可以配置门店管理员和超级管理员")
	}
	if isBuiltInSuperAdmin(role.Code, role.BuiltIn) && (mutation == mutationDisable || mutation == mutationGrants) {
		return fail(consts.CodeForbidden)
	}
	if isBuiltInStoreAdmin(role.Code, role.BuiltIn) && mutation == mutationDisable {
		return fail(consts.CodeForbidden)
	}
	return nil
}

// assertAssignableScope 禁止门店管理员把角色数据范围提升为全租户。
func (s *RoleManagementService) assertAssignableScope(auth *Authorization, dataScope string) error {
	if auth.DataScope != DataScopeTenant && dataScope == DataScopeTenant {
		return fail(consts.CodeForbidden, "门店管理员不能分配全租户数据范围")
	}
	return nil
}

// assertAssignableGrants 校验待分配的权限和菜单都在当前身份允许范围内。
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
		return fail(consts.CodeForbidden, "只能把已拥有的权限分配给下级角色")
	}
	return nil
}

// mustAllowedPermissionIDs 根据当前授权权限码收集可分配的权限 ID，失败时返回空集合。
func (s *RoleManagementService) mustAllowedPermissionIDs(ctx context.Context, auth *Authorization) map[string]struct{} {
	tree, err := s.repository.GetPermissionTree(ctx)
	if err != nil {
		return map[string]struct{}{}
	}
	return permissionIDsForCodes(tree, auth.Permissions)
}

// mustAllowedMenuIDs 根据当前授权权限码收集可分配的菜单 ID，失败时返回空集合。
func (s *RoleManagementService) mustAllowedMenuIDs(ctx context.Context, auth *Authorization) map[string]struct{} {
	tree, err := s.repository.GetPermissionTree(ctx)
	if err != nil {
		return map[string]struct{}{}
	}
	return menuIDsForCodes(tree, auth.Permissions)
}

// canAdministerRoles 判断数据范围是否允许管理角色，仅全租户或指定门店可以。
func canAdministerRoles(scope string) bool {
	return scope == DataScopeTenant || scope == DataScopeAssignedStores
}

// validRoleCode 判断角色编码长度和格式合法，且不是保留编码。
func validRoleCode(v string) bool {
	return validText(v, 1, 64) && managedRoleCodePattern.MatchString(v) && !isReservedRoleCode(v)
}

// isReservedRoleCode 判断角色编码是否属于系统保留编码。
func isReservedRoleCode(v string) bool {
	_, ok := reservedRoleCodes[strings.ToLower(v)]
	return ok
}

// validDataScope 判断数据范围是否为本人、指定门店或全租户之一。
func validDataScope(v string) bool {
	return v == DataScopeSelf || v == DataScopeAssignedStores || v == DataScopeTenant
}

// isBuiltInSuperAdmin 判断是否为内置超级管理员角色。
func isBuiltInSuperAdmin(code string, builtIn bool) bool {
	return builtIn && code == builtInSuperAdminCode
}

// isBuiltInStoreAdmin 判断是否为内置门店管理员角色。
func isBuiltInStoreAdmin(code string, builtIn bool) bool {
	return builtIn && code == builtInStoreAdminCode
}

// isPrivilegedBuiltInRole 判断是否为内置的超级管理员或门店管理员角色。
func isPrivilegedBuiltInRole(code string, builtIn bool) bool {
	return isBuiltInSuperAdmin(code, builtIn) || isBuiltInStoreAdmin(code, builtIn)
}

// validGrantIDList 判断授权 ID 列表数量不超过 200 且每项都是合法 ID。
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

// normalizeMemberPage 把成员列表的页码和每页条数规范到合法范围。
func normalizeMemberPage(in ListRoleMembersInput) (int, int, error) {
	page, pageSize := in.Page, in.PageSize
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return 0, 0, fail(consts.CodeInvalidRequest)
	}
	return page, pageSize, nil
}

// permissionIDsOf 提取角色已绑定权限的 ID 列表。
func permissionIDsOf(role *model.ManagedRoleDetail) []string {
	ids := make([]string, 0, len(role.Permissions))
	for _, item := range role.Permissions {
		ids = append(ids, item.ID)
	}
	return ids
}

// menuIDsOf 提取角色已绑定菜单的 ID 列表。
func menuIDsOf(role *model.ManagedRoleDetail) []string {
	ids := make([]string, 0, len(role.Menus))
	for _, item := range role.Menus {
		ids = append(ids, item.ID)
	}
	return ids
}

// permissionIDsForCodes 根据权限码从权限树中收集对应的权限 ID。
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

// menuIDsForCodes 根据权限码从权限树中收集对应的菜单 ID；无权限码的菜单始终包含。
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

// filterPermissionTree 按允许的权限码过滤权限树中的权限和菜单。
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

// containsOnlyAllowedOrExisting 判断待写入 ID 均属于允许集合或原本已存在的集合。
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

// mergeAssignableIDs 保留当前身份无权改动的已有 ID，并合并允许范围内的新 ID。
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

// stringSet 把非空字符串列表转换为集合。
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
