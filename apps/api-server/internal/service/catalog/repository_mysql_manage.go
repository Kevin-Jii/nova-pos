package catalog

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// escapeLike 转义 LIKE 查询中的反斜杠、百分号和下划线。
func escapeLike(v string) string {
	return strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(v)
}

// ListStoreSKUOverrides 列出指定门店的全部 SKU 价格或可售覆盖。
func (r *MySQLRepository) ListStoreSKUOverrides(ctx context.Context, tenantID, storeID string) ([]model.StoreSKUOverride, error) {
	var rows []struct {
		StoreID     string `orm:"store_id"`
		SKUID       string `orm:"sku_id"`
		PriceAmount *int64 `orm:"price_amount"`
		IsAvailable *int   `orm:"is_available"`
	}
	err := dao.StoreSkuOverrides.Ctx(ctx).Where(do.StoreSkuOverrides{TenantId: tenantID, StoreId: storeID}).Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询门店 SKU 覆盖配置")
	}
	items := make([]model.StoreSKUOverride, 0, len(rows))
	for _, row := range rows {
		var available *bool
		if row.IsAvailable != nil {
			value := *row.IsAvailable != 0
			available = &value
		}
		items = append(items, model.StoreSKUOverride{
			TenantID: tenantID, StoreID: row.StoreID, SKUID: row.SKUID,
			PriceAmount: row.PriceAmount, IsAvailable: available,
		})
	}
	return items, nil
}

// UpdateCategory 按租户和 ID 更新分类字段，空的上级分类写入 SQL NULL。
func (r *MySQLRepository) UpdateCategory(ctx context.Context, value model.CatalogCategory) error {
	parentID := any(nil)
	if value.ParentID != "" {
		parentID = value.ParentID
	}
	result, err := dao.CatalogCategories.Ctx(ctx).Where(do.CatalogCategories{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogCategories{
		ParentId: parentID, Code: value.Code, Name: value.Name, Description: value.Description, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新商品分类")
}

// SetCategoryStatus 更新指定分类的启用状态。
func (r *MySQLRepository) SetCategoryStatus(ctx context.Context, tenantID, categoryID string, status uint8) error {
	result, err := dao.CatalogCategories.Ctx(ctx).Where(do.CatalogCategories{TenantId: tenantID, Id: categoryID}).Data(do.CatalogCategories{Status: status}).Update()
	return catalogUpdateError(result, err, "更新商品分类状态")
}

// DeleteCategory 删除指定分类（服务层已保证无子分类、无商品引用）。
func (r *MySQLRepository) DeleteCategory(ctx context.Context, tenantID, categoryID string) error {
	result, err := dao.CatalogCategories.Ctx(ctx).Where(do.CatalogCategories{TenantId: tenantID, Id: categoryID}).Delete()
	return catalogUpdateError(result, err, "删除商品分类")
}

// ListCategories 按状态和关键字分页查询商品分类。
func (r *MySQLRepository) ListCategories(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogCategoryPage, error) {
	where, args := "WHERE tenant_id=?", []any{tenantID}
	if query.Status != 0 {
		where += " AND status=?"
		args = append(args, query.Status)
	}
	if query.Keyword != "" {
		where += " AND (name LIKE ? OR code LIKE ?)"
		keyword := "%" + escapeLike(query.Keyword) + "%"
		args = append(args, keyword, keyword)
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM catalog_categories "+where, args...); err != nil {
		return model.CatalogCategoryPage{}, gerror.Wrap(err, "统计商品分类")
	}
	args = append(args, query.PageSize, (query.Page-1)*query.PageSize)
	var rows []entity.CatalogCategories
	if err := g.DB().GetScan(ctx, &rows, "SELECT id,tenant_id,COALESCE(parent_id,'') parent_id,code,name,description,sort_order,status FROM catalog_categories "+where+" ORDER BY sort_order,id LIMIT ? OFFSET ?", args...); err != nil {
		return model.CatalogCategoryPage{}, gerror.Wrap(err, "查询商品分类列表")
	}
	items := make([]model.CatalogCategory, 0, len(rows))
	for _, row := range rows {
		items = append(items, *categoryFromEntity(row))
	}
	return model.CatalogCategoryPage{Items: items, Page: query.Page, PageSize: query.PageSize, Total: count.Total}, nil
}

// UpdateProduct 按租户和 ID 更新商品分类、编码、名称等信息。
func (r *MySQLRepository) UpdateProduct(ctx context.Context, value model.CatalogProduct) error {
	result, err := dao.CatalogProducts.Ctx(ctx).Where(do.CatalogProducts{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogProducts{
		CategoryId: value.CategoryID, Code: value.Code, Name: value.Name, Description: value.Description,
		ImageUrl: value.ImageURL, ProductType: value.ProductType, UnitName: value.UnitName, UnitId: value.UnitID, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新商品")
}

// SetProductStatus 更新指定商品的启用状态。
func (r *MySQLRepository) SetProductStatus(ctx context.Context, tenantID, productID string, status uint8) error {
	result, err := dao.CatalogProducts.Ctx(ctx).Where(do.CatalogProducts{TenantId: tenantID, Id: productID}).Data(do.CatalogProducts{Status: status}).Update()
	return catalogUpdateError(result, err, "更新商品状态")
}

// ListProducts 按状态、分类和关键字分页查询商品，并附带 SKU 摘要。
func (r *MySQLRepository) ListProducts(ctx context.Context, tenantID, storeID string, query model.CatalogListQuery) (model.CatalogProductPage, error) {
	where, args := "WHERE p.tenant_id=?", []any{tenantID}
	if query.Status != 0 {
		where += " AND p.status=?"
		args = append(args, query.Status)
	}
	if query.CategoryID != "" {
		where += " AND p.category_id=?"
		args = append(args, query.CategoryID)
	}
	if query.Keyword != "" {
		keyword := "%" + escapeLike(query.Keyword) + "%"
		where += " AND (p.name LIKE ? OR p.code LIKE ? OR EXISTS (SELECT 1 FROM catalog_skus s WHERE s.tenant_id=p.tenant_id AND s.product_id=p.id AND (s.name LIKE ? OR s.code LIKE ? OR s.barcode LIKE ?)))"
		args = append(args, keyword, keyword, keyword, keyword, keyword)
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM catalog_products p "+where, args...); err != nil {
		return model.CatalogProductPage{}, gerror.Wrap(err, "统计商品")
	}
	listArgs := append(append([]any{}, args...), query.PageSize, (query.Page-1)*query.PageSize)
	var products []entity.CatalogProducts
	if err := g.DB().GetScan(ctx, &products, "SELECT p.id,p.tenant_id,p.category_id,p.code,p.name,p.description,p.image_url,p.product_type,p.unit_name,p.unit_id,p.sort_order,p.status FROM catalog_products p "+where+" ORDER BY p.sort_order,p.id LIMIT ? OFFSET ?", listArgs...); err != nil {
		return model.CatalogProductPage{}, gerror.Wrap(err, "查询商品列表")
	}
	items := make([]model.CatalogProductListItem, 0, len(products))
	productIDs := make([]string, 0, len(products))
	for _, row := range products {
		product := *productFromEntity(row)
		items = append(items, model.CatalogProductListItem{CatalogProduct: product, SKUs: []model.CatalogSKUView{}})
		productIDs = append(productIDs, product.ID)
	}
	skuViews, err := r.loadSKUViews(ctx, tenantID, storeID, productIDs)
	if err != nil {
		return model.CatalogProductPage{}, err
	}
	for i := range items {
		if views := skuViews[items[i].ID]; views != nil {
			items[i].SKUs = views
		}
	}
	return model.CatalogProductPage{Items: items, Page: query.Page, PageSize: query.PageSize, Total: count.Total}, nil
}

// GetProductDetail 查询商品及其 SKU、规格和加料等管理详情。
func (r *MySQLRepository) GetProductDetail(ctx context.Context, tenantID, storeID, productID string) (*model.CatalogProductDetail, error) {
	product, err := r.GetProduct(ctx, tenantID, productID)
	if err != nil || product == nil {
		return nil, err
	}
	detail := &model.CatalogProductDetail{
		CatalogProduct: *product,
		SKUs:           []model.CatalogSKUView{},
		SpecGroups:     []model.CatalogProductSpecGroupDetail{},
		ModifierGroups: []model.CatalogProductModifierGroupDetail{},
	}
	skuViews, err := r.loadSKUViews(ctx, tenantID, storeID, []string{product.ID})
	if err != nil {
		return nil, err
	}
	if views := skuViews[product.ID]; views != nil {
		detail.SKUs = views
	}
	if err = r.loadProductSpecDetails(ctx, tenantID, product.ID, detail); err != nil {
		return nil, err
	}
	if err = r.loadProductModifierDetails(ctx, tenantID, product.ID, detail); err != nil {
		return nil, err
	}
	combo, err := r.GetComboByProductID(ctx, tenantID, product.ID)
	if err != nil {
		return nil, err
	}
	if combo != nil {
		comboDetail, err := r.GetComboDetail(ctx, tenantID, combo.ID)
		if err != nil {
			return nil, err
		}
		detail.Combo = comboDetail
	}
	return detail, nil
}

// UpdateSKU 更新 SKU 的名称、价格、成本和条码等信息。
func (r *MySQLRepository) UpdateSKU(ctx context.Context, value model.CatalogSKU) error {
	var cost any
	if value.CostAmount != nil {
		cost = *value.CostAmount
	}
	barcode := any(nil)
	if value.Barcode != "" {
		barcode = value.Barcode
	}
	var quantity any
	if value.QuantityValue != nil {
		quantity = *value.QuantityValue
	}
	var unitID any
	if value.UnitID != "" {
		unitID = value.UnitID
	}
	result, err := dao.CatalogSkus.Ctx(ctx).Where(do.CatalogSkus{TenantId: value.TenantID, Id: value.ID}).Data(g.Map{
		"code": value.Code, "name": value.Name, "quantity_value": quantity, "unit_id": unitID, "unit_name": value.UnitName, "barcode": barcode, "price_amount": value.PriceAmount,
		"cost_amount": cost, "is_default": value.IsDefault, "sort_order": value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新商品 SKU")
}

// SetSKUStatus 更新指定 SKU 的启用状态。
func (r *MySQLRepository) SetSKUStatus(ctx context.Context, tenantID, skuID string, status uint8) error {
	result, err := dao.CatalogSkus.Ctx(ctx).Where(do.CatalogSkus{TenantId: tenantID, Id: skuID}).Data(do.CatalogSkus{Status: status}).Update()
	return catalogUpdateError(result, err, "更新商品 SKU 状态")
}

// UpdateSpecGroup 更新规格组的编码、名称和选择规则。
func (r *MySQLRepository) UpdateSpecGroup(ctx context.Context, value model.CatalogSpecGroup) error {
	result, err := dao.CatalogSpecGroups.Ctx(ctx).Where(do.CatalogSpecGroups{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogSpecGroups{
		Code: value.Code, Name: value.Name, SelectionMode: value.SelectionMode, MinSelect: value.MinSelect, MaxSelect: value.MaxSelect, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新规格组")
}

// SetSpecGroupStatus 更新指定规格组的启用状态。
func (r *MySQLRepository) SetSpecGroupStatus(ctx context.Context, tenantID, groupID string, status uint8) error {
	result, err := dao.CatalogSpecGroups.Ctx(ctx).Where(do.CatalogSpecGroups{TenantId: tenantID, Id: groupID}).Data(do.CatalogSpecGroups{Status: status}).Update()
	return catalogUpdateError(result, err, "更新规格组状态")
}

// ListSpecGroups 按状态和关键字分页查询规格组及其规格值。
func (r *MySQLRepository) ListSpecGroups(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogSpecGroupPage, error) {
	where, args := "WHERE tenant_id=?", []any{tenantID}
	if query.Status != 0 {
		where += " AND status=?"
		args = append(args, query.Status)
	}
	if query.Keyword != "" {
		keyword := "%" + escapeLike(query.Keyword) + "%"
		where += " AND (name LIKE ? OR code LIKE ?)"
		args = append(args, keyword, keyword)
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM catalog_spec_groups "+where, args...); err != nil {
		return model.CatalogSpecGroupPage{}, gerror.Wrap(err, "统计规格组")
	}
	listArgs := append(append([]any{}, args...), query.PageSize, (query.Page-1)*query.PageSize)
	var groups []entity.CatalogSpecGroups
	if err := g.DB().GetScan(ctx, &groups, "SELECT id,tenant_id,code,name,selection_mode,min_select,max_select,sort_order,status FROM catalog_spec_groups "+where+" ORDER BY sort_order,id LIMIT ? OFFSET ?", listArgs...); err != nil {
		return model.CatalogSpecGroupPage{}, gerror.Wrap(err, "查询规格组列表")
	}
	items := make([]model.CatalogSpecGroupDetail, 0, len(groups))
	groupIDs := make([]string, 0, len(groups))
	index := map[string]int{}
	for _, row := range groups {
		group := *specGroupFromEntity(row)
		index[group.ID] = len(items)
		items = append(items, model.CatalogSpecGroupDetail{CatalogSpecGroup: group, Values: []model.CatalogSpecValue{}})
		groupIDs = append(groupIDs, group.ID)
	}
	if len(groupIDs) > 0 {
		var values []entity.CatalogSpecValues
		if err := dao.CatalogSpecValues.Ctx(ctx).Where(do.CatalogSpecValues{TenantId: tenantID}).WhereIn(dao.CatalogSpecValues.Columns().SpecGroupId, groupIDs).OrderAsc(dao.CatalogSpecValues.Columns().SortOrder).OrderAsc(dao.CatalogSpecValues.Columns().Id).Scan(&values); err != nil {
			return model.CatalogSpecGroupPage{}, gerror.Wrap(err, "查询规格值")
		}
		for _, row := range values {
			value := *specValueFromEntity(row)
			if i, ok := index[value.SpecGroupID]; ok {
				items[i].Values = append(items[i].Values, value)
			}
		}
	}
	return model.CatalogSpecGroupPage{Items: items, Page: query.Page, PageSize: query.PageSize, Total: count.Total}, nil
}

// UpdateSpecValue 更新规格值的编码、名称和排序。
func (r *MySQLRepository) UpdateSpecValue(ctx context.Context, value model.CatalogSpecValue) error {
	result, err := dao.CatalogSpecValues.Ctx(ctx).Where(do.CatalogSpecValues{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogSpecValues{
		Code: value.Code, Name: value.Name, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新规格值")
}

// SetSpecValueStatus 更新指定规格值的启用状态。
func (r *MySQLRepository) SetSpecValueStatus(ctx context.Context, tenantID, valueID string, status uint8) error {
	result, err := dao.CatalogSpecValues.Ctx(ctx).Where(do.CatalogSpecValues{TenantId: tenantID, Id: valueID}).Data(do.CatalogSpecValues{Status: status}).Update()
	return catalogUpdateError(result, err, "更新规格值状态")
}

// UpdateModifierGroup 更新加料分组的编码、名称和选择规则。
func (r *MySQLRepository) UpdateModifierGroup(ctx context.Context, value model.CatalogModifierGroup) error {
	result, err := dao.CatalogModifierGroups.Ctx(ctx).Where(do.CatalogModifierGroups{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogModifierGroups{
		Code: value.Code, Name: value.Name, MinSelect: value.MinSelect, MaxSelect: value.MaxSelect, AllowRepeat: value.AllowRepeat, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新加料组")
}

// SetModifierGroupStatus 更新指定加料分组的启用状态。
func (r *MySQLRepository) SetModifierGroupStatus(ctx context.Context, tenantID, groupID string, status uint8) error {
	result, err := dao.CatalogModifierGroups.Ctx(ctx).Where(do.CatalogModifierGroups{TenantId: tenantID, Id: groupID}).Data(do.CatalogModifierGroups{Status: status}).Update()
	return catalogUpdateError(result, err, "更新加料组状态")
}

// ListModifierGroups 按状态和关键字分页查询加料分组及其加料项。
func (r *MySQLRepository) ListModifierGroups(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogModifierGroupPage, error) {
	where, args := "WHERE tenant_id=?", []any{tenantID}
	if query.Status != 0 {
		where += " AND status=?"
		args = append(args, query.Status)
	}
	if query.Keyword != "" {
		keyword := "%" + escapeLike(query.Keyword) + "%"
		where += " AND (name LIKE ? OR code LIKE ?)"
		args = append(args, keyword, keyword)
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM catalog_modifier_groups "+where, args...); err != nil {
		return model.CatalogModifierGroupPage{}, gerror.Wrap(err, "统计加料组")
	}
	listArgs := append(append([]any{}, args...), query.PageSize, (query.Page-1)*query.PageSize)
	var groups []entity.CatalogModifierGroups
	if err := g.DB().GetScan(ctx, &groups, "SELECT id,tenant_id,code,name,min_select,max_select,allow_repeat,sort_order,status FROM catalog_modifier_groups "+where+" ORDER BY sort_order,id LIMIT ? OFFSET ?", listArgs...); err != nil {
		return model.CatalogModifierGroupPage{}, gerror.Wrap(err, "查询加料组列表")
	}
	items := make([]model.CatalogModifierGroupDetail, 0, len(groups))
	groupIDs := make([]string, 0, len(groups))
	index := map[string]int{}
	for _, row := range groups {
		group := *modifierGroupFromEntity(row)
		index[group.ID] = len(items)
		items = append(items, model.CatalogModifierGroupDetail{CatalogModifierGroup: group, Modifiers: []model.CatalogModifier{}})
		groupIDs = append(groupIDs, group.ID)
	}
	if len(groupIDs) > 0 {
		var modifiers []entity.CatalogModifiers
		if err := dao.CatalogModifiers.Ctx(ctx).Where(do.CatalogModifiers{TenantId: tenantID}).WhereIn(dao.CatalogModifiers.Columns().ModifierGroupId, groupIDs).OrderAsc(dao.CatalogModifiers.Columns().SortOrder).OrderAsc(dao.CatalogModifiers.Columns().Id).Scan(&modifiers); err != nil {
			return model.CatalogModifierGroupPage{}, gerror.Wrap(err, "查询加料项")
		}
		for _, row := range modifiers {
			modifier := *modifierFromEntity(row)
			if i, ok := index[modifier.ModifierGroupID]; ok {
				items[i].Modifiers = append(items[i].Modifiers, modifier)
			}
		}
	}
	return model.CatalogModifierGroupPage{Items: items, Page: query.Page, PageSize: query.PageSize, Total: count.Total}, nil
}

// UpdateModifier 更新加料项的编码、名称、加价和排序。
func (r *MySQLRepository) UpdateModifier(ctx context.Context, value model.CatalogModifier) error {
	result, err := dao.CatalogModifiers.Ctx(ctx).Where(do.CatalogModifiers{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogModifiers{
		Code: value.Code, Name: value.Name, PriceAmount: value.PriceAmount, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新加料项")
}

// SetModifierStatus 更新指定加料项的启用状态。
func (r *MySQLRepository) SetModifierStatus(ctx context.Context, tenantID, modifierID string, status uint8) error {
	result, err := dao.CatalogModifiers.Ctx(ctx).Where(do.CatalogModifiers{TenantId: tenantID, Id: modifierID}).Data(do.CatalogModifiers{Status: status}).Update()
	return catalogUpdateError(result, err, "更新加料项状态")
}

// UpdateCombo 更新套餐的编码和名称。
func (r *MySQLRepository) UpdateCombo(ctx context.Context, value model.CatalogCombo) error {
	result, err := dao.CatalogCombos.Ctx(ctx).Where(do.CatalogCombos{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogCombos{
		Code: value.Code, Name: value.Name, PriceAmount: value.PriceAmount,
	}).Update()
	return catalogUpdateError(result, err, "更新商品套餐")
}

// SetComboStatus 更新指定套餐的启用状态。
func (r *MySQLRepository) SetComboStatus(ctx context.Context, tenantID, comboID string, status uint8) error {
	result, err := dao.CatalogCombos.Ctx(ctx).Where(do.CatalogCombos{TenantId: tenantID, Id: comboID}).Data(do.CatalogCombos{Status: status}).Update()
	return catalogUpdateError(result, err, "更新商品套餐状态")
}

// ListCombos 按状态和关键字分页查询套餐。
func (r *MySQLRepository) ListCombos(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogComboPage, error) {
	where, args := "WHERE c.tenant_id=?", []any{tenantID}
	if query.Status != 0 {
		where += " AND c.status=?"
		args = append(args, query.Status)
	}
	if query.Keyword != "" {
		keyword := "%" + escapeLike(query.Keyword) + "%"
		where += " AND (c.name LIKE ? OR c.code LIKE ?)"
		args = append(args, keyword, keyword)
	}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM catalog_combos c "+where, args...); err != nil {
		return model.CatalogComboPage{}, gerror.Wrap(err, "统计套餐")
	}
	listArgs := append(append([]any{}, args...), query.PageSize, (query.Page-1)*query.PageSize)
	var combos []entity.CatalogCombos
	if err := g.DB().GetScan(ctx, &combos, "SELECT c.id,c.tenant_id,c.product_id,c.code,c.name,c.price_amount,c.status FROM catalog_combos c "+where+" ORDER BY c.id LIMIT ? OFFSET ?", listArgs...); err != nil {
		return model.CatalogComboPage{}, gerror.Wrap(err, "查询套餐列表")
	}
	items := make([]model.CatalogComboDetail, 0, len(combos))
	for _, row := range combos {
		combo := *comboFromEntity(row)
		detail, err := r.GetComboDetail(ctx, tenantID, combo.ID)
		if err != nil {
			return model.CatalogComboPage{}, err
		}
		if detail == nil {
			detail = &model.CatalogComboDetail{CatalogCombo: combo, Groups: []model.CatalogComboGroupDetail{}}
		}
		items = append(items, *detail)
	}
	return model.CatalogComboPage{Items: items, Page: query.Page, PageSize: query.PageSize, Total: count.Total}, nil
}

// GetComboDetail 查询套餐及其分组和选项的完整详情。
func (r *MySQLRepository) GetComboDetail(ctx context.Context, tenantID, comboID string) (*model.CatalogComboDetail, error) {
	combo, err := r.GetCombo(ctx, tenantID, comboID)
	if err != nil || combo == nil {
		return nil, err
	}
	detail := &model.CatalogComboDetail{CatalogCombo: *combo, Items: []model.CatalogComboItemDetail{}, Groups: []model.CatalogComboGroupDetail{}}
	items, err := r.loadComboItemDetails(ctx, tenantID, comboID)
	if err != nil {
		return nil, err
	}
	detail.Items = items
	var groups []entity.CatalogComboGroups
	if err = dao.CatalogComboGroups.Ctx(ctx).Where(do.CatalogComboGroups{TenantId: tenantID, ComboId: comboID}).OrderAsc(dao.CatalogComboGroups.Columns().SortOrder).OrderAsc(dao.CatalogComboGroups.Columns().Id).Scan(&groups); err != nil {
		return nil, gerror.Wrap(err, "查询套餐选项组")
	}
	groupIDs := make([]string, 0, len(groups))
	index := map[string]int{}
	for _, row := range groups {
		group := *comboGroupFromEntity(row)
		index[group.ID] = len(detail.Groups)
		detail.Groups = append(detail.Groups, model.CatalogComboGroupDetail{CatalogComboGroup: group, Options: []model.CatalogComboOption{}})
		groupIDs = append(groupIDs, group.ID)
	}
	if len(groupIDs) == 0 {
		return detail, nil
	}
	var options []entity.CatalogComboOptions
	if err = dao.CatalogComboOptions.Ctx(ctx).Where(do.CatalogComboOptions{TenantId: tenantID}).WhereIn(dao.CatalogComboOptions.Columns().ComboGroupId, groupIDs).OrderAsc(dao.CatalogComboOptions.Columns().SortOrder).OrderAsc(dao.CatalogComboOptions.Columns().Id).Scan(&options); err != nil {
		return nil, gerror.Wrap(err, "查询套餐选项")
	}
	for _, row := range options {
		option := *comboOptionFromEntity(row)
		if i, ok := index[option.ComboGroupID]; ok {
			detail.Groups[i].Options = append(detail.Groups[i].Options, option)
		}
	}
	return detail, nil
}

// UpdateComboGroup 更新套餐分组的名称、选择规则和排序。
func (r *MySQLRepository) UpdateComboGroup(ctx context.Context, value model.CatalogComboGroup) error {
	result, err := dao.CatalogComboGroups.Ctx(ctx).Where(do.CatalogComboGroups{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogComboGroups{
		Name: value.Name, MinSelect: value.MinSelect, MaxSelect: value.MaxSelect, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新套餐选项组")
}

// UpdateComboOption 更新套餐选项的 SKU、加价和默认标记。
func (r *MySQLRepository) UpdateComboOption(ctx context.Context, value model.CatalogComboOption) error {
	result, err := dao.CatalogComboOptions.Ctx(ctx).Where(do.CatalogComboOptions{TenantId: value.TenantID, Id: value.ID}).Data(do.CatalogComboOptions{
		SkuId: value.SKUID, PriceDeltaAmount: value.PriceDeltaAmount, IsDefault: value.IsDefault, SortOrder: value.SortOrder,
	}).Update()
	return catalogUpdateError(result, err, "更新套餐选项")
}

// SetComboOptionStatus 更新指定套餐选项的启用状态。
func (r *MySQLRepository) SetComboOptionStatus(ctx context.Context, tenantID, optionID string, status uint8) error {
	result, err := dao.CatalogComboOptions.Ctx(ctx).Where(do.CatalogComboOptions{TenantId: tenantID, Id: optionID}).Data(do.CatalogComboOptions{Status: status}).Update()
	return catalogUpdateError(result, err, "更新套餐选项状态")
}

// ListComboOptionsByGroup 列出指定套餐分组下的全部选项。
func (r *MySQLRepository) ListComboOptionsByGroup(ctx context.Context, tenantID, groupID string) ([]model.CatalogComboOption, error) {
	var rows []entity.CatalogComboOptions
	if err := dao.CatalogComboOptions.Ctx(ctx).Where(do.CatalogComboOptions{TenantId: tenantID, ComboGroupId: groupID}).OrderAsc(dao.CatalogComboOptions.Columns().SortOrder).OrderAsc(dao.CatalogComboOptions.Columns().Id).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "查询套餐选项")
	}
	items := make([]model.CatalogComboOption, 0, len(rows))
	for _, row := range rows {
		items = append(items, *comboOptionFromEntity(row))
	}
	return items, nil
}

// ListComboOptionUsagesBySKU 列出指定 SKU 作为套餐选项时的分组引用情况。
func (r *MySQLRepository) ListComboOptionUsagesBySKU(ctx context.Context, tenantID, skuID string) ([]ComboOptionUsage, error) {
	var rows []struct {
		entity.CatalogComboOptions
		GroupID     string `orm:"group_id"`
		GroupName   string `orm:"group_name"`
		MinSelect   uint   `orm:"min_select"`
		MaxSelect   uint   `orm:"max_select"`
		GroupSort   int    `orm:"group_sort"`
		ComboID     string `orm:"combo_id"`
		ComboCode   string `orm:"combo_code"`
		ComboName   string `orm:"combo_name"`
		ComboStatus uint   `orm:"combo_status"`
		ProductID   string `orm:"product_id"`
		ProductCode string `orm:"product_code"`
		ProductName string `orm:"product_name"`
		ProductType string `orm:"product_type"`
		ProductStat uint   `orm:"product_status"`
	}
	query := "SELECT o.id,o.tenant_id,o.combo_group_id,o.sku_id,o.price_delta_amount,o.is_default,o.sort_order,o.status," +
		"g.id group_id,g.name group_name,g.min_select,g.max_select,g.sort_order group_sort,g.combo_id," +
		"c.code combo_code,c.name combo_name,c.status combo_status,c.product_id," +
		"p.code product_code,p.name product_name,p.product_type,p.status product_status " +
		"FROM catalog_combo_options o " +
		"JOIN catalog_combo_groups g ON g.tenant_id=o.tenant_id AND g.id=o.combo_group_id " +
		"JOIN catalog_combos c ON c.tenant_id=g.tenant_id AND c.id=g.combo_id " +
		"JOIN catalog_products p ON p.tenant_id=c.tenant_id AND p.id=c.product_id " +
		"WHERE o.tenant_id=? AND o.sku_id=?"
	if err := g.DB().GetScan(ctx, &rows, query, tenantID, skuID); err != nil {
		return nil, gerror.Wrap(err, "查询 SKU 套餐引用")
	}
	usages := make([]ComboOptionUsage, 0, len(rows))
	for _, row := range rows {
		usages = append(usages, ComboOptionUsage{
			Option:  *comboOptionFromEntity(row.CatalogComboOptions),
			Group:   model.CatalogComboGroup{ID: row.GroupID, TenantID: tenantID, ComboID: row.ComboID, Name: row.GroupName, MinSelect: row.MinSelect, MaxSelect: row.MaxSelect, SortOrder: row.GroupSort},
			Combo:   model.CatalogCombo{ID: row.ComboID, TenantID: tenantID, ProductID: row.ProductID, Code: row.ComboCode, Name: row.ComboName, Status: uint8(row.ComboStatus)},
			Product: model.CatalogProduct{ID: row.ProductID, TenantID: tenantID, Code: row.ProductCode, Name: row.ProductName, ProductType: row.ProductType, Status: uint8(row.ProductStat)},
		})
	}
	return usages, nil
}

// ListSKUIDsByProduct 列出指定商品下全部 SKU 的 ID。
func (r *MySQLRepository) ListSKUIDsByProduct(ctx context.Context, tenantID, productID string) ([]string, error) {
	var rows []struct {
		ID string `orm:"id"`
	}
	if err := dao.CatalogSkus.Ctx(ctx).Fields(dao.CatalogSkus.Columns().Id).Where(do.CatalogSkus{TenantId: tenantID, ProductId: productID}).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "查询商品 SKU")
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// ListProductIDsByCategory 列出指定分类下全部商品的 ID。
func (r *MySQLRepository) ListProductIDsByCategory(ctx context.Context, tenantID, categoryID string) ([]string, error) {
	var rows []struct {
		ID string `orm:"id"`
	}
	if err := dao.CatalogProducts.Ctx(ctx).Fields(dao.CatalogProducts.Columns().Id).Where(do.CatalogProducts{TenantId: tenantID, CategoryId: categoryID}).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "查询分类下的商品")
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// GetComboByProductID 按商品 ID 查询对应套餐，不存在时返回空。
func (r *MySQLRepository) GetComboByProductID(ctx context.Context, tenantID, productID string) (*model.CatalogCombo, error) {
	var row entity.CatalogCombos
	err := dao.CatalogCombos.Ctx(ctx).Where(do.CatalogCombos{TenantId: tenantID, ProductId: productID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品套餐")
	}
	return comboFromEntity(row), nil
}

// ListPublications 分页查询门店的菜单发布记录。
func (r *MySQLRepository) ListPublications(ctx context.Context, tenantID, storeID string, page, pageSize int) (model.MenuPublicationPage, error) {
	where, args := "WHERE tenant_id=? AND store_id=?", []any{tenantID, storeID}
	var count struct{ Total int }
	if err := g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM store_menu_publications "+where, args...); err != nil {
		return model.MenuPublicationPage{}, gerror.Wrap(err, "统计菜单发布记录")
	}
	args = append(args, pageSize, (page-1)*pageSize)
	var rows []entity.StoreMenuPublications
	if err := g.DB().GetScan(ctx, &rows, "SELECT id,tenant_id,store_id,version,idempotency_key,snapshot_sha256,COALESCE(published_by,'') published_by,COALESCE(platform_published_by,'') platform_published_by,published_at FROM store_menu_publications "+where+" ORDER BY version DESC LIMIT ? OFFSET ?", args...); err != nil {
		return model.MenuPublicationPage{}, gerror.Wrap(err, "查询菜单发布记录")
	}
	items := make([]model.MenuPublicationSummary, 0, len(rows))
	for _, row := range rows {
		item := model.MenuPublicationSummary{
			ID: row.Id, StoreID: row.StoreId, Version: row.Version, IdempotencyKey: row.IdempotencyKey,
			SnapshotSHA256: row.SnapshotSha256, PublishedBy: row.PublishedBy, PlatformPublishedBy: row.PlatformPublishedBy,
		}
		if row.PublishedAt != nil {
			item.PublishedAt = row.PublishedAt.Time
		}
		items = append(items, item)
	}
	return model.MenuPublicationPage{Items: items, Page: page, PageSize: pageSize, Total: count.Total}, nil
}

// GetPublicationByVersion 按版本号查询已发布菜单，不存在时返回空。
func (r *MySQLRepository) GetPublicationByVersion(ctx context.Context, tenantID, storeID string, version uint64) (*model.MenuPublication, error) {
	var row entity.StoreMenuPublications
	err := dao.StoreMenuPublications.Ctx(ctx).Where(do.StoreMenuPublications{TenantId: tenantID, StoreId: storeID, Version: version}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询历史发布菜单")
	}
	return publicationFromEntity(row), nil
}

type skuRow struct {
	ID            string   `orm:"id"`
	TenantId      string   `orm:"tenant_id"`
	ProductId     string   `orm:"product_id"`
	Code          string   `orm:"code"`
	Name          string   `orm:"name"`
	QuantityValue *float64 `orm:"quantity_value"`
	UnitId        *string  `orm:"unit_id"`
	UnitName      string   `orm:"unit_name"`
	Barcode       *string  `orm:"barcode"`
	PriceAmount   int64    `orm:"price_amount"`
	CostAmount    *int64   `orm:"cost_amount"`
	IsDefault     int      `orm:"is_default"`
	SortOrder     int      `orm:"sort_order"`
	Status        uint     `orm:"status"`
}

// skuFromRow 把 SKU 查询行转换为业务模型。
func skuFromRow(row skuRow) model.CatalogSKU {
	barcode := ""
	if row.Barcode != nil {
		barcode = *row.Barcode
	}
	unitID := ""
	if row.UnitId != nil {
		unitID = *row.UnitId
	}
	return model.CatalogSKU{
		ID: row.ID, TenantID: row.TenantId, ProductID: row.ProductId, Code: row.Code, Name: row.Name,
		Barcode: barcode, QuantityValue: row.QuantityValue, UnitID: unitID, UnitName: row.UnitName, PriceAmount: row.PriceAmount, CostAmount: row.CostAmount,
		IsDefault: row.IsDefault == 1, SortOrder: row.SortOrder, Status: uint8(row.Status),
	}
}

// loadSKUViews 按商品 ID 批量加载 SKU 摘要视图。
func (r *MySQLRepository) loadSKUViews(ctx context.Context, tenantID, storeID string, productIDs []string) (map[string][]model.CatalogSKUView, error) {
	result := map[string][]model.CatalogSKUView{}
	if len(productIDs) == 0 {
		return result, nil
	}
	var rows []skuRow
	if err := dao.CatalogSkus.Ctx(ctx).Where(do.CatalogSkus{TenantId: tenantID}).WhereIn(dao.CatalogSkus.Columns().ProductId, productIDs).OrderAsc(dao.CatalogSkus.Columns().SortOrder).OrderAsc(dao.CatalogSkus.Columns().Id).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "查询商品 SKU")
	}
	skuIDs := make([]string, 0, len(rows))
	for _, row := range rows {
		skuIDs = append(skuIDs, row.ID)
	}
	overrides := map[string]model.StoreSKUOverride{}
	if storeID != "" && len(skuIDs) > 0 {
		var overrideRows []struct {
			SKUID       string `orm:"sku_id"`
			PriceAmount *int64 `orm:"price_amount"`
			IsAvailable *int   `orm:"is_available"`
		}
		if err := dao.StoreSkuOverrides.Ctx(ctx).Where(do.StoreSkuOverrides{TenantId: tenantID, StoreId: storeID}).WhereIn(dao.StoreSkuOverrides.Columns().SkuId, skuIDs).Scan(&overrideRows); err != nil {
			return nil, gerror.Wrap(err, "查询门店 SKU 覆盖配置")
		}
		for _, row := range overrideRows {
			var available *bool
			if row.IsAvailable != nil {
				value := *row.IsAvailable != 0
				available = &value
			}
			overrides[row.SKUID] = model.StoreSKUOverride{TenantID: tenantID, StoreID: storeID, SKUID: row.SKUID, PriceAmount: row.PriceAmount, IsAvailable: available}
		}
	}
	for _, row := range rows {
		view := model.CatalogSKUView{CatalogSKU: skuFromRow(row)}
		if override, ok := overrides[row.ID]; ok {
			copied := override
			view.StoreOverride = &copied
		}
		result[row.ProductId] = append(result[row.ProductId], view)
	}
	return result, nil
}

// loadProductSpecDetails 加载商品已绑定的规格组及规格值详情。
func (r *MySQLRepository) loadProductSpecDetails(ctx context.Context, tenantID, productID string, detail *model.CatalogProductDetail) error {
	var bindings []entity.CatalogProductSpecGroups
	if err := dao.CatalogProductSpecGroups.Ctx(ctx).Where(do.CatalogProductSpecGroups{TenantId: tenantID, ProductId: productID}).OrderAsc(dao.CatalogProductSpecGroups.Columns().SortOrder).Scan(&bindings); err != nil {
		return gerror.Wrap(err, "查询商品规格组绑定")
	}
	if len(bindings) == 0 {
		return nil
	}
	groupIDs := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		groupIDs = append(groupIDs, binding.SpecGroupId)
	}
	var groups []entity.CatalogSpecGroups
	if err := dao.CatalogSpecGroups.Ctx(ctx).Where(do.CatalogSpecGroups{TenantId: tenantID}).WhereIn(dao.CatalogSpecGroups.Columns().Id, groupIDs).Scan(&groups); err != nil {
		return gerror.Wrap(err, "查询规格组")
	}
	groupMap := map[string]model.CatalogSpecGroup{}
	for _, row := range groups {
		groupMap[row.Id] = *specGroupFromEntity(row)
	}
	var values []entity.CatalogSpecValues
	if err := dao.CatalogSpecValues.Ctx(ctx).Where(do.CatalogSpecValues{TenantId: tenantID}).WhereIn(dao.CatalogSpecValues.Columns().SpecGroupId, groupIDs).OrderAsc(dao.CatalogSpecValues.Columns().SortOrder).OrderAsc(dao.CatalogSpecValues.Columns().Id).Scan(&values); err != nil {
		return gerror.Wrap(err, "查询规格值")
	}
	valuesByGroup := map[string][]model.CatalogSpecValue{}
	for _, row := range values {
		value := *specValueFromEntity(row)
		valuesByGroup[value.SpecGroupID] = append(valuesByGroup[value.SpecGroupID], value)
	}
	for _, binding := range bindings {
		item := model.CatalogProductSpecGroupDetail{
			CatalogProductSpecGroup: model.CatalogProductSpecGroup{ProductID: binding.ProductId, SpecGroupID: binding.SpecGroupId, SortOrder: binding.SortOrder},
			Group:                   groupMap[binding.SpecGroupId],
			Values:                  valuesByGroup[binding.SpecGroupId],
		}
		if item.Values == nil {
			item.Values = []model.CatalogSpecValue{}
		}
		detail.SpecGroups = append(detail.SpecGroups, item)
	}
	return nil
}

// loadProductModifierDetails 加载商品已绑定的加料分组及加料项详情。
func (r *MySQLRepository) loadProductModifierDetails(ctx context.Context, tenantID, productID string, detail *model.CatalogProductDetail) error {
	var bindings []struct {
		ProductID       string `orm:"product_id"`
		ModifierGroupID string `orm:"modifier_group_id"`
		MinSelect       *uint  `orm:"min_select"`
		MaxSelect       *uint  `orm:"max_select"`
		SortOrder       int    `orm:"sort_order"`
	}
	if err := g.DB().GetScan(ctx, &bindings, "SELECT product_id,modifier_group_id,min_select,max_select,sort_order FROM catalog_product_modifier_groups WHERE tenant_id=? AND product_id=? ORDER BY sort_order,modifier_group_id", tenantID, productID); err != nil {
		return gerror.Wrap(err, "查询商品加料组绑定")
	}
	if len(bindings) == 0 {
		return nil
	}
	groupIDs := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		groupIDs = append(groupIDs, binding.ModifierGroupID)
	}
	var groups []entity.CatalogModifierGroups
	if err := dao.CatalogModifierGroups.Ctx(ctx).Where(do.CatalogModifierGroups{TenantId: tenantID}).WhereIn(dao.CatalogModifierGroups.Columns().Id, groupIDs).Scan(&groups); err != nil {
		return gerror.Wrap(err, "查询加料组")
	}
	groupMap := map[string]model.CatalogModifierGroup{}
	for _, row := range groups {
		groupMap[row.Id] = *modifierGroupFromEntity(row)
	}
	var modifiers []entity.CatalogModifiers
	if err := dao.CatalogModifiers.Ctx(ctx).Where(do.CatalogModifiers{TenantId: tenantID}).WhereIn(dao.CatalogModifiers.Columns().ModifierGroupId, groupIDs).OrderAsc(dao.CatalogModifiers.Columns().SortOrder).OrderAsc(dao.CatalogModifiers.Columns().Id).Scan(&modifiers); err != nil {
		return gerror.Wrap(err, "查询加料项")
	}
	modifiersByGroup := map[string][]model.CatalogModifier{}
	for _, row := range modifiers {
		modifier := *modifierFromEntity(row)
		modifiersByGroup[modifier.ModifierGroupID] = append(modifiersByGroup[modifier.ModifierGroupID], modifier)
	}
	for _, binding := range bindings {
		item := model.CatalogProductModifierGroupDetail{
			CatalogProductModifierGroup: model.CatalogProductModifierGroup{
				ProductID: binding.ProductID, ModifierGroupID: binding.ModifierGroupID, MinSelect: binding.MinSelect, MaxSelect: binding.MaxSelect, SortOrder: binding.SortOrder,
			},
			Group:     groupMap[binding.ModifierGroupID],
			Modifiers: modifiersByGroup[binding.ModifierGroupID],
		}
		if item.Modifiers == nil {
			item.Modifiers = []model.CatalogModifier{}
		}
		detail.ModifierGroups = append(detail.ModifierGroups, item)
	}
	return nil
}

type rowsAffectedResult interface {
	// RowsAffected 返回最近一次写操作影响的行数。
	RowsAffected() (int64, error)
}

// CountOrderItemsBySKUs 统计指定 SKU 在订单明细中出现的次数。
func (r *MySQLRepository) CountOrderItemsBySKUs(ctx context.Context, tenantID string, skuIDs []string) (int, error) {
	if len(skuIDs) == 0 {
		return 0, nil
	}
	count, err := dao.OrderItems.Ctx(ctx).Where(do.OrderItems{TenantId: tenantID}).WhereIn(dao.OrderItems.Columns().SkuId, skuIDs).Count()
	if err != nil {
		return 0, gerror.Wrap(err, "检查订单是否引用商品 SKU")
	}
	return count, nil
}

// DeleteProduct 在事务中删除商品及其 SKU、规格绑定、加料绑定和套餐定义。
func (r *MySQLRepository) DeleteProduct(ctx context.Context, tenantID, productID string) error {
	return dao.CatalogProducts.Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		skuIDs, err := r.ListSKUIDsByProduct(ctx, tenantID, productID)
		if err != nil {
			return err
		}
		combo, err := r.GetComboByProductID(ctx, tenantID, productID)
		if err != nil {
			return err
		}
		var groupIDs []string
		if combo != nil {
			var groups []entity.CatalogComboGroups
			if err = dao.CatalogComboGroups.Ctx(ctx).Fields(dao.CatalogComboGroups.Columns().Id).Where(do.CatalogComboGroups{TenantId: tenantID, ComboId: combo.ID}).Scan(&groups); err != nil {
				return gerror.Wrap(err, "查询商品套餐分组")
			}
			for _, group := range groups {
				groupIDs = append(groupIDs, group.Id)
			}
		}
		if len(skuIDs) > 0 {
			if _, err = dao.CatalogStockMovements.Ctx(ctx).Where(do.CatalogStockMovements{TenantId: tenantID}).WhereIn(dao.CatalogStockMovements.Columns().SkuId, skuIDs).Delete(); err != nil {
				return gerror.Wrap(err, "删除库存流水")
			}
			if _, err = dao.CatalogSkuStocks.Ctx(ctx).Where(do.CatalogSkuStocks{TenantId: tenantID}).WhereIn(dao.CatalogSkuStocks.Columns().SkuId, skuIDs).Delete(); err != nil {
				return gerror.Wrap(err, "删除 SKU 库存")
			}
			if _, err = dao.StoreSkuOverrides.Ctx(ctx).Where(do.StoreSkuOverrides{TenantId: tenantID}).WhereIn(dao.StoreSkuOverrides.Columns().SkuId, skuIDs).Delete(); err != nil {
				return gerror.Wrap(err, "删除门店 SKU 覆盖")
			}
			if _, err = dao.CatalogSkuSpecValues.Ctx(ctx).Where(do.CatalogSkuSpecValues{TenantId: tenantID}).WhereIn(dao.CatalogSkuSpecValues.Columns().SkuId, skuIDs).Delete(); err != nil {
				return gerror.Wrap(err, "删除 SKU 规格绑定")
			}
		}
		if len(groupIDs) > 0 {
			if _, err = dao.CatalogComboOptions.Ctx(ctx).Where(do.CatalogComboOptions{TenantId: tenantID}).WhereIn(dao.CatalogComboOptions.Columns().ComboGroupId, groupIDs).Delete(); err != nil {
				return gerror.Wrap(err, "删除套餐选项")
			}
			if _, err = dao.CatalogComboGroups.Ctx(ctx).Where(do.CatalogComboGroups{TenantId: tenantID}).WhereIn(dao.CatalogComboGroups.Columns().Id, groupIDs).Delete(); err != nil {
				return gerror.Wrap(err, "删除套餐分组")
			}
		}
		if combo != nil {
			if _, err = dao.CatalogComboItems.Ctx(ctx).Where(do.CatalogComboItems{TenantId: tenantID, ComboId: combo.ID}).Delete(); err != nil {
				return gerror.Wrap(err, "删除套餐组成")
			}
			if _, err = dao.CatalogCombos.Ctx(ctx).Where(do.CatalogCombos{TenantId: tenantID, Id: combo.ID}).Delete(); err != nil {
				return gerror.Wrap(err, "删除套餐")
			}
		}
		if _, err = dao.CatalogProductSpecGroups.Ctx(ctx).Where(do.CatalogProductSpecGroups{TenantId: tenantID, ProductId: productID}).Delete(); err != nil {
			return gerror.Wrap(err, "删除商品规格绑定")
		}
		if _, err = dao.CatalogProductModifierGroups.Ctx(ctx).Where(do.CatalogProductModifierGroups{TenantId: tenantID, ProductId: productID}).Delete(); err != nil {
			return gerror.Wrap(err, "删除商品加料绑定")
		}
		if _, err = dao.CatalogSkus.Ctx(ctx).Where(do.CatalogSkus{TenantId: tenantID, ProductId: productID}).Delete(); err != nil {
			return gerror.Wrap(err, "删除商品 SKU")
		}
		result, err := dao.CatalogProducts.Ctx(ctx).Where(do.CatalogProducts{TenantId: tenantID, Id: productID}).Delete()
		return catalogUpdateError(result, err, "删除商品")
	})
}

// catalogUpdateError 把更新失败或未影响到行的结果映射为对应业务错误。
func catalogUpdateError(result rowsAffectedResult, err error, operation string) error {
	if err != nil {
		return catalogWriteError(err, operation)
	}
	if result == nil {
		return fail(consts.CodeInternal, operation)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return gerror.Wrap(err, operation)
	}
	if rows == 0 {
		return fail(consts.CodeNotFound)
	}
	return nil
}

var _ CatalogManagementRepository = (*MySQLRepository)(nil)
