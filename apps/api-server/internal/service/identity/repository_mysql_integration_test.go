package identity

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/oklog/ulid/v2"
)

func TestMySQLRepositoryLifecycle(t *testing.T) {
	dsn := os.Getenv("NOVA_POS_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("NOVA_POS_TEST_DATABASE_DSN is not set")
	}
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	ctx := context.Background()
	if err := dao.Users.DB().PingMaster(); err != nil {
		t.Fatal(err)
	}

	tenantID := ulid.Make().String()
	userID := ulid.Make().String()
	passwordHash, err := HashPassword("integration-password")
	if err != nil {
		t.Fatal(err)
	}
	_, err = dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: tenantID, Code: "test-" + tenantID, Name: "测试租户"}).Insert()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = dao.AuthSessions.Ctx(ctx).Where(do.AuthSessions{TenantId: tenantID}).Delete()
		_, _ = dao.Users.Ctx(ctx).Where(do.Users{TenantId: tenantID}).Delete()
		_, _ = dao.Tenants.Ctx(ctx).Where(do.Tenants{Id: tenantID}).Delete()
	})
	_, err = dao.Users.Ctx(ctx).Data(do.Users{
		Id: userID, TenantId: tenantID, Username: "cashier", DisplayName: "测试收银员",
		PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1,
	}).Insert()
	if err != nil {
		t.Fatal(err)
	}

	repository := NewMySQLRepository()
	missing, err := repository.FindUserByTenantUsername(ctx, "missing-tenant", "missing-user")
	if err != nil || missing != nil {
		t.Fatalf("missing login identity: user=%#v err=%v", missing, err)
	}
	user, err := repository.FindUserByTenantUsername(ctx, "test-"+tenantID, "cashier")
	if err != nil || user == nil || user.ID != userID {
		t.Fatalf("find login user: user=%#v err=%v", user, err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	session := model.AuthSession{
		ID: ulid.Make().String(), TenantID: tenantID, UserID: userID,
		RefreshTokenHash: HashRefreshToken("refresh-one"), TokenVersion: 1,
		DeviceID: "pos-test", ExpiresAt: now.Add(time.Hour),
	}
	if err = repository.CreateSession(ctx, session); err != nil {
		t.Fatal(err)
	}
	loaded, err := repository.FindSessionByRefreshHash(ctx, session.RefreshTokenHash)
	if err != nil || loaded == nil || loaded.ID != session.ID {
		t.Fatalf("load session: session=%#v err=%v", loaded, err)
	}
	loadedByID, err := repository.FindSessionByID(ctx, session.ID)
	if err != nil || loadedByID == nil || loadedByID.RefreshTokenHash != session.RefreshTokenHash {
		t.Fatalf("load session by id: session=%#v err=%v", loadedByID, err)
	}
	newHash := HashRefreshToken("refresh-two")
	rotated, err := repository.RotateRefreshToken(ctx, session.ID, session.RefreshTokenHash, newHash, now, now.Add(2*time.Hour))
	if err != nil || !rotated {
		t.Fatalf("rotate session: rotated=%v err=%v", rotated, err)
	}
	rotated, err = repository.RotateRefreshToken(ctx, session.ID, session.RefreshTokenHash, HashRefreshToken("replay"), now, now.Add(2*time.Hour))
	if err != nil || rotated {
		t.Fatalf("old refresh hash replay accepted: rotated=%v err=%v", rotated, err)
	}
	if err = repository.RevokeSession(ctx, session.ID, now); err != nil {
		t.Fatal(err)
	}
	loaded, err = repository.FindSessionByRefreshHash(ctx, newHash)
	if err != nil || loaded == nil || loaded.RevokedAt == nil {
		t.Fatalf("revoked session not persisted: session=%#v err=%v", loaded, err)
	}
}

func TestMySQLAuthorizationRepository(t *testing.T) {
	dsn := os.Getenv("NOVA_POS_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("NOVA_POS_TEST_DATABASE_DSN is not set")
	}
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	ctx := context.Background()
	if err := dao.Users.DB().PingMaster(); err != nil {
		t.Fatal(err)
	}

	var (
		suffix          = ulid.Make().String()
		tenantID        = ulid.Make().String()
		foreignTenantID = ulid.Make().String()
		assignedUserID  = ulid.Make().String()
		tenantUserID    = ulid.Make().String()
		foreignUserID   = ulid.Make().String()
		storeOneID      = ulid.Make().String()
		storeTwoID      = ulid.Make().String()
		disabledStoreID = ulid.Make().String()
		foreignStoreID  = ulid.Make().String()
		assignedRoleOne = ulid.Make().String()
		assignedRoleTwo = ulid.Make().String()
		disabledRoleID  = ulid.Make().String()
		tenantRoleID    = ulid.Make().String()
		foreignRoleID   = ulid.Make().String()
		readPermission  = ulid.Make().String()
		writePermission = ulid.Make().String()
		foreignPermID   = ulid.Make().String()
		rootMenuID      = ulid.Make().String()
		ordersMenuID    = ulid.Make().String()
		cashierMenuID   = ulid.Make().String()
		readCode        = "test.order.read." + suffix
		writeCode       = "test.order.write." + suffix
		foreignCode     = "test.foreign." + suffix
		rootCode        = "test-root-" + suffix
		ordersCode      = "test-orders-" + suffix
		cashierCode     = "test-cashier-" + suffix
	)

	t.Cleanup(func() {
		_, _ = dao.UserStoreScopes.Ctx(ctx).WhereIn(dao.UserStoreScopes.Columns().TenantId, []string{tenantID, foreignTenantID}).Delete()
		_, _ = dao.RoleMenus.Ctx(ctx).WhereIn(dao.RoleMenus.Columns().TenantId, []string{tenantID, foreignTenantID}).Delete()
		_, _ = dao.RolePermissions.Ctx(ctx).WhereIn(dao.RolePermissions.Columns().TenantId, []string{tenantID, foreignTenantID}).Delete()
		_, _ = dao.UserRoles.Ctx(ctx).WhereIn(dao.UserRoles.Columns().TenantId, []string{tenantID, foreignTenantID}).Delete()
		_, _ = dao.Roles.Ctx(ctx).WhereIn(dao.Roles.Columns().TenantId, []string{tenantID, foreignTenantID}).Delete()
		_, _ = dao.Menus.Ctx(ctx).WhereIn(dao.Menus.Columns().Id, []string{ordersMenuID, cashierMenuID}).Delete()
		_, _ = dao.Menus.Ctx(ctx).Where(do.Menus{Id: rootMenuID}).Delete()
		_, _ = dao.Permissions.Ctx(ctx).WhereIn(dao.Permissions.Columns().Id, []string{readPermission, writePermission, foreignPermID}).Delete()
		_, _ = dao.Users.Ctx(ctx).WhereIn(dao.Users.Columns().TenantId, []string{tenantID, foreignTenantID}).Delete()
		_, _ = dao.Stores.Ctx(ctx).WhereIn(dao.Stores.Columns().TenantId, []string{tenantID, foreignTenantID}).Delete()
		_, _ = dao.Tenants.Ctx(ctx).WhereIn(dao.Tenants.Columns().Id, []string{tenantID, foreignTenantID}).Delete()
	})

	mustInsert := func(resultErr error) {
		t.Helper()
		if resultErr != nil {
			t.Fatal(resultErr)
		}
	}
	_, err := dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: tenantID, Code: "authz-" + suffix, Name: "授权测试租户", Status: activeStatus}).Insert()
	mustInsert(err)
	_, err = dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: foreignTenantID, Code: "foreign-" + suffix, Name: "其他租户", Status: activeStatus}).Insert()
	mustInsert(err)
	for _, store := range []do.Stores{
		{Id: storeOneID, TenantId: tenantID, Code: "A", Name: "一店", Status: activeStatus},
		{Id: storeTwoID, TenantId: tenantID, Code: "B", Name: "二店", Status: activeStatus},
		{Id: disabledStoreID, TenantId: tenantID, Code: "C", Name: "停用店", Status: 2},
		{Id: foreignStoreID, TenantId: foreignTenantID, Code: "X", Name: "其他租户门店", Status: activeStatus},
	} {
		_, err = dao.Stores.Ctx(ctx).Data(store).Insert()
		mustInsert(err)
	}
	passwordHash, err := HashPassword("integration-password")
	mustInsert(err)
	for _, user := range []do.Users{
		{Id: assignedUserID, TenantId: tenantID, Username: "assigned", DisplayName: "指定门店用户", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
		{Id: tenantUserID, TenantId: tenantID, Username: "tenant", DisplayName: "租户用户", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
		{Id: foreignUserID, TenantId: foreignTenantID, Username: "foreign", DisplayName: "其他租户用户", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
	} {
		_, err = dao.Users.Ctx(ctx).Data(user).Insert()
		mustInsert(err)
	}
	for _, permission := range []do.Permissions{
		{Id: readPermission, Code: readCode, Name: "读取订单", Module: "test"},
		{Id: writePermission, Code: writeCode, Name: "写入订单", Module: "test"},
		{Id: foreignPermID, Code: foreignCode, Name: "跨租户权限", Module: "test"},
	} {
		_, err = dao.Permissions.Ctx(ctx).Data(permission).Insert()
		mustInsert(err)
	}
	for _, menu := range []do.Menus{
		{Id: rootMenuID, Code: rootCode, Name: "测试根菜单", MenuType: "directory", SortOrder: 1, Visible: 1},
		{Id: ordersMenuID, ParentId: rootMenuID, Code: ordersCode, Name: "订单", Route: "/test/orders", PermissionCode: readCode, MenuType: "page", SortOrder: 1, Visible: 1},
		{Id: cashierMenuID, ParentId: rootMenuID, Code: cashierCode, Name: "收银", Route: "/test/cashier", PermissionCode: writeCode, MenuType: "page", SortOrder: 2, Visible: 1},
	} {
		_, err = dao.Menus.Ctx(ctx).Data(menu).Insert()
		mustInsert(err)
	}
	for _, role := range []do.Roles{
		{Id: assignedRoleOne, TenantId: tenantID, Code: "assigned-one", Name: "门店角色一", DataScope: DataScopeAssignedStores, Status: activeStatus},
		{Id: assignedRoleTwo, TenantId: tenantID, Code: "assigned-two", Name: "门店角色二", DataScope: DataScopeAssignedStores, Status: activeStatus},
		{Id: disabledRoleID, TenantId: tenantID, Code: "disabled", Name: "停用角色", DataScope: DataScopeTenant, Status: 2},
		{Id: tenantRoleID, TenantId: tenantID, Code: "tenant", Name: "租户角色", DataScope: DataScopeTenant, Status: activeStatus},
		{Id: foreignRoleID, TenantId: foreignTenantID, Code: "foreign", Name: "其他租户角色", DataScope: DataScopeTenant, Status: activeStatus},
	} {
		_, err = dao.Roles.Ctx(ctx).Data(role).Insert()
		mustInsert(err)
	}
	for _, userRole := range []do.UserRoles{
		{TenantId: tenantID, UserId: assignedUserID, RoleId: assignedRoleOne},
		{TenantId: tenantID, UserId: assignedUserID, RoleId: assignedRoleTwo},
		{TenantId: tenantID, UserId: assignedUserID, RoleId: disabledRoleID},
		{TenantId: tenantID, UserId: assignedUserID, RoleId: foreignRoleID}, // deliberately inconsistent tenant
		{TenantId: tenantID, UserId: tenantUserID, RoleId: tenantRoleID},
		{TenantId: foreignTenantID, UserId: foreignUserID, RoleId: foreignRoleID},
	} {
		_, err = dao.UserRoles.Ctx(ctx).Data(userRole).Insert()
		mustInsert(err)
	}
	for _, rolePermission := range []do.RolePermissions{
		{TenantId: tenantID, RoleId: assignedRoleOne, PermissionId: readPermission},
		{TenantId: tenantID, RoleId: assignedRoleTwo, PermissionId: readPermission},
		{TenantId: tenantID, RoleId: assignedRoleTwo, PermissionId: writePermission},
		{TenantId: tenantID, RoleId: disabledRoleID, PermissionId: foreignPermID},
		{TenantId: tenantID, RoleId: tenantRoleID, PermissionId: readPermission},
		{TenantId: foreignTenantID, RoleId: foreignRoleID, PermissionId: foreignPermID},
	} {
		_, err = dao.RolePermissions.Ctx(ctx).Data(rolePermission).Insert()
		mustInsert(err)
	}
	for _, roleMenu := range []do.RoleMenus{
		{TenantId: tenantID, RoleId: assignedRoleOne, MenuId: ordersMenuID},
		{TenantId: tenantID, RoleId: assignedRoleTwo, MenuId: cashierMenuID},
		{TenantId: tenantID, RoleId: tenantRoleID, MenuId: ordersMenuID},
	} {
		_, err = dao.RoleMenus.Ctx(ctx).Data(roleMenu).Insert()
		mustInsert(err)
	}
	for _, scope := range []do.UserStoreScopes{
		{TenantId: tenantID, UserId: assignedUserID, StoreId: storeOneID},
		{TenantId: tenantID, UserId: assignedUserID, StoreId: disabledStoreID},
		{TenantId: tenantID, UserId: assignedUserID, StoreId: foreignStoreID}, // deliberately inconsistent tenant
	} {
		_, err = dao.UserStoreScopes.Ctx(ctx).Data(scope).Insert()
		mustInsert(err)
	}

	repository := NewMySQLRepository()
	authorizationService, err := NewAuthorizationService(repository)
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := authorizationService.GetAuthorization(ctx, tenantID, assignedUserID)
	if err != nil {
		t.Fatal(err)
	}
	if assigned.DataScope != DataScopeAssignedStores {
		t.Fatalf("assigned data scope = %s", assigned.DataScope)
	}
	if !reflect.DeepEqual(assigned.Permissions, []string{readCode, writeCode}) {
		t.Fatalf("multi-role permissions not deduplicated: %#v", assigned.Permissions)
	}
	if len(assigned.Stores) != 1 || assigned.Stores[0].StoreID != storeOneID {
		t.Fatalf("assigned stores leaked disabled/cross-tenant stores: %#v", assigned.Stores)
	}
	if len(assigned.Menus) != 1 || assigned.Menus[0].Code != rootCode || len(assigned.Menus[0].Children) != 2 {
		t.Fatalf("menu ancestor or grants missing: %#v", assigned.Menus)
	}
	if reflect.DeepEqual(assigned.Permissions, []string{foreignCode, readCode, writeCode}) {
		t.Fatalf("cross-tenant/disabled role permission leaked: %#v", assigned.Permissions)
	}

	tenantWide, err := authorizationService.GetAuthorization(ctx, tenantID, tenantUserID)
	if err != nil {
		t.Fatal(err)
	}
	if tenantWide.DataScope != DataScopeTenant || len(tenantWide.Stores) != 2 ||
		tenantWide.Stores[0].StoreID != storeOneID || tenantWide.Stores[1].StoreID != storeTwoID {
		t.Fatalf("tenant scope stores = %#v scope=%s", tenantWide.Stores, tenantWide.DataScope)
	}
	allowed, err := authorizationService.CanAccessStore(ctx, tenantID, assignedUserID, foreignStoreID)
	if err != nil || allowed {
		t.Fatalf("cross-tenant store visible: allowed=%v err=%v", allowed, err)
	}
}
