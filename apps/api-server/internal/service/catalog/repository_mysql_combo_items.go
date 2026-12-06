package catalog

import (
	"context"
	"database/sql"
	"errors"

	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"
)

// CreateComboItem 插入一条套餐组成项记录，同套餐同 SKU 重复时返回冲突。
func (r *MySQLRepository) CreateComboItem(ctx context.Context, value model.CatalogComboItem) error {
	_, err := dao.CatalogComboItems.Ctx(ctx).Data(do.CatalogComboItems{
		Id: value.ID, TenantId: value.TenantID, ComboId: value.ComboID, SkuId: value.SKUID,
		Quantity: value.Quantity, SortOrder: value.SortOrder,
	}).Insert()
	return catalogWriteError(err, "写入套餐组成")
}

// GetComboItem 按租户和 ID 查询套餐组成项，不存在时返回空。
func (r *MySQLRepository) GetComboItem(ctx context.Context, tenantID, itemID string) (*model.CatalogComboItem, error) {
	var row entity.CatalogComboItems
	err := dao.CatalogComboItems.Ctx(ctx).Where(do.CatalogComboItems{TenantId: tenantID, Id: itemID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询套餐组成")
	}
	return comboItemFromEntity(row), nil
}

// UpdateComboItem 更新套餐组成项的 SKU、数量和排序。
func (r *MySQLRepository) UpdateComboItem(ctx context.Context, value model.CatalogComboItem) error {
	result, err := dao.CatalogComboItems.Ctx(ctx).Where(do.CatalogComboItems{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogComboItems{
		SkuId: value.SKUID, Quantity: value.Quantity, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新套餐组成")
}

// DeleteComboItem 删除套餐组成项。
func (r *MySQLRepository) DeleteComboItem(ctx context.Context, tenantID, itemID string) error {
	result, err := dao.CatalogComboItems.Ctx(ctx).Where(do.CatalogComboItems{TenantId: tenantID, Id: itemID}).Delete()
	return catalogUpdateError(result, err, "删除套餐组成")
}

// ListComboItemsByCombo 按排序列出指定套餐的全部组成项。
func (r *MySQLRepository) ListComboItemsByCombo(ctx context.Context, tenantID, comboID string) ([]model.CatalogComboItem, error) {
	var rows []entity.CatalogComboItems
	err := dao.CatalogComboItems.Ctx(ctx).Where(do.CatalogComboItems{TenantId: tenantID, ComboId: comboID}).
		OrderAsc(dao.CatalogComboItems.Columns().SortOrder).OrderAsc(dao.CatalogComboItems.Columns().Id).Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询套餐组成列表")
	}
	items := make([]model.CatalogComboItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, *comboItemFromEntity(row))
	}
	return items, nil
}

// ListComboItemsBySKU 列出引用指定 SKU 的全部套餐组成项。
func (r *MySQLRepository) ListComboItemsBySKU(ctx context.Context, tenantID, skuID string) ([]model.CatalogComboItem, error) {
	var rows []entity.CatalogComboItems
	err := dao.CatalogComboItems.Ctx(ctx).Where(do.CatalogComboItems{TenantId: tenantID, SkuId: skuID}).Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询套餐组成引用")
	}
	items := make([]model.CatalogComboItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, *comboItemFromEntity(row))
	}
	return items, nil
}

// loadComboItemDetails 查询套餐组成项并附带 SKU 与商品展示信息，供套餐详情复用。
func (r *MySQLRepository) loadComboItemDetails(ctx context.Context, tenantID, comboID string) ([]model.CatalogComboItemDetail, error) {
	var rows []struct {
		Id, SkuId                                     string
		Quantity                                      uint
		SortOrder                                     int
		SkuCode, SkuName                              string
		ProductId, ProductCode, ProductName, UnitName string
	}
	err := dao.CatalogComboItems.DB().GetScan(ctx, &rows,
		"SELECT i.id,i.sku_id,i.quantity,i.sort_order,s.code sku_code,s.name sku_name,"+
			"p.id product_id,p.code product_code,p.name product_name,p.unit_name "+
			"FROM catalog_combo_items i "+
			"JOIN catalog_skus s ON s.tenant_id=i.tenant_id AND s.id=i.sku_id "+
			"JOIN catalog_products p ON p.tenant_id=s.tenant_id AND p.id=s.product_id "+
			"WHERE i.tenant_id=? AND i.combo_id=? ORDER BY i.sort_order,i.id", tenantID, comboID)
	if err != nil {
		return nil, gerror.Wrap(err, "查询套餐组成详情")
	}
	details := make([]model.CatalogComboItemDetail, 0, len(rows))
	for _, row := range rows {
		details = append(details, model.CatalogComboItemDetail{
			CatalogComboItem: model.CatalogComboItem{ID: row.Id, TenantID: tenantID, ComboID: comboID, SKUID: row.SkuId, Quantity: row.Quantity, SortOrder: row.SortOrder},
			SKUCode:          row.SkuCode, SKUName: row.SkuName,
			ProductID: row.ProductId, ProductCode: row.ProductCode, ProductName: row.ProductName, UnitName: row.UnitName,
		})
	}
	return details, nil
}
