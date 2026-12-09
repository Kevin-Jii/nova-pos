package dining

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// diningSessionRow 是转台/并台事务里锁定读取的就餐会话行，字段布局与 CloseSession 的扫描结构一致。
type diningSessionRow struct {
	ID, TenantID, StoreID, TableID string
	GuestCount                     uint
	ServiceMode                    string `orm:"service_mode"`
	Status, OpenedBy               string
	PlatformOpenedBy               string `orm:"platform_opened_by"`
	OpenedAt                       *gtime.Time
	ClosedBy                       string
	ClosedAt                       *gtime.Time
	Note                           string
}

// toModel 把会话行转成领域模型。
func (r diningSessionRow) toModel() *model.DiningSession {
	return &model.DiningSession{ID: r.ID, TenantID: r.TenantID, StoreID: r.StoreID, TableID: r.TableID, GuestCount: r.GuestCount, ServiceMode: r.ServiceMode, Status: r.Status, OpenedBy: r.OpenedBy, PlatformOpenedBy: r.PlatformOpenedBy, OpenedAt: toTime(r.OpenedAt), ClosedBy: r.ClosedBy, PlatformClosedBy: "", ClosedAt: nil, Note: r.Note}
}

const diningSessionSelectSQL = "SELECT id,tenant_id,store_id,table_id,guest_count,service_mode,status,opened_by,platform_opened_by,opened_at,closed_by,closed_at,note FROM dining_sessions WHERE tenant_id=? AND store_id=? AND "

// lockSessionByID 在事务中按 ID 锁定一行就餐会话；不存在时返回未找到。
func lockSessionByID(ctx context.Context, tx gdb.TX, tenantID, storeID, sessionID string) (diningSessionRow, error) {
	var row diningSessionRow
	e := tx.Ctx(ctx).GetScan(&row, diningSessionSelectSQL+"id=? FOR UPDATE", tenantID, storeID, sessionID)
	if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
		return row, fail(consts.CodeNotFound, "未找到就餐会话")
	}
	if e != nil {
		return row, gerror.Wrap(e, "锁定就餐会话")
	}
	return row, nil
}

// TransferSession 在事务中把开放会话整体转到目标桌台：会话行只改 table_id，
// 挂在会话上的全部订单（结账与否都算）随会话一起走，不需要逐单迁移。
// 目标桌台必须启用、所属区域启用且当前没有开放会话；已有会话时应改用并台。
func (r *MySQLRepository) TransferSession(ctx context.Context, tenantID, storeID, sessionID, targetTableID, platformAdminID string, at time.Time) (out *model.DiningSession, err error) {
	err = dao.DiningSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		row, e := lockSessionByID(ctx, tx, tenantID, storeID, sessionID)
		if e != nil {
			return e
		}
		if row.Status != model.DiningSessionOpen {
			return fail(consts.CodeConflict, "就餐会话未处于开启状态")
		}
		if row.TableID == targetTableID {
			return fail(consts.CodeInvalidRequest, "目标桌台就是当前桌台")
		}
		var tableRow struct {
			Status     uint8 `orm:"status"`
			AreaStatus uint8 `orm:"area_status"`
		}
		e = tx.Ctx(ctx).GetScan(&tableRow, "SELECT t.status,a.status area_status FROM dining_tables t JOIN dining_areas a ON a.tenant_id=t.tenant_id AND a.store_id=t.store_id AND a.id=t.area_id WHERE t.tenant_id=? AND t.store_id=? AND t.id=? FOR UPDATE", tenantID, storeID, targetTableID)
		if errors.Is(e, sql.ErrNoRows) || tableRow.Status == 0 {
			return fail(consts.CodeNotFound, "未找到目标桌台")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定目标桌台")
		}
		if tableRow.Status != model.DiningStatusActive || tableRow.AreaStatus != model.DiningStatusActive {
			return fail(consts.CodeConflict, "目标桌台或所属区域已禁用")
		}
		var occupied struct {
			Cnt int `orm:"cnt"`
		}
		e = tx.Ctx(ctx).GetScan(&occupied, "SELECT COUNT(*) cnt FROM dining_sessions WHERE tenant_id=? AND store_id=? AND table_id=? AND status='open'", tenantID, storeID, targetTableID)
		if e != nil {
			return gerror.Wrap(e, "检查目标桌台会话")
		}
		if occupied.Cnt > 0 {
			return fail(consts.CodeConflict, "目标桌台已有进行中的会话，请改用并台")
		}
		_, e = tx.Model(dao.DiningSessions.Table()).Safe().Ctx(ctx).Where(do.DiningSessions{TenantId: tenantID, StoreId: storeID, Id: sessionID}).Data(do.DiningSessions{TableId: targetTableID}).Update()
		if e != nil {
			return diningWriteError(e, "更新就餐会话桌台")
		}
		if e = insertPlatformDiningAudit(ctx, tx, platformAdminID, tenantID, "dining.session.transfer", "dining_session", sessionID, storeID); e != nil {
			return e
		}
		row.TableID = targetTableID
		out = row.toModel()
		return nil
	})
	return
}

// MergeSession 在事务中把源会话的未结束订单（草稿/已确认/制作中/待取餐）改挂到目标桌台的
// 开放会话，人数相加，随后关闭源会话释放源桌台；已完成/已取消订单留在源会话下保留历史归属。
// 支付记录挂在订单上，随订单一起走，目标会话的应付/已收聚合自动包含合并过来的订单。
// 堂食与外带不能互并。
func (r *MySQLRepository) MergeSession(ctx context.Context, tenantID, storeID, sessionID, targetTableID, closedBy, platformClosedBy string, closedAt time.Time) (out *model.DiningSession, err error) {
	err = dao.DiningSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		source, e := lockSessionByID(ctx, tx, tenantID, storeID, sessionID)
		if e != nil {
			return e
		}
		if source.Status != model.DiningSessionOpen {
			return fail(consts.CodeConflict, "就餐会话未处于开启状态")
		}
		if source.TableID == targetTableID {
			return fail(consts.CodeInvalidRequest, "目标桌台就是当前桌台")
		}
		var target diningSessionRow
		e = tx.Ctx(ctx).GetScan(&target, diningSessionSelectSQL+"table_id=? AND status='open' FOR UPDATE", tenantID, storeID, targetTableID)
		if errors.Is(e, sql.ErrNoRows) || target.ID == "" {
			return fail(consts.CodeConflict, "目标桌台尚未开台，请改用转台")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定目标会话")
		}
		if source.ServiceMode != target.ServiceMode {
			return fail(consts.CodeConflict, "堂食与外带不能并台")
		}
		mergedGuests := source.GuestCount + target.GuestCount
		if mergedGuests > 65535 {
			return fail(consts.CodeInvalidRequest, "合并后就餐人数超过上限")
		}
		_, e = tx.Ctx(ctx).Exec("UPDATE orders SET dining_session_id=? WHERE tenant_id=? AND store_id=? AND dining_session_id=? AND status IN ('draft','confirmed','preparing','ready')", target.ID, tenantID, storeID, sessionID)
		if e != nil {
			return diningWriteError(e, "合并就餐会话订单")
		}
		_, e = tx.Model(dao.DiningSessions.Table()).Safe().Ctx(ctx).Where(do.DiningSessions{TenantId: tenantID, StoreId: storeID, Id: target.ID}).Data(do.DiningSessions{GuestCount: mergedGuests}).Update()
		if e != nil {
			return diningWriteError(e, "更新目标会话人数")
		}
		// 生成的 do.DiningSessions 尚无 platform_closed_by 字段（dao 未随 00010 重新生成），
		// 与 CloseSession 相同，这里用 g.Map 写入关闭字段；gf gen dao 后可切回结构化。
		_, e = tx.Model(dao.DiningSessions.Table()).Safe().Ctx(ctx).Where(do.DiningSessions{TenantId: tenantID, StoreId: storeID, Id: sessionID}).Data(g.Map{"status": model.DiningSessionClosed, "closed_by": nullableID(closedBy), "platform_closed_by": nullableID(platformClosedBy), "closed_at": gtime.New(closedAt)}).Update()
		if e != nil {
			return diningWriteError(e, "关闭源就餐会话")
		}
		if e = insertPlatformDiningAudit(ctx, tx, platformClosedBy, tenantID, "dining.session.merge", "dining_session", sessionID, storeID); e != nil {
			return e
		}
		target.GuestCount = mergedGuests
		out = target.toModel()
		return nil
	})
	return
}
