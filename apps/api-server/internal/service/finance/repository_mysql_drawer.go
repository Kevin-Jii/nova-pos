package finance

// 钱箱仓储：钱箱的查询、创建、更新、启停与默认钱箱切换（自 repository_mysql.go 拆分）。

import (
	"context"
	"database/sql"
	"errors"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ListDrawers 按租户和门店查询钱箱，默认钱箱排在前面。
func (r *MySQLRepository) ListDrawers(ctx context.Context, tenantID, storeID string) ([]model.CashDrawer, error) {
	var rows []cashDrawerRow
	if err := g.DB().Ctx(ctx).Raw(cashDrawerSelectSQL+" WHERE tenant_id=? AND store_id=? ORDER BY is_default DESC, code ASC, id ASC", tenantID, storeID).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "查询钱箱")
	}
	out := make([]model.CashDrawer, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toModel())
	}
	return out, nil
}

// CreateDrawer 在事务中写入钱箱并记录审计；平台管理员写入尚未启用。
func (r *MySQLRepository) CreateDrawer(ctx context.Context, value *model.CashDrawer, actorID, platformActorID, requestID string) error {
	if platformActorID != "" {
		return fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		storeIDValue, err := tx.Ctx(ctx).GetValue("SELECT id FROM stores WHERE tenant_id=? AND id=? FOR UPDATE", value.TenantID, value.StoreID)
		if err != nil {
			return gerror.Wrap(err, "锁定门店")
		}
		if storeIDValue.String() == "" {
			return fail(consts.CodeNotFound, "未找到门店")
		}
		countValue, err := tx.Ctx(ctx).GetValue("SELECT COUNT(*) FROM cash_drawers WHERE tenant_id=? AND store_id=? AND is_default=1", value.TenantID, value.StoreID)
		if err != nil {
			return gerror.Wrap(err, "查询默认钱箱")
		}
		if countValue.Int() == 0 {
			value.IsDefault = true
		}
		var codes []string
		if err := tx.Ctx(ctx).GetScan(&codes, "SELECT code FROM cash_drawers WHERE tenant_id=? AND store_id=?", value.TenantID, value.StoreID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return gerror.Wrap(err, "查询钱箱编码")
		}
		code, err := nextDrawerCode(codes)
		if err != nil {
			return err
		}
		value.Code = code
		isDefault := 0
		if value.IsDefault {
			isDefault = 1
		}
		_, err = tx.Ctx(ctx).Exec("INSERT INTO cash_drawers (id,tenant_id,store_id,code,name,device_id,is_default,status) VALUES (?,?,?,?,?,?,?,?)", value.ID, value.TenantID, value.StoreID, value.Code, value.Name, value.DeviceID, isDefault, value.Status)
		if err != nil {
			return financeWriteError(err, "写入钱箱")
		}
		return insertAudit(ctx, tx, value.TenantID, value.StoreID, actorID, "cash_drawer.created", "cash_drawer", value.ID, requestID, nil, value)
	})
}

// UpdateDrawer 锁定钱箱后更新名称和设备，并记录审计；平台管理员写入尚未启用。
func (r *MySQLRepository) UpdateDrawer(ctx context.Context, tenantID, storeID, drawerID, name, deviceID, actorID, platformActorID, requestID string) (*model.CashDrawer, error) {
	if platformActorID != "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var updated *model.CashDrawer
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		current, err := getCashDrawerForUpdate(ctx, tx, tenantID, storeID, drawerID)
		if err != nil {
			return err
		}
		before := *current
		if _, err = tx.Ctx(ctx).Exec("UPDATE cash_drawers SET name=?, device_id=? WHERE tenant_id=? AND store_id=? AND id=?", name, deviceID, tenantID, storeID, drawerID); err != nil {
			return financeWriteError(err, "更新钱箱")
		}
		current, err = scanCashDrawer(ctx, tx, tenantID, storeID, drawerID)
		if err != nil {
			return err
		}
		updated = current
		return insertAudit(ctx, tx, tenantID, storeID, actorID, "cash_drawer.updated", "cash_drawer", drawerID, requestID, before, current)
	})
	return updated, err
}

// SetDrawerStatus 锁定钱箱后更新启用状态，必要时调整默认钱箱，并记录审计。
func (r *MySQLRepository) SetDrawerStatus(ctx context.Context, tenantID, storeID, drawerID, actorID, platformActorID string, status uint, requestID string) (*model.CashDrawer, error) {
	if platformActorID != "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var updated *model.CashDrawer
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		current, err := getCashDrawerForUpdate(ctx, tx, tenantID, storeID, drawerID)
		if err != nil {
			return err
		}
		before := *current
		if current.Status == status {
			updated = current
			return nil
		}
		if status == model.CashDrawerDisabled && current.IsDefault {
			replacement, err := nextActiveDrawer(ctx, tx, tenantID, storeID, drawerID)
			if err != nil {
				return err
			}
			if replacement == nil {
				return fail(consts.CodeConflict, "至少需要保留一个默认钱箱")
			}
			if _, err = tx.Ctx(ctx).Exec("UPDATE cash_drawers SET is_default=0 WHERE tenant_id=? AND store_id=? AND id=?", tenantID, storeID, drawerID); err != nil {
				return financeWriteError(err, "取消默认钱箱")
			}
			if _, err = tx.Ctx(ctx).Exec("UPDATE cash_drawers SET is_default=1 WHERE tenant_id=? AND store_id=? AND id=?", tenantID, storeID, replacement.ID); err != nil {
				return financeWriteError(err, "提升默认钱箱")
			}
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE cash_drawers SET status=? WHERE tenant_id=? AND store_id=? AND id=?", status, tenantID, storeID, drawerID); err != nil {
			return financeWriteError(err, "更新钱箱状态")
		}
		current, err = scanCashDrawer(ctx, tx, tenantID, storeID, drawerID)
		if err != nil {
			return err
		}
		updated = current
		action := "cash_drawer.enabled"
		if status == model.CashDrawerDisabled {
			action = "cash_drawer.disabled"
		}
		return insertAudit(ctx, tx, tenantID, storeID, actorID, action, "cash_drawer", drawerID, requestID, before, current)
	})
	return updated, err
}

// SetDefaultDrawer 锁定钱箱后将其设为默认并取消其他默认钱箱，并记录审计。
func (r *MySQLRepository) SetDefaultDrawer(ctx context.Context, tenantID, storeID, drawerID, actorID, platformActorID, requestID string) (*model.CashDrawer, error) {
	if platformActorID != "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var updated *model.CashDrawer
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		current, err := getCashDrawerForUpdate(ctx, tx, tenantID, storeID, drawerID)
		if err != nil {
			return err
		}
		if current.Status != model.CashDrawerActive {
			return fail(consts.CodeConflict, "只能将启用中的钱箱设为默认")
		}
		before := *current
		if _, err = tx.Ctx(ctx).Exec("UPDATE cash_drawers SET is_default=0 WHERE tenant_id=? AND store_id=? AND is_default=1", tenantID, storeID); err != nil {
			return financeWriteError(err, "清除原默认钱箱")
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE cash_drawers SET is_default=1 WHERE tenant_id=? AND store_id=? AND id=?", tenantID, storeID, drawerID); err != nil {
			return financeWriteError(err, "设置默认钱箱")
		}
		current, err = scanCashDrawer(ctx, tx, tenantID, storeID, drawerID)
		if err != nil {
			return err
		}
		updated = current
		return insertAudit(ctx, tx, tenantID, storeID, actorID, "cash_drawer.default_set", "cash_drawer", drawerID, requestID, before, current)
	})
	return updated, err
}

const cashDrawerSelectSQL = "SELECT id,tenant_id,store_id,code,name,device_id,is_default,status,created_at,updated_at FROM cash_drawers"

type cashDrawerRow struct {
	ID, TenantID, StoreID, Code, Name, DeviceID string
	IsDefault                                   int
	Status                                      uint
	CreatedAt, UpdatedAt                        *gtime.Time
}

// toModel 把钱箱查询行转换为业务模型。
func (row cashDrawerRow) toModel() model.CashDrawer {
	return model.CashDrawer{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, Code: row.Code, Name: row.Name, DeviceID: row.DeviceID, IsDefault: row.IsDefault == 1, Status: row.Status, CreatedAt: toTime(row.CreatedAt), UpdatedAt: toTime(row.UpdatedAt)}
}

// getCashDrawerForUpdate 在事务中锁定并查询指定钱箱，不存在时返回未找到。
func getCashDrawerForUpdate(ctx context.Context, tx gdb.TX, tenantID, storeID, drawerID string) (*model.CashDrawer, error) {
	var row cashDrawerRow
	err := tx.Ctx(ctx).GetScan(&row, cashDrawerSelectSQL+" WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, drawerID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, fail(consts.CodeNotFound, "未找到钱箱")
	}
	if err != nil {
		return nil, gerror.Wrap(err, "锁定钱箱")
	}
	value := row.toModel()
	return &value, nil
}

// scanCashDrawer 按 ID 查询钱箱当前数据。
func scanCashDrawer(ctx context.Context, tx gdb.TX, tenantID, storeID, drawerID string) (*model.CashDrawer, error) {
	var row cashDrawerRow
	if err := tx.Ctx(ctx).GetScan(&row, cashDrawerSelectSQL+" WHERE tenant_id=? AND store_id=? AND id=?", tenantID, storeID, drawerID); err != nil {
		return nil, gerror.Wrap(err, "查询钱箱")
	}
	if row.ID == "" {
		return nil, fail(consts.CodeNotFound, "未找到钱箱")
	}
	value := row.toModel()
	return &value, nil
}

// nextActiveDrawer 查找当前门店中下一个仍启用的钱箱，用于替换默认钱箱。
func nextActiveDrawer(ctx context.Context, tx gdb.TX, tenantID, storeID, excludeID string) (*model.CashDrawer, error) {
	var row cashDrawerRow
	err := tx.Ctx(ctx).GetScan(&row, cashDrawerSelectSQL+" WHERE tenant_id=? AND store_id=? AND id<>? AND status=? ORDER BY code ASC, id ASC LIMIT 1 FOR UPDATE", tenantID, storeID, excludeID, model.CashDrawerActive)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, gerror.Wrap(err, "查询可提升的钱箱")
		}
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询可提升的钱箱")
	}
	value := row.toModel()
	return &value, nil
}
