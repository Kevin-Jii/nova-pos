package identity

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	menuTypeDirectory = "directory"
	menuTypePage      = "page"
	menuTypeAction    = "action"
)

var menuSlugPattern = regexp.MustCompile(`[^a-z0-9]+`)

type CreateManagedMenuInput struct {
	Name           string
	Route          string
	Icon           string
	ParentID       string
	MenuType       string
	SortOrder      int
	Visible        bool
	PermissionCode string
	Audience       string
}

type UpdateManagedMenuInput struct {
	Name           string
	Route          string
	Icon           string
	ParentID       string
	MenuType       string
	SortOrder      int
	Visible        bool
	PermissionCode string
	Audience       string
}

type MenuCatalogRepository interface {
	ListAllMenus(context.Context) ([]model.ManagedMenu, error)
	GetMenu(context.Context, string) (*model.ManagedMenu, error)
	CodeExists(context.Context, string) (bool, error)
	PermissionExists(context.Context, string) (bool, error)
	CreateMenu(context.Context, model.ManagedMenu) error
	UpdateMenu(context.Context, model.ManagedMenu) error
	CountChildren(context.Context, string) (int, error)
	CountRoleReferences(context.Context, string) (int, error)
	DeleteMenu(context.Context, string) error
	GrantMenuToSuperAdmins(context.Context, string, []string) error
	ListPermissionOptions(context.Context) ([]model.ManagedPermission, error)
}

type MenuCatalogService struct {
	repository MenuCatalogRepository
	newID      func() string
}

func NewMenuCatalogService(repository MenuCatalogRepository) (*MenuCatalogService, error) {
	if repository == nil {
		return nil, gerror.New("菜单目录存储库不能为空")
	}
	return &MenuCatalogService{repository: repository, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *MenuCatalogService) ListMenuTree(ctx context.Context) ([]*model.ManagedMenu, error) {
	items, err := s.repository.ListAllMenus(ctx)
	if err != nil {
		return nil, err
	}
	return buildManagedMenuForest(items), nil
}

func (s *MenuCatalogService) ListAuthorizedPlatformMenus(ctx context.Context) ([]*model.MenuNode, error) {
	items, err := s.repository.ListAllMenus(ctx)
	if err != nil {
		return nil, err
	}
	definitions := make([]model.MenuDefinition, 0, len(items))
	for _, item := range items {
		definitions = append(definitions, managedMenuDefinition(item))
	}
	return BuildAudienceMenuTree(definitions, nil, nil, menuTreeOptions{
		Audiences: []string{MenuAudiencePlatform, MenuAudienceAll},
	}), nil
}

func (s *MenuCatalogService) ListPermissionOptions(ctx context.Context) ([]model.ManagedPermission, error) {
	items, err := s.repository.ListPermissionOptions(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []model.ManagedPermission{}, nil
	}
	return items, nil
}

func (s *MenuCatalogService) CreateMenu(ctx context.Context, in CreateManagedMenuInput) (*model.ManagedMenu, error) {
	menu, err := s.normalizeMenu(ctx, "", in.Name, in.Route, in.Icon, in.ParentID, in.MenuType, in.SortOrder, in.Visible, in.PermissionCode, in.Audience)
	if err != nil {
		return nil, err
	}
	code, err := s.allocateMenuCode(ctx, menu.Route, menu.Name)
	if err != nil {
		return nil, err
	}
	menu.ID = s.newID()
	menu.Code = code
	if err := s.repository.CreateMenu(ctx, *menu); err != nil {
		return nil, err
	}
	ancestors, err := s.collectAncestorIDs(ctx, menu.ParentID)
	if err != nil {
		return nil, err
	}
	if err := s.repository.GrantMenuToSuperAdmins(ctx, menu.ID, ancestors); err != nil {
		return nil, err
	}
	created, err := s.repository.GetMenu(ctx, menu.ID)
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *MenuCatalogService) UpdateMenu(ctx context.Context, menuID string, in UpdateManagedMenuInput) (*model.ManagedMenu, error) {
	if !validManagedID(menuID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetMenu(ctx, menuID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "菜单不存在")
	}
	menu, err := s.normalizeMenu(ctx, menuID, in.Name, in.Route, in.Icon, in.ParentID, in.MenuType, in.SortOrder, in.Visible, in.PermissionCode, in.Audience)
	if err != nil {
		return nil, err
	}
	menu.ID = current.ID
	menu.Code = current.Code
	if err := s.rejectCycle(ctx, menu.ID, menu.ParentID); err != nil {
		return nil, err
	}
	if err := s.repository.UpdateMenu(ctx, *menu); err != nil {
		return nil, err
	}
	updated, err := s.repository.GetMenu(ctx, menu.ID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *MenuCatalogService) DeleteMenu(ctx context.Context, menuID string) error {
	if !validManagedID(menuID) {
		return gerror.NewCode(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetMenu(ctx, menuID)
	if err != nil {
		return err
	}
	if current == nil {
		return gerror.NewCode(consts.CodeNotFound, "菜单不存在")
	}
	children, err := s.repository.CountChildren(ctx, menuID)
	if err != nil {
		return err
	}
	if children > 0 {
		return gerror.NewCode(consts.CodeConflict, "请先删除或移走子菜单，再删除该菜单。")
	}
	refs, err := s.repository.CountRoleReferences(ctx, menuID)
	if err != nil {
		return err
	}
	if refs > 0 {
		return gerror.NewCode(consts.CodeConflict, "仍有角色正在使用该菜单，请先在角色授权中取消勾选后再删除。")
	}
	return s.repository.DeleteMenu(ctx, menuID)
}

func validateMenuHierarchy(parentType, menuType string) error {
	switch parentType {
	case menuTypeDirectory:
		if menuType != menuTypeDirectory && menuType != menuTypePage {
			return gerror.NewCode(consts.CodeInvalidRequest, "目录下面只能添加菜单或子目录")
		}
	case menuTypePage:
		if menuType != menuTypeAction {
			return gerror.NewCode(consts.CodeInvalidRequest, "菜单下面只能添加按钮")
		}
	case menuTypeAction:
		return gerror.NewCode(consts.CodeInvalidRequest, "按钮下面不能再添加子级")
	default:
		return gerror.NewCode(consts.CodeInvalidRequest, "上级菜单类型无效")
	}
	return nil
}

func (s *MenuCatalogService) normalizeMenu(ctx context.Context, menuID, name, route, icon, parentID, menuType string, sortOrder int, visible bool, permissionCode, audience string) (*model.ManagedMenu, error) {
	name = strings.TrimSpace(name)
	route = strings.TrimSpace(route)
	icon = strings.TrimSpace(icon)
	parentID = strings.TrimSpace(parentID)
	menuType = strings.TrimSpace(menuType)
	permissionCode = strings.TrimSpace(permissionCode)
	audience = NormalizeMenuAudience(strings.TrimSpace(audience))
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "请填写不超过 64 个字的菜单名称")
	}
	if utf8.RuneCountInString(route) > 128 || utf8.RuneCountInString(icon) > 64 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if menuType == "" {
		menuType = menuTypePage
	}
	if menuType != menuTypeDirectory && menuType != menuTypePage && menuType != menuTypeAction {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "菜单类型仅支持 directory、page 或 action")
	}
	if menuType != menuTypeDirectory && route == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "页面或按钮菜单需要填写路由")
	}
	if sortOrder < 0 || sortOrder > 9999 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "排序值需在 0 到 9999 之间")
	}
	if parentID != "" {
		if !validManagedID(parentID) {
			return nil, gerror.NewCode(consts.CodeInvalidRequest)
		}
		if menuID != "" && parentID == menuID {
			return nil, gerror.NewCode(consts.CodeInvalidRequest, "不能将菜单设置为自己的上级")
		}
		parent, err := s.repository.GetMenu(ctx, parentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, gerror.NewCode(consts.CodeInvalidRequest, "指定的上级菜单不存在")
		}
		if err := validateMenuHierarchy(parent.Type, menuType); err != nil {
			return nil, err
		}
	} else if menuType == menuTypeAction {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "按钮必须挂在菜单下面")
	}
	if permissionCode != "" {
		ok, err := s.repository.PermissionExists(ctx, permissionCode)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, gerror.NewCode(consts.CodeInvalidRequest, "关联权限码不存在")
		}
	}
	return &model.ManagedMenu{
		ParentID:       parentID,
		Name:           name,
		Route:          route,
		Icon:           icon,
		PermissionCode: permissionCode,
		Type:           menuType,
		SortOrder:      sortOrder,
		Visible:        visible,
		Audience:       audience,
	}, nil
}

func (s *MenuCatalogService) rejectCycle(ctx context.Context, menuID, parentID string) error {
	if parentID == "" {
		return nil
	}
	current := parentID
	seen := map[string]struct{}{menuID: {}}
	for current != "" {
		if _, ok := seen[current]; ok {
			return gerror.NewCode(consts.CodeInvalidRequest, "不能将菜单移动到自己的子级下面")
		}
		seen[current] = struct{}{}
		item, err := s.repository.GetMenu(ctx, current)
		if err != nil {
			return err
		}
		if item == nil {
			return gerror.NewCode(consts.CodeInvalidRequest, "指定的上级菜单不存在")
		}
		current = item.ParentID
	}
	return nil
}

func (s *MenuCatalogService) allocateMenuCode(ctx context.Context, route, name string) (string, error) {
	base := generateMenuCodeBase(route, name)
	candidates := []string{base}
	for i := 2; i <= 99; i++ {
		candidates = append(candidates, fmt.Sprintf("%s-%d", base, i))
	}
	for _, code := range candidates {
		exists, err := s.repository.CodeExists(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", gerror.NewCode(consts.CodeConflict, "无法生成唯一的菜单编码，请调整路由后再试")
}

func generateMenuCodeBase(route, name string) string {
	slug := menuSlug(route)
	if slug == "" {
		slug = menuSlug(name)
	}
	if slug == "" {
		slug = "item"
	}
	code := "menu." + slug
	if len(code) > 64 {
		code = code[:64]
		code = strings.Trim(code, ".-")
	}
	return code
}

func menuSlug(value string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			builder.WriteRune(r)
			continue
		}
		if r == '.' || r == '_' || r == '-' || unicode.IsSpace(r) {
			builder.WriteByte('-')
		}
	}
	slug := menuSlugPattern.ReplaceAllString(builder.String(), "-")
	return strings.Trim(slug, "-")
}

func buildManagedMenuForest(items []model.ManagedMenu) []*model.ManagedMenu {
	nodes := make(map[string]*model.ManagedMenu, len(items))
	order := make([]*model.ManagedMenu, 0, len(items))
	for i := range items {
		item := items[i]
		item.Children = nil
		clone := item
		nodes[item.ID] = &clone
		order = append(order, &clone)
	}
	roots := make([]*model.ManagedMenu, 0)
	for _, node := range order {
		if node.ParentID != "" {
			if parent := nodes[node.ParentID]; parent != nil {
				parent.Children = append(parent.Children, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	return roots
}

func managedMenuDefinition(item model.ManagedMenu) model.MenuDefinition {
	return model.MenuDefinition{
		ID:             item.ID,
		ParentID:       item.ParentID,
		Code:           item.Code,
		Name:           item.Name,
		Route:          item.Route,
		Icon:           item.Icon,
		PermissionCode: item.PermissionCode,
		Type:           item.Type,
		SortOrder:      item.SortOrder,
		Visible:        item.Visible,
		Audience:       item.Audience,
	}
}

func (s *MenuCatalogService) collectAncestorIDs(ctx context.Context, parentID string) ([]string, error) {
	ids := make([]string, 0)
	current := parentID
	seen := map[string]struct{}{}
	for current != "" {
		if _, ok := seen[current]; ok {
			break
		}
		seen[current] = struct{}{}
		ids = append(ids, current)
		item, err := s.repository.GetMenu(ctx, current)
		if err != nil {
			return nil, err
		}
		if item == nil {
			break
		}
		current = item.ParentID
	}
	return ids, nil
}
