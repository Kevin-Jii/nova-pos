package finance

import (
	"context"
	"encoding/json"

	"api-server/internal/dao"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// autoCompleteOrderIfSettled 在一笔收款落账后检查订单是否可以自动完成：
// 订单须先结清（已付 >= 应付）；已出餐（ready）的订单结清即完成；
// 无菜品的金额单（快速收银）在 confirmed 状态结清即完成（没有出餐环节）。
// 普通订单在 confirmed/preparing 阶段结清时不在此处完成，等出餐流转到 ready 时由订单服务自动完成。
// actorID 为空表示系统自动完成（事件操作者留空）。调用方须已锁定订单行。
func autoCompleteOrderIfSettled(ctx context.Context, tx gdb.TX, tenantID, storeID, orderID, orderStatus string, totalAmount, paidAmount int64, actorID string, changedAt *gtime.Time) error {
	if paidAmount < totalAmount {
		return nil
	}
	completable := orderStatus == "ready"
	if orderStatus == "confirmed" {
		var itemCount struct {
			Count int `orm:"count"`
		}
		e := tx.Ctx(ctx).GetScan(&itemCount, "SELECT COUNT(*) AS count FROM order_items WHERE tenant_id=? AND store_id=? AND order_id=?", tenantID, storeID, orderID)
		if e != nil {
			return gerror.Wrap(e, "统计订单菜品")
		}
		completable = itemCount.Count == 0
	}
	if !completable {
		return nil
	}
	res, e := tx.Ctx(ctx).Exec("UPDATE orders SET status='completed',completed_at=? WHERE tenant_id=? AND store_id=? AND id=? AND status=?", changedAt, tenantID, storeID, orderID, orderStatus)
	if e != nil {
		return financeWriteError(e, "自动完成订单")
	}
	n, e := res.RowsAffected()
	if e != nil {
		return gerror.Wrap(e, "确认自动完成订单结果")
	}
	if n != 1 {
		return nil
	}
	var sequence struct {
		Value uint64 `orm:"value"`
	}
	e = tx.Ctx(ctx).GetScan(&sequence, "SELECT COALESCE(MAX(sequence_no),0)+1 value FROM order_events WHERE tenant_id=? AND store_id=? AND order_id=?", tenantID, storeID, orderID)
	if e != nil {
		return gerror.Wrap(e, "分配订单事件序号")
	}
	payload, e := json.Marshal(struct {
		FromStatus string `json:"fromStatus"`
		ToStatus   string `json:"toStatus"`
	}{orderStatus, "completed"})
	if e != nil {
		return gerror.Wrap(e, "编码订单完成事件")
	}
	var actor any
	if actorID != "" {
		actor = actorID
	}
	_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{Id: ulid.Make().String(), TenantId: tenantID, StoreId: storeID, OrderId: orderID, SequenceNo: sequence.Value, EventType: "order.status_changed", FromStatus: orderStatus, ToStatus: "completed", ActorUserId: actor, RequestId: ulid.Make().String(), Payload: string(payload), CreatedAt: changedAt}).Insert()
	if e != nil {
		return financeWriteError(e, "写入订单完成事件")
	}
	return nil
}
