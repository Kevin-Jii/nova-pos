package identity

import (
	"context"
	"database/sql"
	"errors"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// ListManagedTenants 按关键字和状态分页查询平台管理的租户列表。
func (r *MySQLRepository) ListManagedTenants(ctx context.Context, in ListManagedTenantsInput) (out model.ManagedTenantPage, err error) {
	where, args := " WHERE 1=1", []any{}
	if in.Keyword != "" {
		where += " AND (code LIKE ? OR name LIKE ?)"
		keyword := "%" + escapeLike(in.Keyword) + "%"
		args = append(args, keyword, keyword)
	}
	if in.Status != 0 {
		where += " AND status=?"
		args = append(args, in.Status)
	}
	var count struct{ Total int }
	if err = g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM tenants"+where, args...); err != nil {
		return out, gerror.Wrap(err, "统计平台租户")
	}
	queryArgs := append(append([]any(nil), args...), in.PageSize, (in.Page-1)*in.PageSize)
	items := make([]model.ManagedTenant, 0)
	if err = g.DB().GetScan(ctx, &items, "SELECT id,code,name,status,created_at,updated_at FROM tenants"+where+" ORDER BY created_at DESC,id DESC LIMIT ? OFFSET ?", queryArgs...); err != nil {
		return out, gerror.Wrap(err, "查询平台租户")
	}
	return model.ManagedTenantPage{Items: items, Page: in.Page, PageSize: in.PageSize, Total: count.Total}, nil
}

// GetManagedTenant 按 ID 查询平台管理的租户，不存在时返回空。
func (r *MySQLRepository) GetManagedTenant(ctx context.Context, tenantID string) (*model.ManagedTenant, error) {
	var tenant model.ManagedTenant
	err := g.DB().GetScan(ctx, &tenant, "SELECT id,code,name,status,created_at,updated_at FROM tenants WHERE id=?", tenantID)
	if errors.Is(err, sql.ErrNoRows) || tenant.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "获取平台租户")
	}
	return &tenant, nil
}

// GetManagedStore 按租户和门店 ID 查询平台管理的门店，不存在时返回空。
func (r *MySQLRepository) GetManagedStore(ctx context.Context, tenantID, storeID string) (*model.ManagedStore, error) {
	var store model.ManagedStore
	err := g.DB().GetScan(ctx, &store, "SELECT id,code,name,status FROM stores WHERE tenant_id=? AND id=?", tenantID, storeID)
	if errors.Is(err, sql.ErrNoRows) || store.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "获取平台目标门店")
	}
	return &store, nil
}

var _ PlatformManagementRepository = (*MySQLRepository)(nil)
