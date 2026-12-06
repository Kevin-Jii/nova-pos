package catalog

import (
	"context"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// ListStoreSKUOverrides 测试仓储：返回内存中指定门店的 SKU 覆盖列表。
func (f *fakeRepository) ListStoreSKUOverrides(_ context.Context, tenantID, storeID string) ([]model.StoreSKUOverride, error) {
	items := make([]model.StoreSKUOverride, 0)
	for _, value := range f.storeSKUOverrides {
		if value.TenantID == tenantID && value.StoreID == storeID {
			items = append(items, value)
		}
	}
	return items, nil
}

// UpdateCategory 测试仓储：更新内存中的分类记录。
func (f *fakeRepository) UpdateCategory(_ context.Context, value model.CatalogCategory) error {
	key := value.TenantID + value.ID
	if _, ok := f.categories[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.categories[key] = value
	return nil
}

// SetCategoryStatus 测试仓储：更新内存中分类的启用状态。
func (f *fakeRepository) SetCategoryStatus(_ context.Context, tenantID, categoryID string, status uint8) error {
	key := tenantID + categoryID
	value, ok := f.categories[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.categories[key] = value
	return nil
}

// DeleteCategory 测试仓储：删除内存中的分类记录。
func (f *fakeRepository) DeleteCategory(_ context.Context, tenantID, categoryID string) error {
	key := tenantID + categoryID
	if _, ok := f.categories[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	delete(f.categories, key)
	return nil
}

// CreateUnit 测试仓储：把单位保存到内存（同租户同名视为冲突）。
func (f *fakeRepository) CreateUnit(_ context.Context, value model.CatalogUnit) error {
	for _, unit := range f.units {
		if unit.TenantID == value.TenantID && unit.Name == value.Name {
			return gerror.NewCode(consts.CodeConflict)
		}
	}
	f.units[value.TenantID+value.ID] = value
	return nil
}

// GetUnit 测试仓储：按 ID 返回内存中的单位。
func (f *fakeRepository) GetUnit(_ context.Context, tenantID, unitID string) (*model.CatalogUnit, error) {
	value, ok := f.units[tenantID+unitID]
	if !ok {
		return nil, nil
	}
	return &value, nil
}

// ListUnits 测试仓储：返回内存中租户的全部单位。
func (f *fakeRepository) ListUnits(_ context.Context, tenantID string) ([]model.CatalogUnit, error) {
	items := make([]model.CatalogUnit, 0)
	for _, value := range f.units {
		if value.TenantID == tenantID {
			items = append(items, value)
		}
	}
	return items, nil
}

// UpdateUnit 测试仓储：更新内存中的单位，并同步商品展示快照。
func (f *fakeRepository) UpdateUnit(_ context.Context, value model.CatalogUnit) error {
	key := value.TenantID + value.ID
	if _, ok := f.units[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.units[key] = value
	for productKey, product := range f.products {
		if product.TenantID == value.TenantID && product.UnitID == value.ID {
			product.UnitName = value.Name
			f.products[productKey] = product
		}
	}
	return nil
}

// SetUnitStatus 测试仓储：更新内存中单位的启用状态。
func (f *fakeRepository) SetUnitStatus(_ context.Context, tenantID, unitID string, status uint8) error {
	key := tenantID + unitID
	value, ok := f.units[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.units[key] = value
	return nil
}

// DeleteUnit 测试仓储：删除内存中的单位记录。
func (f *fakeRepository) DeleteUnit(_ context.Context, tenantID, unitID string) error {
	key := tenantID + unitID
	if _, ok := f.units[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	delete(f.units, key)
	return nil
}

// CountProductsUsingUnit 测试仓储：统计引用指定单位的商品数量。
func (f *fakeRepository) CountProductsUsingUnit(_ context.Context, tenantID, unitID string) (int, error) {
	count := 0
	for _, product := range f.products {
		if product.TenantID == tenantID && product.UnitID == unitID {
			count++
		}
	}
	return count, nil
}

// ListCategories 测试仓储：按条件和关键字分页返回内存中的分类。
func (f *fakeRepository) ListCategories(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogCategoryPage, error) {
	items := make([]model.CatalogCategory, 0)
	for _, value := range f.categories {
		if value.TenantID != tenantID {
			continue
		}
		if query.Status != 0 && value.Status != query.Status {
			continue
		}
		if query.Keyword != "" && !containsKeyword(query.Keyword, value.Name, value.Code) {
			continue
		}
		items = append(items, value)
	}
	return paginateCategories(items, query), nil
}

// UpdateProduct 测试仓储：更新内存中的商品记录。
func (f *fakeRepository) UpdateProduct(_ context.Context, value model.CatalogProduct) error {
	key := value.TenantID + value.ID
	if _, ok := f.products[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.products[key] = value
	return nil
}

// SetProductStatus 测试仓储：更新内存中商品的启用状态。
func (f *fakeRepository) SetProductStatus(_ context.Context, tenantID, productID string, status uint8) error {
	key := tenantID + productID
	value, ok := f.products[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.products[key] = value
	return nil
}

// CountOrderItemsBySKUs 测试仓储：统计内存中指定 SKU 被订单引用的次数。
func (f *fakeRepository) CountOrderItemsBySKUs(_ context.Context, tenantID string, skuIDs []string) (int, error) {
	total := 0
	for _, skuID := range skuIDs {
		total += f.orderItemSKUs[tenantID+skuID]
	}
	return total, nil
}

// DeleteProduct 测试仓储：从内存中删除商品及其关联数据。
func (f *fakeRepository) DeleteProduct(_ context.Context, tenantID, productID string) error {
	key := tenantID + productID
	if _, ok := f.products[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	delete(f.products, key)
	for skuKey, sku := range f.skus {
		if sku.TenantID == tenantID && sku.ProductID == productID {
			delete(f.skus, skuKey)
		}
	}
	for comboKey, combo := range f.combos {
		if combo.TenantID == tenantID && combo.ProductID == productID {
			delete(f.combos, comboKey)
		}
	}
	return nil
}

// ListProducts 测试仓储：按条件和关键字分页返回内存中的商品。
func (f *fakeRepository) ListProducts(_ context.Context, tenantID, storeID string, query model.CatalogListQuery) (model.CatalogProductPage, error) {
	items := make([]model.CatalogProductListItem, 0)
	for _, product := range f.products {
		if product.TenantID != tenantID {
			continue
		}
		if query.Status != 0 && product.Status != query.Status {
			continue
		}
		if query.CategoryID != "" && product.CategoryID != query.CategoryID {
			continue
		}
		skus := f.skuViews(tenantID, storeID, product.ID)
		if query.Keyword != "" && !productMatchesKeyword(query.Keyword, product, skus) {
			continue
		}
		items = append(items, model.CatalogProductListItem{CatalogProduct: product, SKUs: skus})
	}
	return paginateProducts(items, query), nil
}

// GetProductDetail 测试仓储：返回内存中商品的完整管理详情。
func (f *fakeRepository) GetProductDetail(_ context.Context, tenantID, storeID, productID string) (*model.CatalogProductDetail, error) {
	product, ok := f.products[tenantID+productID]
	if !ok {
		return nil, nil
	}
	detail := &model.CatalogProductDetail{CatalogProduct: product, SKUs: f.skuViews(tenantID, storeID, productID), SpecGroups: []model.CatalogProductSpecGroupDetail{}, ModifierGroups: []model.CatalogProductModifierGroupDetail{}}
	for _, binding := range f.productSpecGroups {
		if binding.TenantID != tenantID || binding.ProductID != productID {
			continue
		}
		group := f.specGroups[tenantID+binding.SpecGroupID]
		values := make([]model.CatalogSpecValue, 0)
		for _, value := range f.specValues {
			if value.TenantID == tenantID && value.SpecGroupID == binding.SpecGroupID {
				values = append(values, value)
			}
		}
		detail.SpecGroups = append(detail.SpecGroups, model.CatalogProductSpecGroupDetail{CatalogProductSpecGroup: binding, Group: group, Values: values})
	}
	for _, binding := range f.productModifierGroups {
		if binding.TenantID != tenantID || binding.ProductID != productID {
			continue
		}
		group := f.modifierGroups[tenantID+binding.ModifierGroupID]
		modifiers := make([]model.CatalogModifier, 0)
		for _, modifier := range f.modifiers {
			if modifier.TenantID == tenantID && modifier.ModifierGroupID == binding.ModifierGroupID {
				modifiers = append(modifiers, modifier)
			}
		}
		detail.ModifierGroups = append(detail.ModifierGroups, model.CatalogProductModifierGroupDetail{CatalogProductModifierGroup: binding, Group: group, Modifiers: modifiers})
	}
	if combo, _ := f.GetComboByProductID(context.Background(), tenantID, productID); combo != nil {
		detail.Combo, _ = f.GetComboDetail(context.Background(), tenantID, combo.ID)
	}
	return detail, nil
}

// UpdateSKU 测试仓储：更新内存中的 SKU 记录。
func (f *fakeRepository) UpdateSKU(_ context.Context, value model.CatalogSKU) error {
	key := value.TenantID + value.ID
	if _, ok := f.skus[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.skus[key] = value
	return nil
}

// SetSKUStatus 测试仓储：更新内存中 SKU 的启用状态。
func (f *fakeRepository) SetSKUStatus(_ context.Context, tenantID, skuID string, status uint8) error {
	key := tenantID + skuID
	value, ok := f.skus[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.skus[key] = value
	return nil
}

// UpdateSpecGroup 测试仓储：更新内存中的规格组记录。
func (f *fakeRepository) UpdateSpecGroup(_ context.Context, value model.CatalogSpecGroup) error {
	key := value.TenantID + value.ID
	if _, ok := f.specGroups[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.specGroups[key] = value
	return nil
}

// SetSpecGroupStatus 测试仓储：更新内存中规格组的启用状态。
func (f *fakeRepository) SetSpecGroupStatus(_ context.Context, tenantID, groupID string, status uint8) error {
	key := tenantID + groupID
	value, ok := f.specGroups[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.specGroups[key] = value
	return nil
}

// ListSpecGroups 测试仓储：按条件和关键字分页返回内存中的规格组。
func (f *fakeRepository) ListSpecGroups(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogSpecGroupPage, error) {
	items := make([]model.CatalogSpecGroupDetail, 0)
	for _, group := range f.specGroups {
		if group.TenantID != tenantID {
			continue
		}
		if query.Status != 0 && group.Status != query.Status {
			continue
		}
		if query.Keyword != "" && !containsKeyword(query.Keyword, group.Name, group.Code) {
			continue
		}
		values := make([]model.CatalogSpecValue, 0)
		for _, value := range f.specValues {
			if value.TenantID == tenantID && value.SpecGroupID == group.ID {
				values = append(values, value)
			}
		}
		items = append(items, model.CatalogSpecGroupDetail{CatalogSpecGroup: group, Values: values})
	}
	return paginateSpecGroups(items, query), nil
}

// UpdateSpecValue 测试仓储：更新内存中的规格值记录。
func (f *fakeRepository) UpdateSpecValue(_ context.Context, value model.CatalogSpecValue) error {
	key := value.TenantID + value.ID
	if _, ok := f.specValues[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.specValues[key] = value
	return nil
}

// SetSpecValueStatus 测试仓储：更新内存中规格值的启用状态。
func (f *fakeRepository) SetSpecValueStatus(_ context.Context, tenantID, valueID string, status uint8) error {
	key := tenantID + valueID
	value, ok := f.specValues[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.specValues[key] = value
	return nil
}

// UpdateModifierGroup 测试仓储：更新内存中的加料分组记录。
func (f *fakeRepository) UpdateModifierGroup(_ context.Context, value model.CatalogModifierGroup) error {
	key := value.TenantID + value.ID
	if _, ok := f.modifierGroups[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.modifierGroups[key] = value
	return nil
}

// SetModifierGroupStatus 测试仓储：更新内存中加料分组的启用状态。
func (f *fakeRepository) SetModifierGroupStatus(_ context.Context, tenantID, groupID string, status uint8) error {
	key := tenantID + groupID
	value, ok := f.modifierGroups[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.modifierGroups[key] = value
	return nil
}

// ListModifierGroups 测试仓储：按条件和关键字分页返回内存中的加料分组。
func (f *fakeRepository) ListModifierGroups(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogModifierGroupPage, error) {
	items := make([]model.CatalogModifierGroupDetail, 0)
	for _, group := range f.modifierGroups {
		if group.TenantID != tenantID {
			continue
		}
		if query.Status != 0 && group.Status != query.Status {
			continue
		}
		if query.Keyword != "" && !containsKeyword(query.Keyword, group.Name, group.Code) {
			continue
		}
		modifiers := make([]model.CatalogModifier, 0)
		for _, modifier := range f.modifiers {
			if modifier.TenantID == tenantID && modifier.ModifierGroupID == group.ID {
				modifiers = append(modifiers, modifier)
			}
		}
		items = append(items, model.CatalogModifierGroupDetail{CatalogModifierGroup: group, Modifiers: modifiers})
	}
	return paginateModifierGroups(items, query), nil
}

// UpdateModifier 测试仓储：更新内存中的加料项记录。
func (f *fakeRepository) UpdateModifier(_ context.Context, value model.CatalogModifier) error {
	key := value.TenantID + value.ID
	if _, ok := f.modifiers[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.modifiers[key] = value
	return nil
}

// SetModifierStatus 测试仓储：更新内存中加料项的启用状态。
func (f *fakeRepository) SetModifierStatus(_ context.Context, tenantID, modifierID string, status uint8) error {
	key := tenantID + modifierID
	value, ok := f.modifiers[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.modifiers[key] = value
	return nil
}

// UpdateCombo 测试仓储：更新内存中的套餐记录。
func (f *fakeRepository) UpdateCombo(_ context.Context, value model.CatalogCombo) error {
	key := value.TenantID + value.ID
	if _, ok := f.combos[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.combos[key] = value
	return nil
}

// SetComboStatus 测试仓储：更新内存中套餐的启用状态。
func (f *fakeRepository) SetComboStatus(_ context.Context, tenantID, comboID string, status uint8) error {
	key := tenantID + comboID
	value, ok := f.combos[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.combos[key] = value
	return nil
}

// ListCombos 测试仓储：按条件和关键字分页返回内存中的套餐。
func (f *fakeRepository) ListCombos(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogComboPage, error) {
	items := make([]model.CatalogComboDetail, 0)
	for _, combo := range f.combos {
		if combo.TenantID != tenantID {
			continue
		}
		if query.Status != 0 && combo.Status != query.Status {
			continue
		}
		if query.Keyword != "" && !containsKeyword(query.Keyword, combo.Name, combo.Code) {
			continue
		}
		detail, _ := f.GetComboDetail(context.Background(), tenantID, combo.ID)
		if detail == nil {
			detail = &model.CatalogComboDetail{CatalogCombo: combo, Groups: []model.CatalogComboGroupDetail{}}
		}
		items = append(items, *detail)
	}
	return paginateCombos(items, query), nil
}

// GetComboDetail 测试仓储：返回内存中套餐的完整管理详情。
func (f *fakeRepository) GetComboDetail(_ context.Context, tenantID, comboID string) (*model.CatalogComboDetail, error) {
	combo, ok := f.combos[tenantID+comboID]
	if !ok {
		return nil, nil
	}
	detail := &model.CatalogComboDetail{CatalogCombo: combo, Items: []model.CatalogComboItemDetail{}, Groups: []model.CatalogComboGroupDetail{}}
	for _, item := range f.comboItems {
		if item.TenantID != tenantID || item.ComboID != comboID {
			continue
		}
		itemDetail := model.CatalogComboItemDetail{CatalogComboItem: item}
		if sku, ok := f.skus[tenantID+item.SKUID]; ok {
			itemDetail.SKUCode = sku.Code
			itemDetail.SKUName = sku.Name
			itemDetail.ProductID = sku.ProductID
			if product, ok := f.products[tenantID+sku.ProductID]; ok {
				itemDetail.ProductCode = product.Code
				itemDetail.ProductName = product.Name
				itemDetail.UnitName = product.UnitName
			}
		}
		detail.Items = append(detail.Items, itemDetail)
	}
	for _, group := range f.comboGroups {
		if group.TenantID != tenantID || group.ComboID != comboID {
			continue
		}
		options := make([]model.CatalogComboOption, 0)
		for _, option := range f.comboOptions {
			if option.TenantID == tenantID && option.ComboGroupID == group.ID {
				options = append(options, option)
			}
		}
		detail.Groups = append(detail.Groups, model.CatalogComboGroupDetail{CatalogComboGroup: group, Options: options})
	}
	return detail, nil
}

// UpdateComboGroup 测试仓储：更新内存中的套餐分组记录。
func (f *fakeRepository) UpdateComboGroup(_ context.Context, value model.CatalogComboGroup) error {
	key := value.TenantID + value.ID
	if _, ok := f.comboGroups[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.comboGroups[key] = value
	return nil
}

// UpdateComboOption 测试仓储：更新内存中的套餐选项记录。
func (f *fakeRepository) UpdateComboOption(_ context.Context, value model.CatalogComboOption) error {
	key := value.TenantID + value.ID
	if _, ok := f.comboOptions[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.comboOptions[key] = value
	return nil
}

// SetComboOptionStatus 测试仓储：更新内存中套餐选项的启用状态。
func (f *fakeRepository) SetComboOptionStatus(_ context.Context, tenantID, optionID string, status uint8) error {
	key := tenantID + optionID
	value, ok := f.comboOptions[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.comboOptions[key] = value
	return nil
}

// ListComboOptionsByGroup 测试仓储：列出指定分组下内存中的套餐选项。
func (f *fakeRepository) ListComboOptionsByGroup(_ context.Context, tenantID, groupID string) ([]model.CatalogComboOption, error) {
	items := make([]model.CatalogComboOption, 0)
	for _, option := range f.comboOptions {
		if option.TenantID == tenantID && option.ComboGroupID == groupID {
			items = append(items, option)
		}
	}
	return items, nil
}

// ListComboOptionUsagesBySKU 测试仓储：列出指定 SKU 在内存套餐选项中的引用。
func (f *fakeRepository) ListComboOptionUsagesBySKU(_ context.Context, tenantID, skuID string) ([]ComboOptionUsage, error) {
	items := make([]ComboOptionUsage, 0)
	for _, option := range f.comboOptions {
		if option.TenantID != tenantID || option.SKUID != skuID {
			continue
		}
		group := f.comboGroups[tenantID+option.ComboGroupID]
		combo := f.combos[tenantID+group.ComboID]
		product := f.products[tenantID+combo.ProductID]
		items = append(items, ComboOptionUsage{Option: option, Group: group, Combo: combo, Product: product})
	}
	return items, nil
}

// ListSKUIDsByProduct 测试仓储：列出指定商品在内存中的 SKU ID。
func (f *fakeRepository) ListSKUIDsByProduct(_ context.Context, tenantID, productID string) ([]string, error) {
	ids := make([]string, 0)
	for _, sku := range f.skus {
		if sku.TenantID == tenantID && sku.ProductID == productID {
			ids = append(ids, sku.ID)
		}
	}
	return ids, nil
}

// ListProductIDsByCategory 测试仓储：列出指定分类在内存中的商品 ID。
func (f *fakeRepository) ListProductIDsByCategory(_ context.Context, tenantID, categoryID string) ([]string, error) {
	ids := make([]string, 0)
	for _, product := range f.products {
		if product.TenantID == tenantID && product.CategoryID == categoryID {
			ids = append(ids, product.ID)
		}
	}
	return ids, nil
}

// GetComboByProductID 测试仓储：按商品 ID 查找内存中的套餐。
func (f *fakeRepository) GetComboByProductID(_ context.Context, tenantID, productID string) (*model.CatalogCombo, error) {
	for _, combo := range f.combos {
		if combo.TenantID == tenantID && combo.ProductID == productID {
			value := combo
			return &value, nil
		}
	}
	return nil, nil
}

// ListPublications 测试仓储：分页返回内存中的菜单发布记录。
func (f *fakeRepository) ListPublications(_ context.Context, tenantID, storeID string, page, pageSize int) (model.MenuPublicationPage, error) {
	items := make([]model.MenuPublicationSummary, 0)
	for _, publication := range f.publications {
		if publication.TenantID == tenantID && publication.StoreID == storeID {
			items = append(items, model.MenuPublicationSummary{ID: publication.ID, StoreID: publication.StoreID, Version: publication.Version, IdempotencyKey: publication.IdempotencyKey, SnapshotSHA256: publication.SnapshotSHA256, PublishedBy: publication.PublishedBy, PlatformPublishedBy: publication.PlatformPublishedBy, PublishedAt: publication.PublishedAt})
		}
	}
	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return model.MenuPublicationPage{Items: items[start:end], Page: page, PageSize: pageSize, Total: total}, nil
}

// GetPublicationByVersion 测试仓储：按版本号返回内存中的已发布菜单。
func (f *fakeRepository) GetPublicationByVersion(_ context.Context, tenantID, storeID string, version uint64) (*model.MenuPublication, error) {
	for _, publication := range f.publications {
		if publication.TenantID == tenantID && publication.StoreID == storeID && publication.Version == version {
			value := publication
			return &value, nil
		}
	}
	return nil, nil
}

// skuViews 测试辅助：把商品下的 SKU 转换为摘要视图。
func (f *fakeRepository) skuViews(tenantID, storeID, productID string) []model.CatalogSKUView {
	items := make([]model.CatalogSKUView, 0)
	for _, sku := range f.skus {
		if sku.TenantID != tenantID || sku.ProductID != productID {
			continue
		}
		view := model.CatalogSKUView{CatalogSKU: sku}
		if override, ok := f.storeSKUOverrides[tenantID+storeID+sku.ID]; ok {
			copied := override
			view.StoreOverride = &copied
		}
		items = append(items, view)
	}
	return items
}

// containsKeyword 测试辅助：判断文本是否包含关键字。
func containsKeyword(keyword string, parts ...string) bool {
	needle := strings.ToLower(keyword)
	for _, part := range parts {
		if strings.Contains(strings.ToLower(part), needle) {
			return true
		}
	}
	return false
}

// productMatchesKeyword 测试辅助：判断商品或其 SKU 是否匹配关键字。
func productMatchesKeyword(keyword string, product model.CatalogProduct, skus []model.CatalogSKUView) bool {
	if containsKeyword(keyword, product.Name, product.Code) {
		return true
	}
	for _, sku := range skus {
		if containsKeyword(keyword, sku.Name, sku.Code, sku.Barcode) {
			return true
		}
	}
	return false
}

// paginateSlice 测试辅助：按页码和页大小切分切片，并返回当前页与总条数。
func paginateSlice[T any](items []T, page, pageSize int) ([]T, int) {
	total := len(items)
	start := (page - 1) * pageSize
	if start < 0 {
		start = 0
	}
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total
}

// paginateCategories 测试辅助：对分类切片进行分页。
func paginateCategories(items []model.CatalogCategory, query model.CatalogListQuery) model.CatalogCategoryPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogCategoryPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}

// paginateProducts 测试辅助：对商品切片进行分页。
func paginateProducts(items []model.CatalogProductListItem, query model.CatalogListQuery) model.CatalogProductPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogProductPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}

// paginateSpecGroups 测试辅助：对规格组切片进行分页。
func paginateSpecGroups(items []model.CatalogSpecGroupDetail, query model.CatalogListQuery) model.CatalogSpecGroupPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogSpecGroupPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}

// paginateModifierGroups 测试辅助：对加料分组切片进行分页。
func paginateModifierGroups(items []model.CatalogModifierGroupDetail, query model.CatalogListQuery) model.CatalogModifierGroupPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogModifierGroupPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}

// CreateComboItem 测试仓储：把套餐组成项保存到内存，同套餐同 SKU 重复时返回冲突。
func (f *fakeRepository) CreateComboItem(_ context.Context, value model.CatalogComboItem) error {
	for _, item := range f.comboItems {
		if item.TenantID == value.TenantID && item.ComboID == value.ComboID && item.SKUID == value.SKUID {
			return gerror.NewCode(consts.CodeConflict)
		}
	}
	f.comboItems[value.TenantID+value.ID] = value
	return nil
}

// GetComboItem 测试仓储：按 ID 从内存中查询套餐组成项。
func (f *fakeRepository) GetComboItem(_ context.Context, tenantID, id string) (*model.CatalogComboItem, error) {
	value, ok := f.comboItems[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}

// UpdateComboItem 测试仓储：更新内存中的套餐组成项。
func (f *fakeRepository) UpdateComboItem(_ context.Context, value model.CatalogComboItem) error {
	key := value.TenantID + value.ID
	if _, ok := f.comboItems[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.comboItems[key] = value
	return nil
}

// DeleteComboItem 测试仓储：从内存中删除套餐组成项。
func (f *fakeRepository) DeleteComboItem(_ context.Context, tenantID, id string) error {
	key := tenantID + id
	if _, ok := f.comboItems[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	delete(f.comboItems, key)
	return nil
}

// ListComboItemsByCombo 测试仓储：列出内存中指定套餐的全部组成项。
func (f *fakeRepository) ListComboItemsByCombo(_ context.Context, tenantID, comboID string) ([]model.CatalogComboItem, error) {
	items := make([]model.CatalogComboItem, 0)
	for _, item := range f.comboItems {
		if item.TenantID == tenantID && item.ComboID == comboID {
			items = append(items, item)
		}
	}
	return items, nil
}

// ListComboItemsBySKU 测试仓储：列出内存中引用指定 SKU 的全部组成项。
func (f *fakeRepository) ListComboItemsBySKU(_ context.Context, tenantID, skuID string) ([]model.CatalogComboItem, error) {
	items := make([]model.CatalogComboItem, 0)
	for _, item := range f.comboItems {
		if item.TenantID == tenantID && item.SKUID == skuID {
			items = append(items, item)
		}
	}
	return items, nil
}

// GetSKUStock 测试仓储：按门店和 SKU 从内存中查询库存。
func (f *fakeRepository) GetSKUStock(_ context.Context, tenantID, storeID, skuID string) (*model.CatalogSKUStock, error) {
	value, ok := f.stocks[tenantID+storeID+skuID]
	if !ok {
		return nil, nil
	}
	return &value, nil
}

// ListSKUStocksByStore 测试仓储：列出内存中指定门店的全部库存。
func (f *fakeRepository) ListSKUStocksByStore(_ context.Context, tenantID, storeID string) ([]model.CatalogSKUStock, error) {
	items := make([]model.CatalogSKUStock, 0)
	for _, stock := range f.stocks {
		if stock.TenantID == tenantID && stock.StoreID == storeID {
			items = append(items, stock)
		}
	}
	return items, nil
}

// ApplySKUStock 测试仓储：把库存设置保存到内存，流水非空时一并追加。
func (f *fakeRepository) ApplySKUStock(_ context.Context, stock model.CatalogSKUStock, movement *model.CatalogStockMovement) error {
	f.stocks[stock.TenantID+stock.StoreID+stock.SKUID] = stock
	if movement != nil {
		f.movements = append(f.movements, *movement)
	}
	return nil
}

// ListAutoRefillDue 测试仓储：返回开启自动补满、已设默认库存且当日未补的内存库存。
func (f *fakeRepository) ListAutoRefillDue(_ context.Context, today string) ([]model.CatalogSKUStock, error) {
	items := make([]model.CatalogSKUStock, 0)
	for _, stock := range f.stocks {
		if stock.AutoRefill && stock.TrackStock && stock.DefaultQty != nil && stock.LastRefilledOn != today {
			items = append(items, stock)
		}
	}
	return items, nil
}

// ApplyAutoRefill 测试仓储：保存补满后的库存，流水非空时一并追加。
func (f *fakeRepository) ApplyAutoRefill(_ context.Context, stock model.CatalogSKUStock, movement *model.CatalogStockMovement) error {
	f.stocks[stock.TenantID+stock.StoreID+stock.SKUID] = stock
	if movement != nil {
		f.movements = append(f.movements, *movement)
	}
	return nil
}

// ListStockMovements 测试仓储：分页返回内存中的库存流水（后写入的在前）。
func (f *fakeRepository) ListStockMovements(_ context.Context, tenantID, storeID, skuID string, page, pageSize int) (model.CatalogStockMovementPage, error) {
	items := make([]model.CatalogStockMovement, 0)
	for i := len(f.movements) - 1; i >= 0; i-- {
		movement := f.movements[i]
		if movement.TenantID == tenantID && movement.StoreID == storeID && movement.SKUID == skuID {
			items = append(items, movement)
		}
	}
	sliced, total := paginateSlice(items, page, pageSize)
	return model.CatalogStockMovementPage{Items: sliced, Page: page, PageSize: pageSize, Total: total}, nil
}

// paginateCombos 测试辅助：对套餐切片进行分页。
func paginateCombos(items []model.CatalogComboDetail, query model.CatalogListQuery) model.CatalogComboPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogComboPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}
