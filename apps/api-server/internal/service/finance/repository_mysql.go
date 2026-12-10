package finance

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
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
	if in.ActorUserID != "" {
		query = query.Where("actor_user_id", in.ActorUserID)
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
