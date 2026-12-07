package order

import (
	"context"
	"database/sql"
	"errors"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

var _ PublicOrderRepository = (*MySQLRepository)(nil)

// LoadLatestPublication 返回门店最新一次已发布菜单（版本号最大），不存在时返回空。
func (r *MySQLRepository) LoadLatestPublication(ctx context.Context, tenantID, storeID string) (*model.MenuPublication, error) {
	var row entity.StoreMenuPublications
	c := dao.StoreMenuPublications.Columns()
	err := dao.StoreMenuPublications.Ctx(ctx).Where(do.StoreMenuPublications{TenantId: tenantID, StoreId: storeID}).OrderDesc(c.Version).Limit(1).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询最新菜单发布记录")
	}
	if row.Id == "" {
		return nil, nil
	}
	out := &model.MenuPublication{ID: row.Id, TenantID: row.TenantId, StoreID: row.StoreId, Version: row.Version, IdempotencyKey: row.IdempotencyKey, Snapshot: []byte(row.Snapshot), SnapshotSHA256: row.SnapshotSha256, PublishedBy: row.PublishedBy}
	if row.PublishedAt != nil {
		out.PublishedAt = row.PublishedAt.Time
	}
	return out, nil
}

// EnsureGuestDiningSession 返回桌台当前开放的堂食会话；不存在时在同一事务内
// 锁定桌台行后自助开台（顾客扫码开台，opened_by 与 platform_opened_by 均为空，
// 以 note 标记来源）。锁桌台行保证同桌并发下单只开出一台会话。
func (r *MySQLRepository) EnsureGuestDiningSession(ctx context.Context, session model.DiningSession) (out *model.DiningSession, err error) {
	err = dao.DiningSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var table struct {
			ID     string
			Status uint8
		}
		e := tx.Ctx(ctx).GetScan(&table, "SELECT id,status FROM dining_tables WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", session.TenantID, session.StoreID, session.TableID)
		if errors.Is(e, sql.ErrNoRows) {
			return fail(consts.CodeNotFound, "未找到餐桌")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定餐桌")
		}
		if table.ID == "" {
			return fail(consts.CodeNotFound, "未找到餐桌")
		}
		if table.Status != model.DiningStatusActive {
			return fail(consts.CodeConflict, "餐桌已停用")
		}
		var existing struct {
			ID          string
			GuestCount  uint
			ServiceMode string      `orm:"service_mode"`
			OpenedAt    *gtime.Time `orm:"opened_at"`
		}
		e = tx.Ctx(ctx).GetScan(&existing, "SELECT id,guest_count,service_mode,opened_at FROM dining_sessions WHERE tenant_id=? AND store_id=? AND table_id=? AND status='open' ORDER BY opened_at DESC LIMIT 1", session.TenantID, session.StoreID, session.TableID)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "查询开放会话")
		}
		if existing.ID != "" {
			openedAt := session.OpenedAt
			if existing.OpenedAt != nil {
				openedAt = existing.OpenedAt.Time
			}
			out = &model.DiningSession{ID: existing.ID, TenantID: session.TenantID, StoreID: session.StoreID, TableID: session.TableID, GuestCount: existing.GuestCount, ServiceMode: existing.ServiceMode, Status: model.DiningSessionOpen, OpenedAt: openedAt}
			return nil
		}
		if _, e = tx.Ctx(ctx).Exec("INSERT INTO dining_sessions (id,tenant_id,store_id,table_id,guest_count,service_mode,status,opened_by,platform_opened_by,opened_at,note) VALUES (?,?,?,?,?,?,?,NULL,NULL,?,?)",
			session.ID, session.TenantID, session.StoreID, session.TableID, session.GuestCount, model.DiningServiceDineIn, model.DiningSessionOpen, session.OpenedAt, session.Note); e != nil {
			return orderWriteError(e, "写入就餐会话")
		}
		created := session
		out = &created
		return nil
	})
	return out, err
}

// MarkOrderSource 把订单来源标记为扫码点餐（qr_order），供收银台订单列表区分渠道。
func (r *MySQLRepository) MarkOrderSource(ctx context.Context, tenantID, storeID, orderID string) error {
	if _, err := g.DB().Exec(ctx, "UPDATE orders SET source=? WHERE tenant_id=? AND store_id=? AND id=?", model.OrderSourceQROrder, tenantID, storeID, orderID); err != nil {
		return gerror.Wrap(err, "标记订单来源")
	}
	return nil
}
