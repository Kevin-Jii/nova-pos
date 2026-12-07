package dining

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

var _ PublicTableLookupRepository = (*MySQLRepository)(nil)

// FindTableByToken 按桌码 token 解析桌台：租户、门店、桌台或桌码任一停用都统一按
// 无效处理（返回空，不泄露具体停用层级）；与 ResolveTableByToken 的区别是只读、
// 不累计扫码次数与最近扫码时间，供下单/订单查询的归属校验反复调用。
func (r *MySQLRepository) FindTableByToken(ctx context.Context, token string) (*model.ResolvedTableContext, error) {
	var row struct {
		ID, TenantID, StoreID, Name string
		Status                      uint8
		QrStatus                    uint8  `orm:"qr_status"`
		StoreName                   string `orm:"store_name"`
		StoreStatus                 uint8  `orm:"store_status"`
		TenantStatus                uint8  `orm:"tenant_status"`
	}
	err := g.DB().GetScan(ctx, &row, "SELECT t.id,t.tenant_id,t.store_id,t.name,t.status,t.qr_status,s.name store_name,s.status store_status,tn.status tenant_status FROM dining_tables t JOIN stores s ON s.tenant_id=t.tenant_id AND s.id=t.store_id JOIN tenants tn ON tn.id=t.tenant_id WHERE t.qr_token=?", token)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "校验桌码")
	}
	if row.ID == "" {
		return nil, nil
	}
	if row.TenantStatus != model.DiningStatusActive || row.StoreStatus != model.DiningStatusActive || row.Status != model.DiningStatusActive || row.QrStatus != model.DiningStatusActive {
		return nil, nil
	}
	versionValue, err := g.DB().GetValue(ctx, "SELECT COALESCE(MAX(version),0) FROM store_menu_publications WHERE tenant_id=? AND store_id=?", row.TenantID, row.StoreID)
	if err != nil {
		return nil, gerror.Wrap(err, "读取已发布菜单版本")
	}
	version := versionValue.Uint64()
	menuVersion := ""
	if version > 0 {
		menuVersion = strconv.FormatUint(version, 10)
	}
	return &model.ResolvedTableContext{
		TenantID:    row.TenantID,
		Store:       model.Brief{ID: row.StoreID, Name: row.StoreName},
		Table:       &model.Brief{ID: row.ID, Name: row.Name},
		QRToken:     token,
		MenuVersion: menuVersion,
	}, nil
}
