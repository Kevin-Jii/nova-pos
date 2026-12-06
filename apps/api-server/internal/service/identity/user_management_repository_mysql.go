package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

var _ ManagementRepository = (*MySQLRepository)(nil)

type managedUserRow struct {
	ID, Username, DisplayName, Phone string
	Status                           uint
	DepartmentID                     string     `orm:"department_id"`
	DepartmentName                   string     `orm:"department_name"`
	LastLoginAt                      *time.Time `orm:"last_login_at"`
	CreatedAt, UpdatedAt             time.Time
}

// ListManagedUsers 按关键字、状态和部门分页查询租户用户。
func (r *MySQLRepository) ListManagedUsers(ctx context.Context, tenantID string, in ListManagedUsersInput) (out model.ManagedUserPage, err error) {
	where, args := " WHERE u.tenant_id=?", []any{tenantID}
	if in.Keyword != "" {
		where += " AND (u.username LIKE ? OR u.display_name LIKE ? OR u.phone LIKE ?)"
		keyword := "%" + escapeLike(in.Keyword) + "%"
		args = append(args, keyword, keyword, keyword)
	}
	if in.Status != 0 {
		where += " AND u.status=?"
		args = append(args, in.Status)
	}
	var count struct{ Total int }
	if err = g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM users u"+where, args...); err != nil {
		return out, gerror.Wrap(err, "统计受管用户")
	}
	args = append(args, in.PageSize, (in.Page-1)*in.PageSize)
	var rows []managedUserRow
	if err = g.DB().GetScan(ctx, &rows, "SELECT u.id,u.username,u.display_name,COALESCE(u.phone,'') phone,u.status,COALESCE(u.department_id,'') department_id,COALESCE(d.name,'') department_name,u.last_login_at,u.created_at,u.updated_at FROM users u LEFT JOIN departments d ON d.id=u.department_id AND d.tenant_id=u.tenant_id"+where+" ORDER BY u.created_at DESC,u.id DESC LIMIT ? OFFSET ?", args...); err != nil {
		return out, gerror.Wrap(err, "查询受管用户")
	}
	out = model.ManagedUserPage{Items: make([]model.ManagedUser, 0, len(rows)), Page: in.Page, PageSize: in.PageSize, Total: count.Total}
	for _, row := range rows {
		user, loadErr := r.loadManagedUser(ctx, tenantID, row.ID)
		if loadErr != nil {
			return model.ManagedUserPage{}, loadErr
		}
		if user != nil {
			out.Items = append(out.Items, *user)
		}
	}
	return out, nil
}

// GetManagedUser 按 ID 查询用户详情，不存在时返回空。
func (r *MySQLRepository) GetManagedUser(ctx context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	return r.loadManagedUser(ctx, tenantID, userID)
}

// loadManagedUser 加载用户及其角色、门店和部门信息。
func (r *MySQLRepository) loadManagedUser(ctx context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	var row managedUserRow
	err := g.DB().GetScan(ctx, &row, "SELECT u.id,u.username,u.display_name,COALESCE(u.phone,'') phone,u.status,COALESCE(u.department_id,'') department_id,COALESCE(d.name,'') department_name,u.last_login_at,u.created_at,u.updated_at FROM users u LEFT JOIN departments d ON d.id=u.department_id AND d.tenant_id=u.tenant_id WHERE u.tenant_id=? AND u.id=?", tenantID, userID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "获取受管用户")
	}
	var roles []model.ManagedRole
	if err = g.DB().GetScan(ctx, &roles, "SELECT r.id,r.code,r.name,r.data_scope,r.built_in,r.status FROM roles r JOIN user_roles ur ON ur.tenant_id=r.tenant_id AND ur.role_id=r.id WHERE ur.tenant_id=? AND ur.user_id=? ORDER BY r.name,r.id", tenantID, userID); err != nil {
		return nil, gerror.Wrap(err, "查询受管用户角色")
	}
	var stores []model.ManagedStore
	if err = g.DB().GetScan(ctx, &stores, "SELECT s.id,s.code,s.name,s.status FROM stores s JOIN user_store_scopes us ON us.tenant_id=s.tenant_id AND us.store_id=s.id WHERE us.tenant_id=? AND us.user_id=? ORDER BY s.name,s.id", tenantID, userID); err != nil {
		return nil, gerror.Wrap(err, "查询受管用户门店")
	}
	return &model.ManagedUser{ID: row.ID, Username: row.Username, DisplayName: row.DisplayName, Phone: row.Phone, Status: row.Status, DepartmentID: row.DepartmentID, DepartmentName: row.DepartmentName, Roles: nonNilRoles(roles), Stores: nonNilStores(stores), LastLoginAt: row.LastLoginAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}, nil
}

// CreateManagedUser 在事务中创建用户并可绑定角色、门店和部门，同时记审计。
func (r *MySQLRepository) CreateManagedUser(ctx context.Context, tenantID, actorID string, value model.ManagedUser, passwordHash string, roleIDs, storeIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := validateRoleIDs(ctx, tx, tenantID, roleIDs); err != nil {
			return err
		}
		if err := rejectSuperAdminAssignment(ctx, tx, tenantID, roleIDs); err != nil {
			return err
		}
		if err := validateStoreIDs(ctx, tx, tenantID, storeIDs); err != nil {
			return err
		}
		var phone any
		if value.Phone != "" {
			phone = value.Phone
		}
		if err := validateUserDepartmentID(ctx, tx, tenantID, value.DepartmentID, ""); err != nil {
			return err
		}
		var departmentID any
		if value.DepartmentID != "" {
			departmentID = value.DepartmentID
		}
		_, e := tx.Ctx(ctx).Exec("INSERT INTO users (id,tenant_id,username,display_name,phone,password_hash,status,token_version,department_id) VALUES (?,?,?,?,?,?,?,1,?)", value.ID, tenantID, value.Username, value.DisplayName, phone, passwordHash, value.Status, departmentID)
		if e != nil {
			return managementWriteError(e, "创建受管用户")
		}
		for _, id := range roleIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_roles (tenant_id,user_id,role_id) VALUES (?,?,?)", tenantID, value.ID, id); e != nil {
				return managementWriteError(e, "分配初始用户角色")
			}
		}
		for _, id := range storeIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_store_scopes (tenant_id,user_id,store_id) VALUES (?,?,?)", tenantID, value.ID, id); e != nil {
				return managementWriteError(e, "分配初始用户门店")
			}
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.created", value.ID, requestID, nil, userAuditData{Username: value.Username, DisplayName: value.DisplayName, Phone: value.Phone, Status: value.Status, DepartmentID: value.DepartmentID, RoleIDs: roleIDs, StoreIDs: storeIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, value.ID)
}

// UpdateManagedUser 锁定用户后更新显示名、手机号和部门等信息，并记审计。
func (r *MySQLRepository) UpdateManagedUser(ctx context.Context, tenantID, actorID, userID, displayName, phone, departmentID, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedUser(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		if e = validateUserDepartmentID(ctx, tx, tenantID, departmentID, before.DepartmentID); e != nil {
			return e
		}
		var phoneValue any
		if phone != "" {
			phoneValue = phone
		}
		var departmentValue any
		if departmentID != "" {
			departmentValue = departmentID
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE users SET display_name=?,phone=?,department_id=? WHERE tenant_id=? AND id=?", displayName, phoneValue, departmentValue, tenantID, userID); e != nil {
			return managementWriteError(e, "更新受管用户")
		}
		after := before
		after.DisplayName, after.Phone, after.DepartmentID = displayName, phone, departmentID
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.updated", userID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// SetManagedUserStatus 锁定用户后更新启用状态；停用时提升令牌版本并撤销会话。
func (r *MySQLRepository) SetManagedUserStatus(ctx context.Context, tenantID, actorID, userID string, status uint, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedUser(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		if before.Status == status {
			return insertManagementAudit(ctx, tx, tenantID, actorID, "user.status.changed", userID, requestID, before, before)
		}
		if status == 2 {
			protected, e := hasBuiltInSuperAdmin(ctx, tx, tenantID, userID)
			if e != nil {
				return e
			}
			if protected {
				return fail(consts.CodeForbidden, "不能禁用内置超级管理员")
			}
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE users SET status=?,token_version=token_version+1 WHERE tenant_id=? AND id=?", status, tenantID, userID); e != nil {
			return managementWriteError(e, "变更受管用户状态")
		}
		if e = revokeManagedUserSessions(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		after := before
		after.Status = status
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.status.changed", userID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// ResetManagedUserPassword 锁定用户后重置密码哈希，并提升令牌版本撤销会话。
func (r *MySQLRepository) ResetManagedUserPassword(ctx context.Context, tenantID, actorID, userID, passwordHash, requestID string) (err error) {
	return dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedUser(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE users SET password_hash=?,token_version=token_version+1 WHERE tenant_id=? AND id=?", passwordHash, tenantID, userID); e != nil {
			return managementWriteError(e, "重置受管用户密码")
		}
		if e = revokeManagedUserSessions(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.password.reset", userID, requestID, map[string]any{"status": before.Status}, map[string]any{"status": before.Status, "sessionsRevoked": true})
	})
}

// ReplaceManagedUserRoles 锁定用户后替换其角色绑定，必要时拒绝分配超级管理员。
func (r *MySQLRepository) ReplaceManagedUserRoles(ctx context.Context, tenantID, actorID, userID string, roleIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, e := lockManagedUser(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		if e := validateRoleIDs(ctx, tx, tenantID, roleIDs); e != nil {
			return e
		}
		before, e := currentIDs(ctx, tx, "SELECT role_id id FROM user_roles WHERE tenant_id=? AND user_id=? ORDER BY role_id FOR UPDATE", tenantID, userID)
		if e != nil {
			return e
		}
		protected, e := hasBuiltInSuperAdmin(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		if !protected {
			if e = rejectSuperAdminAssignment(ctx, tx, tenantID, roleIDs); e != nil {
				return e
			}
		}
		if protected {
			var keeps bool
			for _, id := range roleIDs {
				var row struct{ ID string }
				if e = tx.Ctx(ctx).GetScan(&row, "SELECT id FROM roles WHERE tenant_id=? AND id=? AND code='super_admin' AND built_in=1", tenantID, id); e != nil && !errors.Is(e, sql.ErrNoRows) {
					return gerror.Wrap(e, "校验受保护角色")
				}
				keeps = keeps || row.ID != ""
			}
			if !keeps {
				return fail(consts.CodeForbidden, "不能移除内置超级管理员角色")
			}
		}
		if sameIDs(before, roleIDs) {
			return insertManagementAudit(ctx, tx, tenantID, actorID, "user.roles.replaced", userID, requestID, map[string]any{"roleIds": before}, map[string]any{"roleIds": before})
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM user_roles WHERE tenant_id=? AND user_id=?", tenantID, userID); e != nil {
			return managementWriteError(e, "清除受管用户角色")
		}
		for _, id := range roleIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_roles (tenant_id,user_id,role_id) VALUES (?,?,?)", tenantID, userID, id); e != nil {
				return managementWriteError(e, "分配受管用户角色")
			}
		}
		if e = bumpAndRevoke(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.roles.replaced", userID, requestID, map[string]any{"roleIds": before}, map[string]any{"roleIds": roleIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// ReplaceManagedUserStores 锁定用户后替换其可访问门店绑定。
func (r *MySQLRepository) ReplaceManagedUserStores(ctx context.Context, tenantID, actorID, userID string, storeIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, e := lockManagedUser(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		if e := validateStoreIDs(ctx, tx, tenantID, storeIDs); e != nil {
			return e
		}
		before, e := currentIDs(ctx, tx, "SELECT store_id id FROM user_store_scopes WHERE tenant_id=? AND user_id=? ORDER BY store_id FOR UPDATE", tenantID, userID)
		if e != nil {
			return e
		}
		if sameIDs(before, storeIDs) {
			return insertManagementAudit(ctx, tx, tenantID, actorID, "user.stores.replaced", userID, requestID, map[string]any{"storeIds": before}, map[string]any{"storeIds": before})
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM user_store_scopes WHERE tenant_id=? AND user_id=?", tenantID, userID); e != nil {
			return managementWriteError(e, "清除受管用户门店")
		}
		for _, id := range storeIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_store_scopes (tenant_id,user_id,store_id) VALUES (?,?,?)", tenantID, userID, id); e != nil {
				return managementWriteError(e, "分配受管用户门店")
			}
		}
		if e = bumpAndRevoke(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.stores.replaced", userID, requestID, map[string]any{"storeIds": before}, map[string]any{"storeIds": storeIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// ListManagedRoles 列出本租户可供分配的角色。
func (r *MySQLRepository) ListManagedRoles(ctx context.Context, tenantID string) (out []model.ManagedRole, err error) {
	err = g.DB().GetScan(ctx, &out, "SELECT id,code,name,data_scope,built_in,status FROM roles WHERE tenant_id=? AND status=1 AND NOT (code='super_admin' AND built_in=1) ORDER BY name,id", tenantID)
	if err != nil {
		return nil, gerror.Wrap(err, "查询可分配角色")
	}
	return nonNilRoles(out), nil
}

// ListManagedStores 列出本租户可供分配的门店。
func (r *MySQLRepository) ListManagedStores(ctx context.Context, tenantID string) (out []model.ManagedStore, err error) {
	err = g.DB().GetScan(ctx, &out, "SELECT id,code,name,status FROM stores WHERE tenant_id=? AND status=1 ORDER BY name,id", tenantID)
	if err != nil {
		return nil, gerror.Wrap(err, "查询可分配门店")
	}
	return nonNilStores(out), nil
}

type userAuditData struct {
	Username     string   `json:"username,omitempty"`
	DisplayName  string   `json:"displayName"`
	Phone        string   `json:"phone,omitempty"`
	Status       uint     `json:"status"`
	DepartmentID string   `json:"departmentId,omitempty"`
	RoleIDs      []string `json:"roleIds,omitempty"`
	StoreIDs     []string `json:"storeIds,omitempty"`
}

// lockManagedUser 在事务中锁定并查询指定用户，不存在时返回未找到。
func lockManagedUser(ctx context.Context, tx gdb.TX, tenantID, userID string) (userAuditData, error) {
	var row struct {
		Username, DisplayName, Phone, DepartmentID string
		Status                                     uint
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT u.username,u.display_name,COALESCE(u.phone,'') phone,u.status,COALESCE(u.department_id,'') department_id FROM users u WHERE u.tenant_id=? AND u.id=? FOR UPDATE", tenantID, userID)
	if errors.Is(err, sql.ErrNoRows) || row.Username == "" {
		return userAuditData{}, fail(consts.CodeNotFound)
	}
	if err != nil {
		return userAuditData{}, gerror.Wrap(err, "锁定受管用户")
	}
	return userAuditData{Username: row.Username, DisplayName: row.DisplayName, Phone: row.Phone, Status: row.Status, DepartmentID: row.DepartmentID}, nil
}

// validateUserDepartmentID 校验所属部门存在且可用，空部门则跳过。
func validateUserDepartmentID(ctx context.Context, tx gdb.TX, tenantID, departmentID, currentID string) error {
	if departmentID == "" {
		return nil
	}
	var row struct {
		ID     string
		Status uint
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT id,status FROM departments WHERE tenant_id=? AND id=?", tenantID, departmentID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return gerror.Wrap(err, "校验员工部门")
	}
	if row.ID == "" {
		return fail(consts.CodeNotFound, "部门不存在或不属于当前餐厅")
	}
	if row.Status != DepartmentStatusEnabled && departmentID != currentID {
		return fail(consts.CodeConflict, "不能将员工归属到已停用的部门")
	}
	return nil
}

// rejectSuperAdminAssignment 禁止把内置超级管理员角色分配给普通用户管理流程。
func rejectSuperAdminAssignment(ctx context.Context, tx gdb.TX, tenantID string, ids []string) error {
	for _, id := range ids {
		var row struct{ ID string }
		err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM roles WHERE tenant_id=? AND id=? AND code='super_admin' AND built_in=1", tenantID, id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return gerror.Wrap(err, "检查受保护角色分配")
		}
		if row.ID != "" {
			return fail(consts.CodeForbidden, "不能分配内置超级管理员角色")
		}
	}
	return nil
}

// validateRoleIDs 校验角色 ID 均属于当前租户且数量匹配。
func validateRoleIDs(ctx context.Context, tx gdb.TX, tenantID string, ids []string) error {
	for _, id := range ids {
		var row struct{ ID string }
		err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM roles WHERE tenant_id=? AND id=? AND status=1 FOR UPDATE", tenantID, id)
		if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到角色")
		}
		if err != nil {
			return gerror.Wrap(err, "校验受管用户角色")
		}
	}
	return nil
}

// validateStoreIDs 校验门店 ID 均属于当前租户且数量匹配。
func validateStoreIDs(ctx context.Context, tx gdb.TX, tenantID string, ids []string) error {
	for _, id := range ids {
		var row struct{ ID string }
		err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM stores WHERE tenant_id=? AND id=? AND status=1 FOR UPDATE", tenantID, id)
		if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到门店")
		}
		if err != nil {
			return gerror.Wrap(err, "校验受管用户门店")
		}
	}
	return nil
}

// currentIDs 提取角色或门店摘要中的 ID 列表。
func currentIDs(ctx context.Context, tx gdb.TX, query string, args ...any) ([]string, error) {
	var rows []struct{ ID string }
	if err := tx.Ctx(ctx).GetScan(&rows, query, args...); err != nil {
		return nil, gerror.Wrap(err, "加载当前分配关系")
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ID)
	}
	return out, nil
}

// sameIDs 判断两个 ID 列表在去重后是否完全相同。
func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]bool{}
	for _, v := range a {
		seen[v] = true
	}
	for _, v := range b {
		if !seen[v] {
			return false
		}
	}
	return true
}

// hasBuiltInSuperAdmin 判断角色列表中是否包含内置超级管理员。
func hasBuiltInSuperAdmin(ctx context.Context, tx gdb.TX, tenantID, userID string) (bool, error) {
	var row struct{ ID string }
	err := tx.Ctx(ctx).GetScan(&row, "SELECT r.id FROM roles r JOIN user_roles ur ON ur.tenant_id=r.tenant_id AND ur.role_id=r.id WHERE ur.tenant_id=? AND ur.user_id=? AND r.code='super_admin' AND r.built_in=1 FOR UPDATE", tenantID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, gerror.Wrap(err, "检查受保护管理员")
	}
	return row.ID != "", nil
}

// revokeManagedUserSessions 撤销指定用户尚未失效的认证会话。
func revokeManagedUserSessions(ctx context.Context, tx gdb.TX, tenantID, userID string) error {
	if _, err := tx.Ctx(ctx).Exec("UPDATE auth_sessions SET revoked_at=COALESCE(revoked_at,UTC_TIMESTAMP(3)) WHERE tenant_id=? AND user_id=? AND revoked_at IS NULL", tenantID, userID); err != nil {
		return managementWriteError(err, "撤销受管用户会话")
	}
	return nil
}

// bumpAndRevoke 提升用户令牌版本并撤销其有效会话。
func bumpAndRevoke(ctx context.Context, tx gdb.TX, tenantID, userID string) error {
	if _, err := tx.Ctx(ctx).Exec("UPDATE users SET token_version=token_version+1 WHERE tenant_id=? AND id=?", tenantID, userID); err != nil {
		return managementWriteError(err, "递增受管用户令牌版本")
	}
	return revokeManagedUserSessions(ctx, tx, tenantID, userID)
}

// insertManagementAudit 写入用户管理审计事件。
func insertManagementAudit(ctx context.Context, tx gdb.TX, tenantID, actorID, action, userID, requestID string, before, after any) error {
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
		return gerror.Wrap(err, "编码用户审计变更前数据")
	}
	afterJSON, err := encode(after)
	if err != nil {
		return gerror.Wrap(err, "编码用户审计变更后数据")
	}
	_, err = tx.Ctx(ctx).Exec("INSERT INTO audit_events (id,tenant_id,store_id,actor_user_id,action,resource_type,resource_id,request_id,before_data,after_data) VALUES (?,?,NULL,?,?,?,?,?,?,?)", ulid.Make().String(), tenantID, actorID, action, "user", userID, requestID, beforeJSON, afterJSON)
	return managementWriteError(err, "写入用户审计记录")
}

// managementWriteError 把 MySQL 唯一冲突等错误映射为对应用户管理业务错误。
func managementWriteError(err error, message string) error {
	if err == nil {
		return nil
	}
	var my *mysqlDriver.MySQLError
	if errors.As(err, &my) {
		switch my.Number {
		case 1062:
			return gerror.WrapCode(consts.CodeConflict, err, message)
		case 1451, 1452:
			return gerror.WrapCode(consts.CodeNotFound, err, message)
		case 3819:
			return gerror.WrapCode(consts.CodeInvalidRequest, err, message)
		}
	}
	return gerror.Wrap(err, message)
}

// nonNilRoles 保证角色切片不为 nil，空值返回空列表。
func nonNilRoles(v []model.ManagedRole) []model.ManagedRole {
	if v == nil {
		return []model.ManagedRole{}
	}
	return v
}

// nonNilStores 保证门店切片不为 nil，空值返回空列表。
func nonNilStores(v []model.ManagedStore) []model.ManagedStore {
	if v == nil {
		return []model.ManagedStore{}
	}
	return v
}

// escapeLike 转义 LIKE 查询中的反斜杠、百分号和下划线。
func escapeLike(v string) string {
	return strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(v)
}
