package identity

import (
	"context"
	"sort"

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

type AuthorizationRepository interface {
	FindActiveRoleGrants(ctx context.Context, tenantID, userID string) ([]model.RoleGrant, error)
	FindAllMenuDefinitions(ctx context.Context) ([]model.MenuDefinition, error)
	FindAccessibleStores(ctx context.Context, tenantID, userID, dataScope string) ([]model.StoreScope, error)
}

type AuthorizationService struct {
	repository AuthorizationRepository
}

func NewAuthorizationService(repository AuthorizationRepository) (*AuthorizationService, error) {
	if repository == nil {
		return nil, gerror.New("authorization repository is required")
	}
	return &AuthorizationService{repository: repository}, nil
}

// GetAuthorization always reloads active roles, grants, menu definitions and
// active stores. Authorization changes therefore take effect without waiting
// for the access token to expire.
func (s *AuthorizationService) GetAuthorization(ctx context.Context, tenantID, userID string) (Authorization, error) {
	roles, err := s.repository.FindActiveRoleGrants(ctx, tenantID, userID)
	if err != nil {
		return Authorization{}, gerror.Wrap(err, "find active role grants")
	}
	definitions, err := s.repository.FindAllMenuDefinitions(ctx)
	if err != nil {
		return Authorization{}, gerror.Wrap(err, "find menu definitions")
	}
	resolved := ResolveAuthorization(roles, definitions, nil)
	stores, err := s.repository.FindAccessibleStores(ctx, tenantID, userID, resolved.DataScope)
	if err != nil {
		return Authorization{}, gerror.Wrap(err, "find accessible stores")
	}
	resolved.Stores = append([]model.StoreScope(nil), stores...)
	sort.Slice(resolved.Stores, func(i, j int) bool { return resolved.Stores[i].Code < resolved.Stores[j].Code })
	return resolved, nil
}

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

// ResolveAuthorization merges multiple role grants deterministically. Tenant
// scope dominates assigned stores, which dominates self scope.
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
	menus := buildMenuTree(definitions, menuSet, permissionSet)
	stores := append([]model.StoreScope(nil), assignedStores...)
	sort.Slice(stores, func(i, j int) bool { return stores[i].Code < stores[j].Code })
	return Authorization{
		Permissions: permissions,
		Menus:       menus,
		Stores:      stores,
		DataScope:   dataScope,
	}
}

func buildMenuTree(
	definitions []model.MenuDefinition,
	allowedMenus map[string]struct{},
	permissions map[string]struct{},
) []*model.MenuNode {
	definitionByID := make(map[string]model.MenuDefinition, len(definitions))
	include := make(map[string]bool, len(definitions))
	for _, definition := range definitions {
		definitionByID[definition.ID] = definition
		_, menuAllowed := allowedMenus[definition.Code]
		_, permissionAllowed := permissions[definition.PermissionCode]
		include[definition.ID] = definition.Visible && menuAllowed && (definition.PermissionCode == "" || permissionAllowed)
	}
	// Include visible ancestors of authorized pages so their route remains reachable.
	for id, included := range include {
		if !included {
			continue
		}
		for parentID := definitionByID[id].ParentID; parentID != ""; parentID = definitionByID[parentID].ParentID {
			parent, exists := definitionByID[parentID]
			if !exists || !parent.Visible {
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

func sortedKeys(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
