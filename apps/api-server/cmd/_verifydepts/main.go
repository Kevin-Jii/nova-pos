package main

import (
	"context"
	"fmt"
	"os"

	"api-server/internal/bootstrap"
	"api-server/internal/databaseconfig"

	"github.com/gogf/gf/v2/frame/g"
	_ "github.com/gogf/gf/v2/contrib/drivers/mysql/v2"
)

// main 诊断用命令，打印迁移版本、departments 表以及部门相关权限是否就绪。
func main() {
	if err := bootstrap.LoadLocalEnvironment(); err != nil {
		fmt.Fprintf(os.Stderr, "加载本地 .env 失败：%v\n", err)
		os.Exit(1)
	}
	if _, err := databaseconfig.DSNFromEnvironment(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	var version int
	if err := g.DB().GetScan(ctx, &version, "SELECT version_id FROM goose_db_version WHERE is_applied=1 ORDER BY id DESC LIMIT 1"); err != nil {
		fmt.Fprintf(os.Stderr, "查询版本失败：%v\n", err)
		os.Exit(1)
	}
	fmt.Printf("goose_version=%d\n", version)

	var table struct{ Name string }
	_ = g.DB().GetScan(ctx, &table, "SELECT table_name name FROM information_schema.tables WHERE table_schema=DATABASE() AND table_name='departments'")
	fmt.Printf("departments_table=%s\n", table.Name)

	var col struct{ Field, Type, Null string }
	_ = g.DB().GetScan(ctx, &col, "SELECT column_name Field, column_type Type, is_nullable `Null` FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='users' AND column_name='department_id'")
	fmt.Printf("users.department_id type=%s nullable=%s\n", col.Type, col.Null)

	var perms []struct{ ID, Code, Name, Module string }
	_ = g.DB().GetScan(ctx, &perms, "SELECT id,code,name,module FROM permissions WHERE code LIKE 'department.%' ORDER BY code")
	for _, p := range perms {
		fmt.Printf("permission id_len=%d id=%s code=%s name=%s module=%s\n", len(p.ID), p.ID, p.Code, p.Name, p.Module)
	}

	var grants []struct{ Role, Code string; N int }
	_ = g.DB().GetScan(ctx, &grants, `
SELECT r.code role, p.code, COUNT(*) n
FROM role_permissions rp
JOIN roles r ON r.tenant_id=rp.tenant_id AND r.id=rp.role_id
JOIN permissions p ON p.id=rp.permission_id
WHERE p.code LIKE 'department.%%'
GROUP BY r.code, p.code
ORDER BY r.code, p.code`)
	for _, g := range grants {
		fmt.Printf("grant role=%s perm=%s count=%d\n", g.Role, g.Code, g.N)
	}

	var menus []struct {
		ID, ParentID, Code, Name, Route, Icon, PermissionCode, MenuType, Audience string
		SortOrder, Visible, IDLen, ParentLen                                      int
	}
	_ = g.DB().GetScan(ctx, &menus, `
SELECT id, CHAR_LENGTH(id) id_len, COALESCE(parent_id,'') parent_id, CHAR_LENGTH(COALESCE(parent_id,'')) parent_len,
       code,name,route,icon,COALESCE(permission_code,'') permission_code, menu_type, sort_order, visible, audience
FROM menus WHERE code='menu.departments'`)
	for _, m := range menus {
		fmt.Printf("menu id=%s id_len=%d parent=%s parent_len=%d code=%s name=%s route=%s icon=%s perm=%s type=%s sort=%d visible=%d audience=%s\n",
			m.ID, m.IDLen, m.ParentID, m.ParentLen, m.Code, m.Name, m.Route, m.Icon, m.PermissionCode, m.MenuType, m.SortOrder, m.Visible, m.Audience)
	}

	var roleMenus []struct{ Role string; N int }
	_ = g.DB().GetScan(ctx, &roleMenus, `
SELECT r.code role, COUNT(*) n
FROM role_menus rm
JOIN roles r ON r.tenant_id=rm.tenant_id AND r.id=rm.role_id
JOIN menus m ON m.id=rm.menu_id
WHERE m.code='menu.departments'
GROUP BY r.code
ORDER BY r.code`)
	for _, r := range roleMenus {
		fmt.Printf("role_menus role=%s count=%d\n", r.Role, r.N)
	}

	var ancestors []struct{ Role, Menu string; N int }
	_ = g.DB().GetScan(ctx, &ancestors, `
SELECT r.code role, m.code menu, COUNT(*) n
FROM role_menus rm
JOIN roles r ON r.tenant_id=rm.tenant_id AND r.id=rm.role_id
JOIN menus m ON m.id=rm.menu_id
WHERE m.code IN ('menu.org','menu.departments')
  AND r.code IN ('super_admin','store_admin','cashier')
GROUP BY r.code, m.code
ORDER BY r.code, m.code`)
	for _, r := range ancestors {
		fmt.Printf("ancestor role=%s menu=%s count=%d\n", r.Role, r.Menu, r.N)
	}

	var tenants, depts int
	_ = g.DB().GetScan(ctx, &tenants, "SELECT COUNT(*) FROM tenants")
	_ = g.DB().GetScan(ctx, &depts, "SELECT COUNT(*) FROM departments")
	fmt.Printf("tenants=%d departments_rows=%d\n", tenants, depts)
}
