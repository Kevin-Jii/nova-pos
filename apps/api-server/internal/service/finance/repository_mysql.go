package finance

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const (
	cashPaymentOperation        = "payment.cash"
	cashRefundRequestOperation  = "refund.cash.request"
	cashRefundDecideOperation   = "refund.decide"
	cashRefundCompleteOperation = "refund.cash.complete"
	cashPaymentTTLHours         = 24
)

type MySQLRepository struct{}

// NewMySQLRepository 构造资金模块的 MySQL 仓储。
func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

var _ Repository = (*MySQLRepository)(nil)

// ListAuditEvents 按动作、资源类型和资源 ID 等条件分页查询审计事件。
func (r *MySQLRepository) ListAuditEvents(ctx context.Context, tenantID, storeID string, in ListAuditEventsInput) (model.AuditEventPage, error) {
	query := dao.AuditEvents.Ctx(ctx).Where(do.AuditEvents{TenantId: tenantID, StoreId: storeID})
	if in.Action != "" {
		query = query.Where("action", in.Action)
	}
	if in.ResourceType != "" {
		query = query.Where("resource_type", in.ResourceType)
	}
	if in.ResourceID != "" {
		query = query.Where("resource_id", in.ResourceID)
	}
	if in.RequestID != "" {
		query = query.Where("request_id", in.RequestID)
	}
	total, err := query.Count()
	if err != nil {
		return model.AuditEventPage{}, gerror.Wrap(err, "统计审计事件")
	}
	var rows []struct {
		ID, TenantID, StoreID, ActorUserID, Action string
		ResourceType, ResourceID, RequestID        string
		BeforeData, AfterData, IPAddress           string
		CreatedAt                                  *gtime.Time
	}
	if err = query.Fields("id,tenant_id,store_id,COALESCE(actor_user_id,'') actor_user_id,action,resource_type,resource_id,request_id,before_data,after_data,ip_address,created_at").Order("created_at DESC,id DESC").Page(in.Page, in.PageSize).Scan(&rows); err != nil {
		return model.AuditEventPage{}, gerror.Wrap(err, "查询审计事件")
	}
	items := make([]model.AuditEvent, 0, len(rows))
	for _, row := range rows {
		items = append(items, model.AuditEvent{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, ActorUserID: row.ActorUserID, Action: row.Action, ResourceType: row.ResourceType, ResourceID: row.ResourceID, RequestID: row.RequestID, BeforeData: json.RawMessage(row.BeforeData), AfterData: json.RawMessage(row.AfterData), IPAddress: row.IPAddress, CreatedAt: toTime(row.CreatedAt)})
	}
	return model.AuditEventPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: total}, nil
}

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

// GetCurrentOpenShift 查询指定用户在该门店的当前开放班次。
func (r *MySQLRepository) GetCurrentOpenShift(ctx context.Context, tenantID, storeID, openedBy string) (*model.Shift, error) {
	var row struct {
		ID, TenantID, StoreID, DrawerID, ShiftNo, Status, OpenedBy, Note string
		OpenedAt, CreatedAt, UpdatedAt                                   *gtime.Time
		OpeningFloatAmount                                               int64 `orm:"opening_float_amount"`
	}
	err := g.DB().GetScan(ctx, &row, "SELECT id,tenant_id,store_id,drawer_id,shift_no,status,opened_by,opened_at,opening_float_amount,note,created_at,updated_at FROM shifts WHERE tenant_id=? AND store_id=? AND status=? AND opened_by=? ORDER BY opened_at DESC, id DESC LIMIT 1", tenantID, storeID, model.ShiftStatusOpen, openedBy)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询当前班次")
	}
	return &model.Shift{
		ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, DrawerID: row.DrawerID,
		ShiftNo: row.ShiftNo, Status: row.Status, OpenedBy: row.OpenedBy, OpenedAt: toTime(row.OpenedAt),
		OpeningFloatAmount: row.OpeningFloatAmount, Note: row.Note, CreatedAt: toTime(row.CreatedAt), UpdatedAt: toTime(row.UpdatedAt),
	}, nil
}

// GetCurrentOpenShiftForUser 查询指定用户最新的开放班次，不限定门店。
func (r *MySQLRepository) GetCurrentOpenShiftForUser(ctx context.Context, tenantID, openedBy string) (*model.Shift, error) {
	var row struct {
		ID, TenantID, StoreID, DrawerID, ShiftNo, Status, OpenedBy, Note string
		OpenedAt, CreatedAt, UpdatedAt                                   *gtime.Time
		OpeningFloatAmount                                               int64 `orm:"opening_float_amount"`
	}
	err := g.DB().GetScan(ctx, &row, "SELECT id,tenant_id,store_id,drawer_id,shift_no,status,opened_by,opened_at,opening_float_amount,note,created_at,updated_at FROM shifts WHERE tenant_id=? AND status=? AND opened_by=? ORDER BY opened_at DESC, id DESC LIMIT 1", tenantID, model.ShiftStatusOpen, openedBy)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询当前班次")
	}
	return &model.Shift{
		ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, DrawerID: row.DrawerID,
		ShiftNo: row.ShiftNo, Status: row.Status, OpenedBy: row.OpenedBy, OpenedAt: toTime(row.OpenedAt),
		OpeningFloatAmount: row.OpeningFloatAmount, Note: row.Note, CreatedAt: toTime(row.CreatedAt), UpdatedAt: toTime(row.UpdatedAt),
	}, nil
}

// OpenShift 在事务中校验钱箱可用后开启班次，并写入开班备用金流水。
func (r *MySQLRepository) OpenShift(ctx context.Context, value model.Shift, requestID string) error {
	if value.PlatformOpenedBy != "" {
		return fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	return dao.Shifts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var drawer struct {
			ID     string `orm:"id"`
			Status uint   `orm:"status"`
		}
		err := tx.Ctx(ctx).GetScan(&drawer, "SELECT id,status FROM cash_drawers WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", value.TenantID, value.StoreID, value.DrawerID)
		if errors.Is(err, sql.ErrNoRows) || drawer.ID == "" {
			return fail(consts.CodeNotFound, "未找到钱箱")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定钱箱")
		}
		if drawer.Status != model.CashDrawerActive {
			return fail(consts.CodeConflict, "钱箱已禁用")
		}
		// 显式列按设计省略生成列 active_drawer_id。
		_, err = tx.Ctx(ctx).Exec("INSERT INTO shifts (id,tenant_id,store_id,drawer_id,shift_no,status,opened_by,opened_at,opening_float_amount,note) VALUES (?,?,?,?,?,'open',?,?,?,?)", value.ID, value.TenantID, value.StoreID, value.DrawerID, value.ShiftNo, value.OpenedBy, value.OpenedAt, value.OpeningFloatAmount, value.Note)
		if err != nil {
			return financeWriteError(err, "写入开启班次")
		}
		if value.OpeningFloatAmount > 0 {
			_, err = tx.Ctx(ctx).Exec("INSERT INTO cash_movements (id,tenant_id,store_id,shift_id,sequence_no,movement_type,amount,reason,actor_user_id,request_id,occurred_at) VALUES (?,?,?,?,1,'opening_float',?,?,?,?,?)", ulid.Make().String(), value.TenantID, value.StoreID, value.ID, value.OpeningFloatAmount, "opening float", value.OpenedBy, requestID, value.OpenedAt)
			if err != nil {
				return financeWriteError(err, "写入备用金流水")
			}
		}
		return insertAudit(ctx, tx, value.TenantID, value.StoreID, value.OpenedBy, "shift.opened", "shift", value.ID, requestID, nil, value)
	})
}

// CloseShift 在事务中关闭指定开放班次并记录审计；平台管理员写入尚未启用。
func (r *MySQLRepository) CloseShift(ctx context.Context, tenantID, storeID, shiftID, actorID, platformActorID string, actual int64, note, requestID string, closedAt time.Time) (out *model.Shift, err error) {
	if platformActorID != "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.Shifts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		closed, e := closeOpenShiftTx(ctx, tx, tenantID, storeID, shiftID, actorID, actual, note, requestID, closedAt)
		if e != nil {
			return e
		}
		out = closed
		return nil
	})
	return
}

// HandoverShift 在事务中关闭当前班次并为继任者开启新班次。
func (r *MySQLRepository) HandoverShift(ctx context.Context, command HandoverShiftCommand) (out *model.HandoverShiftResult, err error) {
	if command.PlatformActorID != "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.Shifts.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		closed, e := closeOpenShiftTx(ctx, tx, command.TenantID, command.StoreID, command.ShiftID, command.ActorID, command.Actual, command.Note, command.RequestID, command.At)
		if e != nil {
			return e
		}
		var drawer struct {
			ID     string `orm:"id"`
			Status uint   `orm:"status"`
		}
		e = tx.Ctx(ctx).GetScan(&drawer, "SELECT id,status FROM cash_drawers WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, closed.DrawerID)
		if errors.Is(e, sql.ErrNoRows) || drawer.ID == "" {
			return fail(consts.CodeNotFound, "未找到钱箱")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定钱箱")
		}
		if drawer.Status != model.CashDrawerActive {
			return fail(consts.CodeConflict, "钱箱已禁用")
		}
		var successorOpen struct {
			ID string `orm:"id"`
		}
		e = tx.Ctx(ctx).GetScan(&successorOpen, "SELECT id FROM shifts WHERE tenant_id=? AND status=? AND opened_by=? FOR UPDATE", command.TenantID, model.ShiftStatusOpen, command.SuccessorUserID)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "查询接班同事当前班次")
		}
		if successorOpen.ID != "" {
			return fail(consts.CodeConflict, "该同事已有未关闭班次")
		}
		openedNote := handoverOpenedNote(closed.ShiftNo, command.Note)
		opened := model.Shift{
			ID: command.NewShiftID, TenantID: command.TenantID, StoreID: command.StoreID, DrawerID: closed.DrawerID,
			ShiftNo: "S-" + command.NewShiftID, Status: model.ShiftStatusOpen, OpenedBy: command.SuccessorUserID,
			OpenedAt: command.At, OpeningFloatAmount: command.Actual, Note: openedNote, CreatedAt: command.At, UpdatedAt: command.At,
		}
		_, e = tx.Ctx(ctx).Exec("INSERT INTO shifts (id,tenant_id,store_id,drawer_id,shift_no,status,opened_by,opened_at,opening_float_amount,note) VALUES (?,?,?,?,?,'open',?,?,?,?)", opened.ID, opened.TenantID, opened.StoreID, opened.DrawerID, opened.ShiftNo, opened.OpenedBy, opened.OpenedAt, opened.OpeningFloatAmount, opened.Note)
		if e != nil {
			return financeWriteError(e, "写入交接开班")
		}
		if opened.OpeningFloatAmount > 0 {
			_, e = tx.Ctx(ctx).Exec("INSERT INTO cash_movements (id,tenant_id,store_id,shift_id,sequence_no,movement_type,amount,reason,actor_user_id,request_id,occurred_at) VALUES (?,?,?,?,1,'opening_float',?,?,?,?,?)", ulid.Make().String(), opened.TenantID, opened.StoreID, opened.ID, opened.OpeningFloatAmount, "opening float", opened.OpenedBy, command.RequestID, opened.OpenedAt)
			if e != nil {
				return financeWriteError(e, "写入备用金流水")
			}
		}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "shift.opened", "shift", opened.ID, command.RequestID, nil, opened); e != nil {
			return e
		}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "shift.handed_over", "shift", closed.ID, command.RequestID, closed, opened); e != nil {
			return e
		}
		out = &model.HandoverShiftResult{ClosedShift: *closed, OpenedShift: opened}
		return nil
	})
	return
}

// closeOpenShiftTx 锁定开放班次后计算预期现金并关班，非开放状态时返回冲突。
func closeOpenShiftTx(ctx context.Context, tx gdb.TX, tenantID, storeID, shiftID, actorID string, actual int64, note, requestID string, closedAt time.Time) (*model.Shift, error) {
	var row struct {
		ID, TenantID, StoreID, DrawerID, ShiftNo, Status, OpenedBy, Note string
		OpenedAt, CreatedAt, UpdatedAt                                   *gtime.Time
		OpeningFloatAmount                                               int64 `orm:"opening_float_amount"`
	}
	e := tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,drawer_id,shift_no,status,opened_by,opened_at,opening_float_amount,note,created_at,updated_at FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, shiftID)
	if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
		return nil, fail(consts.CodeNotFound, "未找到班次")
	}
	if e != nil {
		return nil, gerror.Wrap(e, "锁定班次")
	}
	if row.Status != model.ShiftStatusOpen {
		return nil, fail(consts.CodeConflict, "班次未处于开启状态")
	}
	var aggregate struct {
		Expected int64 `orm:"expected"`
	}
	e = tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) expected FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", tenantID, storeID, shiftID)
	if e != nil {
		return nil, gerror.Wrap(e, "汇总班次现金流水")
	}
	variance := actual - aggregate.Expected
	_, e = tx.Ctx(ctx).Exec("UPDATE shifts SET status='closed',closed_by=?,closed_at=?,expected_cash_amount=?,actual_cash_amount=?,variance_amount=?,note=? WHERE tenant_id=? AND store_id=? AND id=? AND status='open'", actorID, closedAt, aggregate.Expected, actual, variance, note, tenantID, storeID, shiftID)
	if e != nil {
		return nil, financeWriteError(e, "更新已关闭班次")
	}
	expectedValue, actualValue, varianceValue := aggregate.Expected, actual, variance
	closed := &model.Shift{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, DrawerID: row.DrawerID, ShiftNo: row.ShiftNo, Status: model.ShiftStatusClosed, OpenedBy: row.OpenedBy, OpenedAt: toTime(row.OpenedAt), OpeningFloatAmount: row.OpeningFloatAmount, ClosedBy: actorID, ClosedAt: &closedAt, ExpectedCashAmount: &expectedValue, ActualCashAmount: &actualValue, VarianceAmount: &varianceValue, Note: note, CreatedAt: toTime(row.CreatedAt), UpdatedAt: closedAt}
	before := model.Shift{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, DrawerID: row.DrawerID, ShiftNo: row.ShiftNo, Status: row.Status, OpenedBy: row.OpenedBy, OpenedAt: toTime(row.OpenedAt), OpeningFloatAmount: row.OpeningFloatAmount, Note: row.Note}
	if e = insertAudit(ctx, tx, tenantID, storeID, actorID, "shift.closed", "shift", shiftID, requestID, before, closed); e != nil {
		return nil, e
	}
	return closed, nil
}

// handoverOpenedNote 生成交班开班备注，超长时截断到 500 个字符。
func handoverOpenedNote(closedShiftNo, note string) string {
	base := "交班接收自班次 " + closedShiftNo
	if note != "" {
		base += "：" + note
	}
	runes := []rune(base)
	if len(runes) > 500 {
		return string(runes[:500])
	}
	return base
}

// CreateCashPayment 在事务中占用幂等键，锁定订单和班次后登记现金支付。
func (r *MySQLRepository) CreateCashPayment(ctx context.Context, command model.CashPaymentCommand) (out model.CashPaymentResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.PaymentTransactions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 锁定顺序按设计为 idempotency -> order -> shift -> payment aggregate。
		_, e := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", ulid.Make().String(), command.TenantID, command.StoreID, cashPaymentOperation, command.RequestID, command.RequestSHA256, command.TransactionID, cashPaymentTTLHours)
		if e != nil {
			return financeWriteError(e, "占用现金支付请求")
		}
		var idem struct {
			ID, StoreID, RequestSHA256, Status, LeaseOwner, ResponseBody string
		}
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, cashPaymentOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定现金支付请求")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码现金支付重放响应")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != command.TransactionID {
			return fail(consts.CodeConflict, "现金支付请求仍在处理中")
		}

		var orderRow struct {
			ID, Status      string
			Held            uint
			TotalAmount     int64  `orm:"total_amount"`
			DiningSessionID string `orm:"dining_session_id"`
		}
		e = tx.Ctx(ctx).GetScan(&orderRow, "SELECT id,status,held,total_amount,COALESCE(dining_session_id,'') dining_session_id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || orderRow.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定支付关联订单")
		}
		if orderRow.Held != 0 || (orderRow.Status != "confirmed" && orderRow.Status != "preparing" && orderRow.Status != "ready") {
			return fail(consts.CodeConflict, "订单当前不可支付")
		}

		var shift struct{ ID, Status, OpenedBy string }
		e = tx.Ctx(ctx).GetScan(&shift, "SELECT id,status,opened_by FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.ShiftID)
		if errors.Is(e, sql.ErrNoRows) || shift.ID == "" {
			return fail(consts.CodeNotFound, "未找到班次")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定支付关联班次")
		}
		if shift.Status != model.ShiftStatusOpen || shift.OpenedBy != command.ActorID {
			return fail(consts.CodeConflict, "收银员没有本人开启的班次")
		}

		var paymentRows []struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&paymentRows, "SELECT id FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded' FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定支付汇总记录")
		}
		var aggregate struct {
			Paid int64 `orm:"paid"`
		}
		e = tx.Ctx(ctx).GetScan(&aggregate, "SELECT COALESCE(SUM(amount),0) paid FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return gerror.Wrap(e, "汇总支付金额")
		}
		if aggregate.Paid > orderRow.TotalAmount || command.Amount > orderRow.TotalAmount-aggregate.Paid {
			return fail(consts.CodeConflict, "现金支付金额超过订单总额")
		}

		change := command.ReceivedAmount - command.Amount
		payment := model.CashPaymentTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentIntentID: command.IntentID, PaymentAttemptID: command.AttemptID, ShiftID: command.ShiftID, TransactionNo: "P-" + command.TransactionID, Channel: model.PayChannelCash, Amount: command.Amount, ReceivedAmount: command.ReceivedAmount, ChangeAmount: change, Status: model.PayStatusSucceeded, CashierUserID: command.ActorID, PaidAt: command.PaidAt}
		_, e = tx.Model(dao.PaymentIntents.Table()).Safe().Ctx(ctx).Data(do.PaymentIntents{Id: command.IntentID, TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID, Channel: model.PayChannelCash, RequestedAmount: command.Amount, Status: model.PayStatusSucceeded, CreatedBy: command.ActorID, SucceededAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入支付意图")
		}
		_, e = tx.Model(dao.PaymentAttempts.Table()).Safe().Ctx(ctx).Data(do.PaymentAttempts{Id: command.AttemptID, TenantId: command.TenantID, StoreId: command.StoreID, PaymentIntentId: command.IntentID, AttemptNo: 1, Status: "succeeded", FailureReason: "", StartedAt: gtime.New(command.PaidAt), FinishedAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入支付尝试")
		}
		_, e = tx.Model(dao.PaymentTransactions.Table()).Safe().Ctx(ctx).Data(do.PaymentTransactions{Id: payment.ID, TenantId: payment.TenantID, StoreId: payment.StoreID, OrderId: payment.OrderID, PaymentIntentId: payment.PaymentIntentID, PaymentAttemptId: payment.PaymentAttemptID, ShiftId: payment.ShiftID, TransactionNo: payment.TransactionNo, Channel: payment.Channel, Amount: payment.Amount, ReceivedAmount: payment.ReceivedAmount, ChangeAmount: payment.ChangeAmount, Status: payment.Status, CashierUserId: payment.CashierUserID, PaidAt: gtime.New(payment.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入支付交易")
		}
		var sequence struct {
			Value uint64 `orm:"value"`
		}
		e = tx.Ctx(ctx).GetScan(&sequence, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", command.TenantID, command.StoreID, command.ShiftID)
		if e != nil {
			return gerror.Wrap(e, "分配现金流水序号")
		}
		_, e = tx.Model(dao.CashMovements.Table()).Safe().Ctx(ctx).Data(do.CashMovements{Id: command.MovementID, TenantId: command.TenantID, StoreId: command.StoreID, ShiftId: command.ShiftID, SequenceNo: sequence.Value, MovementType: "cash_sale", Amount: command.Amount, PaymentTransactionId: command.TransactionID, Reason: "cash sale", ActorUserId: command.ActorID, RequestId: command.RequestID, OccurredAt: gtime.New(command.PaidAt)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入现金销售流水")
		}
		out = model.CashPaymentResult{Payment: payment}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "payment.cash.succeeded", "payment_transaction", command.TransactionID, command.RequestID, nil, out); e != nil {
			return e
		}
		// 本次收款结清且订单已出餐（或无菜品金额单）时自动完成订单。
		if e = autoCompleteOrderIfSettled(ctx, tx, command.TenantID, command.StoreID, command.OrderID, orderRow.Status, orderRow.TotalAmount, aggregate.Paid+command.Amount, command.ActorID, gtime.New(command.PaidAt)); e != nil {
			return e
		}
		// 本次收款后会话内订单全部结清（其余订单已取消/已完成）时自动清台，与微信结算同规则。
		if e = closeDiningSessionIfSettled(ctx, tx, command.TenantID, command.StoreID, orderRow.DiningSessionID, gtime.New(command.PaidAt)); e != nil {
			return e
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码现金支付响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='payment_transaction',resource_id=?,response_code=200,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", command.TransactionID, string(body), cashPaymentTTLHours, idem.ID, command.TransactionID)
		if e != nil {
			return financeWriteError(e, "完成现金支付请求")
		}
		n, e := res.RowsAffected()
		if e != nil || n != 1 {
			return fail(consts.CodeConflict, "现金支付请求完成状态丢失")
		}
		return nil
	})
	return
}

const refundSelectSQL = "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,COALESCE(requested_by,'') requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds"

type refundRow struct {
	ID, TenantID, StoreID, OrderID, PaymentTransactionID string
	RefundNo, Reason, Status, RequestedBy                string
	ApprovedBy, RejectedBy, RejectionReason              string
	RequestedAmount                                      int64
	RequestedAt, ApprovedAt, RejectedAt, CompletedAt     *gtime.Time
}

// refundModel 把退款查询行转换为业务模型。
func refundModel(row refundRow) model.CashRefund {
	out := model.CashRefund{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, OrderID: row.OrderID, PaymentTransactionID: row.PaymentTransactionID, RefundNo: row.RefundNo, RequestedAmount: row.RequestedAmount, Reason: row.Reason, Status: row.Status, RequestedBy: row.RequestedBy, RequestedAt: toTime(row.RequestedAt), ApprovedBy: row.ApprovedBy, RejectedBy: row.RejectedBy, RejectionReason: row.RejectionReason}
	if row.ApprovedAt != nil {
		v := row.ApprovedAt.Time
		out.ApprovedAt = &v
	}
	if row.RejectedAt != nil {
		v := row.RejectedAt.Time
		out.RejectedAt = &v
	}
	if row.CompletedAt != nil {
		v := row.CompletedAt.Time
		out.CompletedAt = &v
	}
	return out
}

// GetOrderCashRefundContext 读取订单上已成功的现金支付，并按待审批、已批准和已完成退款计算可退余额。
func (r *MySQLRepository) GetOrderCashRefundContext(ctx context.Context, tenantID, storeID, orderID string) (model.OrderCashRefundContext, error) {
	var order struct {
		ID      string
		OrderNo string `orm:"order_no"`
		Status  string
	}
	err := g.DB().GetScan(ctx, &order, "SELECT id,order_no,status FROM orders WHERE tenant_id=? AND store_id=? AND id=?", tenantID, storeID, orderID)
	if errors.Is(err, sql.ErrNoRows) || order.ID == "" {
		return model.OrderCashRefundContext{}, fail(consts.CodeNotFound, "未找到订单")
	}
	if err != nil {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询退款订单")
	}
	var store struct {
		ID       string
		Required int `orm:"refund_approval_required"`
	}
	err = g.DB().GetScan(ctx, &store, "SELECT id,refund_approval_required FROM stores WHERE tenant_id=? AND id=?", tenantID, storeID)
	if errors.Is(err, sql.ErrNoRows) || store.ID == "" {
		return model.OrderCashRefundContext{}, fail(consts.CodeNotFound, "未找到门店")
	}
	if err != nil {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询退款审批配置")
	}
	var payments []struct {
		ID     string
		Amount int64
	}
	if err = g.DB().Ctx(ctx).Raw("SELECT id,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND channel='cash' AND status='succeeded' ORDER BY paid_at ASC, id ASC", tenantID, storeID, orderID).Scan(&payments); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询可退现金支付")
	}
	var refunds []refundRow
	if err = g.DB().Ctx(ctx).Raw(refundSelectSQL+" WHERE tenant_id=? AND store_id=? AND order_id=? ORDER BY requested_at ASC, id ASC", tenantID, storeID, orderID).Scan(&refunds); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.OrderCashRefundContext{}, gerror.Wrap(err, "查询订单现金退款")
	}
	grouped := make(map[string][]model.CashRefund, len(payments))
	reserved := make(map[string]int64, len(payments))
	for _, row := range refunds {
		item := refundModel(row)
		grouped[row.PaymentTransactionID] = append(grouped[row.PaymentTransactionID], item)
		if row.Status != model.RefundStatusPending && row.Status != model.RefundStatusApproved && row.Status != model.RefundStatusCompleted {
			continue
		}
		next, addErr := addReservedAmount(reserved[row.PaymentTransactionID], row.RequestedAmount)
		if addErr != nil {
			return model.OrderCashRefundContext{}, addErr
		}
		reserved[row.PaymentTransactionID] = next
	}
	out := model.OrderCashRefundContext{OrderID: order.ID, OrderNo: order.OrderNo, Status: order.Status, RefundApprovalRequired: store.Required != 0, Payments: make([]model.CashRefundablePayment, 0, len(payments))}
	for _, payment := range payments {
		held := reserved[payment.ID]
		refundable := payment.Amount - held
		if held > payment.Amount {
			refundable = 0
		}
		items := grouped[payment.ID]
		if items == nil {
			items = make([]model.CashRefund, 0)
		}
		out.Payments = append(out.Payments, model.CashRefundablePayment{PaymentTransactionID: payment.ID, Channel: model.PayChannelCash, Amount: payment.Amount, ReservedAmount: held, RefundableAmount: refundable, Refunds: items})
	}
	return out, nil
}

// ListCashRefunds 按状态分页查询门店现金退款。未指定状态时只返回待审批和已批准。
func (r *MySQLRepository) ListCashRefunds(ctx context.Context, tenantID, storeID string, in ListCashRefundsInput) (model.CashRefundPage, error) {
	args := []any{tenantID, storeID}
	where := " WHERE tenant_id=? AND store_id=?"
	if in.Status != "" {
		where += " AND status=?"
		args = append(args, in.Status)
	} else {
		where += " AND status IN ('pending','approved')"
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(1) total FROM refunds"+where, args...); err != nil {
		return model.CashRefundPage{}, gerror.Wrap(err, "统计现金退款")
	}
	queryArgs := append(append([]any(nil), args...), in.PageSize, (in.Page-1)*in.PageSize)
	var rows []refundRow
	if err := g.DB().Ctx(ctx).Raw(refundSelectSQL+where+" ORDER BY requested_at DESC, id DESC LIMIT ? OFFSET ?", queryArgs...).Scan(&rows); err != nil {
		return model.CashRefundPage{}, gerror.Wrap(err, "查询现金退款")
	}
	items := make([]model.CashRefund, 0, len(rows))
	for _, row := range rows {
		items = append(items, refundModel(row))
	}
	return model.CashRefundPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: count.Total}, nil
}

// addReservedAmount 安全累加已占用的退款金额，溢出时拒绝。
func addReservedAmount(total, amount int64) (int64, error) {
	if amount <= 0 || total > math.MaxInt64-amount {
		return 0, fail(consts.CodeConflict, "退款汇总数据无效")
	}
	return total + amount, nil
}

// claimFinanceRequest 插入或查询资金操作的幂等请求，已完成则返回可回放的响应体。
func claimFinanceRequest(ctx context.Context, tx gdb.TX, operation, owner, tenantID, storeID, requestID, requestHash string) (string, string, bool, error) {
	_, err := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", ulid.Make().String(), tenantID, storeID, operation, requestID, requestHash, owner, cashPaymentTTLHours)
	if err != nil {
		return "", "", false, financeWriteError(err, "占用资金操作请求")
	}
	var row struct{ ID, StoreID, RequestSHA256, Status, LeaseOwner, ResponseBody string }
	if err = tx.Ctx(ctx).GetScan(&row, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", tenantID, operation, requestID); err != nil {
		return "", "", false, gerror.Wrap(err, "锁定资金操作请求")
	}
	if row.StoreID != storeID || row.RequestSHA256 != requestHash {
		return "", "", false, fail(consts.CodeConflict, "幂等键已被其他请求使用")
	}
	if row.Status == "completed" {
		return row.ID, row.ResponseBody, true, nil
	}
	if row.Status != "processing" || row.LeaseOwner != owner {
		return "", "", false, fail(consts.CodeConflict, "资金操作请求仍在处理中")
	}
	return row.ID, "", false, nil
}

// completeFinanceRequest 把资金操作响应写入幂等请求并标记为已完成。
func completeFinanceRequest(ctx context.Context, tx gdb.TX, idemID, owner, resourceType, resourceID string, response any) error {
	body, err := json.Marshal(response)
	if err != nil {
		return gerror.Wrap(err, "编码资金操作响应")
	}
	result, err := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type=?,resource_id=?,response_code=200,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", resourceType, resourceID, string(body), cashPaymentTTLHours, idemID, owner)
	if err != nil {
		return financeWriteError(err, "完成资金操作请求")
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return fail(consts.CodeConflict, "资金操作请求完成状态丢失")
	}
	return nil
}

// lockRefundAggregate 锁定同一笔支付下的退款记录，用于汇总已申请金额。
func lockRefundAggregate(ctx context.Context, tx gdb.TX, tenantID, storeID, paymentID string) (int64, error) {
	var rows []struct {
		ID              string
		RequestedAmount int64 `orm:"requested_amount"`
	}
	if err := tx.Ctx(ctx).GetScan(&rows, "SELECT id,requested_amount FROM refunds WHERE tenant_id=? AND store_id=? AND payment_transaction_id=? AND status IN ('pending','approved','completed') FOR UPDATE", tenantID, storeID, paymentID); err != nil {
		return 0, gerror.Wrap(err, "锁定退款汇总记录")
	}
	var total int64
	for _, row := range rows {
		if row.RequestedAmount <= 0 || total > math.MaxInt64-row.RequestedAmount {
			return 0, fail(consts.CodeConflict, "退款汇总数据无效")
		}
		total += row.RequestedAmount
	}
	return total, nil
}

// loadRefundApprovalRequired 锁定门店行并读取退款是否需要审批。缺省为需要审批。
func loadRefundApprovalRequired(ctx context.Context, tx gdb.TX, tenantID, storeID string) (bool, error) {
	var row struct {
		ID       string `orm:"id"`
		Required int    `orm:"refund_approval_required"`
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT id,refund_approval_required FROM stores WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, storeID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return true, fail(consts.CodeNotFound, "未找到门店")
	}
	if err != nil {
		return true, gerror.Wrap(err, "查询退款审批配置")
	}
	return row.Required != 0, nil
}

// RequestCashRefund 在事务中占用幂等键并创建现金退款申请。是否直接批准由门店配置决定。
func (r *MySQLRepository) RequestCashRefund(ctx context.Context, command model.CashRefundCommand) (out model.CashRefundResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundRequestOperation, command.RefundID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "解码退款请求重放响应")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || order.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款关联订单")
		}
		var payment struct {
			ID, OrderID, Channel, Status string
			Amount                       int64
		}
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id,channel,status,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return fail(consts.CodeNotFound, "未找到支付交易")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款关联支付")
		}
		if payment.OrderID != command.OrderID || payment.Channel != model.PayChannelCash || payment.Status != model.PayStatusSucceeded {
			return fail(consts.CodeConflict, "支付当前不可退款")
		}
		reserved, e := lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID)
		if e != nil {
			return e
		}
		if reserved > payment.Amount || command.Amount > payment.Amount-reserved {
			return fail(consts.CodeConflict, "现金退款金额超过可退支付金额")
		}
		approvalRequired, e := loadRefundApprovalRequired(ctx, tx, command.TenantID, command.StoreID)
		if e != nil {
			return e
		}
		status := initialRefundStatus(approvalRequired, command.ActorID)
		refund := model.CashRefund{ID: command.RefundID, TenantID: command.TenantID, StoreID: command.StoreID, OrderID: command.OrderID, PaymentTransactionID: payment.ID, RefundNo: "R-" + command.RefundID, RequestedAmount: command.Amount, Reason: command.Reason, Status: status, RequestedBy: command.ActorID, RequestedAt: command.At}
		approvedBy := any(nil)
		var approvedAt *gtime.Time
		if status == model.RefundStatusApproved {
			approvedBy = command.ActorID
			approvedAt = gtime.New(command.At)
			refund.ApprovedBy = command.ActorID
			at := command.At
			refund.ApprovedAt = &at
		}
		_, e = tx.Model(dao.Refunds.Table()).Safe().Ctx(ctx).Data(do.Refunds{Id: refund.ID, TenantId: refund.TenantID, StoreId: refund.StoreID, OrderId: refund.OrderID, PaymentTransactionId: refund.PaymentTransactionID, RefundNo: refund.RefundNo, RequestedAmount: refund.RequestedAmount, Reason: refund.Reason, Status: refund.Status, RequestedBy: refund.RequestedBy, RequestedAt: gtime.New(refund.RequestedAt), ApprovedBy: approvedBy, ApprovedAt: approvedAt, RejectionReason: ""}).Insert()
		if e != nil {
			return financeWriteError(e, "写入退款请求")
		}
		out = model.CashRefundResult{Refund: refund}
		action := "refund.cash.requested"
		if status == model.RefundStatusApproved {
			action = "refund.cash.auto_approved"
		}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, action, "refund", refund.ID, command.RequestID, nil, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, command.RefundID, "refund", refund.ID, out)
	})
	return
}

// DecideCashRefund 在事务中批准或驳回退款申请，并写入相应审计。
func (r *MySQLRepository) DecideCashRefund(ctx context.Context, command model.CashRefundDecisionCommand) (out model.CashRefundResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var located struct{ OrderID, PaymentTransactionID string }
	if err = dao.Refunds.Ctx(ctx).Fields("order_id,payment_transaction_id").Where(do.Refunds{TenantId: command.TenantID, StoreId: command.StoreID, Id: command.RefundID}).Scan(&located); err != nil {
		return out, gerror.Wrap(err, "定位退款审批记录")
	}
	if located.OrderID == "" {
		return out, fail(consts.CodeNotFound, "未找到退款")
	}
	owner := ulid.Make().String()
	err = dao.Refunds.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundDecideOperation, owner, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "解码退款审批重放响应")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款审批关联订单")
		}
		var payment struct{ ID, OrderID string }
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return fail(consts.CodeNotFound, "未找到支付交易")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款审批关联支付")
		}
		if payment.OrderID != located.OrderID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if _, e = lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, located.PaymentTransactionID); e != nil {
			return e
		}
		var row refundRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款审批记录")
		}
		if row.OrderID != located.OrderID || row.PaymentTransactionID != located.PaymentTransactionID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if row.Status != model.RefundStatusPending {
			return fail(consts.CodeConflict, "退款不处于待审批状态")
		}
		before := refundModel(row)
		var updateResult sql.Result
		if command.Approve {
			updateResult, e = tx.Ctx(ctx).Exec("UPDATE refunds SET status='approved',approved_by=?,approved_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='pending'", command.ActorID, command.At, command.TenantID, command.StoreID, command.RefundID)
			row.Status = model.RefundStatusApproved
			row.ApprovedBy = command.ActorID
			row.ApprovedAt = gtime.New(command.At)
		} else {
			updateResult, e = tx.Ctx(ctx).Exec("UPDATE refunds SET status='rejected',rejected_by=?,rejected_at=?,rejection_reason=? WHERE tenant_id=? AND store_id=? AND id=? AND status='pending'", command.ActorID, command.At, command.RejectionReason, command.TenantID, command.StoreID, command.RefundID)
			row.Status = model.RefundStatusRejected
			row.RejectedBy = command.ActorID
			row.RejectedAt = gtime.New(command.At)
			row.RejectionReason = command.RejectionReason
		}
		if e != nil {
			return financeWriteError(e, "更新退款审批结果")
		}
		if affected, rowsErr := updateResult.RowsAffected(); rowsErr != nil || affected != 1 {
			return fail(consts.CodeConflict, "退款审批状态更新丢失")
		}
		out = model.CashRefundResult{Refund: refundModel(row)}
		action := "refund.cash.rejected"
		if command.Approve {
			action = "refund.cash.approved"
		}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, action, "refund", command.RefundID, command.RequestID, before, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, owner, "refund", command.RefundID, out)
	})
	return
}

// CompleteCashRefund 在事务中完成已批准退款，登记退款流水并更新支付状态。
func (r *MySQLRepository) CompleteCashRefund(ctx context.Context, command model.CashRefundCommand) (out model.CashRefundCompletionResult, err error) {
	if command.PlatformActorID != "" {
		return out, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var located struct{ OrderID, PaymentTransactionID string }
	if err = dao.Refunds.Ctx(ctx).Fields("order_id,payment_transaction_id").Where(do.Refunds{TenantId: command.TenantID, StoreId: command.StoreID, Id: command.RefundID}).Scan(&located); err != nil {
		return out, gerror.Wrap(err, "定位退款完成记录")
	}
	if located.OrderID == "" {
		return out, fail(consts.CodeNotFound, "未找到退款")
	}
	err = dao.RefundTransactions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID, body, replay, e := claimFinanceRequest(ctx, tx, cashRefundCompleteOperation, command.TransactionID, command.TenantID, command.StoreID, command.RequestID, command.RequestSHA256)
		if e != nil {
			return e
		}
		if replay {
			if e = json.Unmarshal([]byte(body), &out); e != nil {
				return gerror.Wrap(e, "解码退款完成重放响应")
			}
			out.Idempotent = true
			return nil
		}
		var order struct{ ID string }
		e = tx.Ctx(ctx).GetScan(&order, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.OrderID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成关联订单")
		}
		var shift struct{ ID, Status, OpenedBy string }
		e = tx.Ctx(ctx).GetScan(&shift, "SELECT id,status,opened_by FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.ShiftID)
		if errors.Is(e, sql.ErrNoRows) || shift.ID == "" {
			return fail(consts.CodeNotFound, "未找到班次")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成关联班次")
		}
		if shift.Status != model.ShiftStatusOpen || shift.OpenedBy != command.ActorID {
			return fail(consts.CodeConflict, "收银员没有本人开启的班次")
		}
		var payment struct {
			ID, OrderID, Status, Channel string
			Amount                       int64
		}
		e = tx.Ctx(ctx).GetScan(&payment, "SELECT id,order_id,status,channel,amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, located.PaymentTransactionID)
		if errors.Is(e, sql.ErrNoRows) || payment.ID == "" {
			return fail(consts.CodeNotFound, "未找到支付交易")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成关联支付")
		}
		if payment.OrderID != located.OrderID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if payment.Status != model.PayStatusSucceeded || payment.Channel != model.PayChannelCash {
			return fail(consts.CodeConflict, "支付当前不可退款")
		}
		if _, e = lockRefundAggregate(ctx, tx, command.TenantID, command.StoreID, payment.ID); e != nil {
			return e
		}
		var row refundRow
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,order_id,payment_transaction_id,refund_no,requested_amount,reason,status,requested_by,requested_at,COALESCE(approved_by,'') approved_by,approved_at,COALESCE(rejected_by,'') rejected_by,rejected_at,rejection_reason,completed_at FROM refunds WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return gerror.Wrap(e, "锁定退款完成记录")
		}
		if row.OrderID != located.OrderID || row.PaymentTransactionID != located.PaymentTransactionID {
			return fail(consts.CodeConflict, "退款归属已变更")
		}
		if row.Status != model.RefundStatusApproved {
			return fail(consts.CodeConflict, "退款未获批准")
		}
		before := refundModel(row)
		transaction := model.CashRefundTransaction{ID: command.TransactionID, TenantID: command.TenantID, StoreID: command.StoreID, RefundID: command.RefundID, PaymentTransactionID: payment.ID, ShiftID: command.ShiftID, TransactionNo: "RT-" + command.TransactionID, Channel: model.PayChannelCash, Amount: row.RequestedAmount, Status: model.PayStatusSucceeded, HandledBy: command.ActorID, ProcessedAt: command.At}
		_, e = tx.Model(dao.RefundTransactions.Table()).Safe().Ctx(ctx).Data(do.RefundTransactions{Id: transaction.ID, TenantId: transaction.TenantID, StoreId: transaction.StoreID, RefundId: transaction.RefundID, PaymentTransactionId: transaction.PaymentTransactionID, ShiftId: transaction.ShiftID, TransactionNo: transaction.TransactionNo, Channel: transaction.Channel, Amount: transaction.Amount, Status: transaction.Status, HandledBy: transaction.HandledBy, ProcessedAt: gtime.New(transaction.ProcessedAt), FailureReason: ""}).Insert()
		if e != nil {
			return financeWriteError(e, "写入退款交易")
		}
		var seq struct {
			Value uint64 `orm:"value"`
		}
		if e = tx.Ctx(ctx).GetScan(&seq, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", command.TenantID, command.StoreID, command.ShiftID); e != nil {
			return gerror.Wrap(e, "分配退款流水序号")
		}
		_, e = tx.Model(dao.CashMovements.Table()).Safe().Ctx(ctx).Data(do.CashMovements{Id: command.MovementID, TenantId: command.TenantID, StoreId: command.StoreID, ShiftId: command.ShiftID, SequenceNo: seq.Value, MovementType: "cash_refund", Amount: -row.RequestedAmount, RefundTransactionId: transaction.ID, Reason: row.Reason, ActorUserId: command.ActorID, RequestId: command.RequestID, OccurredAt: gtime.New(command.At)}).Insert()
		if e != nil {
			return financeWriteError(e, "写入现金退款流水")
		}
		updateResult, e := tx.Ctx(ctx).Exec("UPDATE refunds SET status='completed',completed_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='approved'", command.At, command.TenantID, command.StoreID, command.RefundID)
		if e != nil {
			return financeWriteError(e, "完成退款")
		}
		if affected, rowsErr := updateResult.RowsAffected(); rowsErr != nil || affected != 1 {
			return fail(consts.CodeConflict, "退款完成状态更新丢失")
		}
		row.Status = model.RefundStatusCompleted
		row.CompletedAt = gtime.New(command.At)
		out = model.CashRefundCompletionResult{Refund: refundModel(row), Transaction: transaction}
		if e = insertAudit(ctx, tx, command.TenantID, command.StoreID, command.ActorID, "refund.cash.completed", "refund", command.RefundID, command.RequestID, before, out); e != nil {
			return e
		}
		return completeFinanceRequest(ctx, tx, idemID, command.TransactionID, "refund", command.RefundID, out)
	})
	return
}

const shiftSelectSQL = "SELECT s.id,s.tenant_id,s.store_id,s.drawer_id,s.shift_no,s.status,COALESCE(s.opened_by,'') opened_by,COALESCE(s.platform_opened_by,'') platform_opened_by,s.opened_at,s.opening_float_amount,COALESCE(s.closed_by,'') closed_by,COALESCE(s.platform_closed_by,'') platform_closed_by,s.closed_at,CASE WHEN s.status='closed' THEN s.expected_cash_amount ELSE COALESCE(m.expected,0) END expected_cash_amount,s.actual_cash_amount,s.variance_amount,s.note,s.created_at,s.updated_at FROM shifts s LEFT JOIN (SELECT tenant_id,store_id,shift_id,SUM(amount) expected FROM cash_movements GROUP BY tenant_id,store_id,shift_id) m ON m.tenant_id=s.tenant_id AND m.store_id=s.store_id AND m.shift_id=s.id"

type shiftScanRow struct {
	ID, TenantID, StoreID, DrawerID, ShiftNo, Status, OpenedBy, PlatformOpenedBy, ClosedBy, PlatformClosedBy, Note string
	OpenedAt, ClosedAt, CreatedAt, UpdatedAt                                                                       *gtime.Time
	OpeningFloatAmount                                                                                             int64  `orm:"opening_float_amount"`
	ExpectedCashAmount                                                                                             *int64 `orm:"expected_cash_amount"`
	ActualCashAmount                                                                                               *int64 `orm:"actual_cash_amount"`
	VarianceAmount                                                                                                 *int64 `orm:"variance_amount"`
}

// toModel 把班次查询行转换为业务模型。
func (row shiftScanRow) toModel() model.Shift {
	value := model.Shift{
		ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, DrawerID: row.DrawerID,
		ShiftNo: row.ShiftNo, Status: row.Status, OpenedBy: row.OpenedBy, PlatformOpenedBy: row.PlatformOpenedBy,
		OpenedAt: toTime(row.OpenedAt), OpeningFloatAmount: row.OpeningFloatAmount, ClosedBy: row.ClosedBy,
		PlatformClosedBy: row.PlatformClosedBy, Note: row.Note, CreatedAt: toTime(row.CreatedAt), UpdatedAt: toTime(row.UpdatedAt),
	}
	if row.ClosedAt != nil {
		closedAt := toTime(row.ClosedAt)
		value.ClosedAt = &closedAt
	}
	value.ExpectedCashAmount = row.ExpectedCashAmount
	value.ActualCashAmount = row.ActualCashAmount
	value.VarianceAmount = row.VarianceAmount
	return value
}

// summarizeMovements 按现金出入类型汇总班次的备用金、收款、退款和预计现金。
func summarizeMovements(shift model.Shift, movements []model.CashMovement) model.ShiftCashSummary {
	summary := model.ShiftCashSummary{OpeningFloatAmount: shift.OpeningFloatAmount}
	for _, movement := range movements {
		switch movement.MovementType {
		case model.CashMovementOpeningFloat:
			summary.OpeningFloatAmount = movement.Amount
		case model.CashMovementCashSale:
			summary.CashSalesAmount += movement.Amount
		case model.CashMovementCashRefund:
			summary.CashRefundAmount += -movement.Amount
		case model.CashMovementCashIn:
			summary.CashInAmount += movement.Amount
		case model.CashMovementCashOut:
			summary.CashOutAmount += -movement.Amount
		case model.CashMovementCashDrop:
			summary.CashDropAmount += -movement.Amount
		}
		summary.ExpectedCashAmount += movement.Amount
	}
	if len(movements) == 0 {
		summary.ExpectedCashAmount = shift.OpeningFloatAmount
	}
	return summary
}

// ListShifts 按状态分页查询班次列表并返回总数。
func (r *MySQLRepository) ListShifts(ctx context.Context, tenantID, storeID string, in ListShiftsInput) (model.ShiftPage, error) {
	args := []any{tenantID, storeID}
	where := " WHERE s.tenant_id=? AND s.store_id=?"
	if in.Status != "" {
		where += " AND s.status=?"
		args = append(args, in.Status)
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(1) total FROM shifts s"+where, args...); err != nil {
		return model.ShiftPage{}, gerror.Wrap(err, "统计班次历史")
	}
	queryArgs := append(append([]any(nil), args...), in.PageSize, (in.Page-1)*in.PageSize)
	var rows []shiftScanRow
	if err := g.DB().Ctx(ctx).Raw(shiftSelectSQL+where+" ORDER BY s.opened_at DESC, s.id DESC LIMIT ? OFFSET ?", queryArgs...).Scan(&rows); err != nil {
		return model.ShiftPage{}, gerror.Wrap(err, "查询班次历史")
	}
	items := make([]model.Shift, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.toModel())
	}
	return model.ShiftPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: count.Total}, nil
}

// GetShift 查询班次详情及其现金流水汇总，不存在时返回空。
func (r *MySQLRepository) GetShift(ctx context.Context, tenantID, storeID, shiftID string) (*model.ShiftDetail, error) {
	var row shiftScanRow
	err := g.DB().GetScan(ctx, &row, shiftSelectSQL+" WHERE s.tenant_id=? AND s.store_id=? AND s.id=?", tenantID, storeID, shiftID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询班次")
	}
	shift := row.toModel()
	var movementRows []struct {
		ID, TenantID, StoreID, ShiftID, MovementType, Reason, ActorUserID, PlatformActorID, RequestID string
		PaymentTransactionID, RefundTransactionID                                                     string
		OccurredAt                                                                                    *gtime.Time
		SequenceNo                                                                                    int64 `orm:"sequence_no"`
		Amount                                                                                        int64
	}
	if err = g.DB().Ctx(ctx).Raw("SELECT id,tenant_id,store_id,shift_id,sequence_no,movement_type,amount,COALESCE(payment_transaction_id,'') payment_transaction_id,COALESCE(refund_transaction_id,'') refund_transaction_id,reason,COALESCE(actor_user_id,'') actor_user_id,COALESCE(platform_actor_id,'') platform_actor_id,request_id,occurred_at FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=? ORDER BY sequence_no ASC, occurred_at ASC, id ASC", tenantID, storeID, shiftID).Scan(&movementRows); err != nil {
		return nil, gerror.Wrap(err, "查询班次现金流水")
	}
	movements := make([]model.CashMovement, 0, len(movementRows))
	for _, movement := range movementRows {
		movements = append(movements, model.CashMovement{
			ID: movement.ID, TenantID: movement.TenantID, StoreID: movement.StoreID, ShiftID: movement.ShiftID,
			SequenceNo: movement.SequenceNo, MovementType: movement.MovementType, Amount: movement.Amount,
			PaymentTransactionID: movement.PaymentTransactionID, RefundTransactionID: movement.RefundTransactionID,
			Reason: movement.Reason, ActorUserID: movement.ActorUserID, PlatformActorID: movement.PlatformActorID,
			RequestID: movement.RequestID, OccurredAt: toTime(movement.OccurredAt),
		})
	}
	summary := summarizeMovements(shift, movements)
	if shift.Status != model.ShiftStatusClosed {
		expected := summary.ExpectedCashAmount
		shift.ExpectedCashAmount = &expected
	}
	return &model.ShiftDetail{Shift: shift, Summary: summary, Movements: movements}, nil
}

// CreateShiftCashMovement 在事务中为开放班次追加一笔现金出入，并分配序号。
func (r *MySQLRepository) CreateShiftCashMovement(ctx context.Context, tenantID, storeID, actorID, platformActorID string, movement model.CashMovement) (out model.CashMovement, err error) {
	if platformActorID != "" {
		return model.CashMovement{}, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	err = dao.CashMovements.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var shift struct{ ID, Status string }
		e := tx.Ctx(ctx).GetScan(&shift, "SELECT id,status FROM shifts WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, movement.ShiftID)
		if errors.Is(e, sql.ErrNoRows) || shift.ID == "" {
			return fail(consts.CodeNotFound, "未找到班次")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定班次")
		}
		if shift.Status != model.ShiftStatusOpen {
			return fail(consts.CodeConflict, "班次未处于开启状态")
		}
		var existing struct {
			ID, TenantID, StoreID, ShiftID, MovementType, Reason, ActorUserID, PlatformActorID, RequestID string
			OccurredAt                                                                                    *gtime.Time
			SequenceNo                                                                                    int64 `orm:"sequence_no"`
			Amount                                                                                        int64
		}
		e = tx.Ctx(ctx).GetScan(&existing, "SELECT id,tenant_id,store_id,shift_id,sequence_no,movement_type,amount,reason,COALESCE(actor_user_id,'') actor_user_id,COALESCE(platform_actor_id,'') platform_actor_id,request_id,occurred_at FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=? AND request_id=? LIMIT 1", tenantID, storeID, movement.ShiftID, movement.RequestID)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "查询已登记的现金流水")
		}
		if existing.ID != "" {
			out = model.CashMovement{
				ID: existing.ID, TenantID: existing.TenantID, StoreID: existing.StoreID, ShiftID: existing.ShiftID,
				SequenceNo: existing.SequenceNo, MovementType: existing.MovementType, Amount: existing.Amount,
				Reason: existing.Reason, ActorUserID: existing.ActorUserID, PlatformActorID: existing.PlatformActorID,
				RequestID: existing.RequestID, OccurredAt: toTime(existing.OccurredAt),
			}
			return nil
		}
		var sequence struct{ Value int64 }
		if e = tx.Ctx(ctx).GetScan(&sequence, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM cash_movements WHERE tenant_id=? AND store_id=? AND shift_id=?", tenantID, storeID, movement.ShiftID); e != nil {
			return gerror.Wrap(e, "计算现金流水序号")
		}
		movement.SequenceNo = sequence.Value
		_, e = tx.Ctx(ctx).Exec("INSERT INTO cash_movements (id,tenant_id,store_id,shift_id,sequence_no,movement_type,amount,reason,actor_user_id,request_id,occurred_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)", movement.ID, tenantID, storeID, movement.ShiftID, movement.SequenceNo, movement.MovementType, movement.Amount, movement.Reason, actorID, movement.RequestID, movement.OccurredAt)
		if e != nil {
			return financeWriteError(e, "写入现金流水")
		}
		out = movement
		out.ActorUserID = actorID
		action := "cash.out.recorded"
		if movement.MovementType == model.CashMovementCashDrop {
			action = "cash.drop.recorded"
		}
		return insertAudit(ctx, tx, tenantID, storeID, actorID, action, "cash_movement", movement.ID, movement.RequestID, nil, out)
	})
	return
}

// insertAudit 把变更前后数据编码后写入审计事件。
func insertAudit(ctx context.Context, tx gdb.TX, tenantID, storeID, actorID, action, resourceType, resourceID, requestID string, before, after any) error {
	var beforeJSON, afterJSON []byte
	var err error
	if before != nil {
		beforeJSON, err = json.Marshal(before)
		if err != nil {
			return gerror.Wrap(err, "编码审计变更前数据")
		}
	}
	if after != nil {
		afterJSON, err = json.Marshal(after)
		if err != nil {
			return gerror.Wrap(err, "编码审计变更后数据")
		}
	}
	_, err = tx.Model(dao.AuditEvents.Table()).Safe().Ctx(ctx).Data(do.AuditEvents{Id: ulid.Make().String(), TenantId: tenantID, StoreId: storeID, ActorUserId: actorID, Action: action, ResourceType: resourceType, ResourceId: resourceID, RequestId: requestID, BeforeData: nullableJSON(beforeJSON), AfterData: nullableJSON(afterJSON)}).Insert()
	return financeWriteError(err, "写入审计事件")
}

// nullableJSON 空字节切片转为 SQL NULL，否则返回对应字符串。
func nullableJSON(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return string(value)
}

// financeWriteError 把 MySQL 唯一冲突等错误映射为对应业务错误。
func financeWriteError(err error, message string) error {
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

// toTime 把 GoFrame 时间指针转为 time.Time，空指针返回零值。
func toTime(value *gtime.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.Time
}
