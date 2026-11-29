package identity

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// TestMySQLRepositoryLifecycle 在测试库上验证身份仓储的登录会话生命周期；未配置 DSN 时跳过。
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
	missing, err := repository.FindUsersByUsername(ctx, "missing-user")
	if err != nil || len(missing) != 0 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", missing, err)
	}
	users, err := repository.FindUsersByUsername(ctx, "cashier")
	var user *model.UserIdentity
	for i := range users {
		if users[i].ID == userID {
			user = &users[i]
			break
		}
	}
	if err != nil || user == nil {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", users, err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	session := model.AuthSession{
		ID: ulid.Make().String(), TenantID: tenantID, UserID: userID,
		RefreshTokenHash: HashRefreshToken("refresh-one"), TokenVersion: 1,
		DeviceID: "pos-test", ExpiresAt: now.Add(time.Hour),
	}
	if err = repository.CreateLoginSession(ctx, session, now); err != nil {
		t.Fatal(err)
	}
	var lastLogin struct{ LastLoginAt *time.Time }
	if err = dao.Users.Ctx(ctx).Fields("last_login_at").Where(do.Users{Id: userID, TenantId: tenantID}).Scan(&lastLogin); err != nil {
		t.Fatal(err)
	}
	if lastLogin.LastLoginAt == nil || !lastLogin.LastLoginAt.Equal(now) {
		t.Fatalf("测试未通过：参数1=%v，参数2=%s", lastLogin.LastLoginAt, now)
	}
	loaded, err := repository.FindSessionByRefreshHash(ctx, session.RefreshTokenHash)
	if err != nil || loaded == nil || loaded.ID != session.ID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", loaded, err)
	}
	var lastUsed struct{ LastUsedAt *time.Time }
	if err = dao.AuthSessions.Ctx(ctx).Fields("last_used_at").Where(do.AuthSessions{Id: session.ID}).Scan(&lastUsed); err != nil {
		t.Fatal(err)
	}
	if lastUsed.LastUsedAt == nil || !lastUsed.LastUsedAt.Equal(now) {
		t.Fatalf("测试未通过：参数1=%v，参数2=%s", lastUsed.LastUsedAt, now)
	}
	stale := session
	stale.ID = ulid.Make().String()
	stale.RefreshTokenHash = HashRefreshToken("stale-login")
	stale.TokenVersion++
	if err = repository.CreateLoginSession(ctx, stale, now.Add(time.Minute)); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	unchanged := &struct{ LastLoginAt *time.Time }{}
	if err = dao.Users.Ctx(ctx).Fields("last_login_at").Where(do.Users{Id: userID, TenantId: tenantID}).Scan(unchanged); err != nil {
		t.Fatal(err)
	}
	if unchanged.LastLoginAt == nil || !unchanged.LastLoginAt.Equal(now) {
		t.Fatalf("测试未通过：参数1=%v", unchanged.LastLoginAt)
	}
	loadedByID, err := repository.FindSessionByID(ctx, session.ID)
	if err != nil || loadedByID == nil || loadedByID.RefreshTokenHash != session.RefreshTokenHash {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", loadedByID, err)
	}
	newHash := HashRefreshToken("refresh-two")
	rotated, err := repository.RotateRefreshToken(ctx, session.ID, session.RefreshTokenHash, newHash, now, now.Add(2*time.Hour))
	if err != nil || !rotated {
		t.Fatalf("测试未通过：参数1=%v，参数2=%v", rotated, err)
	}
	rotated, err = repository.RotateRefreshToken(ctx, session.ID, session.RefreshTokenHash, HashRefreshToken("replay"), now, now.Add(2*time.Hour))
	if err != nil || rotated {
		t.Fatalf("测试未通过：参数1=%v，参数2=%v", rotated, err)
	}
	if err = repository.RevokeSession(ctx, session.ID, now); err != nil {
		t.Fatal(err)
	}
	loaded, err = repository.FindSessionByRefreshHash(ctx, newHash)
	if err != nil || loaded == nil || loaded.RevokedAt == nil {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", loaded, err)
	}
}

// TestMySQLAuthorizationRepository 在测试库上验证授权仓储的角色、权限和门店查询；未配置 DSN 时跳过。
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
		{TenantId: tenantID, UserId: assignedUserID, RoleId: foreignRoleID}, // 按设计使用不一致的租户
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
		{TenantId: tenantID, UserId: assignedUserID, StoreId: foreignStoreID}, // 按设计使用不一致的租户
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
		t.Fatalf("测试未通过：参数1=%s", assigned.DataScope)
	}
	if !reflect.DeepEqual(assigned.Permissions, []string{readCode, writeCode}) {
		t.Fatalf("测试未通过：参数1=%#v", assigned.Permissions)
	}
	if len(assigned.Stores) != 1 || assigned.Stores[0].StoreID != storeOneID {
		t.Fatalf("测试未通过：参数1=%#v", assigned.Stores)
	}
	if len(assigned.Menus) != 1 || assigned.Menus[0].Code != rootCode || len(assigned.Menus[0].Children) != 2 {
		t.Fatalf("测试未通过：参数1=%#v", assigned.Menus)
	}
	if reflect.DeepEqual(assigned.Permissions, []string{foreignCode, readCode, writeCode}) {
		t.Fatalf("测试未通过：参数1=%#v", assigned.Permissions)
	}

	tenantWide, err := authorizationService.GetAuthorization(ctx, tenantID, tenantUserID)
	if err != nil {
		t.Fatal(err)
	}
	if tenantWide.DataScope != DataScopeTenant || len(tenantWide.Stores) != 2 ||
		tenantWide.Stores[0].StoreID != storeOneID || tenantWide.Stores[1].StoreID != storeTwoID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%s", tenantWide.Stores, tenantWide.DataScope)
	}
	allowed, err := authorizationService.CanAccessStore(ctx, tenantID, assignedUserID, foreignStoreID)
	if err != nil || allowed {
		t.Fatalf("测试未通过：参数1=%v，参数2=%v", allowed, err)
	}
}

// TestMySQLUserManagementRepository 在测试库上验证用户管理仓储的增改与绑定；未配置 DSN 时跳过。
func TestMySQLUserManagementRepository(t *testing.T) {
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
		suffix             = ulid.Make().String()
		tenantID           = ulid.Make().String()
		foreignTenantID    = ulid.Make().String()
		actorID            = ulid.Make().String()
		foreignActorID     = ulid.Make().String()
		managedUserID      = ulid.Make().String()
		foreignUserID      = ulid.Make().String()
		roleID             = ulid.Make().String()
		replacementRoleID  = ulid.Make().String()
		disabledRoleID     = ulid.Make().String()
		superRoleID        = ulid.Make().String()
		foreignRoleID      = ulid.Make().String()
		storeID            = ulid.Make().String()
		replacementStoreID = ulid.Make().String()
		disabledStoreID    = ulid.Make().String()
		foreignStoreID     = ulid.Make().String()
	)

	t.Cleanup(func() {
		ids := []string{tenantID, foreignTenantID}
		_, _ = dao.AuthSessions.Ctx(ctx).WhereIn(dao.AuthSessions.Columns().TenantId, ids).Delete()
		_, _ = dao.AuditEvents.Ctx(ctx).WhereIn(dao.AuditEvents.Columns().TenantId, ids).Delete()
		_, _ = dao.UserStoreScopes.Ctx(ctx).WhereIn(dao.UserStoreScopes.Columns().TenantId, ids).Delete()
		_, _ = dao.UserRoles.Ctx(ctx).WhereIn(dao.UserRoles.Columns().TenantId, ids).Delete()
		_, _ = dao.Users.Ctx(ctx).WhereIn(dao.Users.Columns().TenantId, ids).Delete()
		_, _ = dao.Roles.Ctx(ctx).WhereIn(dao.Roles.Columns().TenantId, ids).Delete()
		_, _ = dao.Stores.Ctx(ctx).WhereIn(dao.Stores.Columns().TenantId, ids).Delete()
		_, _ = dao.Tenants.Ctx(ctx).WhereIn(dao.Tenants.Columns().Id, ids).Delete()
	})
	mustInsert := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tenant := range []do.Tenants{
		{Id: tenantID, Code: "users-" + suffix, Name: "用户管理测试租户", Status: activeStatus},
		{Id: foreignTenantID, Code: "users-foreign-" + suffix, Name: "其他用户管理租户", Status: activeStatus},
	} {
		_, err := dao.Tenants.Ctx(ctx).Data(tenant).Insert()
		mustInsert(err)
	}
	passwordHash, err := HashPassword("integration-password")
	mustInsert(err)
	for _, user := range []do.Users{
		{Id: actorID, TenantId: tenantID, Username: "manager", DisplayName: "管理员", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
		{Id: foreignActorID, TenantId: foreignTenantID, Username: "manager", DisplayName: "其他管理员", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
		{Id: foreignUserID, TenantId: foreignTenantID, Username: "foreign-user", DisplayName: "其他员工", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
	} {
		_, err = dao.Users.Ctx(ctx).Data(user).Insert()
		mustInsert(err)
	}
	for _, role := range []do.Roles{
		{Id: roleID, TenantId: tenantID, Code: "cashier", Name: "收银员", DataScope: DataScopeAssignedStores, Status: activeStatus},
		{Id: replacementRoleID, TenantId: tenantID, Code: "supervisor", Name: "主管", DataScope: DataScopeTenant, Status: activeStatus},
		{Id: disabledRoleID, TenantId: tenantID, Code: "disabled", Name: "停用角色", DataScope: DataScopeTenant, Status: 2},
		{Id: superRoleID, TenantId: tenantID, Code: "super_admin", Name: "超级管理员", DataScope: DataScopeTenant, BuiltIn: 1, Status: activeStatus},
		{Id: foreignRoleID, TenantId: foreignTenantID, Code: "foreign", Name: "其他角色", DataScope: DataScopeTenant, Status: activeStatus},
	} {
		_, err = dao.Roles.Ctx(ctx).Data(role).Insert()
		mustInsert(err)
	}
	_, err = dao.UserRoles.Ctx(ctx).Data(do.UserRoles{TenantId: tenantID, UserId: actorID, RoleId: superRoleID}).Insert()
	mustInsert(err)

	for _, store := range []do.Stores{
		{Id: storeID, TenantId: tenantID, Code: "S1", Name: "一店", Status: activeStatus},
		{Id: replacementStoreID, TenantId: tenantID, Code: "S2", Name: "二店", Status: activeStatus},
		{Id: disabledStoreID, TenantId: tenantID, Code: "SD", Name: "停用店", Status: 2},
		{Id: foreignStoreID, TenantId: foreignTenantID, Code: "SF", Name: "其他店", Status: activeStatus},
	} {
		_, err = dao.Stores.Ctx(ctx).Data(store).Insert()
		mustInsert(err)
	}

	repository := NewMySQLRepository()
	created, err := repository.CreateManagedUser(ctx, tenantID, actorID, model.ManagedUser{
		ID: managedUserID, Username: "cashier-one", DisplayName: "收银员一", Phone: "13800000001", Status: activeStatus,
	}, passwordHash, []string{roleID}, []string{storeID}, "request-create")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != managedUserID || len(created.Roles) != 1 || created.Roles[0].ID != roleID || len(created.Stores) != 1 || created.Stores[0].ID != storeID {
		t.Fatalf("测试未通过：参数1=%#v", created)
	}
	got, err := repository.GetManagedUser(ctx, tenantID, managedUserID)
	if err != nil || got == nil || got.Username != "cashier-one" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", got, err)
	}
	foreignView, err := repository.GetManagedUser(ctx, foreignTenantID, managedUserID)
	if err != nil || foreignView != nil {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", foreignView, err)
	}
	hiddenSuperAdmin, err := repository.GetManagedUser(ctx, tenantID, actorID)
	if err != nil || hiddenSuperAdmin != nil {
		t.Fatalf("超级管理员按 ID 读取也必须隐藏：参数1=%#v，参数2=%v", hiddenSuperAdmin, err)
	}
	if _, err = repository.UpdateManagedUser(ctx, tenantID, actorID, actorID, "不可修改", "", "", "request-hidden"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("超级管理员按 ID 修改必须表现为未找到：参数1=%v", err)
	}
	if _, err = repository.SetManagedUserStatus(ctx, tenantID, actorID, actorID, 2, "request-hidden"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("超级管理员按 ID 启停必须表现为未找到：参数1=%v", err)
	}
	if err = repository.ResetManagedUserPassword(ctx, tenantID, actorID, actorID, passwordHash, "request-hidden"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("超级管理员按 ID 重置密码必须表现为未找到：参数1=%v", err)
	}
	if _, err = repository.ReplaceManagedUserRoles(ctx, tenantID, actorID, actorID, []string{superRoleID}, "request-hidden"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("超级管理员按 ID 替换角色必须表现为未找到：参数1=%v", err)
	}
	if _, err = repository.ReplaceManagedUserStores(ctx, tenantID, actorID, actorID, []string{storeID}, "request-hidden"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("超级管理员按 ID 替换门店必须表现为未找到：参数1=%v", err)
	}
	page, err := repository.ListManagedUsers(ctx, tenantID, ListManagedUsersInput{Page: 1, PageSize: 20})
	if err != nil || page.Total != 1 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", page, err)
	}
	for _, item := range page.Items {
		if item.ID == foreignUserID || item.ID == actorID {
			t.Fatalf("测试未通过：参数1=%#v", page.Items)
		}
	}
	roles, err := repository.ListManagedRoles(ctx, tenantID)
	if err != nil || len(roles) != 2 || roles[0].ID == disabledRoleID || roles[0].ID == superRoleID || roles[0].ID == foreignRoleID || roles[1].ID == disabledRoleID || roles[1].ID == superRoleID || roles[1].ID == foreignRoleID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", roles, err)
	}
	stores, err := repository.ListManagedStores(ctx, tenantID)
	if err != nil || len(stores) != 2 || stores[0].ID == disabledStoreID || stores[0].ID == foreignStoreID || stores[1].ID == disabledStoreID || stores[1].ID == foreignStoreID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", stores, err)
	}

	updated, err := repository.UpdateManagedUser(ctx, tenantID, actorID, managedUserID, "收银员甲", "13900000001", "", "request-update")
	if err != nil || updated.DisplayName != "收银员甲" || updated.Phone != "13900000001" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", updated, err)
	}
	var version struct{ TokenVersion uint }
	if err = dao.Users.Ctx(ctx).Fields("token_version").Where(do.Users{Id: managedUserID, TenantId: tenantID}).Scan(&version); err != nil || version.TokenVersion != 1 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%v", version.TokenVersion, err)
	}

	assertSensitiveMutation := func(name string, mutate func() error) {
		t.Helper()
		var before struct{ TokenVersion uint }
		if scanErr := dao.Users.Ctx(ctx).Fields("token_version").Where(do.Users{Id: managedUserID, TenantId: tenantID}).Scan(&before); scanErr != nil {
			t.Fatal(scanErr)
		}
		sessionID := ulid.Make().String()
		_, insertErr := dao.AuthSessions.Ctx(ctx).Data(do.AuthSessions{
			Id: sessionID, TenantId: tenantID, UserId: managedUserID, RefreshTokenHash: HashRefreshToken(name + suffix),
			TokenVersion: before.TokenVersion, ExpiresAt: gtime.New(time.Now().UTC().Add(time.Hour)),
		}).Insert()
		mustInsert(insertErr)
		if mutationErr := mutate(); mutationErr != nil {
			t.Fatalf("测试未通过：参数1=%s，参数2=%v", name, mutationErr)
		}
		var after struct{ TokenVersion uint }
		if scanErr := dao.Users.Ctx(ctx).Fields("token_version").Where(do.Users{Id: managedUserID, TenantId: tenantID}).Scan(&after); scanErr != nil {
			t.Fatal(scanErr)
		}
		if after.TokenVersion != before.TokenVersion+1 {
			t.Fatalf("测试未通过：参数1=%s，参数2=%d，参数3=%d", name, after.TokenVersion, before.TokenVersion+1)
		}
		var session struct{ RevokedAt *time.Time }
		if scanErr := dao.AuthSessions.Ctx(ctx).Fields("revoked_at").Where(do.AuthSessions{Id: sessionID}).Scan(&session); scanErr != nil {
			t.Fatal(scanErr)
		}
		if session.RevokedAt == nil {
			t.Fatalf("测试未通过：参数1=%s", name)
		}
	}
	assertSensitiveMutation("status", func() error {
		_, mutationErr := repository.SetManagedUserStatus(ctx, tenantID, actorID, managedUserID, 2, "request-status")
		return mutationErr
	})
	newPasswordHash, err := HashPassword("new-integration-password")
	mustInsert(err)
	assertSensitiveMutation("password", func() error {
		return repository.ResetManagedUserPassword(ctx, tenantID, actorID, managedUserID, newPasswordHash, "request-password")
	})
	var passwordRow struct{ PasswordHash string }
	if err = dao.Users.Ctx(ctx).Fields("password_hash").Where(do.Users{Id: managedUserID, TenantId: tenantID}).Scan(&passwordRow); err != nil || !VerifyPassword(passwordRow.PasswordHash, "new-integration-password") {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	assertSensitiveMutation("roles", func() error {
		value, mutationErr := repository.ReplaceManagedUserRoles(ctx, tenantID, actorID, managedUserID, []string{replacementRoleID}, "request-roles")
		if mutationErr == nil && (len(value.Roles) != 1 || value.Roles[0].ID != replacementRoleID) {
			return errors.New("replacement role not returned")
		}
		return mutationErr
	})
	assertSensitiveMutation("stores", func() error {
		value, mutationErr := repository.ReplaceManagedUserStores(ctx, tenantID, actorID, managedUserID, []string{replacementStoreID}, "request-stores")
		if mutationErr == nil && (len(value.Stores) != 1 || value.Stores[0].ID != replacementStoreID) {
			return errors.New("replacement store not returned")
		}
		return mutationErr
	})

	var audits []struct {
		Action, RequestID string
	}
	if err = dao.AuditEvents.Ctx(ctx).Fields("action,request_id").Where(do.AuditEvents{TenantId: tenantID, ResourceId: managedUserID}).Order("created_at,id").Scan(&audits); err != nil {
		t.Fatal(err)
	}
	wantAudits := map[string]string{
		"user.created": "request-create", "user.updated": "request-update", "user.status.changed": "request-status",
		"user.password.reset": "request-password", "user.roles.replaced": "request-roles", "user.stores.replaced": "request-stores",
	}
	if len(audits) != len(wantAudits) {
		t.Fatalf("测试未通过：参数1=%#v", audits)
	}
	for _, audit := range audits {
		if wantAudits[audit.Action] != audit.RequestID {
			t.Fatalf("测试未通过：参数1=%#v", audit)
		}
	}
}
