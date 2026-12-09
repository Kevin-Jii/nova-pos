package order

import (
	"context"
	"encoding/json"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// quickOrderOperation 是金额单创建在幂等表中的操作名，与普通下单分开占键。
const quickOrderOperation = "order.quick_create"

var _ QuickOrderRepository = (*MySQLRepository)(nil)

// CreateQuickOrder 在单个事务内完成幂等占用、金额单写入（无明细行）、创建事件
// 与幂等完成。金额单不走菜单定价与门店计费规则：subtotal=total=输入金额，
// 其余费用为 0；状态直接 confirmed，履约类型按外带记账（柜台即时收款），
// menu_publication_id 留空（迁移 00045 已放开为可空）。
func (r *MySQLRepository) CreateQuickOrder(ctx context.Context, command model.QuickOrderCommand) (*model.QuickOrderResult, error) {
	var result *model.QuickOrderResult
	err := dao.Orders.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, e := tx.Ctx(ctx).Exec(
			"INSERT INTO idempotency_requests (id,tenant_id,store_id,operation,request_id,request_sha256,status,lease_owner,lease_expires_at,expires_at) VALUES (?,?,?,?,?,?,'processing',?,DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND),DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR)) ON DUPLICATE KEY UPDATE id=id",
			ulid.Make().String(), command.TenantID, command.StoreID, quickOrderOperation, command.RequestID, command.RequestSHA256, command.OrderID, idempotencyTTLHours)
		if e != nil {
			return orderWriteError(e, "占用快速收银请求")
		}
		var idem idempotencyRow
		e = tx.Ctx(ctx).GetScan(&idem, "SELECT id,store_id,request_sha256,status,lease_owner,response_body,(lease_expires_at<=UTC_TIMESTAMP(3)) lease_expired FROM idempotency_requests WHERE tenant_id=? AND operation=? AND request_id=? FOR UPDATE", command.TenantID, quickOrderOperation, command.RequestID)
		if e != nil {
			return gerror.Wrap(e, "锁定快速收银请求")
		}
		if idem.RequestSHA256 != command.RequestSHA256 || idem.StoreID != command.StoreID {
			return fail(consts.CodeConflict, "幂等键已被其他请求使用")
		}
		if idem.Status == "completed" {
			var stored model.QuickOrderResult
			if e = json.Unmarshal([]byte(idem.ResponseBody), &stored); e != nil {
				return gerror.WrapCode(consts.CodeInternal, e, "解码快速收银重放响应")
			}
			stored.Idempotent = true
			result = &stored
			return nil
		}
		if idem.Status != "processing" {
			return fail(consts.CodeConflict, "快速收银请求状态异常")
		}
		if idem.LeaseOwner != command.OrderID {
			if idem.LeaseExpired == 0 {
				return fail(consts.CodeConflict, "快速收银请求仍在处理中")
			}
			res, updateErr := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET lease_owner=?,lease_expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 30 SECOND) WHERE id=? AND status='processing'", command.OrderID, idem.ID)
			if updateErr != nil {
				return gerror.Wrap(updateErr, "接管快速收银请求")
			}
			if n, updateErr := res.RowsAffected(); updateErr != nil || n != 1 {
				return fail(consts.CodeConflict, "快速收银请求租约获取失败")
			}
		}

		orderNo := "O-" + command.OrderID
		_, e = tx.Model(dao.Orders.Table()).Safe().Ctx(ctx).Data(do.Orders{
			Id: command.OrderID, TenantId: command.TenantID, StoreId: command.StoreID, OrderNo: orderNo,
			OrderType: model.OrderTypeQuickSale, FulfillmentType: "takeaway",
			Status: model.OrderStatusConfirmed, Held: 0, GuestCount: 1,
			SubtotalAmount: command.Amount, DiscountAmount: 0, ServiceChargeAmount: 0,
			PackagingFeeAmount: 0, TaxAmount: 0, RoundingAmount: 0, TotalAmount: command.Amount,
			Note:      command.Note,
			CreatedBy: nullableOrderActor(command.ActorID), PlatformCreatedBy: nullableOrderActor(command.PlatformActorID),
		}).Insert()
		if e != nil {
			return orderWriteError(e, "写入快速收银订单")
		}
		createdAt := command.CreatedAt
		var created struct {
			CreatedAt *gtime.Time `orm:"created_at"`
		}
		if e = tx.Ctx(ctx).GetScan(&created, "SELECT created_at FROM orders WHERE tenant_id=? AND store_id=? AND id=?", command.TenantID, command.StoreID, command.OrderID); e != nil {
			return gerror.Wrap(e, "读取快速收银订单时间")
		}
		if created.CreatedAt != nil {
			createdAt = created.CreatedAt.Time
		}
		payload, e := json.Marshal(struct {
			OrderID string `json:"orderId"`
			Amount  int64  `json:"amount"`
			Quick   bool   `json:"quickOrder"`
		}{command.OrderID, command.Amount, true})
		if e != nil {
			return gerror.Wrap(e, "编码快速收银事件")
		}
		_, e = tx.Model(dao.OrderEvents.Table()).Safe().Ctx(ctx).Data(do.OrderEvents{
			Id: ulid.Make().String(), TenantId: command.TenantID, StoreId: command.StoreID, OrderId: command.OrderID,
			SequenceNo: 1, EventType: "order.created", FromStatus: nil, ToStatus: model.OrderStatusConfirmed,
			ActorUserId: nullableOrderActor(command.ActorID), PlatformActorId: nullableOrderActor(command.PlatformActorID),
			RequestId: command.RequestID, Payload: string(payload),
		}).Insert()
		if e != nil {
			return orderWriteError(e, "写入快速收银订单事件")
		}
		result = &model.QuickOrderResult{
			ID: command.OrderID, OrderNo: orderNo, Status: model.OrderStatusConfirmed,
			TotalAmount: command.Amount, CreatedAt: createdAt,
		}
		body, e := json.Marshal(result)
		if e != nil {
			return gerror.Wrap(e, "编码快速收银响应")
		}
		res, e := tx.Ctx(ctx).Exec("UPDATE idempotency_requests SET status='completed',lease_owner=NULL,lease_expires_at=NULL,resource_type='order',resource_id=?,response_code=201,response_body=?,expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? HOUR) WHERE id=? AND status='processing' AND lease_owner=?", command.OrderID, string(body), idempotencyTTLHours, idem.ID, command.OrderID)
		if e != nil {
			return orderWriteError(e, "完成快速收银请求")
		}
		if n, e := res.RowsAffected(); e != nil || n != 1 {
			return fail(consts.CodeConflict, "快速收银请求完成状态丢失")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, fail(consts.CodeInternal, "快速收银订单创建未返回结果")
	}
	return result, nil
}
