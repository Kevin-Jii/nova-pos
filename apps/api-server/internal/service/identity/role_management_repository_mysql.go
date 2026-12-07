package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

var _ RoleManagementRepository = (*MySQLRepository)(nil)

type managedRoleRow struct {
	ID, Code, Name, DataScope string
	BuiltIn                   bool
	Status                    uint
	MemberCount               int `orm:"member_count"`
	CreatedAt, UpdatedAt      time.Time
}

// ListManagedRoleDetails 按关键字和状态分页查询租户角色及其权限摘要。
func (r *MySQLRepository) ListManagedRoleDetails(ctx context.Context, tenantID string, in ListManagedRolesInput) (out model.ManagedRolePage, err error) {
	// 内置超级管理员（super_admin）默认拥有全部权限、不在角色页维护，列表中不返回。
	where, args := " WHERE r.tenant_id=? AND NOT (r.built_in=1 AND r.code=?)", []any{tenantID, builtInSuperAdminCode}
	if in.Keyword != "" {
		where += " AND (r.code LIKE ? OR r.name LIKE ?)"
		keyword := "%" + escapeLike(in.Keyword) + "%"
		args = append(args, keyword, keyword)
	}
	if in.Status != 0 {
		where += " AND r.status=?"
		args = append(args, in.Status)
	}
	var count struct{ Total int }
	if err = g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM roles r"+where, args...); err != nil {
		return out, gerror.Wrap(err, "统计受管角色")
	}
	args = append(args, in.PageSize, (in.Page-1)*in.PageSize)
	var rows []managedRoleRow
	query := "SELECT r.id,r.code,r.name,r.data_scope,r.built_in,r.status,r.created_at,r.updated_at," +
		"(SELECT COUNT(*) FROM user_roles ur WHERE ur.tenant_id=r.tenant_id AND ur.role_id=r.id) member_count " +
		"FROM roles r" + where + " ORDER BY r.built_in DESC,r.name,r.id LIMIT ? OFFSET ?"
	if err = g.DB().GetScan(ctx, &rows, query, args...); err != nil {
		return out, gerror.Wrap(err, "查询受管角色")
	}
	out = model.ManagedRolePage{Items: make([]model.ManagedRoleDetail, 0, len(rows)), Page: in.Page, PageSize: in.PageSize, Total: count.Total}
	for _, row := range rows {
		detail, loadErr := r.loadManagedRole(ctx, tenantID, row.ID)
		if loadErr != nil {
			return model.ManagedRolePage{}, loadErr
		}
		if detail != nil {
			out.Items = append(out.Items, *detail)
		}
	}
	return out, nil
}

// GetManagedRole 按 ID 查询角色详情，不存在时返回空。
func (r *MySQLRepository) GetManagedRole(ctx context.Context, tenantID, roleID string) (*model.ManagedRoleDetail, error) {
	return r.loadManagedRole(ctx, tenantID, roleID)
}

// loadManagedRole 加载角色及其已绑定的权限、菜单和成员信息。
func (r *MySQLRepository) loadManagedRole(ctx context.Context, tenantID, roleID string) (*model.ManagedRoleDetail, error) {
	var row managedRoleRow
	err := g.DB().GetScan(ctx, &row, "SELECT r.id,r.code,r.name,r.data_scope,r.built_in,r.status,r.created_at,r.updated_at,"+
		"(SELECT COUNT(*) FROM user_roles ur WHERE ur.tenant_id=r.tenant_id AND ur.role_id=r.id) member_count "+
		"FROM roles r WHERE r.tenant_id=? AND r.id=?", tenantID, roleID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "获取受管角色")
	}
	permissions, err := listRolePermissions(ctx, tenantID, roleID)
	if err != nil {
		return nil, err
	}
	menus, err := listRoleMenus(ctx, tenantID, roleID)
	if err != nil {
		return nil, err
	}
	return &model.ManagedRoleDetail{
		ManagedRole: model.ManagedRole{ID: row.ID, Code: row.Code, Name: row.Name, DataScope: row.DataScope, BuiltIn: row.BuiltIn, Status: row.Status, MemberCount: row.MemberCount, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt},
		Permissions: permissions,
		Menus:       menus,
		MemberCount: row.MemberCount,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

// CreateManagedRole 在事务中写入角色并可同时绑定权限和菜单，同时记审计。
func (r *MySQLRepository) CreateManagedRole(ctx context.Context, actor ManagementActor, value model.ManagedRole, permissionIDs, menuIDs []string, autoMenus bool, requestID string) (out *model.ManagedRoleDetail, err error) {
	tenantID, actorID := actor.TenantID, actor.UserID
	_ = actorID
	err = dao.Roles.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := validatePermissionIDs(ctx, tx, permissionIDs); err != nil {
			return err
		}
		resolvedMenus, err := resolveRoleMenuIDs(ctx, tx, permissionIDs, menuIDs, autoMenus)
		if err != nil {
			return err
		}
		if _, e := tx.Ctx(ctx).Exec("INSERT INTO roles (id,tenant_id,code,name,data_scope,built_in,status) VALUES (?,?,?,?,?,0,1)", value.ID, tenantID, value.Code, value.Name, value.DataScope); e != nil {
			return managementWriteError(e, "创建受管角色")
		}
		if err = replaceRoleGrantRows(ctx, tx, tenantID, value.ID, permissionIDs, resolvedMenus); err != nil {
			return err
		}
		return insertRoleAudit(ctx, tx, tenantID, actor, "role.created", value.ID, requestID, nil, roleAuditData{Code: value.Code, Name: value.Name, DataScope: value.DataScope, Status: value.Status, PermissionIDs: permissionIDs, MenuIDs: resolvedMenus})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedRole(ctx, tenantID, value.ID)
}

// UpdateManagedRole 锁定角色后更新名称和数据范围等字段，并记审计。
func (r *MySQLRepository) UpdateManagedRole(ctx context.Context, actor ManagementActor, roleID, name, dataScope, requestID string) (out *model.ManagedRoleDetail, err error) {
	tenantID, actorID := actor.TenantID, actor.UserID
	_ = actorID
	err = dao.Roles.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedRole(ctx, tx, tenantID, roleID)
		if e != nil {
			return e
		}
		if isBuiltInSuperAdmin(before.Code, before.BuiltIn) && dataScope != DataScopeTenant {
			return fail(consts.CodeForbidden, "不能修改内置超级管理员的数据范围")
		}
		if isBuiltInStoreAdmin(before.Code, before.BuiltIn) && dataScope != DataScopeAssignedStores {
			return fail(consts.CodeForbidden, "不能修改内置门店管理员的数据范围")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE roles SET name=?,data_scope=? WHERE tenant_id=? AND id=?", name, dataScope, tenantID, roleID); e != nil {
			return managementWriteError(e, "更新受管角色")
		}
		after := before
		after.Name, after.DataScope = name, dataScope
		if before.DataScope != dataScope {
			if e = bumpAndRevokeRoleMembers(ctx, tx, tenantID, roleID); e != nil {
				return e
			}
		}
		return insertRoleAudit(ctx, tx, tenantID, actor, "role.updated", roleID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedRole(ctx, tenantID, roleID)
}

// SetManagedRoleStatus 锁定角色后更新启用状态；停用时提升成员令牌版本并撤销会话。
func (r *MySQLRepository) SetManagedRoleStatus(ctx context.Context, actor ManagementActor, roleID string, status uint, requestID string) (out *model.ManagedRoleDetail, err error) {
	tenantID, actorID := actor.TenantID, actor.UserID
	_ = actorID
	err = dao.Roles.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedRole(ctx, tx, tenantID, roleID)
		if e != nil {
			return e
		}
		if isBuiltInSuperAdmin(before.Code, before.BuiltIn) && status == 2 {
			return fail(consts.CodeForbidden, "不能停用内置超级管理员角色")
		}
		if isBuiltInStoreAdmin(before.Code, before.BuiltIn) && status == 2 {
			return fail(consts.CodeForbidden, "不能停用内置门店管理员角色")
		}
		if before.Status == status {
			return insertRoleAudit(ctx, tx, tenantID, actor, "role.status.changed", roleID, requestID, before, before)
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE roles SET status=? WHERE tenant_id=? AND id=?", status, tenantID, roleID); e != nil {
			return managementWriteError(e, "变更受管角色状态")
		}
		if e = bumpAndRevokeRoleMembers(ctx, tx, tenantID, roleID); e != nil {
			return e
		}
		after := before
		after.Status = status
		return insertRoleAudit(ctx, tx, tenantID, actor, "role.status.changed", roleID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedRole(ctx, tenantID, roleID)
}

// ReplaceManagedRoleGrants 锁定角色后替换其权限和菜单绑定，并记审计。
func (r *MySQLRepository) ReplaceManagedRoleGrants(ctx context.Context, actor ManagementActor, roleID string, permissionIDs, menuIDs []string, autoMenus bool, requestID string) (out *model.ManagedRoleDetail, err error) {
	tenantID, actorID := actor.TenantID, actor.UserID
	_ = actorID
	err = dao.Roles.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedRole(ctx, tx, tenantID, roleID)
		if e != nil {
			return e
		}
		if isBuiltInSuperAdmin(before.Code, before.BuiltIn) {
			return fail(consts.CodeForbidden, "不能修改内置超级管理员的权限")
		}
		if e = validatePermissionIDs(ctx, tx, permissionIDs); e != nil {
			return e
		}
		resolvedMenus, e := resolveRoleMenuIDs(ctx, tx, permissionIDs, menuIDs, autoMenus)
		if e != nil {
			return e
		}
		beforePermissions, e := currentIDs(ctx, tx, "SELECT permission_id id FROM role_permissions WHERE tenant_id=? AND role_id=? ORDER BY permission_id FOR UPDATE", tenantID, roleID)
		if e != nil {
			return e
		}
		beforeMenus, e := currentIDs(ctx, tx, "SELECT menu_id id FROM role_menus WHERE tenant_id=? AND role_id=? ORDER BY menu_id FOR UPDATE", tenantID, roleID)
		if e != nil {
			return e
		}
		if sameIDs(beforePermissions, permissionIDs) && sameIDs(beforeMenus, resolvedMenus) {
			return insertRoleAudit(ctx, tx, tenantID, actor, "role.permissions.replaced", roleID, requestID, roleAuditData{PermissionIDs: beforePermissions, MenuIDs: beforeMenus}, roleAuditData{PermissionIDs: beforePermissions, MenuIDs: beforeMenus})
		}
		if e = replaceRoleGrantRows(ctx, tx, tenantID, roleID, permissionIDs, resolvedMenus); e != nil {
			return e
		}
		if e = bumpAndRevokeRoleMembers(ctx, tx, tenantID, roleID); e != nil {
			return e
		}
		return insertRoleAudit(ctx, tx, tenantID, actor, "role.permissions.replaced", roleID, requestID, roleAuditData{PermissionIDs: beforePermissions, MenuIDs: beforeMenus}, roleAuditData{PermissionIDs: permissionIDs, MenuIDs: resolvedMenus})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedRole(ctx, tenantID, roleID)
}

// ListManagedRoleMembers 分页列出指定角色的成员。
func (r *MySQLRepository) ListManagedRoleMembers(ctx context.Context, tenantID, roleID string, in ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	if err := requireManagedRoleExists(ctx, tenantID, roleID); err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	return listRoleUsers(ctx, tenantID, roleID, in, false)
}

// ListManagedRoleMemberCandidates 分页列出可加入指定角色的用户。
func (r *MySQLRepository) ListManagedRoleMemberCandidates(ctx context.Context, tenantID, roleID string, in ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	if err := requireManagedRoleExists(ctx, tenantID, roleID); err != nil {
		return model.ManagedRoleMemberPage{}, err
	}
	return listRoleUsers(ctx, tenantID, roleID, in, true)
}

// AddManagedRoleMember 校验用户有效后把其加入角色，并记审计。
func (r *MySQLRepository) AddManagedRoleMember(ctx context.Context, actor ManagementActor, roleID, userID, requestID string) (out *model.ManagedRoleDetail, err error) {
	tenantID, actorID := actor.TenantID, actor.UserID
	_ = actorID
	err = dao.Roles.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		role, e := lockManagedRole(ctx, tx, tenantID, roleID)
		if e != nil {
			return e
		}
		if role.Status != 1 {
			return fail(consts.CodeConflict, "不能向已停用角色添加成员")
		}
		if e = requireActiveTenantUser(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		var existing struct{ UserID string }
		if e = tx.Ctx(ctx).GetScan(&existing, "SELECT user_id FROM user_roles WHERE tenant_id=? AND role_id=? AND user_id=? FOR UPDATE", tenantID, roleID, userID); e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "检查角色成员")
		}
		if existing.UserID != "" {
			return insertRoleAudit(ctx, tx, tenantID, actor, "role.member.added", roleID, requestID, map[string]any{"userId": userID}, map[string]any{"userId": userID})
		}
		if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_roles (tenant_id,user_id,role_id) VALUES (?,?,?)", tenantID, userID, roleID); e != nil {
			return managementWriteError(e, "加入角色成员")
		}
		if e = bumpAndRevoke(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertRoleAudit(ctx, tx, tenantID, actor, "role.member.added", roleID, requestID, nil, map[string]any{"userId": userID})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedRole(ctx, tenantID, roleID)
}

// RemoveManagedRoleMember 把用户从角色中移除，必要时撤销其会话，并记审计。
func (r *MySQLRepository) RemoveManagedRoleMember(ctx context.Context, actor ManagementActor, roleID, userID, requestID string) (out *model.ManagedRoleDetail, err error) {
	tenantID, actorID := actor.TenantID, actor.UserID
	_ = actorID
	err = dao.Roles.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		role, e := lockManagedRole(ctx, tx, tenantID, roleID)
		if e != nil {
			return e
		}
		var existing struct{ UserID string }
		if e = tx.Ctx(ctx).GetScan(&existing, "SELECT user_id FROM user_roles WHERE tenant_id=? AND role_id=? AND user_id=? FOR UPDATE", tenantID, roleID, userID); e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "检查角色成员")
		}
		if existing.UserID == "" {
			return fail(consts.CodeNotFound, "未找到角色成员")
		}
		if isBuiltInSuperAdmin(role.Code, role.BuiltIn) {
			var count struct{ Total int }
			if e = tx.Ctx(ctx).GetScan(&count, "SELECT COUNT(*) total FROM user_roles ur JOIN users u ON u.tenant_id=ur.tenant_id AND u.id=ur.user_id WHERE ur.tenant_id=? AND ur.role_id=? AND u.status=1 FOR UPDATE", tenantID, roleID); e != nil {
				return gerror.Wrap(e, "统计超级管理员成员")
			}
			var member struct{ Status uint }
			if e = tx.Ctx(ctx).GetScan(&member, "SELECT status FROM users WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, userID); e != nil && !errors.Is(e, sql.ErrNoRows) {
				return gerror.Wrap(e, "锁定角色成员")
			}
			if member.Status == 1 && count.Total <= 1 {
				return fail(consts.CodeForbidden, "不能移出最后一个超级管理员")
			}
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM user_roles WHERE tenant_id=? AND role_id=? AND user_id=?", tenantID, roleID, userID); e != nil {
			return managementWriteError(e, "移出角色成员")
		}
		if e = bumpAndRevoke(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertRoleAudit(ctx, tx, tenantID, actor, "role.member.removed", roleID, requestID, map[string]any{"userId": userID}, nil)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedRole(ctx, tenantID, roleID)
}

// GetPermissionTree 查询全部权限和菜单并组装成权限树。
func (r *MySQLRepository) GetPermissionTree(ctx context.Context) (model.PermissionTree, error) {
	var permissions []model.ManagedPermission
	if err := g.DB().GetScan(ctx, &permissions, "SELECT id,code,name,module,description FROM permissions ORDER BY module,code,id"); err != nil {
		return model.PermissionTree{}, gerror.Wrap(err, "查询权限定义")
	}
	modules := make([]model.PermissionModule, 0)
	index := map[string]int{}
	for _, permission := range permissions {
		idx, ok := index[permission.Module]
		if !ok {
			idx = len(modules)
			index[permission.Module] = idx
			modules = append(modules, model.PermissionModule{Module: permission.Module, Name: permissionModuleName(permission.Module), Permissions: []model.ManagedPermission{}})
		}
		modules[idx].Permissions = append(modules[idx].Permissions, permission)
	}
	var menus []model.ManagedMenu
	if err := g.DB().GetScan(ctx, &menus, "SELECT id,COALESCE(parent_id,'') parent_id,code,name,route,icon,COALESCE(permission_code,'') permission_code,menu_type AS type,sort_order,visible,COALESCE(NULLIF(audience,''),'all') audience FROM menus WHERE COALESCE(NULLIF(audience,''),'all') IN ('tenant','all') ORDER BY sort_order,code,id"); err != nil {
		return model.PermissionTree{}, gerror.Wrap(err, "查询菜单定义")
	}
	if menus == nil {
		menus = []model.ManagedMenu{}
	}
	return model.PermissionTree{Modules: modules, Menus: menus}, nil
}

type roleAuditData struct {
	Code          string   `json:"code,omitempty"`
	Name          string   `json:"name,omitempty"`
	DataScope     string   `json:"dataScope,omitempty"`
	BuiltIn       bool     `json:"-"`
	Status        uint     `json:"status,omitempty"`
	PermissionIDs []string `json:"permissionIds,omitempty"`
	MenuIDs       []string `json:"menuIds,omitempty"`
}

// lockManagedRole 在事务中锁定并查询指定角色，不存在时返回未找到。
func lockManagedRole(ctx context.Context, tx gdb.TX, tenantID, roleID string) (roleAuditData, error) {
	var row struct {
		Code, Name, DataScope string
		BuiltIn               bool
		Status                uint
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT code,name,data_scope,built_in,status FROM roles WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, roleID)
	if errors.Is(err, sql.ErrNoRows) || row.Code == "" {
		return roleAuditData{}, fail(consts.CodeNotFound)
	}
	if err != nil {
		return roleAuditData{}, gerror.Wrap(err, "锁定受管角色")
	}
	return roleAuditData{Code: row.Code, Name: row.Name, DataScope: row.DataScope, Status: row.Status, BuiltIn: row.BuiltIn}, nil
}

// requireManagedRoleExists 确认指定角色存在，否则返回未找到。
func requireManagedRoleExists(ctx context.Context, tenantID, roleID string) error {
	var row struct{ ID string }
	err := g.DB().GetScan(ctx, &row, "SELECT id FROM roles WHERE tenant_id=? AND id=?", tenantID, roleID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return fail(consts.CodeNotFound)
	}
	if err != nil {
		return gerror.Wrap(err, "校验受管角色")
	}
	return nil
}

// requireActiveTenantUser 确认指定用户存在且为启用状态。
func requireActiveTenantUser(ctx context.Context, tx gdb.TX, tenantID, userID string) error {
	var row struct {
		ID     string
		Status uint
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT id,status FROM users WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, userID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return fail(consts.CodeNotFound, "未找到员工")
	}
	if err != nil {
		return gerror.Wrap(err, "校验角色成员")
	}
	if row.Status != 1 {
		return fail(consts.CodeConflict, "只能将已启用员工加入角色")
	}
	return nil
}

// listRoleUsers 查询角色成员或可加入候选人的分页列表。
func listRoleUsers(ctx context.Context, tenantID, roleID string, in ListRoleMembersInput, candidates bool) (out model.ManagedRoleMemberPage, err error) {
	join := " FROM users u"
	where, args := " WHERE u.tenant_id=?", []any{tenantID}
	if candidates {
		join += " LEFT JOIN user_roles ur ON ur.tenant_id=u.tenant_id AND ur.user_id=u.id AND ur.role_id=?"
		where += " AND ur.user_id IS NULL AND u.status=1"
	} else {
		join += " JOIN user_roles ur ON ur.tenant_id=u.tenant_id AND ur.user_id=u.id AND ur.role_id=?"
	}
	args = append([]any{roleID}, args...)
	if in.Keyword != "" {
		where += " AND (u.username LIKE ? OR u.display_name LIKE ? OR u.phone LIKE ?)"
		keyword := "%" + escapeLike(in.Keyword) + "%"
		args = append(args, keyword, keyword, keyword)
	}
	var count struct{ Total int }
	if err = g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total"+join+where, args...); err != nil {
		return out, gerror.Wrap(err, "统计角色成员")
	}
	args = append(args, in.PageSize, (in.Page-1)*in.PageSize)
	var rows []struct {
		ID, Username, DisplayName, Phone string
		Status                           uint
		LastLoginAt                      *time.Time `orm:"last_login_at"`
		CreatedAt                        time.Time
	}
	if err = g.DB().GetScan(ctx, &rows, "SELECT u.id,u.username,u.display_name,COALESCE(u.phone,'') phone,u.status,u.last_login_at,u.created_at"+join+where+" ORDER BY u.display_name,u.id LIMIT ? OFFSET ?", args...); err != nil {
		return out, gerror.Wrap(err, "查询角色成员")
	}
	out = model.ManagedRoleMemberPage{Items: make([]model.ManagedRoleMember, 0, len(rows)), Page: in.Page, PageSize: in.PageSize, Total: count.Total}
	for _, row := range rows {
		out.Items = append(out.Items, model.ManagedRoleMember{ID: row.ID, Username: row.Username, DisplayName: row.DisplayName, Phone: row.Phone, Status: row.Status, LastLoginAt: row.LastLoginAt, CreatedAt: row.CreatedAt})
	}
	return out, nil
}

// listRolePermissions 列出角色已绑定的权限。
func listRolePermissions(ctx context.Context, tenantID, roleID string) ([]model.ManagedPermission, error) {
	var items []model.ManagedPermission
	err := g.DB().GetScan(ctx, &items, "SELECT p.id,p.code,p.name,p.module,p.description FROM permissions p JOIN role_permissions rp ON rp.permission_id=p.id WHERE rp.tenant_id=? AND rp.role_id=? ORDER BY p.module,p.code,p.id", tenantID, roleID)
	if err != nil {
		return nil, gerror.Wrap(err, "查询角色权限")
	}
	if items == nil {
		return []model.ManagedPermission{}, nil
	}
	return items, nil
}

// listRoleMenus 列出角色已绑定的菜单。
func listRoleMenus(ctx context.Context, tenantID, roleID string) ([]model.ManagedMenu, error) {
	var items []model.ManagedMenu
	err := g.DB().GetScan(ctx, &items, "SELECT m.id,COALESCE(m.parent_id,'') parent_id,m.code,m.name,m.route,m.icon,COALESCE(m.permission_code,'') permission_code,m.menu_type AS type,m.sort_order,m.visible,COALESCE(NULLIF(m.audience,''),'all') audience FROM menus m JOIN role_menus rm ON rm.menu_id=m.id WHERE rm.tenant_id=? AND rm.role_id=? ORDER BY m.sort_order,m.code,m.id", tenantID, roleID)
	if err != nil {
		return nil, gerror.Wrap(err, "查询角色菜单")
	}
	if items == nil {
		return []model.ManagedMenu{}, nil
	}
	return items, nil
}

// validatePermissionIDs 校验权限 ID 均存在且数量匹配。
func validatePermissionIDs(ctx context.Context, tx gdb.TX, ids []string) error {
	for _, id := range ids {
		var row struct{ ID string }
		err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM permissions WHERE id=? FOR UPDATE", id)
		if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到权限")
		}
		if err != nil {
			return gerror.Wrap(err, "校验角色权限")
		}
	}
	return nil
}

// resolveRoleMenuIDs 解析并补齐角色菜单 ID，必要时包含祖先菜单。
func resolveRoleMenuIDs(ctx context.Context, tx gdb.TX, permissionIDs, menuIDs []string, autoMenus bool) ([]string, error) {
	if !autoMenus {
		for _, id := range menuIDs {
			var row struct{ ID string }
			err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM menus WHERE id=? FOR UPDATE", id)
			if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
				return nil, fail(consts.CodeNotFound, "未找到菜单")
			}
			if err != nil {
				return nil, gerror.Wrap(err, "校验角色菜单")
			}
		}
		return menuIDs, nil
	}
	if len(permissionIDs) == 0 {
		return []string{}, nil
	}
	var rows []struct {
		ID, ParentID, PermissionCode string
		Visible                      bool
	}
	if err := tx.Ctx(ctx).GetScan(&rows, "SELECT id,COALESCE(parent_id,'') parent_id,COALESCE(permission_code,'') permission_code,visible FROM menus"); err != nil {
		return nil, gerror.Wrap(err, "加载菜单定义")
	}
	var codes []struct{ Code string }
	if err := tx.Ctx(ctx).GetScan(&codes, "SELECT code FROM permissions WHERE id IN (?)", permissionIDs); err != nil {
		return nil, gerror.Wrap(err, "加载权限编码")
	}
	allowed := map[string]struct{}{}
	for _, code := range codes {
		allowed[code.Code] = struct{}{}
	}
	byID := map[string]struct {
		ParentID string
		Visible  bool
	}{}
	selected := map[string]struct{}{}
	for _, row := range rows {
		byID[row.ID] = struct {
			ParentID string
			Visible  bool
		}{ParentID: row.ParentID, Visible: row.Visible}
		if row.Visible && row.PermissionCode != "" {
			if _, ok := allowed[row.PermissionCode]; ok {
				selected[row.ID] = struct{}{}
			}
		}
	}
	for id := range selected {
		for parentID := byID[id].ParentID; parentID != ""; parentID = byID[parentID].ParentID {
			parent, ok := byID[parentID]
			if !ok || !parent.Visible {
				break
			}
			selected[parentID] = struct{}{}
		}
	}
	out := make([]string, 0, len(selected))
	for id := range selected {
		out = append(out, id)
	}
	sort.Strings(out)
	return out, nil
}

// replaceRoleGrantRows 先删除再写入角色的权限和菜单绑定行。
func replaceRoleGrantRows(ctx context.Context, tx gdb.TX, tenantID, roleID string, permissionIDs, menuIDs []string) error {
	if _, err := tx.Ctx(ctx).Exec("DELETE FROM role_permissions WHERE tenant_id=? AND role_id=?", tenantID, roleID); err != nil {
		return managementWriteError(err, "清除角色权限")
	}
	for _, id := range permissionIDs {
		if _, err := tx.Ctx(ctx).Exec("INSERT INTO role_permissions (tenant_id,role_id,permission_id) VALUES (?,?,?)", tenantID, roleID, id); err != nil {
			return managementWriteError(err, "分配角色权限")
		}
	}
	if _, err := tx.Ctx(ctx).Exec("DELETE FROM role_menus WHERE tenant_id=? AND role_id=?", tenantID, roleID); err != nil {
		return managementWriteError(err, "清除角色菜单")
	}
	for _, id := range menuIDs {
		if _, err := tx.Ctx(ctx).Exec("INSERT INTO role_menus (tenant_id,role_id,menu_id) VALUES (?,?,?)", tenantID, roleID, id); err != nil {
			return managementWriteError(err, "分配角色菜单")
		}
	}
	return nil
}

// bumpAndRevokeRoleMembers 提升角色成员的令牌版本并撤销其有效会话。
func bumpAndRevokeRoleMembers(ctx context.Context, tx gdb.TX, tenantID, roleID string) error {
	var rows []struct{ UserID string }
	if err := tx.Ctx(ctx).GetScan(&rows, "SELECT user_id FROM user_roles WHERE tenant_id=? AND role_id=? FOR UPDATE", tenantID, roleID); err != nil {
		return gerror.Wrap(err, "加载角色成员")
	}
	for _, row := range rows {
		if err := bumpAndRevoke(ctx, tx, tenantID, row.UserID); err != nil {
			return err
		}
	}
	return nil
}

// insertRoleAudit 写入角色管理审计事件。
func insertRoleAudit(ctx context.Context, tx gdb.TX, tenantID string, actor ManagementActor, action, roleID, requestID string, before, after any) error {
	encode := func(v any) (any, error) {
		if v == nil {
			return nil, nil
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	}
	beforeJSON, err := encode(before)
	if err != nil {
		return gerror.Wrap(err, "编码角色审计变更前数据")
	}
	afterJSON, err := encode(after)
	if err != nil {
		return gerror.Wrap(err, "编码角色审计变更后数据")
	}
	var actorUserID, platformActorID any
	if actor.Platform {
		platformActorID = actor.UserID
	} else {
		actorUserID = actor.UserID
	}
	_, err = tx.Ctx(ctx).Exec("INSERT INTO audit_events (id,tenant_id,store_id,actor_user_id,platform_actor_id,action,resource_type,resource_id,request_id,before_data,after_data) VALUES (?,?,NULL,?,?,?,?,?,?,?,?)", ulid.Make().String(), tenantID, actorUserID, platformActorID, action, "role", roleID, requestID, beforeJSON, afterJSON)
	return managementWriteError(err, "写入角色审计记录")
}

// permissionModuleName 根据权限编码推导所属模块名称。
func permissionModuleName(module string) string {
	switch module {
	case "identity":
		return "身份与权限"
	case "catalog":
		return "菜单商品"
	case "dining":
		return "桌台"
	case "order":
		return "订单"
	case "shift":
		return "班次"
	case "payment":
		return "支付"
	case "refund":
		return "退款"
	case "audit":
		return "审计"
	case "store":
		return "门店设置"
	case "printer":
		return "打印机"
	default:
		return module
	}
}
