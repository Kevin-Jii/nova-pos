package finance

// 班次仓储：开班、关班、交班、班次查询与班内现金流水（自 repository_mysql.go 拆分）。

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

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
