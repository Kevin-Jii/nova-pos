package finance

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
)

var _ PayConfigRepository = (*MySQLRepository)(nil)

// payConfigFromEntity 把支付配置表行转成仓储记录。
func payConfigFromEntity(row entity.TenantPayConfigs) model.PayConfigRecord {
	record := model.PayConfigRecord{
		ID:             row.Id,
		TenantID:       row.TenantId,
		Mode:           row.Mode,
		WxAppID:        row.WxAppid,
		WxMchID:        row.WxMchid,
		WxSubMchID:     row.WxSubMchid,
		CertSerialNo:   row.CertSerialNo,
		APIV3KeyEnc:    row.ApiV3KeyEnc,
		PrivateKeyPath: row.PrivateKeyPath,
		NotifyBaseURL:  row.NotifyBaseUrl,
		Status:         row.Status,
	}
	if row.CreatedAt != nil {
		record.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt != nil {
		record.UpdatedAt = row.UpdatedAt.Time
	}
	return record
}

// GetPayConfig 按租户读取支付配置，不存在时返回 nil。
func (r *MySQLRepository) GetPayConfig(ctx context.Context, tenantID string) (*model.PayConfigRecord, error) {
	var row entity.TenantPayConfigs
	if err := dao.TenantPayConfigs.Ctx(ctx).Where(do.TenantPayConfigs{TenantId: tenantID}).Scan(&row); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, gerror.Wrap(err, "查询租户支付配置")
	}
	if row.Id == "" {
		return nil, nil
	}
	record := payConfigFromEntity(row)
	// 公钥验签两列是 00043 新增、生成代码（entity/do）尚未包含，先用结构化
	// 扫描补读；用户跑 gf gen dao 后应并入 payConfigFromEntity 并删除此处。
	var extra struct {
		WxPayPublicKeyID   string `orm:"wx_pay_public_key_id"`
		WxPayPublicKeyPath string `orm:"wx_pay_public_key_path"`
		APIV2KeyEnc        string `orm:"wx_api_v2_key_enc"`
	}
	if err := g.DB().GetScan(ctx, &extra, "SELECT wx_pay_public_key_id, wx_pay_public_key_path, wx_api_v2_key_enc FROM tenant_pay_configs WHERE tenant_id=?", tenantID); err != nil {
		return nil, gerror.Wrap(err, "读取微信支付公钥配置")
	}
	record.WxPayPublicKeyID = extra.WxPayPublicKeyID
	record.WxPayPublicKeyPath = extra.WxPayPublicKeyPath
	record.APIV2KeyEnc = extra.APIV2KeyEnc
	return &record, nil
}

// SavePayConfig 在事务内按租户新增或更新支付配置并写审计（审计快照只含对外视图，
// 不含密钥密文）；平台管理员写入按资金模块既有边界拒绝。
func (r *MySQLRepository) SavePayConfig(ctx context.Context, storeID, actorID, platformActorID, requestID string, record model.PayConfigRecord) (*model.PayConfigRecord, error) {
	if platformActorID != "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	var saved *model.PayConfigRecord
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var before entity.TenantPayConfigs
		if err := tx.Ctx(ctx).GetScan(&before, "SELECT * FROM tenant_pay_configs WHERE tenant_id=? FOR UPDATE", record.TenantID); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return gerror.Wrap(err, "锁定租户支付配置")
		}
		data := do.TenantPayConfigs{
			Mode:           record.Mode,
			WxAppid:        record.WxAppID,
			WxMchid:        record.WxMchID,
			WxSubMchid:     record.WxSubMchID,
			CertSerialNo:   record.CertSerialNo,
			ApiV3KeyEnc:    record.APIV3KeyEnc,
			PrivateKeyPath: record.PrivateKeyPath,
			NotifyBaseUrl:  record.NotifyBaseURL,
			Status:         record.Status,
		}
		if before.Id == "" {
			data.Id = record.ID
			data.TenantId = record.TenantID
			if _, err := tx.Model(dao.TenantPayConfigs.Table()).Safe().Ctx(ctx).Data(data).Insert(); err != nil {
				return financeWriteError(err, "写入支付配置")
			}
		} else if _, err := tx.Model(dao.TenantPayConfigs.Table()).Safe().Ctx(ctx).Where(do.TenantPayConfigs{TenantId: record.TenantID}).Data(data).Update(); err != nil {
			return financeWriteError(err, "更新支付配置")
		}
		// 公钥验签两列同 GetPayConfig 的说明：生成代码未包含前用结构化写入补齐。
		if _, err := tx.Ctx(ctx).Exec("UPDATE tenant_pay_configs SET wx_pay_public_key_id=?, wx_pay_public_key_path=?, wx_api_v2_key_enc=? WHERE tenant_id=?", record.WxPayPublicKeyID, record.WxPayPublicKeyPath, record.APIV2KeyEnc, record.TenantID); err != nil {
			return financeWriteError(err, "写入微信支付公钥配置")
		}
		var current entity.TenantPayConfigs
		if err := tx.Model(dao.TenantPayConfigs.Table()).Safe().Ctx(ctx).Where(do.TenantPayConfigs{TenantId: record.TenantID}).Scan(&current); err != nil {
			return gerror.Wrap(err, "回读支付配置")
		}
		currentRecord := payConfigFromEntity(current)
		currentRecord.WxPayPublicKeyID = record.WxPayPublicKeyID
		currentRecord.WxPayPublicKeyPath = record.WxPayPublicKeyPath
		currentRecord.APIV2KeyEnc = record.APIV2KeyEnc
		saved = &currentRecord
		var beforeAny any
		if before.Id != "" {
			beforeAny = payConfigFromEntity(before).View()
		}
		return insertAudit(ctx, tx, record.TenantID, storeID, actorID, "pay_config.wechat.saved", "tenant_pay_config", currentRecord.ID, requestID, beforeAny, currentRecord.View())
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}
