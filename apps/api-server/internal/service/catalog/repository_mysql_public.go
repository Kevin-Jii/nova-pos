package catalog

import (
	"context"
	"database/sql"
	"errors"

	"api-server/internal/dao"
)

var _ PublicStoreRepository = (*MySQLRepository)(nil)

// FindPublicStoreBrief 校验租户与门店均启用且门店属于该租户，返回门店名称；
// 任一不满足返回空串，调用方统一按不存在处理。
func (r *MySQLRepository) FindPublicStoreBrief(ctx context.Context, tenantID, storeID string) (string, error) {
	var row struct {
		Name string `orm:"name"`
	}
	err := dao.Stores.Ctx(ctx).As("s").
		InnerJoin("tenants tn", "tn.id=s.tenant_id").
		Fields("s.name").
		Where("s.tenant_id", tenantID).
		Where("s.id", storeID).
		Where("s.status", 1).
		Where("tn.status", 1).
		Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.Name, nil
}
