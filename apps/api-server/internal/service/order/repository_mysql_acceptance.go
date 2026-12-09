package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// LookupCompletedOrderID 按幂等键查找已完成的开单或加菜，返回对应订单。未命中时为空。
func (r *MySQLRepository) LookupCompletedOrderID(ctx context.Context, tenantID, storeID, requestID string) (string, error) {
	var row struct {
		ResourceID string `orm:"resource_id"`
	}
	err := g.DB().GetScan(ctx, &row, "SELECT resource_id FROM idempotency_requests WHERE tenant_id=? AND store_id=? AND request_id=? AND status='completed' AND operation IN (?,?) ORDER BY FIELD(operation,?,?) LIMIT 1", tenantID, storeID, requestID, createOrderOperation, addOrderItemsOperation, addOrderItemsOperation, createOrderOperation)
	if errors.Is(err, sql.ErrNoRows) || row.ResourceID == "" {
		return "", nil
	}
	if err != nil {
		return "", gerror.Wrap(err, "查询下单幂等记录")
	}
	return row.ResourceID, nil
}

// FindAppendableScanOrder 返回同桌最近一张仍可加菜的扫码订单。制作中及之后不在这里追加。
func (r *MySQLRepository) FindAppendableScanOrder(ctx context.Context, tenantID, storeID, sessionID string) (string, error) {
	var row struct {
		ID string `orm:"id"`
	}
	err := g.DB().GetScan(ctx, &row, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND dining_session_id=? AND source=? AND held=0 AND status IN (?,?) ORDER BY created_at DESC, id DESC LIMIT 1", tenantID, storeID, sessionID, model.OrderSourceQROrder, model.OrderStatusDraft, model.OrderStatusConfirmed)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return "", nil
	}
	if err != nil {
		return "", gerror.Wrap(err, "查询同桌扫码订单")
	}
	return row.ID, nil
}

// MarkScanAcceptancePending 把订单标为待接单。新单只在接单状态仍为 none 时写入，避免重放打回已接单。
// 加菜批次在已接单且批次号更小时重新进入待接单。markSource 为真时同时把来源写成扫码点餐。
func (r *MySQLRepository) MarkScanAcceptancePending(ctx context.Context, tenantID, storeID, orderID string, batchNo uint, markSource bool) error {
	var err error
	if markSource {
		_, err = g.DB().Exec(ctx, "UPDATE orders SET source=?, acceptance_status=?, pending_batch_no=? WHERE tenant_id=? AND store_id=? AND id=? AND acceptance_status=?", model.OrderSourceQROrder, model.OrderAcceptancePending, batchNo, tenantID, storeID, orderID, model.OrderAcceptanceNone)
	} else {
		_, err = g.DB().Exec(ctx, "UPDATE orders SET acceptance_status=?, pending_batch_no=? WHERE tenant_id=? AND store_id=? AND id=? AND status IN (?,?) AND (acceptance_status IN (?,?) OR (acceptance_status=? AND pending_batch_no<?))", model.OrderAcceptancePending, batchNo, tenantID, storeID, orderID, model.OrderStatusDraft, model.OrderStatusConfirmed, model.OrderAcceptanceNone, model.OrderAcceptancePending, model.OrderAcceptanceAccepted, batchNo)
	}
	if err != nil {
		return gerror.Wrap(err, "标记待接单")
	}
	return nil
}

// DecideOrderAcceptance 在事务内接单或拒单。已成功收款的订单不能拒单。
func (r *MySQLRepository) DecideOrderAcceptance(ctx context.Context, command model.OrderAcceptanceCommand) (out model.OrderAcceptanceResult, err error) {
	owner := ulid.Make().String()
	err = dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		idemID := ulid.Make().String()
		_, e := tx.Ctx(ctx).Exec("INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id", idemID, command.TenantID, command.StoreID, acceptanceOperation, command.RequestID, command.RequestSHA256, owner, idempotencyLeaseSeconds, idempotencyTTLHours)
		if e != nil {
			return orderWriteError(e, "占用接单请求")
		}
		var idem idempotencyRow
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, acceptanceOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定接单请求")
		}
		if idem.StoreID != command.StoreID || idem.RequestSHA256 != command.RequestSHA256 {
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			if e = json.Unmarshal([]byte(idem.ResponseBody), &out); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码接单重放响应")
			}
			out.Idempotent = true
			return nil
		}
		if idem.Status != "processing" || idem.LeaseOwner != owner {
			return fail(consts.CodeConflict, "接单请求仍在处理中")
		}
		var row struct {
			ID               string `orm:"id"`
			Status           string `orm:"status"`
			Held             int    `orm:"held"`
			AcceptanceStatus string `orm:"acceptance_status"`
		}
		e = tx.Ctx(ctx).GetScan(&row, "SELECT id,status,held,acceptance_status FROM orders WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", command.TenantID, command.StoreID, command.OrderID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到订单")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定接单订单")
		}
		if row.Held != 0 {
			return fail(consts.CodeConflict, "挂起订单不能接单或拒单")
		}
		if row.AcceptanceStatus != model.OrderAcceptancePending {
			return fail(consts.CodeConflict, "订单不在待接单状态")
		}
		changedAt := gtime.New(command.ChangedAt)
		nextStatus := row.Status
		eventType := "order.accepted"
		if command.Decision == "reject" {
			var paid struct {
				Amount int64 `orm:"amount"`
			}
			e = tx.Ctx(ctx).GetScan(&paid, "SELECT COALESCE(SUM(amount),0) amount FROM payment_transactions WHERE tenant_id=? AND store_id=? AND order_id=? AND status='succeeded'", command.TenantID, command.StoreID, command.OrderID)
			if e != nil {
				return gerror.Wrap(e, "检查订单收款状态")
			}
			if paid.Amount > 0 {
				return fail(consts.CodeConflict, "订单已收款，不能拒单，请走退款")
			}
			if !validOrderTransition(row.Status, model.OrderStatusCanceled) {
				return fail(consts.CodeConflict, "订单当前不能拒单")
			}
			if _, e = tx.Ctx(ctx).Exec("UPDATE orders SET acceptance_status=?, reject_reason=?, rejected_at=?, status=?, canceled_at=? WHERE tenant_id=? AND store_id=? AND id=? AND acceptance_status=?", model.OrderAcceptanceRejected, command.Reason, changedAt, model.OrderStatusCanceled, changedAt, command.TenantID, command.StoreID, command.OrderID, model.OrderAcceptancePending); e != nil {
				return orderWriteError(e, "拒单")
			}
			nextStatus = model.OrderStatusCanceled
			eventType = "order.rejected"
			out = model.OrderAcceptanceResult{OrderID: command.OrderID, AcceptanceStatus: model.OrderAcceptanceRejected, Status: nextStatus, RejectReason: command.Reason}
		} else {
			if _, e = tx.Ctx(ctx).Exec("UPDATE orders SET acceptance_status=?, accepted_at=? WHERE tenant_id=? AND store_id=? AND id=? AND acceptance_status=?", model.OrderAcceptanceAccepted, changedAt, command.TenantID, command.StoreID, command.OrderID, model.OrderAcceptancePending); e != nil {
				return orderWriteError(e, "接单")
			}
			out = model.OrderAcceptanceResult{OrderID: command.OrderID, AcceptanceStatus: model.OrderAcceptanceAccepted, Status: nextStatus}
		}
		next, e := nextOrderEventSequence(ctx, tx, command.TenantID, command.StoreID, command.OrderID)
		if e != nil {
			return e
		}
		payload, e := json.Marshal(struct {
			Decision   string `json:"decision"`
			Reason     string `json:"reason,omitempty"`
			Acceptance string `json:"acceptanceStatus"`
		}{command.Decision, command.Reason, out.AcceptanceStatus})
		if e != nil {
			return gerror.Wrap(e, "编码接单事件")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{
			Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID,
			SequenceNo: next, EventType: eventType, FromStatus: row.Status, ToStatus: nextStatus,
			ActorUserId: nullableOrderActor(command.ActorID), PlatformActorId: nullableOrderActor(command.PlatformActorID),
			RequestId: command.RequestID, Payload: string(payload), CreatedAt: changedAt,
		}).Insert()
		if e != nil {
			return orderWriteError(e, "写入接单事件")
		}
		if e = insertPlatformOrderAudit(ctx, tx, command.PlatformActorID, command.TenantID, "order.acceptance", "order", command.OrderID, command.RequestID, command.StoreID); e != nil {
			return e
		}
		body, e := json.Marshal(out)
		if e != nil {
			return gerror.Wrap(e, "编码接单响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order',resource_id=?,response_code=200,response_body=? WHERE id=? AND status='processing' AND lease_owner=?", command.OrderID, string(body), idem.ID, owner)
		if e != nil {
			return orderWriteError(e, "完成接单请求")
		}
		if n, rowsErr := res.RowsAffected(); rowsErr != nil || n != 1 {
			return fail(consts.CodeConflict, "接单请求完成状态丢失")
		}
		return nil
	})
	return out, err
}
