package identity

import (
	"context"
	"sort"
	"sync"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	DataScopeSelf           = "self"
	DataScopeAssignedStores = "assigned_stores"
	DataScopeTenant         = "tenant"
)

type Authorization struct {
	Permissions []string           `json:"permissions"`
	Menus       []*model.MenuNode  `json:"menus"`
	Stores      []model.StoreScope `json:"stores"`
	DataScope   string             `json:"dataScope"`
}

// ActiveUser 是交接班等资金场景使用的精简用户视图，不含密码哈希，也不依赖 user.read。
type ActiveUser struct {
	ID          string
	Username    string
	DisplayName string
}

type AuthorizationRepository interface {
	// FindActiveRoleGrants 查询用户当前有效的角色授权。
	FindActiveRoleGrants(ctx context.Context, tenantID, userID string) ([]model.RoleGrant, error)
	// FindAllMenuDefinitions 查询全部菜单定义。
	FindAllMenuDefinitions(ctx context.Context) ([]model.MenuDefinition, error)
	// FindAccessibleStores 按数据范围查询用户可访问的门店。
	FindAccessibleStores(ctx context.Context, tenantID, userID, dataScope string) ([]model.StoreScope, error)
	// ListActiveUsers 列出租户下的在职用户，没有数据时返回空列表。
	ListActiveUsers(ctx context.Context, tenantID string) ([]ActiveUser, error)
	// FindActiveUser 按 ID 查找租户下的在职用户。
	FindActiveUser(ctx context.Context, tenantID, userID string) (*ActiveUser, error)
}

// authorizationCacheTTL 是单用户授权数据的进程内缓存时长。业务接口每次调用都要校验授权，
// 无缓存时每个请求都要往返数据库多次；代价是授权变更最长延迟该时长生效，
// 需要立即生效的场景可调用 InvalidateAuthorizationCache 主动清空。
const authorizationCacheTTL = 10 * time.Second

// authorizationCacheEntry 缓存一个用户的角色授权与可访问门店（菜单定义另有仓储级缓存）。
type authorizationCacheEntry struct {
	roles     []model.RoleGrant
	stores    []model.StoreScope
	expiresAt time.Time
}

type AuthorizationService struct {
	repository AuthorizationRepository
	cacheMu    sync.Mutex
	cache      map[string]authorizationCacheEntry
}

// NewAuthorizationService 构造授权服务，注入授权仓储。
func NewAuthorizationService(repository AuthorizationRepository) (*AuthorizationService, error) {
	if repository == nil {
		return nil, gerror.New("授权存储库不能为空")
	}
	return &AuthorizationService{
		repository: repository,
		cache:      make(map[string]authorizationCacheEntry),
	}, nil
}

// InvalidateAuthorizationCache 清空全部授权缓存，下一次授权查询将重新加载。
func (s *AuthorizationService) InvalidateAuthorizationCache() {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.cache = make(map[string]authorizationCacheEntry)
}

// GetAuthorization 组装用户的权限、菜单树与可访问门店。角色授权与门店走 authorizationCacheTTL
// 短时缓存、菜单定义走仓储级缓存，命中时不查库；菜单树每次按缓存数据重新组装（纯内存、微秒级）。
func (s *AuthorizationService) GetAuthorization(ctx context.Context, tenantID, userID string) (Authorization, error) {
	roles, stores, err := s.loadGrantsAndStores(ctx, tenantID, userID)
	if err != nil {
		return Authorization{}, err
	}
	definitions, err := s.repository.FindAllMenuDefinitions(ctx)
	if err != nil {
		return Authorization{}, gerror.Wrap(err, "查找菜单定义")
	}
	return ResolveAuthorization(roles, definitions, stores), nil
}

// loadGrantsAndStores 加载用户的角色授权与可访问门店，命中短时缓存时不查库。
func (s *AuthorizationService) loadGrantsAndStores(ctx context.Context, tenantID, userID string) ([]model.RoleGrant, []model.StoreScope, error) {
	key := tenantID + "\x00" + userID
	s.cacheMu.Lock()
	if entry, ok := s.cache[key]; ok && time.Now().Before(entry.expiresAt) {
		roles, stores := entry.roles, entry.stores
		s.cacheMu.Unlock()
		return roles, stores, nil
	}
	s.cacheMu.Unlock()

	roles, err := s.repository.FindActiveRoleGrants(ctx, tenantID, userID)
	if err != nil {
		return nil, nil, gerror.Wrap(err, "查找有效角色授权")
	}
	stores, err := s.repository.FindAccessibleStores(ctx, tenantID, userID, effectiveDataScope(roles))
	if err != nil {
		return nil, nil, gerror.Wrap(err, "查找可访问门店")
	}

	s.cacheMu.Lock()
	if len(s.cache) >= 1024 {
		// 简单防膨胀：条目过多时整体清空重建。
		s.cache = make(map[string]authorizationCacheEntry)
	}
	s.cache[key] = authorizationCacheEntry{
		roles:     roles,
		stores:    stores,
		expiresAt: time.Now().Add(authorizationCacheTTL),
	}
	s.cacheMu.Unlock()
	return roles, stores, nil
}

// effectiveDataScope 计算多个角色合并后的有效数据范围（租户 > 指定门店 > 本人）。
func effectiveDataScope(roles []model.RoleGrant) string {
	scope := DataScopeSelf
	for _, role := range roles {
		if scopeRank(role.DataScope) > scopeRank(scope) {
			scope = role.DataScope
		}
	}
	return scope
}

// ListActiveUsers 列出租户下的在职用户，没有数据时返回空列表。
func (s *AuthorizationService) ListActiveUsers(ctx context.Context, tenantID string) ([]ActiveUser, error) {
	users, err := s.repository.ListActiveUsers(ctx, tenantID)
	if err != nil {
		return nil, gerror.Wrap(err, "列出有效用户")
	}
	if users == nil {
		return []ActiveUser{}, nil
	}
	return users, nil
}

// FindActiveUser 按 ID 查找租户下的在职用户。
func (s *AuthorizationService) FindActiveUser(ctx context.Context, tenantID, userID string) (*ActiveUser, error) {
	user, err := s.repository.FindActiveUser(ctx, tenantID, userID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找有效用户")
	}
	return user, nil
}

// CanAccessStore 判断用户授权范围是否包含指定门店。
func (s *AuthorizationService) CanAccessStore(ctx context.Context, tenantID, userID, storeID string) (bool, error) {
	authorization, err := s.GetAuthorization(ctx, tenantID, userID)
	if err != nil {
		return false, err
	}
	for _, store := range authorization.Stores {
		if store.StoreID == storeID {
			return true, nil
		}
	}
	return false, nil
}

// ResolveAuthorization 以确定性方式合并多个角色授权。租户作用域优先于指定门店作用域，指定门店作用域
// 又优先于本人作用域。
func ResolveAuthorization(
	roles []model.RoleGrant,
	definitions []model.MenuDefinition,
	assignedStores []model.StoreScope,
) Authorization {
	permissionSet := make(map[string]struct{})
	menuSet := make(map[string]struct{})
	dataScope := DataScopeSelf
	for _, role := range roles {
		if scopeRank(role.DataScope) > scopeRank(dataScope) {
			dataScope = role.DataScope
		}
		for _, permission := range role.PermissionCodes {
			permissionSet[permission] = struct{}{}
		}
		for _, menu := range role.MenuCodes {
			menuSet[menu] = struct{}{}
		}
	}

	permissions := sortedKeys(permissionSet)
	menus := buildMenuTree(definitions, menuSet, permissionSet, menuTreeOptions{
		RequireMenuGrant: true,
		CheckPermission:  true,
		Audiences:        []string{MenuAudienceTenant, MenuAudienceAll},
	})
	stores := append([]model.StoreScope(nil), assignedStores...)
	sort.Slice(stores, func(i, j int) bool { return stores[i].Code < stores[j].Code })
	return Authorization{
		Permissions: permissions,
		Menus:       menus,
		Stores:      stores,
		DataScope:   dataScope,
	}
}

const (
	MenuAudiencePlatform = "platform"
	MenuAudienceTenant   = "tenant"
	MenuAudienceAll      = "all"
)

type menuTreeOptions struct {
	RequireMenuGrant bool
	CheckPermission  bool
	Audiences        []string
}

// NormalizeMenuAudience 把菜单受众规范为平台、租户或全部，未知值视为全部。
func NormalizeMenuAudience(audience string) string {
	switch audience {
	case MenuAudiencePlatform, MenuAudienceTenant, MenuAudienceAll:
		return audience
	default:
		return MenuAudienceAll
	}
}

// menuAudienceAllowed 判断当前菜单受众是否在允许列表中，列表为空时视为全部允许。
func menuAudienceAllowed(audience string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	current := NormalizeMenuAudience(audience)
	for _, item := range allowed {
		if current == item {
			return true
		}
	}
	return false
}

// BuildAudienceMenuTree 按可见性、受众和可选的角色授权构建菜单树。平台侧不要求 role_menus。
func BuildAudienceMenuTree(
	definitions []model.MenuDefinition,
	allowedMenus map[string]struct{},
	permissions map[string]struct{},
	opts menuTreeOptions,
) []*model.MenuNode {
	return buildMenuTree(definitions, allowedMenus, permissions, opts)
}

// buildMenuTree 按允许的菜单编码把菜单定义组装成树。
func buildMenuTree(
	definitions []model.MenuDefinition,
	allowedMenus map[string]struct{},
	permissions map[string]struct{},
	opts menuTreeOptions,
) []*model.MenuNode {
	definitionByID := make(map[string]model.MenuDefinition, len(definitions))
	include := make(map[string]bool, len(definitions))
	for _, definition := range definitions {
		definitionByID[definition.ID] = definition
		_, menuAllowed := allowedMenus[definition.Code]
		_, permissionAllowed := permissions[definition.PermissionCode]
		granted := !opts.RequireMenuGrant || menuAllowed
		permitted := !opts.CheckPermission || definition.PermissionCode == "" || permissionAllowed
		include[definition.ID] = definition.Visible && granted && permitted && menuAudienceAllowed(definition.Audience, opts.Audiences)
	}
	// 包含已授权页面的可见祖先节点，确保其路由仍然可达。
	for id, included := range include {
		if !included {
			continue
		}
		for parentID := definitionByID[id].ParentID; parentID != ""; parentID = definitionByID[parentID].ParentID {
			parent, exists := definitionByID[parentID]
			if !exists || !parent.Visible || !menuAudienceAllowed(parent.Audience, opts.Audiences) {
				break
			}
			include[parentID] = true
		}
	}

	nodes := make(map[string]*model.MenuNode)
	for _, definition := range definitions {
		if include[definition.ID] {
			nodes[definition.ID] = &model.MenuNode{
				Code:  definition.Code,
				Name:  definition.Name,
				Route: definition.Route,
				Icon:  definition.Icon,
				Type:  definition.Type,
			}
		}
	}
	roots := make([]*model.MenuNode, 0)
	for _, definition := range definitions {
		node := nodes[definition.ID]
		if node == nil {
			continue
		}
		if parent := nodes[definition.ParentID]; parent != nil {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	sortMenuNodes(roots, definitions)
	return roots
}

// sortMenuNodes 按菜单定义中的排序号对菜单树各层节点排序。
func sortMenuNodes(nodes []*model.MenuNode, definitions []model.MenuDefinition) {
	order := make(map[string]int, len(definitions))
	for _, definition := range definitions {
		order[definition.Code] = definition.SortOrder
	}
	var sortLevel func(items []*model.MenuNode)
	sortLevel = func(items []*model.MenuNode) {
		sort.Slice(items, func(i, j int) bool {
			if order[items[i].Code] == order[items[j].Code] {
				return items[i].Code < items[j].Code
			}
			return order[items[i].Code] < order[items[j].Code]
		})
		for _, item := range items {
			sortLevel(item.Children)
		}
	}
	sortLevel(nodes)
}

// scopeRank 返回数据范围的权重，租户范围最高，指定门店次之。
func scopeRank(scope string) int {
	switch scope {
	case DataScopeTenant:
		return 3
	case DataScopeAssignedStores:
		return 2
	default:
		return 1
	}
}

// sortedKeys 返回映射中排好序的键列表。
func sortedKeys(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
