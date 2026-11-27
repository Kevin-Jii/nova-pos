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

func (f *fakeMenuCatalogRepository) ListAllMenus(context.Context) ([]model.ManagedMenu, error) {
	items := make([]model.ManagedMenu, 0, len(f.menus))
	for _, item := range f.menus {
		items = append(items, item)
	}
	return items, nil
}
func (f *fakeMenuCatalogRepository) GetMenu(_ context.Context, id string) (*model.ManagedMenu, error) {
	item, ok := f.menus[id]
	if !ok {
		return nil, nil
	}
	clone := item
	return &clone, nil
}
func (f *fakeMenuCatalogRepository) CodeExists(_ context.Context, code string) (bool, error) {
	for _, item := range f.menus {
		if item.Code == code {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeMenuCatalogRepository) PermissionExists(_ context.Context, code string) (bool, error) {
	return f.permissions[code], nil
}
func (f *fakeMenuCatalogRepository) CreateMenu(_ context.Context, menu model.ManagedMenu) error {
	f.menus[menu.ID] = menu
	return nil
}
func (f *fakeMenuCatalogRepository) UpdateMenu(_ context.Context, menu model.ManagedMenu) error {
	f.menus[menu.ID] = menu
	return nil
}
func (f *fakeMenuCatalogRepository) CountChildren(_ context.Context, id string) (int, error) {
	count := 0
	for _, item := range f.menus {
		if item.ParentID == id {
			count++
		}
	}
	return count, nil
}
func (f *fakeMenuCatalogRepository) CountRoleReferences(_ context.Context, id string) (int, error) {
	return f.roleRefs[id], nil
}
func (f *fakeMenuCatalogRepository) DeleteMenu(_ context.Context, id string) error {
	delete(f.menus, id)
	return nil
}
func (f *fakeMenuCatalogRepository) GrantMenuToSuperAdmins(_ context.Context, menuID string, ancestorIDs []string) error {
	f.grants = append(append([]string{menuID}, ancestorIDs...), f.grants...)
	return nil
}
func (f *fakeMenuCatalogRepository) ListPermissionOptions(context.Context) ([]model.ManagedPermission, error) {
	return []model.ManagedPermission{{ID: "1", Code: "user.read", Name: "查看员工", Module: "user"}}, nil
}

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

func TestCreateMenuRejectsUnknownPermission(t *testing.T) {
	service, _ := NewMenuCatalogService(newFakeMenuCatalogRepository())
	_, err := service.CreateMenu(context.Background(), CreateManagedMenuInput{Name: "库存", Route: "stock", MenuType: menuTypePage, PermissionCode: "stock.missing", Audience: MenuAudienceTenant})
	if err == nil || gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || !strings.Contains(err.Error(), "关联权限码不存在") {
		t.Fatalf("err=%v", err)
	}
}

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
