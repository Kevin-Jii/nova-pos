package identity

import (
	"context"
	"database/sql"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

const menuSelectColumns = "id,COALESCE(parent_id,'') parent_id,code,name,route,icon,COALESCE(permission_code,'') permission_code,menu_type AS type,sort_order,visible,COALESCE(NULLIF(audience,''),'all') audience"

type MenuCatalogMySQLRepository struct{}

// NewMenuCatalogMySQLRepository 构造平台菜单目录的 MySQL 仓储。
func NewMenuCatalogMySQLRepository() *MenuCatalogMySQLRepository {
	return &MenuCatalogMySQLRepository{}
}

// ListAllMenus 查询全部菜单定义。
func (r *MenuCatalogMySQLRepository) ListAllMenus(ctx context.Context) ([]model.ManagedMenu, error) {
	var items []model.ManagedMenu
	if err := g.DB().GetScan(ctx, &items, "SELECT "+menuSelectColumns+" FROM menus ORDER BY sort_order,code,id"); err != nil {
		return nil, gerror.Wrap(err, "查询菜单定义")
	}
	if items == nil {
		return []model.ManagedMenu{}, nil
	}
	return items, nil
}

// GetMenu 按 ID 查询菜单，不存在时返回空。
func (r *MenuCatalogMySQLRepository) GetMenu(ctx context.Context, menuID string) (*model.ManagedMenu, error) {
	var item model.ManagedMenu
	err := g.DB().GetScan(ctx, &item, "SELECT "+menuSelectColumns+" FROM menus WHERE id=?", menuID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, gerror.Wrap(err, "查询菜单")
	}
	if item.ID == "" {
		return nil, nil
	}
	return &item, nil
}

// CodeExists 判断指定菜单编码是否已被占用。
func (r *MenuCatalogMySQLRepository) CodeExists(ctx context.Context, code string) (bool, error) {
	value, err := g.DB().GetValue(ctx, "SELECT 1 FROM menus WHERE code=? LIMIT 1", code)
	if err != nil {
		return false, gerror.Wrap(err, "检查菜单编码")
	}
	return !value.IsEmpty(), nil
}

// PermissionExists 判断指定权限编码是否存在。
func (r *MenuCatalogMySQLRepository) PermissionExists(ctx context.Context, code string) (bool, error) {
	value, err := g.DB().GetValue(ctx, "SELECT 1 FROM permissions WHERE code=? LIMIT 1", code)
	if err != nil {
		return false, gerror.Wrap(err, "检查权限码")
	}
	return !value.IsEmpty(), nil
}

// CreateMenu 插入一条菜单记录。
func (r *MenuCatalogMySQLRepository) CreateMenu(ctx context.Context, menu model.ManagedMenu) error {
	_, err := g.DB().Exec(ctx, `
		INSERT INTO menus (id, parent_id, code, name, route, icon, permission_code, menu_type, sort_order, visible, audience)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, menu.ID, nullableMenuString(menu.ParentID), menu.Code, menu.Name, menu.Route, menu.Icon, nullableMenuString(menu.PermissionCode), menu.Type, menu.SortOrder, boolToTinyint(menu.Visible), menu.Audience)
	if err != nil {
		return managementWriteError(err, "创建菜单")
	}
	return nil
}

// UpdateMenu 按 ID 更新菜单字段。
func (r *MenuCatalogMySQLRepository) UpdateMenu(ctx context.Context, menu model.ManagedMenu) error {
	result, err := g.DB().Exec(ctx, `
		UPDATE menus
		SET parent_id=?, name=?, route=?, icon=?, permission_code=?, menu_type=?, sort_order=?, visible=?, audience=?
		WHERE id=?
	`, nullableMenuString(menu.ParentID), menu.Name, menu.Route, menu.Icon, nullableMenuString(menu.PermissionCode), menu.Type, menu.SortOrder, boolToTinyint(menu.Visible), menu.Audience, menu.ID)
	if err != nil {
		return managementWriteError(err, "更新菜单")
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return fail(consts.CodeNotFound, "菜单不存在")
	}
	return nil
}

// CountChildren 统计指定菜单的直接子菜单数量。
func (r *MenuCatalogMySQLRepository) CountChildren(ctx context.Context, menuID string) (int, error) {
	value, err := g.DB().GetValue(ctx, "SELECT COUNT(1) FROM menus WHERE parent_id=?", menuID)
	if err != nil {
		return 0, gerror.Wrap(err, "统计子菜单")
	}
	return value.Int(), nil
}

// CountRoleReferences 统计有多少角色引用了指定菜单。
func (r *MenuCatalogMySQLRepository) CountRoleReferences(ctx context.Context, menuID string) (int, error) {
	value, err := g.DB().GetValue(ctx, "SELECT COUNT(1) FROM role_menus WHERE menu_id=?", menuID)
	if err != nil {
		return 0, gerror.Wrap(err, "统计菜单角色引用")
	}
	return value.Int(), nil
}

// DeleteMenu 删除指定菜单记录。
func (r *MenuCatalogMySQLRepository) DeleteMenu(ctx context.Context, menuID string) error {
	result, err := g.DB().Exec(ctx, "DELETE FROM menus WHERE id=?", menuID)
	if err != nil {
		return managementWriteError(err, "删除菜单")
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return fail(consts.CodeNotFound, "菜单不存在")
	}
	return nil
}

// GrantMenuToSuperAdmins 把新菜单授权给全部内置超级管理员角色。
func (r *MenuCatalogMySQLRepository) GrantMenuToSuperAdmins(ctx context.Context, menuID string, ancestorIDs []string) error {
	ids := uniqueMenuIDs(append([]string{menuID}, ancestorIDs...))
	if len(ids) == 0 {
		return nil
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, id := range ids {
			if _, err := tx.Ctx(ctx).Exec(`
				INSERT INTO role_menus (tenant_id, role_id, menu_id)
				SELECT r.tenant_id, r.id, ?
				FROM roles r
				WHERE r.code = 'super_admin' AND r.built_in = 1 AND r.status = 1
				ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id)
			`, id); err != nil {
				return managementWriteError(err, "向超级管理员授予菜单")
			}
		}
		return nil
	})
}

// ListPermissionOptions 列出可供菜单绑定的权限选项。
func (r *MenuCatalogMySQLRepository) ListPermissionOptions(ctx context.Context) ([]model.ManagedPermission, error) {
	var items []model.ManagedPermission
	if err := g.DB().GetScan(ctx, &items, "SELECT id,code,name,module,description FROM permissions ORDER BY module,code,id"); err != nil {
		return nil, gerror.Wrap(err, "查询权限定义")
	}
	if items == nil {
		return []model.ManagedPermission{}, nil
	}
	return items, nil
}

// nullableMenuString 空字符串转为 SQL NULL，否则返回原值。
func nullableMenuString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// boolToTinyint 把布尔值转换为 TinyInt 的 1 或 0。
func boolToTinyint(value bool) int {
	if value {
		return 1
	}
	return 0
}

// uniqueMenuIDs 去除菜单 ID 列表中的重复项。
func uniqueMenuIDs(values []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
