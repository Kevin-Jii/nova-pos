package identity

import (
	"context"
	"os"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// TestMySQLRoleManagementRepository 在测试库上验证角色管理仓储的增改与授权写入；未配置 DSN 时跳过。
func TestMySQLRoleManagementRepository(t *testing.T) {
	dsn := os.Getenv("NOVA_POS_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("NOVA_POS_TEST_DATABASE_DSN is not set")
	}
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	ctx := context.Background()
	if err := dao.Roles.DB().PingMaster(); err != nil {
		t.Fatal(err)
	}

	var (
		suffix          = ulid.Make().String()
		tenantID        = ulid.Make().String()
		foreignTenantID = ulid.Make().String()
		actorID         = ulid.Make().String()
		memberID        = ulid.Make().String()
		secondAdminID   = ulid.Make().String()
		foreignUserID   = ulid.Make().String()
		superRoleID     = ulid.Make().String()
		directoryMenuID = ulid.Make().String()
		pageMenuID      = ulid.Make().String()
	)

	t.Cleanup(func() {
		ids := []string{tenantID, foreignTenantID}
		_, _ = dao.AuthSessions.Ctx(ctx).WhereIn(dao.AuthSessions.Columns().TenantId, ids).Delete()
		_, _ = dao.AuditEvents.Ctx(ctx).WhereIn(dao.AuditEvents.Columns().TenantId, ids).Delete()
		_, _ = dao.RolePermissions.Ctx(ctx).WhereIn(dao.RolePermissions.Columns().TenantId, ids).Delete()
		_, _ = dao.RoleMenus.Ctx(ctx).WhereIn(dao.RoleMenus.Columns().TenantId, ids).Delete()
		_, _ = dao.UserRoles.Ctx(ctx).WhereIn(dao.UserRoles.Columns().TenantId, ids).Delete()
		_, _ = dao.UserStoreScopes.Ctx(ctx).WhereIn(dao.UserStoreScopes.Columns().TenantId, ids).Delete()
		_, _ = dao.Users.Ctx(ctx).WhereIn(dao.Users.Columns().TenantId, ids).Delete()
		_, _ = dao.Roles.Ctx(ctx).WhereIn(dao.Roles.Columns().TenantId, ids).Delete()
		_, _ = dao.Stores.Ctx(ctx).WhereIn(dao.Stores.Columns().TenantId, ids).Delete()
		_, _ = dao.Tenants.Ctx(ctx).WhereIn(dao.Tenants.Columns().Id, ids).Delete()
		_, _ = dao.Menus.Ctx(ctx).Where(dao.Menus.Columns().Id, pageMenuID).Delete()
		_, _ = dao.Menus.Ctx(ctx).Where(dao.Menus.Columns().Id, directoryMenuID).Delete()
	})
	mustInsert := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	permissionID := func(code string) string {
		t.Helper()
		var row struct{ ID string }
		if err := g.DB().GetScan(ctx, &row, "SELECT id FROM permissions WHERE code=?", code); err != nil || row.ID == "" {
			t.Fatalf("测试数据库缺少权限 %s：%v", code, err)
		}
		return row.ID
	}
	readPermissionID := permissionID("user.read")
	createPermissionID := permissionID("user.create")

	for _, tenant := range []do.Tenants{
		{Id: tenantID, Code: "roles-" + suffix, Name: "角色管理测试租户", Status: activeStatus},
		{Id: foreignTenantID, Code: "roles-foreign-" + suffix, Name: "其他角色管理租户", Status: activeStatus},
	} {
		_, err := dao.Tenants.Ctx(ctx).Data(tenant).Insert()
		mustInsert(err)
	}
	passwordHash, err := HashPassword("integration-password")
	mustInsert(err)
	for _, user := range []do.Users{
		{Id: actorID, TenantId: tenantID, Username: "owner", DisplayName: "店主", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
		{Id: memberID, TenantId: tenantID, Username: "cashier", DisplayName: "收银员", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
		{Id: secondAdminID, TenantId: tenantID, Username: "owner-2", DisplayName: "第二管理员", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
		{Id: foreignUserID, TenantId: foreignTenantID, Username: "foreign", DisplayName: "其他员工", PasswordHash: passwordHash, Status: activeStatus, TokenVersion: 1},
	} {
		_, err = dao.Users.Ctx(ctx).Data(user).Insert()
		mustInsert(err)
	}
	_, err = dao.Roles.Ctx(ctx).Data(do.Roles{Id: superRoleID, TenantId: tenantID, Code: "super_admin", Name: "超级管理员", DataScope: DataScopeTenant, BuiltIn: 1, Status: activeStatus}).Insert()
	mustInsert(err)
	_, err = dao.UserRoles.Ctx(ctx).Data(do.UserRoles{TenantId: tenantID, UserId: actorID, RoleId: superRoleID}).Insert()
	mustInsert(err)
	_, err = dao.Menus.Ctx(ctx).Data(do.Menus{Id: directoryMenuID, Code: "admin-" + suffix, Name: "组织", Route: "", MenuType: "directory", SortOrder: 1, Visible: 1}).Insert()
	mustInsert(err)
	_, err = dao.Menus.Ctx(ctx).Data(do.Menus{Id: pageMenuID, ParentId: directoryMenuID, Code: "admin-users-" + suffix, Name: "员工", Route: "/users", PermissionCode: "user.read", MenuType: "page", SortOrder: 2, Visible: 1}).Insert()
	mustInsert(err)

	repository := NewMySQLRepository()
	actor := ManagementActor{TenantID: tenantID, UserID: actorID}
	created, err := repository.CreateManagedRole(ctx, actor, model.ManagedRole{ID: ulid.Make().String(), Code: "cashier", Name: "收银员", DataScope: DataScopeSelf, Status: activeStatus}, []string{readPermissionID}, nil, true, "request-create")
	if err != nil {
		t.Fatal(err)
	}
	if created.Code != "cashier" || created.DataScope != DataScopeSelf || created.BuiltIn || len(created.Permissions) != 1 || created.Permissions[0].ID != readPermissionID {
		t.Fatalf("测试未通过：参数1=%#v", created)
	}
	menuIDs := map[string]bool{}
	for _, menu := range created.Menus {
		menuIDs[menu.ID] = true
	}
	if !menuIDs[pageMenuID] || !menuIDs[directoryMenuID] {
		t.Fatalf("自动同步菜单失败：参数1=%#v", created.Menus)
	}
	foreignView, err := repository.GetManagedRole(ctx, foreignTenantID, created.ID)
	if err != nil || foreignView != nil {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", foreignView, err)
	}

	if _, err = repository.CreateManagedRole(ctx, actor, model.ManagedRole{ID: ulid.Make().String(), Code: "cashier", Name: "重复", DataScope: DataScopeTenant, Status: activeStatus}, nil, nil, false, "request-dup"); gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("测试未通过：参数1=%v", err)
	}

	updated, err := repository.UpdateManagedRole(ctx, actor, created.ID, "一线收银", DataScopeAssignedStores, "request-update")
	if err != nil || updated.Name != "一线收银" || updated.DataScope != DataScopeAssignedStores {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", updated, err)
	}

	added, err := repository.AddManagedRoleMember(ctx, actor, created.ID, memberID, "request-add")
	if err != nil || added.MemberCount != 1 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", added, err)
	}
	if _, err = repository.AddManagedRoleMember(ctx, actor, created.ID, foreignUserID, "request-foreign"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	members, err := repository.ListManagedRoleMembers(ctx, tenantID, created.ID, ListRoleMembersInput{Page: 1, PageSize: 20})
	if err != nil || members.Total != 1 || members.Items[0].ID != memberID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", members, err)
	}
	candidates, err := repository.ListManagedRoleMemberCandidates(ctx, tenantID, created.ID, ListRoleMembersInput{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range candidates.Items {
		if item.ID == memberID || item.ID == foreignUserID {
			t.Fatalf("测试未通过：参数1=%#v", candidates.Items)
		}
	}

	assertSensitive := func(name, userID string, mutate func() error) {
		t.Helper()
		var before struct{ TokenVersion uint }
		if scanErr := dao.Users.Ctx(ctx).Fields("token_version").Where(do.Users{Id: userID, TenantId: tenantID}).Scan(&before); scanErr != nil {
			t.Fatal(scanErr)
		}
		sessionID := ulid.Make().String()
		_, insertErr := dao.AuthSessions.Ctx(ctx).Data(do.AuthSessions{
			Id: sessionID, TenantId: tenantID, UserId: userID, RefreshTokenHash: HashRefreshToken(name + suffix + userID),
			TokenVersion: before.TokenVersion, ExpiresAt: gtime.New(time.Now().UTC().Add(time.Hour)),
		}).Insert()
		mustInsert(insertErr)
		if mutationErr := mutate(); mutationErr != nil {
			t.Fatalf("测试未通过：参数1=%s，参数2=%v", name, mutationErr)
		}
		var after struct{ TokenVersion uint }
		if scanErr := dao.Users.Ctx(ctx).Fields("token_version").Where(do.Users{Id: userID, TenantId: tenantID}).Scan(&after); scanErr != nil {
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
	assertSensitive("grants", memberID, func() error {
		_, mutationErr := repository.ReplaceManagedRoleGrants(ctx, actor, created.ID, []string{readPermissionID, createPermissionID}, nil, true, "request-grants")
		return mutationErr
	})
	assertSensitive("status", memberID, func() error {
		_, mutationErr := repository.SetManagedRoleStatus(ctx, actor, created.ID, 2, "request-status")
		return mutationErr
	})
	if _, err = repository.AddManagedRoleMember(ctx, actor, created.ID, secondAdminID, "request-disabled"); gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("停用角色不能添加成员：参数1=%v", err)
	}
	if _, err = repository.SetManagedRoleStatus(ctx, actor, created.ID, 1, "request-enable"); err != nil {
		t.Fatal(err)
	}
	assertSensitive("remove-member", memberID, func() error {
		_, mutationErr := repository.RemoveManagedRoleMember(ctx, actor, created.ID, memberID, "request-remove")
		return mutationErr
	})

	if _, err = repository.SetManagedRoleStatus(ctx, actor, superRoleID, 2, "request-super-disable"); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = repository.UpdateManagedRole(ctx, actor, superRoleID, "超级管理员", DataScopeSelf, "request-super-scope"); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = repository.ReplaceManagedRoleGrants(ctx, actor, superRoleID, []string{readPermissionID}, nil, true, "request-super-grants"); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = repository.RemoveManagedRoleMember(ctx, actor, superRoleID, actorID, "request-last-admin"); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = repository.AddManagedRoleMember(ctx, actor, superRoleID, secondAdminID, "request-add-admin"); err != nil {
		t.Fatal(err)
	}
	if _, err = repository.RemoveManagedRoleMember(ctx, actor, superRoleID, secondAdminID, "request-remove-admin"); err != nil {
		t.Fatal(err)
	}
	if _, err = repository.RemoveManagedRoleMember(ctx, actor, superRoleID, actorID, "request-last-admin-again"); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("测试未通过：参数1=%v", err)
	}

	renamed, err := repository.UpdateManagedRole(ctx, actor, superRoleID, "内置超级管理员", DataScopeTenant, "request-super-name")
	if err != nil || renamed.Name != "内置超级管理员" || renamed.DataScope != DataScopeTenant {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", renamed, err)
	}

	page, err := repository.ListManagedRoleDetails(ctx, tenantID, ListManagedRolesInput{Page: 1, PageSize: 20})
	if err != nil || page.Total != 2 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", page, err)
	}
	tree, err := repository.GetPermissionTree(ctx)
	if err != nil || len(tree.Modules) == 0 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", tree, err)
	}

	var audits []struct{ Action, ResourceType, ResourceID string }
	if err = g.DB().GetScan(ctx, &audits, "SELECT action,resource_type,resource_id FROM audit_events WHERE tenant_id=? AND resource_type='role'", tenantID); err != nil || len(audits) == 0 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", audits, err)
	}
	seen := map[string]bool{}
	for _, audit := range audits {
		seen[audit.Action] = true
		if audit.ResourceType != "role" {
			t.Fatalf("测试未通过：参数1=%#v", audit)
		}
	}
	for _, action := range []string{"role.created", "role.updated", "role.permissions.replaced", "role.status.changed", "role.member.added", "role.member.removed"} {
		if !seen[action] {
			t.Fatalf("缺少审计动作：%s，已有=%v", action, seen)
		}
	}
}
