package dining

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// qrTableRow 是桌码操作锁定读取的桌台行。
type qrTableRow struct {
	ID, AreaID, Code, Name string
	Capacity               uint
	SortOrder              int
	Status                 uint8
	QrToken                string      `orm:"qr_token"`
	QrStatus               uint8       `orm:"qr_status"`
	QrScanCount            int64       `orm:"qr_scan_count"`
	QrLastScannedAt        *gtime.Time `orm:"qr_last_scanned_at"`
	CreatedAt              *gtime.Time
	AreaStatus             uint8 `orm:"area_status"`
	Occupied               int
}

const qrTableLockQuery = "SELECT t.id,t.area_id,t.code,t.name,t.capacity,t.sort_order,t.status,t.qr_token,t.qr_status,t.qr_scan_count,t.qr_last_scanned_at,t.created_at,a.status area_status,EXISTS(SELECT 1 FROM dining_sessions s WHERE s.tenant_id=t.tenant_id AND s.store_id=t.store_id AND s.table_id=t.id AND s.status='open') occupied FROM dining_tables t JOIN dining_areas a ON a.tenant_id=t.tenant_id AND a.store_id=t.store_id AND a.id=t.area_id WHERE t.tenant_id=? AND t.store_id=? AND t.id=? FOR UPDATE"

// qrTableFromRow 把锁定行组装为桌台模型（updatedAt 由调用方按本次操作时间传入）。
func qrTableFromRow(row qrTableRow, tenantID, storeID string, updatedAt time.Time) *model.DiningTable {
	table := &model.DiningTable{ID: row.ID, TenantID: tenantID, StoreID: storeID, AreaID: row.AreaID, Code: row.Code, Name: row.Name, Capacity: row.Capacity, SortOrder: row.SortOrder, Status: row.Status, QrToken: row.QrToken, QrStatus: row.QrStatus, QrScanCount: row.QrScanCount, Occupied: row.Occupied > 0, AreaStatus: row.AreaStatus, CreatedAt: toTime(row.CreatedAt), UpdatedAt: updatedAt}
	if row.QrLastScannedAt != nil {
		lastScanned := row.QrLastScannedAt.Time
		table.QrLastScannedAt = &lastScanned
	}
	return table
}

// insertDiningAudit 写租户侧审计事件（audit_events）；actorID 为空时跳过，平台操作另走 platform_audit_events。
func insertDiningAudit(ctx context.Context, tx gdb.TX, tenantID, storeID, actorID, action, resourceType, resourceID, requestID string, after any) error {
	if actorID == "" {
		return nil
	}
	var afterValue any
	if after != nil {
		encoded, err := json.Marshal(after)
		if err != nil {
			return gerror.Wrap(err, "编码审计数据")
		}
		afterValue = string(encoded)
	}
	_, err := tx.Ctx(ctx).Exec(
		"INSERT INTO audit_events (id,tenant_id,store_id,actor_user_id,action,resource_type,resource_id,request_id,after_data) VALUES (?,?,?,?,?,?,?,?,?)",
		ulid.Make().String(), tenantID, storeID, actorID, action, resourceType, resourceID, requestID, afterValue,
	)
	return diningWriteError(err, "写入审计事件")
}

// SetTableQRStatus 启用或停用桌码（与桌台本身的启停相互独立），并写审计。
func (r *MySQLRepository) SetTableQRStatus(ctx context.Context, tenantID, storeID, tableID string, status uint8, updatedAt time.Time, actorID, platformAdminID, requestID string) (out *model.DiningTable, err error) {
	err = dao.DiningTables.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row qrTableRow
		e := tx.Ctx(ctx).GetScan(&row, qrTableLockQuery, tenantID, storeID, tableID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到餐桌")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定餐桌")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE dining_tables SET qr_status=? WHERE tenant_id=? AND store_id=? AND id=?", status, tenantID, storeID, tableID); e != nil {
			return diningWriteError(e, "更新桌码状态")
		}
		if e = insertPlatformDiningAudit(ctx, tx, platformAdminID, tenantID, "dining.table.qr_status", "dining_table", tableID, storeID); e != nil {
			return e
		}
		if e = insertDiningAudit(ctx, tx, tenantID, storeID, actorID, "dining.table.qr_status", "dining_table", tableID, requestID, map[string]any{"qrStatus": status}); e != nil {
			return e
		}
		row.QrStatus = status
		out = qrTableFromRow(row, tenantID, storeID, updatedAt)
		return nil
	})
	return
}

// ResetTableQRToken 轮换桌码 token：旧 token 立即失效，扫码统计清零，并写审计（审计不记录 token 本身）。
func (r *MySQLRepository) ResetTableQRToken(ctx context.Context, tenantID, storeID, tableID, newToken string, updatedAt time.Time, actorID, platformAdminID, requestID string) (out *model.DiningTable, err error) {
	err = dao.DiningTables.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row qrTableRow
		e := tx.Ctx(ctx).GetScan(&row, qrTableLockQuery, tenantID, storeID, tableID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到餐桌")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定餐桌")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE dining_tables SET qr_token=?, qr_scan_count=0, qr_last_scanned_at=NULL WHERE tenant_id=? AND store_id=? AND id=?", newToken, tenantID, storeID, tableID); e != nil {
			return diningWriteError(e, "重置桌码")
		}
		if e = insertPlatformDiningAudit(ctx, tx, platformAdminID, tenantID, "dining.table.qr_reset", "dining_table", tableID, storeID); e != nil {
			return e
		}
		if e = insertDiningAudit(ctx, tx, tenantID, storeID, actorID, "dining.table.qr_reset", "dining_table", tableID, requestID, map[string]any{"qrReset": true}); e != nil {
			return e
		}
		row.QrToken = newToken
		row.QrScanCount = 0
		row.QrLastScannedAt = nil
		out = qrTableFromRow(row, tenantID, storeID, updatedAt)
		return nil
	})
	return
}

// ResolveTableByToken 按桌码 token 解析桌台：租户、门店、桌台或桌码任一停用都统一按无效桌码处理
// （不泄露具体停用层级）；解析成功在同一事务内累计扫码次数并记录最近扫码时间。
func (r *MySQLRepository) ResolveTableByToken(ctx context.Context, token string, at time.Time) (*model.ResolvedTableContext, error) {
	var out *model.ResolvedTableContext
	err := dao.DiningTables.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID, TenantID, StoreID, Name string
			Status                      uint8
			QrStatus                    uint8  `orm:"qr_status"`
			StoreName                   string `orm:"store_name"`
			StoreStatus                 uint8  `orm:"store_status"`
			TenantStatus                uint8  `orm:"tenant_status"`
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT t.id,t.tenant_id,t.store_id,t.name,t.status,t.qr_status,s.name store_name,s.status store_status,tn.status tenant_status FROM dining_tables t JOIN stores s ON s.tenant_id=t.tenant_id AND s.id=t.store_id JOIN tenants tn ON tn.id=t.tenant_id WHERE t.qr_token=? FOR UPDATE", token)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "桌码无效或已停用")
		}
		if e != nil {
			return gerror.Wrap(e, "解析桌码")
		}
		if row.TenantStatus != model.DiningStatusActive || row.StoreStatus != model.DiningStatusActive || row.Status != model.DiningStatusActive || row.QrStatus != model.DiningStatusActive {
			return fail(consts.CodeNotFound, "桌码无效或已停用")
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE dining_tables SET qr_scan_count=qr_scan_count+1, qr_last_scanned_at=? WHERE tenant_id=? AND store_id=? AND id=?", at, row.TenantID, row.StoreID, row.ID); e != nil {
			return diningWriteError(e, "记录扫码统计")
		}
		versionValue, e := tx.Ctx(ctx).GetValue("SELECT COALESCE(MAX(version),0) FROM store_menu_publications WHERE tenant_id=? AND store_id=?", row.TenantID, row.StoreID)
		if e != nil {
			return gerror.Wrap(e, "读取已发布菜单版本")
		}
		menuVersion := ""
		if version := versionValue.Uint64(); version > 0 {
			menuVersion = strconv.FormatUint(version, 10)
		}
		out = &model.ResolvedTableContext{
			TenantID:    row.TenantID,
			Store:       model.Brief{ID: row.StoreID, Name: row.StoreName},
			Table:       &model.Brief{ID: row.ID, Name: row.Name},
			QRToken:     token,
			MenuVersion: menuVersion,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
