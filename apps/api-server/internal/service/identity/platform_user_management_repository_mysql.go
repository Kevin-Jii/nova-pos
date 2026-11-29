package identity

import (
	"context"
	"encoding/json"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

// CreatePlatformManagedUser 由平台管理员在目标租户下创建用户，并写入平台审计。
func (r *MySQLRepository) CreatePlatformManagedUser(ctx context.Context, tenantID, platformAdminID string, value model.ManagedUser, passwordHash string, roleIDs, storeIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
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
		if _, err := tx.Ctx(ctx).Exec("INSERT INTO users (id,tenant_id,username,display_name,phone,password_hash,status,token_version,department_id) VALUES (?,?,?,?,?,?,?,1,?)", value.ID, tenantID, value.Username, value.DisplayName, phone, passwordHash, value.Status, departmentID); err != nil {
			return managementWriteError(err, "平台创建租户员工")
		}
		for _, id := range roleIDs {
			if _, err := tx.Ctx(ctx).Exec("INSERT INTO user_roles (tenant_id,user_id,role_id) VALUES (?,?,?)", tenantID, value.ID, id); err != nil {
				return managementWriteError(err, "平台分配初始员工角色")
			}
		}
		for _, id := range storeIDs {
			if _, err := tx.Ctx(ctx).Exec("INSERT INTO user_store_scopes (tenant_id,user_id,store_id) VALUES (?,?,?)", tenantID, value.ID, id); err != nil {
				return managementWriteError(err, "平台分配初始员工门店")
			}
		}
		after := userAuditData{Username: value.Username, DisplayName: value.DisplayName, Phone: value.Phone, Status: value.Status, DepartmentID: value.DepartmentID, RoleIDs: roleIDs, StoreIDs: storeIDs}
		return insertPlatformUserAudit(ctx, tx, platformAdminID, tenantID, "user.created", value.ID, requestID, nil, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, value.ID)
}

// UpdatePlatformManagedUser 由平台管理员更新目标租户用户，并写入平台审计。
func (r *MySQLRepository) UpdatePlatformManagedUser(ctx context.Context, tenantID, platformAdminID, userID, displayName, phone, departmentID, requestID string) (out *model.ManagedUser, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := lockManagedUser(ctx, tx, tenantID, userID)
		if err != nil {
			return err
		}
		if err = validateUserDepartmentID(ctx, tx, tenantID, departmentID, before.DepartmentID); err != nil {
			return err
		}
		var phoneValue any
		if phone != "" {
			phoneValue = phone
		}
		var departmentValue any
		if departmentID != "" {
			departmentValue = departmentID
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE users SET display_name=?,phone=?,department_id=? WHERE tenant_id=? AND id=?", displayName, phoneValue, departmentValue, tenantID, userID); err != nil {
			return managementWriteError(err, "平台更新租户员工")
		}
		after := before
		after.DisplayName, after.Phone, after.DepartmentID = displayName, phone, departmentID
		return insertPlatformUserAudit(ctx, tx, platformAdminID, tenantID, "user.updated", userID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// SetPlatformManagedUserStatus 由平台管理员启用或停用目标租户用户，并写入平台审计。
func (r *MySQLRepository) SetPlatformManagedUserStatus(ctx context.Context, tenantID, platformAdminID, userID string, status uint, requestID string) (out *model.ManagedUser, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := lockManagedUser(ctx, tx, tenantID, userID)
		if err != nil {
			return err
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE users SET status=?,token_version=token_version+1 WHERE tenant_id=? AND id=?", status, tenantID, userID); err != nil {
			return managementWriteError(err, "平台变更租户员工状态")
		}
		if err = revokeManagedUserSessions(ctx, tx, tenantID, userID); err != nil {
			return err
		}
		after := before
		after.Status = status
		return insertPlatformUserAudit(ctx, tx, platformAdminID, tenantID, "user.status.changed", userID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// ResetPlatformManagedUserPassword 由平台管理员重置目标租户用户密码，并写入平台审计。
func (r *MySQLRepository) ResetPlatformManagedUserPassword(ctx context.Context, tenantID, platformAdminID, userID, passwordHash, requestID string) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := lockManagedUser(ctx, tx, tenantID, userID)
		if err != nil {
			return err
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE users SET password_hash=?,token_version=token_version+1 WHERE tenant_id=? AND id=?", passwordHash, tenantID, userID); err != nil {
			return managementWriteError(err, "平台重置租户员工密码")
		}
		if err = revokeManagedUserSessions(ctx, tx, tenantID, userID); err != nil {
			return err
		}
		return insertPlatformUserAudit(ctx, tx, platformAdminID, tenantID, "user.password.reset", userID, requestID, map[string]any{"status": before.Status}, map[string]any{"status": before.Status, "sessionsRevoked": true})
	})
}

// ReplacePlatformManagedUserRoles 由平台管理员替换目标租户用户的角色，并写入平台审计。
func (r *MySQLRepository) ReplacePlatformManagedUserRoles(ctx context.Context, tenantID, platformAdminID, userID string, roleIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := lockManagedUser(ctx, tx, tenantID, userID); err != nil {
			return err
		}
		if err := validateRoleIDs(ctx, tx, tenantID, roleIDs); err != nil {
			return err
		}
		if err := rejectSuperAdminAssignment(ctx, tx, tenantID, roleIDs); err != nil {
			return err
		}
		before, err := currentIDs(ctx, tx, "SELECT role_id id FROM user_roles WHERE tenant_id=? AND user_id=? ORDER BY role_id FOR UPDATE", tenantID, userID)
		if err != nil {
			return err
		}
		if !sameIDs(before, roleIDs) {
			if _, err = tx.Ctx(ctx).Exec("DELETE FROM user_roles WHERE tenant_id=? AND user_id=?", tenantID, userID); err != nil {
				return managementWriteError(err, "平台清除租户员工角色")
			}
			for _, id := range roleIDs {
				if _, err = tx.Ctx(ctx).Exec("INSERT INTO user_roles (tenant_id,user_id,role_id) VALUES (?,?,?)", tenantID, userID, id); err != nil {
					return managementWriteError(err, "平台分配租户员工角色")
				}
			}
			if err = bumpAndRevoke(ctx, tx, tenantID, userID); err != nil {
				return err
			}
		}
		return insertPlatformUserAudit(ctx, tx, platformAdminID, tenantID, "user.roles.replaced", userID, requestID, map[string]any{"roleIds": before}, map[string]any{"roleIds": roleIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// ReplacePlatformManagedUserStores 由平台管理员替换目标租户用户的门店，并写入平台审计。
func (r *MySQLRepository) ReplacePlatformManagedUserStores(ctx context.Context, tenantID, platformAdminID, userID string, storeIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := lockManagedUser(ctx, tx, tenantID, userID); err != nil {
			return err
		}
		if err := validateStoreIDs(ctx, tx, tenantID, storeIDs); err != nil {
			return err
		}
		before, err := currentIDs(ctx, tx, "SELECT store_id id FROM user_store_scopes WHERE tenant_id=? AND user_id=? ORDER BY store_id FOR UPDATE", tenantID, userID)
		if err != nil {
			return err
		}
		if !sameIDs(before, storeIDs) {
			if _, err = tx.Ctx(ctx).Exec("DELETE FROM user_store_scopes WHERE tenant_id=? AND user_id=?", tenantID, userID); err != nil {
				return managementWriteError(err, "平台清除租户员工门店")
			}
			for _, id := range storeIDs {
				if _, err = tx.Ctx(ctx).Exec("INSERT INTO user_store_scopes (tenant_id,user_id,store_id) VALUES (?,?,?)", tenantID, userID, id); err != nil {
					return managementWriteError(err, "平台分配租户员工门店")
				}
			}
			if err = bumpAndRevoke(ctx, tx, tenantID, userID); err != nil {
				return err
			}
		}
		return insertPlatformUserAudit(ctx, tx, platformAdminID, tenantID, "user.stores.replaced", userID, requestID, map[string]any{"storeIds": before}, map[string]any{"storeIds": storeIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

// insertPlatformUserAudit 写入平台管理用户相关的审计事件。
func insertPlatformUserAudit(ctx context.Context, tx gdb.TX, platformAdminID, tenantID, action, userID, requestID string, before, after any) error {
	details, err := json.Marshal(map[string]any{"before": before, "after": after})
	if err != nil {
		return gerror.Wrap(err, "编码平台员工审计详情")
	}
	_, err = tx.Ctx(ctx).Exec(
		"INSERT INTO platform_audit_events (id,platform_admin_id,target_tenant_id,action,resource_type,resource_id,request_id,details) VALUES (?,?,?,?,?,?,?,?)",
		ulid.Make().String(), platformAdminID, tenantID, action, "user", userID, requestID, string(details),
	)
	return managementWriteError(err, "写入平台员工审计记录")
}
