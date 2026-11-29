package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

const storeSelectSQL = "SELECT id,code,name,timezone,TIME_FORMAT(business_day_cutoff,'%H:%i:%s') AS businessDayCutoff,status FROM stores"

// TenantCodeExists 判断指定餐厅编码是否已被占用。
func (r *MySQLRepository) TenantCodeExists(ctx context.Context, code string) (bool, error) {
	var row struct {
		ID string
	}
	err := g.DB().GetScan(ctx, &row, "SELECT id FROM tenants WHERE code=? LIMIT 1", code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, gerror.Wrap(err, "检查餐厅编码")
	}
	return row.ID != "", nil
}

// CreatePlatformTenant 在事务中创建租户及其默认角色、菜单授权，并记平台审计。
func (r *MySQLRepository) CreatePlatformTenant(ctx context.Context, platformAdminID, requestID string, tenant model.ManagedTenant, superAdminRoleID, storeAdminRoleID, cashierRoleID string, store *model.ManagedStore) (out *model.ManagedTenant, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Ctx(ctx).Exec(
			"INSERT INTO tenants (id,code,name,status) VALUES (?,?,?,?)",
			tenant.ID, tenant.Code, tenant.Name, tenant.Status,
		); err != nil {
			return managementWriteError(err, "创建餐厅租户")
		}
		if _, err := tx.Ctx(ctx).Exec(
			"INSERT INTO roles (id,tenant_id,code,name,data_scope,built_in,status) VALUES (?,?,?,?,?,?,1)",
			superAdminRoleID, tenant.ID, "super_admin", "超级管理员", "tenant", 1,
		); err != nil {
			return managementWriteError(err, "创建餐厅内置超级管理员角色")
		}
		if _, err := tx.Ctx(ctx).Exec(
			"INSERT INTO roles (id,tenant_id,code,name,data_scope,built_in,status) VALUES (?,?,?,?,?,?,1)",
			storeAdminRoleID, tenant.ID, "store_admin", "门店管理员", "assigned_stores", 1,
		); err != nil {
			return managementWriteError(err, "创建餐厅内置门店管理员角色")
		}
		if _, err := tx.Ctx(ctx).Exec(
			"INSERT INTO roles (id,tenant_id,code,name,data_scope,built_in,status) VALUES (?,?,?,?,?,?,1)",
			cashierRoleID, tenant.ID, "cashier", "收银员", "assigned_stores", 1,
		); err != nil {
			return managementWriteError(err, "创建餐厅内置收银员角色")
		}
		if _, err := tx.Ctx(ctx).Exec(
			"INSERT INTO role_permissions (tenant_id,role_id,permission_id) SELECT ?,?,id FROM permissions",
			tenant.ID, superAdminRoleID,
		); err != nil {
			return managementWriteError(err, "初始化超级管理员权限")
		}
		placeholders, args := permissionCodeArgs(tenant.ID, storeAdminRoleID, storeAdminRolePermissionCodes)
		if _, err := tx.Ctx(ctx).Exec(
			"INSERT INTO role_permissions (tenant_id,role_id,permission_id) SELECT ?,?,id FROM permissions WHERE code IN ("+placeholders+")",
			args...,
		); err != nil {
			return managementWriteError(err, "初始化门店管理员运营权限")
		}
		placeholders, args = permissionCodeArgs(tenant.ID, cashierRoleID, cashierRolePermissionCodes)
		if _, err := tx.Ctx(ctx).Exec(
			"INSERT INTO role_permissions (tenant_id,role_id,permission_id) SELECT ?,?,id FROM permissions WHERE code IN ("+placeholders+")",
			args...,
		); err != nil {
			return managementWriteError(err, "初始化收银员权限")
		}
		for _, roleID := range []string{superAdminRoleID, storeAdminRoleID, cashierRoleID} {
			if err := insertRoleMenusFromPermissions(ctx, tx, tenant.ID, roleID); err != nil {
				return err
			}
		}
		if store != nil {
			if err := insertPlatformStore(ctx, tx, tenant.ID, *store); err != nil {
				return err
			}
			if err := insertDefaultCashDrawer(ctx, tx, tenant.ID, *store); err != nil {
				return err
			}
		}
		after := map[string]any{"code": tenant.Code, "name": tenant.Name, "status": tenant.Status}
		if store != nil {
			after["store"] = map[string]any{"id": store.ID, "code": store.Code, "name": store.Name}
		}
		return insertPlatformAudit(ctx, tx, platformAdminID, tenant.ID, "tenant.created", "tenant", tenant.ID, requestID, nil, after)
	})
	if err != nil {
		return nil, err
	}
	return r.GetManagedTenant(ctx, tenant.ID)
}

// UpdatePlatformTenant 锁定租户后更新名称等信息，并记平台审计。
func (r *MySQLRepository) UpdatePlatformTenant(ctx context.Context, platformAdminID, tenantID, name, requestID string) (out *model.ManagedTenant, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := lockPlatformTenant(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE tenants SET name=? WHERE id=?", name, tenantID); err != nil {
			return managementWriteError(err, "更新餐厅租户")
		}
		return insertPlatformAudit(ctx, tx, platformAdminID, tenantID, "tenant.updated", "tenant", tenantID, requestID, before, map[string]any{"code": before["code"], "name": name, "status": before["status"]})
	})
	if err != nil {
		return nil, err
	}
	return r.GetManagedTenant(ctx, tenantID)
}

// SetPlatformTenantStatus 锁定租户后更新启用状态，并记平台审计。
func (r *MySQLRepository) SetPlatformTenantStatus(ctx context.Context, platformAdminID, tenantID string, status uint, requestID string) (out *model.ManagedTenant, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := lockPlatformTenant(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE tenants SET status=? WHERE id=?", status, tenantID); err != nil {
			return managementWriteError(err, "更新餐厅状态")
		}
		return insertPlatformAudit(ctx, tx, platformAdminID, tenantID, "tenant.status.changed", "tenant", tenantID, requestID, before, map[string]any{"code": before["code"], "name": before["name"], "status": status})
	})
	if err != nil {
		return nil, err
	}
	return r.GetManagedTenant(ctx, tenantID)
}

// ListPlatformStores 列出指定租户下的全部门店。
func (r *MySQLRepository) ListPlatformStores(ctx context.Context, tenantID string) (out []model.ManagedStore, err error) {
	err = g.DB().GetScan(ctx, &out, storeSelectSQL+" WHERE tenant_id=? ORDER BY name,id", tenantID)
	if err != nil {
		return nil, gerror.Wrap(err, "查询餐厅门店")
	}
	if out == nil {
		out = []model.ManagedStore{}
	}
	return out, nil
}

// CreatePlatformStore 在事务中创建门店并初始化默认钱箱，并记平台审计。
func (r *MySQLRepository) CreatePlatformStore(ctx context.Context, platformAdminID, tenantID, requestID string, store model.ManagedStore) (out *model.ManagedStore, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := insertPlatformStore(ctx, tx, tenantID, store); err != nil {
			return err
		}
		if err := insertDefaultCashDrawer(ctx, tx, tenantID, store); err != nil {
			return err
		}
		return insertPlatformAudit(ctx, tx, platformAdminID, tenantID, "store.created", "store", store.ID, requestID, nil, storeAuditData(store))
	})
	if err != nil {
		return nil, err
	}
	return getPlatformStore(ctx, tenantID, store.ID)
}

// UpdatePlatformStore 锁定门店后更新名称和营业日切时间，并记平台审计。
func (r *MySQLRepository) UpdatePlatformStore(ctx context.Context, platformAdminID, tenantID, storeID string, store model.ManagedStore, requestID string) (out *model.ManagedStore, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := lockPlatformStore(ctx, tx, tenantID, storeID)
		if err != nil {
			return err
		}
		if _, err = tx.Ctx(ctx).Exec(
			"UPDATE stores SET name=?,business_day_cutoff=? WHERE tenant_id=? AND id=?",
			store.Name, store.BusinessDayCutoff, tenantID, storeID,
		); err != nil {
			return managementWriteError(err, "更新餐厅门店")
		}
		return insertPlatformAudit(ctx, tx, platformAdminID, tenantID, "store.updated", "store", storeID, requestID, before, storeAuditData(store))
	})
	if err != nil {
		return nil, err
	}
	return getPlatformStore(ctx, tenantID, storeID)
}

// SetPlatformStoreStatus 锁定门店后更新启用状态，并记平台审计。
func (r *MySQLRepository) SetPlatformStoreStatus(ctx context.Context, platformAdminID, tenantID, storeID string, status uint, requestID string) (out *model.ManagedStore, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := lockPlatformStore(ctx, tx, tenantID, storeID)
		if err != nil {
			return err
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE stores SET status=? WHERE tenant_id=? AND id=?", status, tenantID, storeID); err != nil {
			return managementWriteError(err, "更新门店状态")
		}
		after := map[string]any{}
		for k, v := range before {
			after[k] = v
		}
		after["status"] = status
		return insertPlatformAudit(ctx, tx, platformAdminID, tenantID, "store.status.changed", "store", storeID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return getPlatformStore(ctx, tenantID, storeID)
}

// insertPlatformStore 插入一条平台门店记录。
func insertPlatformStore(ctx context.Context, tx gdb.TX, tenantID string, store model.ManagedStore) error {
	_, err := tx.Ctx(ctx).Exec(
		"INSERT INTO stores (id,tenant_id,code,name,timezone,business_day_cutoff,status) VALUES (?,?,?,?,?,?,?)",
		store.ID, tenantID, store.Code, store.Name, store.Timezone, store.BusinessDayCutoff, store.Status,
	)
	return managementWriteError(err, "创建餐厅门店")
}

// insertDefaultCashDrawer 为新门店插入默认钱箱。
func insertDefaultCashDrawer(ctx context.Context, tx gdb.TX, tenantID string, store model.ManagedStore) error {
	_, err := tx.Ctx(ctx).Exec(
		"INSERT INTO cash_drawers (id,tenant_id,store_id,code,name,device_id,is_default,status) VALUES (?,?,?,?,?,?,1,1)",
		ulid.Make().String(), tenantID, store.ID, "D01", "默认钱箱", "",
	)
	return managementWriteError(err, "创建默认钱箱")
}

// getPlatformStore 按租户和门店 ID 查询门店，不存在时返回空。
func getPlatformStore(ctx context.Context, tenantID, storeID string) (*model.ManagedStore, error) {
	var store model.ManagedStore
	err := g.DB().GetScan(ctx, &store, storeSelectSQL+" WHERE tenant_id=? AND id=?", tenantID, storeID)
	if err != nil || store.ID == "" {
		if err == nil {
			return nil, gerror.New("创建后未能读取门店")
		}
		return nil, gerror.Wrap(err, "读取餐厅门店")
	}
	return &store, nil
}

// lockPlatformTenant 在事务中锁定并查询指定租户。
func lockPlatformTenant(ctx context.Context, tx gdb.TX, tenantID string) (map[string]any, error) {
	var row struct {
		Code, Name string
		Status     uint
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT code,name,status FROM tenants WHERE id=? FOR UPDATE", tenantID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fail(consts.CodeNotFound)
		}
		return nil, managementWriteError(err, "锁定餐厅租户")
	}
	if row.Code == "" {
		return nil, fail(consts.CodeNotFound)
	}
	return map[string]any{"code": row.Code, "name": row.Name, "status": row.Status}, nil
}

// lockPlatformStore 在事务中锁定并查询指定门店。
func lockPlatformStore(ctx context.Context, tx gdb.TX, tenantID, storeID string) (map[string]any, error) {
	var row model.ManagedStore
	err := tx.Ctx(ctx).GetScan(&row, storeSelectSQL+" WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, storeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fail(consts.CodeNotFound)
		}
		return nil, managementWriteError(err, "锁定餐厅门店")
	}
	if row.ID == "" {
		return nil, fail(consts.CodeNotFound)
	}
	return storeAuditData(row), nil
}

// storeAuditData 构造门店审计所需的变更数据。
func storeAuditData(store model.ManagedStore) map[string]any {
	return map[string]any{
		"id": store.ID, "code": store.Code, "name": store.Name,
		"timezone": store.Timezone, "businessDayCutoff": store.BusinessDayCutoff, "status": store.Status,
	}
}

// insertPlatformAudit 写入平台管理审计事件。
func insertPlatformAudit(ctx context.Context, tx gdb.TX, platformAdminID, tenantID, action, resourceType, resourceID, requestID string, before, after any) error {
	details, err := json.Marshal(map[string]any{"before": before, "after": after})
	if err != nil {
		return gerror.Wrap(err, "编码平台审计详情")
	}
	_, err = tx.Ctx(ctx).Exec(
		"INSERT INTO platform_audit_events (id,platform_admin_id,target_tenant_id,action,resource_type,resource_id,request_id,details) VALUES (?,?,?,?,?,?,?,?)",
		ulid.Make().String(), platformAdminID, tenantID, action, resourceType, resourceID, requestID, string(details),
	)
	return managementWriteError(err, "写入平台审计记录")
}

// permissionCodeArgs 把权限编码列表转换为 SQL 查询参数。
func permissionCodeArgs(tenantID, roleID string, codes []string) (string, []any) {
	placeholders := make([]string, len(codes))
	args := make([]any, 0, 2+len(codes))
	args = append(args, tenantID, roleID)
	for i, code := range codes {
		placeholders[i] = "?"
		args = append(args, code)
	}
	return strings.Join(placeholders, ","), args
}

// insertRoleMenusFromPermissions 按权限编码为角色写入对应的菜单绑定。
func insertRoleMenusFromPermissions(ctx context.Context, tx gdb.TX, tenantID, roleID string) error {
	if _, err := tx.Ctx(ctx).Exec(`
		INSERT INTO role_menus (tenant_id, role_id, menu_id)
		SELECT ?, ?, m.id
		FROM menus m
		WHERE m.visible = 1
		  AND m.permission_code IS NOT NULL
		  AND m.permission_code <> ''
		  AND m.permission_code IN (
		      SELECT p.code
		      FROM permissions p
		      JOIN role_permissions rp ON rp.permission_id = p.id
		      WHERE rp.tenant_id = ? AND rp.role_id = ?
		  )
		ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id)
	`, tenantID, roleID, tenantID, roleID); err != nil {
		return managementWriteError(err, "初始化角色菜单")
	}
	if _, err := tx.Ctx(ctx).Exec(`
		INSERT INTO role_menus (tenant_id, role_id, menu_id)
		SELECT DISTINCT ?, ?, parent.id
		FROM role_menus rm
		JOIN menus child ON child.id = rm.menu_id
		JOIN menus parent ON parent.id = child.parent_id AND parent.visible = 1
		WHERE rm.tenant_id = ? AND rm.role_id = ?
		ON DUPLICATE KEY UPDATE menu_id = VALUES(menu_id)
	`, tenantID, roleID, tenantID, roleID); err != nil {
		return managementWriteError(err, "初始化角色菜单目录")
	}
	return nil
}
