package order

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

// closeSessionIfAllOrdersFinished 在订单取消或完成（同一事务内）后检查其所属就餐会话：
// 会话内全部订单都已结束——已取消、已完成，或虽未结束但已付清——时自动关台，
// 桌台计时随之停止并释放桌台，下一桌客人重新开台。与 finance 微信/现金结算的
// 自动清台（closeDiningSessionIfSettled）同规则同口径。会话不存在或已关闭时跳过；
// 关闭人留空表示系统自动关台，不另写审计（与支付侧自动清台一致）。
func closeSessionIfAllOrdersFinished(ctx context.Context, tx gdb.TX, tenantID, storeID, sessionID string, closedAt time.Time) error {
	if sessionID == "" {
		return nil
	}
	var session struct {
		ID     string
		Status string
	}
	e := tx.Ctx(ctx).GetScan(&session, "SELECT id,status FROM dining_sessions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, sessionID)
	if errors.Is(e, sql.ErrNoRows) || session.ID == "" {
		return nil
	}
	if e != nil {
		return gerror.Wrap(e, "锁定就餐会话")
	}
	if session.Status != model.DiningSessionOpen {
		return nil
	}
	var unfinished struct {
		Count int `orm:"cnt"`
	}
	e = tx.Ctx(ctx).GetScan(&unfinished, "SELECT COUNT(*) cnt FROM orders o WHERE o.tenant_id=? AND o.store_id=? AND o.dining_session_id=? AND o.status NOT IN ('canceled','completed') AND o.total_amount > (SELECT COALESCE(SUM(t.amount),0) FROM payment_transactions t WHERE t.tenant_id=o.tenant_id AND t.store_id=o.store_id AND t.order_id=o.id AND t.status='succeeded')", tenantID, storeID, sessionID)
	if e != nil {
		return gerror.Wrap(e, "统计会话未结订单")
	}
	if unfinished.Count > 0 {
		return nil
	}
	if _, e = tx.Ctx(ctx).Exec("UPDATE dining_sessions SET status=?, closed_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status='open'", model.DiningSessionClosed, gtime.New(closedAt), tenantID, storeID, sessionID); e != nil {
		return gerror.Wrap(e, "自动关台关闭就餐会话")
	}
	return nil
}
