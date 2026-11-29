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
	// ListAllMenus 查询全部菜单定义。
	ListAllMenus(context.Context) ([]model.ManagedMenu, error)
	// GetMenu 按 ID 查询菜单。
	GetMenu(context.Context, string) (*model.ManagedMenu, error)
	// CodeExists 判断指定菜单编码是否已被占用。
	CodeExists(context.Context, string) (bool, error)
	// PermissionExists 判断指定权限编码是否存在。
	PermissionExists(context.Context, string) (bool, error)
	// CreateMenu 规范化菜单字段后分配编码并创建菜单。
	CreateMenu(context.Context, model.ManagedMenu) error
	// UpdateMenu 校验菜单存在后更新名称、路由、层级和权限绑定等字段。
	UpdateMenu(context.Context, model.ManagedMenu) error
	// CountChildren 统计指定菜单的直接子菜单数量。
	CountChildren(context.Context, string) (int, error)
	// CountRoleReferences 统计有多少角色引用了指定菜单。
	CountRoleReferences(context.Context, string) (int, error)
	// DeleteMenu 校验菜单存在且没有子级后删除该菜单。
	DeleteMenu(context.Context, string) error
	// GrantMenuToSuperAdmins 把菜单授权给内置超级管理员角色。
	GrantMenuToSuperAdmins(context.Context, string, []string) error
	// ListPermissionOptions 列出可供菜单绑定的权限选项，没有数据时返回空列表。
	ListPermissionOptions(context.Context) ([]model.ManagedPermission, error)
}

type MenuCatalogService struct {
	repository MenuCatalogRepository
	newID      func() string
}

// NewMenuCatalogService 构造平台菜单目录服务，并设置默认的 ID 生成器。
func NewMenuCatalogService(repository MenuCatalogRepository) (*MenuCatalogService, error) {
	if repository == nil {
		return nil, gerror.New("菜单目录存储库不能为空")
	}
	return &MenuCatalogService{repository: repository, newID: func() string { return ulid.Make().String() }}, nil
}

// ListMenuTree 列出全部菜单并组装成管理端菜单树。
func (s *MenuCatalogService) ListMenuTree(ctx context.Context) ([]*model.ManagedMenu, error) {
	items, err := s.repository.ListAllMenus(ctx)
	if err != nil {
		return nil, err
	}
	return buildManagedMenuForest(items), nil
}

// ListAuthorizedPlatformMenus 列出平台管理员可见的菜单树。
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

// ListPermissionOptions 列出可供菜单绑定的权限选项，没有数据时返回空列表。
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

// CreateMenu 规范化菜单字段后分配编码并创建菜单。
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

// UpdateMenu 校验菜单存在后更新名称、路由、层级和权限绑定等字段。
func (s *MenuCatalogService) UpdateMenu(ctx context.Context, menuID string, in UpdateManagedMenuInput) (*model.ManagedMenu, error) {
	if !validManagedID(menuID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetMenu(ctx, menuID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fail(consts.CodeNotFound, "菜单不存在")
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

// DeleteMenu 校验菜单存在且没有子级后删除该菜单。
func (s *MenuCatalogService) DeleteMenu(ctx context.Context, menuID string) error {
	if !validManagedID(menuID) {
		return fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetMenu(ctx, menuID)
	if err != nil {
		return err
	}
	if current == nil {
		return fail(consts.CodeNotFound, "菜单不存在")
	}
	children, err := s.repository.CountChildren(ctx, menuID)
	if err != nil {
		return err
	}
	if children > 0 {
		return fail(consts.CodeConflict, "请先删除或移走子菜单，再删除该菜单。")
	}
	refs, err := s.repository.CountRoleReferences(ctx, menuID)
	if err != nil {
		return err
	}
	if refs > 0 {
		return fail(consts.CodeConflict, "仍有角色正在使用该菜单，请先在角色授权中取消勾选后再删除。")
	}
	return s.repository.DeleteMenu(ctx, menuID)
}

// validateMenuHierarchy 校验菜单类型与上级类型是否匹配，例如目录下只能挂目录或页面。
func validateMenuHierarchy(parentType, menuType string) error {
	switch parentType {
	case menuTypeDirectory:
		if menuType != menuTypeDirectory && menuType != menuTypePage {
			return fail(consts.CodeInvalidRequest, "目录下面只能添加菜单或子目录")
		}
	case menuTypePage:
		if menuType != menuTypeAction {
			return fail(consts.CodeInvalidRequest, "菜单下面只能添加按钮")
		}
	case menuTypeAction:
		return fail(consts.CodeInvalidRequest, "按钮下面不能再添加子级")
	default:
		return fail(consts.CodeInvalidRequest, "上级菜单类型无效")
	}
	return nil
}

// normalizeMenu 规范化菜单名称、路由、图标和类型，并校验层级与权限编码。
func (s *MenuCatalogService) normalizeMenu(ctx context.Context, menuID, name, route, icon, parentID, menuType string, sortOrder int, visible bool, permissionCode, audience string) (*model.ManagedMenu, error) {
	name = strings.TrimSpace(name)
	route = strings.TrimSpace(route)
	icon = strings.TrimSpace(icon)
	parentID = strings.TrimSpace(parentID)
	menuType = strings.TrimSpace(menuType)
	permissionCode = strings.TrimSpace(permissionCode)
	audience = NormalizeMenuAudience(strings.TrimSpace(audience))
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return nil, fail(consts.CodeInvalidRequest, "请填写不超过 64 个字的菜单名称")
	}
	if utf8.RuneCountInString(route) > 128 || utf8.RuneCountInString(icon) > 64 {
		return nil, fail(consts.CodeInvalidRequest)
	}
	if menuType == "" {
		menuType = menuTypePage
	}
	if menuType != menuTypeDirectory && menuType != menuTypePage && menuType != menuTypeAction {
		return nil, fail(consts.CodeInvalidRequest, "菜单类型仅支持 directory、page 或 action")
	}
	if menuType != menuTypeDirectory && route == "" {
		return nil, fail(consts.CodeInvalidRequest, "页面或按钮菜单需要填写路由")
	}
	if sortOrder < 0 || sortOrder > 9999 {
		return nil, fail(consts.CodeInvalidRequest, "排序值需在 0 到 9999 之间")
	}
	if parentID != "" {
		if !validManagedID(parentID) {
			return nil, fail(consts.CodeInvalidRequest)
		}
		if menuID != "" && parentID == menuID {
			return nil, fail(consts.CodeInvalidRequest, "不能将菜单设置为自己的上级")
		}
		parent, err := s.repository.GetMenu(ctx, parentID)
		if err != nil {
			return nil, err
		}
		if parent == nil {
			return nil, fail(consts.CodeInvalidRequest, "指定的上级菜单不存在")
		}
		if err := validateMenuHierarchy(parent.Type, menuType); err != nil {
			return nil, err
		}
	} else if menuType == menuTypeAction {
		return nil, fail(consts.CodeInvalidRequest, "按钮必须挂在菜单下面")
	}
	if permissionCode != "" {
		ok, err := s.repository.PermissionExists(ctx, permissionCode)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fail(consts.CodeInvalidRequest, "关联权限码不存在")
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

// rejectCycle 沿上级链路检查菜单不会形成循环引用。
func (s *MenuCatalogService) rejectCycle(ctx context.Context, menuID, parentID string) error {
	if parentID == "" {
		return nil
	}
	current := parentID
	seen := map[string]struct{}{menuID: {}}
	for current != "" {
		if _, ok := seen[current]; ok {
			return fail(consts.CodeInvalidRequest, "不能将菜单移动到自己的子级下面")
		}
		seen[current] = struct{}{}
		item, err := s.repository.GetMenu(ctx, current)
		if err != nil {
			return err
		}
		if item == nil {
			return fail(consts.CodeInvalidRequest, "指定的上级菜单不存在")
		}
		current = item.ParentID
	}
	return nil
}

// allocateMenuCode 按路由或名称生成尚未占用的菜单编码。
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
	return "", fail(consts.CodeConflict, "无法生成唯一的菜单编码，请调整路由后再试")
}

// generateMenuCodeBase 根据路由或名称生成 menu. 前缀的基础编码。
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

// menuSlug 把文本转为仅含字母数字和分隔符的菜单编码片段。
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

// buildManagedMenuForest 按父子关系把菜单列表组装成森林。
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

// managedMenuDefinition 把管理端菜单转换为授权模块使用的菜单定义。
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

// collectAncestorIDs 沿上级链路收集全部祖先菜单 ID。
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
