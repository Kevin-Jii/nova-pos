package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

const storeSelectSQL = "SELECT id,tenant_id,code,name,timezone,TIME_FORMAT(business_day_cutoff,'%H:%i:%s') AS business_day_cutoff,TIME_FORMAT(business_hours_start,'%H:%i:%s') AS business_hours_start,TIME_FORMAT(business_hours_end,'%H:%i:%s') AS business_hours_end,service_charge_rate_basis_points,packaging_fee_amount,rounding_mode,refund_approval_required,status,updated_at FROM stores"

type MySQLRepository struct{}

// NewMySQLRepository 构造门店设置的 MySQL 仓储。
func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

// GetStore 按租户和门店 ID 查询门店设置。
func (r *MySQLRepository) GetStore(ctx context.Context, tenantID, storeID string) (*model.StoreSettings, error) {
	store, err := scanStore(ctx, nil, tenantID, storeID)
	if err != nil {
		return nil, gerror.Wrap(err, "查询门店设置")
	}
	return store, nil
}

// UpdateStore 在事务中更新门店设置并写入变更前后的审计记录。
func (r *MySQLRepository) UpdateStore(ctx context.Context, tenantID, storeID, actorID string, in model.StoreSettings, requestID string) (*model.StoreSettings, error) {
	var out *model.StoreSettings
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := scanStore(ctx, tx, tenantID, storeID)
		if err != nil {
			return err
		}
		if before == nil {
			return nil
		}
		_, err = tx.Ctx(ctx).Exec(
			"UPDATE stores SET name=?,timezone=?,business_day_cutoff=?,business_hours_start=?,business_hours_end=?,service_charge_rate_basis_points=?,packaging_fee_amount=?,rounding_mode=?,refund_approval_required=? WHERE tenant_id=? AND id=?",
			in.Name, in.Timezone, in.BusinessDayCutoff, in.BusinessHoursStart, in.BusinessHoursEnd,
			in.ServiceChargeRateBasisPoints, in.PackagingFeeAmount, in.RoundingMode, boolToTiny(in.RefundApprovalRequired), tenantID, storeID,
		)
		if err != nil {
			return storeWriteError(err, "更新门店设置")
		}
		after, err := scanStore(ctx, tx, tenantID, storeID)
		if err != nil {
			return err
		}
		out = after
		return insertStoreAudit(ctx, tx, tenantID, storeID, actorID, "store.updated", requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// SetStoreStatus 在事务中更新门店状态并写入启用或停用的审计记录。
func (r *MySQLRepository) SetStoreStatus(ctx context.Context, tenantID, storeID, actorID string, status uint, requestID string) (*model.StoreSettings, error) {
	var out *model.StoreSettings
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, err := scanStore(ctx, tx, tenantID, storeID)
		if err != nil {
			return err
		}
		if before == nil {
			return nil
		}
		_, err = tx.Ctx(ctx).Exec("UPDATE stores SET status=? WHERE tenant_id=? AND id=?", status, tenantID, storeID)
		if err != nil {
			return storeWriteError(err, "更新门店状态")
		}
		after, err := scanStore(ctx, tx, tenantID, storeID)
		if err != nil {
			return err
		}
		out = after
		action := "store.enabled"
		if status == model.StoreDisabled {
			action = "store.disabled"
		}
		return insertStoreAudit(ctx, tx, tenantID, storeID, actorID, action, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// scanStore 查询门店设置；在事务中使用行锁，没有记录时返回空。
func scanStore(ctx context.Context, tx gdb.TX, tenantID, storeID string) (*model.StoreSettings, error) {
	var row struct {
		ID, TenantID, Code, Name, Timezone                      string
		BusinessDayCutoff, BusinessHoursStart, BusinessHoursEnd string
		ServiceChargeRateBasisPoints                            int
		PackagingFeeAmount                                      int64
		RoundingMode                                            string
		RefundApprovalRequired                                  int
		Status                                                  uint
		UpdatedAt                                               *gtime.Time
	}
	var err error
	if tx != nil {
		err = tx.Ctx(ctx).GetScan(&row, storeSelectSQL+" WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, storeID)
	} else {
		err = g.DB().GetScan(ctx, &row, storeSelectSQL+" WHERE tenant_id=? AND id=?", tenantID, storeID)
	}
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return mapStore(row.ID, row.TenantID, row.Code, row.Name, row.Timezone, row.BusinessDayCutoff, row.BusinessHoursStart, row.BusinessHoursEnd, row.ServiceChargeRateBasisPoints, row.PackagingFeeAmount, row.RoundingMode, row.RefundApprovalRequired != 0, row.Status, row.UpdatedAt), nil
}

// mapStore 把查询行映射为门店设置模型。金额字段单位为分。
func mapStore(id, tenantID, code, name, timezone, cutoff, start, end string, serviceRate int, packagingFee int64, roundingMode string, refundApprovalRequired bool, status uint, updatedAt *gtime.Time) *model.StoreSettings {
	updated := time.Time{}
	if updatedAt != nil {
		updated = updatedAt.Time
	}
	if roundingMode == "" {
		roundingMode = model.StoreRoundingModeNone
	}
	return &model.StoreSettings{
		ID: id, TenantID: tenantID, Code: code, Name: name, Timezone: timezone,
		BusinessDayCutoff: cutoff, BusinessHoursStart: start, BusinessHoursEnd: end,
		ServiceChargeRateBasisPoints: serviceRate, PackagingFeeAmount: packagingFee,
		RoundingMode: roundingMode, RefundApprovalRequired: refundApprovalRequired,
		Status: status, UpdatedAt: updated,
	}
}

// boolToTiny 把布尔值写成 MySQL TINYINT。
func boolToTiny(value bool) int {
	if value {
		return 1
	}
	return 0
}

// insertStoreAudit 把门店变更前后的数据写入审计事件表。
func insertStoreAudit(ctx context.Context, tx gdb.TX, tenantID, storeID, actorID, action, requestID string, before, after any) error {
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
	_, err = tx.Model(dao.AuditEvents.Table()).Safe().Ctx(ctx).Data(do.AuditEvents{
		Id: ulid.Make().String(), TenantId: tenantID, StoreId: storeID, ActorUserId: actorID,
		Action: action, ResourceType: "store", ResourceId: storeID, RequestId: requestID,
		BeforeData: nullableJSON(beforeJSON), AfterData: nullableJSON(afterJSON),
	}).Insert()
	return storeWriteError(err, "写入审计事件")
}

// nullableJSON 空字节切片转为 nil，否则转为 JSON 字符串，供审计字段使用。
func nullableJSON(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return string(value)
}

// storeWriteError 把 MySQL 唯一冲突、外键和检查约束等错误映射为对应业务错误码。
func storeWriteError(err error, message string) error {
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
