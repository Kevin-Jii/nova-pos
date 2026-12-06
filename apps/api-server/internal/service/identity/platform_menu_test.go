package identity

import (
	"context"
	"strings"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeMenuCatalogRepository struct {
	menus       map[string]model.ManagedMenu
	permissions map[string]bool
	roleRefs    map[string]int
	grants      []string
}

// newFakeMenuCatalogRepository 测试辅助：构造内存中的菜单目录仓储。
func newFakeMenuCatalogRepository(items ...model.ManagedMenu) *fakeMenuCatalogRepository {
	repo := &fakeMenuCatalogRepository{
		menus:       map[string]model.ManagedMenu{},
		permissions: map[string]bool{"user.read": true, "catalog.read": true},
		roleRefs:    map[string]int{},
	}
	for _, item := range items {
		repo.menus[item.ID] = item
	}
	return repo
}

// ListAllMenus 测试仓储：返回内存中的全部菜单。
func (f *fakeMenuCatalogRepository) ListAllMenus(context.Context) ([]model.ManagedMenu, error) {
	items := make([]model.ManagedMenu, 0, len(f.menus))
	for _, item := range f.menus {
		items = append(items, item)
	}
	return items, nil
}

// GetMenu 测试仓储：按 ID 从内存中查询菜单。
func (f *fakeMenuCatalogRepository) GetMenu(_ context.Context, id string) (*model.ManagedMenu, error) {
	item, ok := f.menus[id]
	if !ok {
		return nil, nil
	}
	clone := item
	return &clone, nil
}

// CodeExists 测试仓储：判断内存中是否已存在指定菜单编码。
func (f *fakeMenuCatalogRepository) CodeExists(_ context.Context, code string) (bool, error) {
	for _, item := range f.menus {
		if item.Code == code {
			return true, nil
		}
	}
	return false, nil
}

// PermissionExists 测试仓储：判断内存中是否存在指定权限编码。
func (f *fakeMenuCatalogRepository) PermissionExists(_ context.Context, code string) (bool, error) {
	return f.permissions[code], nil
}

// CreateMenu 测试仓储：把菜单保存到内存。
func (f *fakeMenuCatalogRepository) CreateMenu(_ context.Context, menu model.ManagedMenu) error {
	f.menus[menu.ID] = menu
	return nil
}

// UpdateMenu 测试仓储：更新内存中的菜单记录。
func (f *fakeMenuCatalogRepository) UpdateMenu(_ context.Context, menu model.ManagedMenu) error {
	f.menus[menu.ID] = menu
	return nil
}

// CountChildren 测试仓储：统计内存中指定菜单的子菜单数量。
func (f *fakeMenuCatalogRepository) CountChildren(_ context.Context, id string) (int, error) {
	count := 0
	for _, item := range f.menus {
		if item.ParentID == id {
			count++
		}
	}
	return count, nil
}

// CountRoleReferences 测试仓储：返回预设的角色引用计数。
func (f *fakeMenuCatalogRepository) CountRoleReferences(_ context.Context, id string) (int, error) {
	return f.roleRefs[id], nil
}

// DeleteMenu 测试仓储：从内存中删除指定菜单。
func (f *fakeMenuCatalogRepository) DeleteMenu(_ context.Context, id string) error {
	delete(f.menus, id)
	return nil
}

// GrantMenuToSuperAdmins 测试仓储：记录已把菜单授权给超级管理员。
func (f *fakeMenuCatalogRepository) GrantMenuToSuperAdmins(_ context.Context, menuID string, ancestorIDs []string) error {
	f.grants = append(append([]string{menuID}, ancestorIDs...), f.grants...)
	return nil
}

// ListPermissionOptions 测试仓储：返回内存中的权限选项。
func (f *fakeMenuCatalogRepository) ListPermissionOptions(context.Context) ([]model.ManagedPermission, error) {
	return []model.ManagedPermission{{ID: "1", Code: "user.read", Name: "查看员工", Module: "user"}}, nil
}

// TestGenerateMenuCodeBase 验证菜单基础编码由路由或名称正确生成。
func TestGenerateMenuCodeBase(t *testing.T) {
	if got := generateMenuCodeBase("catalog", "商品"); got != "menu.catalog" {
		t.Fatalf("code=%s", got)
	}
	if got := generateMenuCodeBase("", "组织管理"); got != "menu.item" {
		t.Fatalf("empty slug should fall back, got %s", got)
	}
	if got := generateMenuCodeBase("Users List", ""); got != "menu.users-list" {
		t.Fatalf("code=%s", got)
	}
}

// TestCreateMenuGeneratesCodeAndGrantsSuperAdmin 验证创建菜单会生成编码，并授权给超级管理员。
func TestCreateMenuGeneratesCodeAndGrantsSuperAdmin(t *testing.T) {
	repo := newFakeMenuCatalogRepository(model.ManagedMenu{ID: "01JMENU0000000000000000001", Code: "menu.org", Name: "组织管理", Type: menuTypeDirectory, Audience: MenuAudienceAll})
	service, err := NewMenuCatalogService(repo)
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return "01JMENU0000000000000000111" }
	created, err := service.CreateMenu(context.Background(), CreateManagedMenuInput{
		Name: "库存", Route: "inventory", Icon: "warehouse", ParentID: "01JMENU0000000000000000001",
		MenuType: menuTypePage, SortOrder: 90, Visible: true, Audience: MenuAudienceTenant, PermissionCode: "catalog.read",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Code != "menu.inventory" || created.ID != "01JMENU0000000000000000111" || created.Audience != MenuAudienceTenant {
		t.Fatalf("created=%+v", created)
	}
	if len(repo.grants) == 0 || repo.grants[0] != created.ID || repo.grants[1] != "01JMENU0000000000000000001" {
		t.Fatalf("grants=%v", repo.grants)
	}
}

// TestCreateMenuSuffixesConflictingCode 验证菜单编码冲突时会追加序号后缀。
func TestCreateMenuSuffixesConflictingCode(t *testing.T) {
	repo := newFakeMenuCatalogRepository(model.ManagedMenu{ID: "01JMENU0000000000000000030", Code: "menu.catalog", Name: "商品", Route: "catalog", Type: menuTypePage})
	service, _ := NewMenuCatalogService(repo)
	service.newID = func() string { return "01JMENU0000000000000000112" }
	created, err := service.CreateMenu(context.Background(), CreateManagedMenuInput{Name: "新商品", Route: "catalog", MenuType: menuTypePage, Visible: true, Audience: MenuAudienceTenant})
	if err != nil {
		t.Fatal(err)
	}
	if created.Code != "menu.catalog-2" {
		t.Fatalf("code=%s", created.Code)
	}
}

// TestCreateMenuRejectsUnknownPermission 验证绑定未知权限编码时拒绝创建菜单。
func TestCreateMenuRejectsUnknownPermission(t *testing.T) {
	service, _ := NewMenuCatalogService(newFakeMenuCatalogRepository())
	_, err := service.CreateMenu(context.Background(), CreateManagedMenuInput{Name: "库存", Route: "stock", MenuType: menuTypePage, PermissionCode: "stock.missing", Audience: MenuAudienceTenant})
	if err == nil || gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || !strings.Contains(err.Error(), "关联权限码不存在") {
		t.Fatalf("err=%v", err)
	}
}

// TestDeleteMenuRejectsChildrenAndRoleReferences 验证菜单仍有子级或被角色引用时拒绝删除。
func TestDeleteMenuRejectsChildrenAndRoleReferences(t *testing.T) {
	parent := model.ManagedMenu{ID: "01JMENU0000000000000000001", Code: "menu.org", Name: "组织管理", Type: menuTypeDirectory}
	child := model.ManagedMenu{ID: "01JMENU0000000000000000040", ParentID: parent.ID, Code: "menu.users", Name: "员工", Type: menuTypePage}
	repo := newFakeMenuCatalogRepository(parent, child)
	service, _ := NewMenuCatalogService(repo)
	err := service.DeleteMenu(context.Background(), parent.ID)
	if err == nil || gerror.Code(err).Code() != consts.CodeConflict.Code() || !strings.Contains(err.Error(), "子菜单") {
		t.Fatalf("children err=%v", err)
	}
	repo = newFakeMenuCatalogRepository(child)
	repo.roleRefs[child.ID] = 2
	service, _ = NewMenuCatalogService(repo)
	err = service.DeleteMenu(context.Background(), child.ID)
	if err == nil || gerror.Code(err).Code() != consts.CodeConflict.Code() || !strings.Contains(err.Error(), "角色正在使用") {
		t.Fatalf("refs err=%v", err)
	}
}

// TestUpdateMenuRejectsCycle 验证更新菜单上级时会拒绝形成循环。
func TestUpdateMenuRejectsCycle(t *testing.T) {
	parent := model.ManagedMenu{ID: "01JMENU0000000000000000001", Code: "menu.org", Name: "组织管理", Type: menuTypeDirectory, Audience: MenuAudienceAll}
	child := model.ManagedMenu{ID: "01JMENU0000000000000000040", ParentID: parent.ID, Code: "menu.hr", Name: "人事", Type: menuTypeDirectory, Audience: MenuAudienceAll}
	service, _ := NewMenuCatalogService(newFakeMenuCatalogRepository(parent, child))
	_, err := service.UpdateMenu(context.Background(), parent.ID, UpdateManagedMenuInput{
		Name: "组织管理", ParentID: child.ID, MenuType: menuTypeDirectory, Audience: MenuAudienceAll,
	})
	if err == nil || !strings.Contains(err.Error(), "自己的子级") {
		t.Fatalf("cycle err=%v", err)
	}
}

// TestMenuHierarchyRules 验证目录、页面和按钮之间的层级约束。
func TestMenuHierarchyRules(t *testing.T) {
	directory := model.ManagedMenu{ID: "01JMENU0000000000000000001", Code: "menu.org", Name: "组织管理", Type: menuTypeDirectory, Audience: MenuAudienceAll}
	page := model.ManagedMenu{ID: "01JMENU0000000000000000040", ParentID: directory.ID, Code: "menu.users", Name: "员工", Route: "users", Type: menuTypePage, Audience: MenuAudienceAll}
	service, _ := NewMenuCatalogService(newFakeMenuCatalogRepository(directory, page))

	_, err := service.CreateMenu(context.Background(), CreateManagedMenuInput{Name: "重置密码", Route: "users.reset", MenuType: menuTypeAction, ParentID: directory.ID, Audience: MenuAudienceAll})
	if err == nil || !strings.Contains(err.Error(), "目录下面只能添加菜单") {
		t.Fatalf("action under directory err=%v", err)
	}

	_, err = service.CreateMenu(context.Background(), CreateManagedMenuInput{Name: "子页面", Route: "users.profile", MenuType: menuTypePage, ParentID: page.ID, Audience: MenuAudienceAll})
	if err == nil || !strings.Contains(err.Error(), "菜单下面只能添加按钮") {
		t.Fatalf("page under page err=%v", err)
	}

	_, err = service.CreateMenu(context.Background(), CreateManagedMenuInput{Name: "独立按钮", Route: "orphan", MenuType: menuTypeAction, Audience: MenuAudienceAll})
	if err == nil || !strings.Contains(err.Error(), "按钮必须挂在菜单下面") {
		t.Fatalf("root action err=%v", err)
	}

	created, err := service.CreateMenu(context.Background(), CreateManagedMenuInput{Name: "重置密码", Route: "users.reset", MenuType: menuTypeAction, ParentID: page.ID, Audience: MenuAudienceAll})
	if err != nil {
		t.Fatalf("action under page: %v", err)
	}
	if created.Type != menuTypeAction || created.ParentID != page.ID {
		t.Fatalf("created=%+v", created)
	}
}
