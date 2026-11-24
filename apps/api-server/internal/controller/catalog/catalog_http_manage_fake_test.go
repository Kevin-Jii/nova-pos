package catalog

import (
	"context"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"
	catalogService "api-server/internal/service/catalog"

	"github.com/gogf/gf/v2/errors/gerror"
)


func (f *catalogHTTPRepository) ListStoreSKUOverrides(_ context.Context, tenantID, storeID string) ([]model.StoreSKUOverride, error) {
	items := make([]model.StoreSKUOverride, 0)
	for _, value := range f.storeSKUOverrides {
		if value.TenantID == tenantID && value.StoreID == storeID {
			items = append(items, value)
		}
	}
	return items, nil
}
func (f *catalogHTTPRepository) UpdateCategory(_ context.Context, value model.CatalogCategory) error {
	key := value.TenantID + value.ID
	if _, ok := f.categories[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.categories[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetCategoryStatus(_ context.Context, tenantID, categoryID string, status uint8) error {
	key := tenantID + categoryID
	value, ok := f.categories[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.categories[key] = value
	return nil
}
func (f *catalogHTTPRepository) ListCategories(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogCategoryPage, error) {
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
func (f *catalogHTTPRepository) UpdateProduct(_ context.Context, value model.CatalogProduct) error {
	key := value.TenantID + value.ID
	if _, ok := f.products[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.products[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetProductStatus(_ context.Context, tenantID, productID string, status uint8) error {
	key := tenantID + productID
	value, ok := f.products[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.products[key] = value
	return nil
}

func (f *catalogHTTPRepository) CountOrderItemsBySKUs(_ context.Context, tenantID string, skuIDs []string) (int, error) {
	total := 0
	for _, skuID := range skuIDs {
		total += f.orderItemSKUs[tenantID+skuID]
	}
	return total, nil
}
func (f *catalogHTTPRepository) DeleteProduct(_ context.Context, tenantID, productID string) error {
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
func (f *catalogHTTPRepository) ListProducts(_ context.Context, tenantID, storeID string, query model.CatalogListQuery) (model.CatalogProductPage, error) {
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
func (f *catalogHTTPRepository) GetProductDetail(_ context.Context, tenantID, storeID, productID string) (*model.CatalogProductDetail, error) {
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
func (f *catalogHTTPRepository) UpdateSKU(_ context.Context, value model.CatalogSKU) error {
	key := value.TenantID + value.ID
	if _, ok := f.skus[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.skus[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetSKUStatus(_ context.Context, tenantID, skuID string, status uint8) error {
	key := tenantID + skuID
	value, ok := f.skus[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.skus[key] = value
	return nil
}
func (f *catalogHTTPRepository) UpdateSpecGroup(_ context.Context, value model.CatalogSpecGroup) error {
	key := value.TenantID + value.ID
	if _, ok := f.specGroups[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.specGroups[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetSpecGroupStatus(_ context.Context, tenantID, groupID string, status uint8) error {
	key := tenantID + groupID
	value, ok := f.specGroups[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.specGroups[key] = value
	return nil
}
func (f *catalogHTTPRepository) ListSpecGroups(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogSpecGroupPage, error) {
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
func (f *catalogHTTPRepository) UpdateSpecValue(_ context.Context, value model.CatalogSpecValue) error {
	key := value.TenantID + value.ID
	if _, ok := f.specValues[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.specValues[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetSpecValueStatus(_ context.Context, tenantID, valueID string, status uint8) error {
	key := tenantID + valueID
	value, ok := f.specValues[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.specValues[key] = value
	return nil
}
func (f *catalogHTTPRepository) UpdateModifierGroup(_ context.Context, value model.CatalogModifierGroup) error {
	key := value.TenantID + value.ID
	if _, ok := f.modifierGroups[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.modifierGroups[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetModifierGroupStatus(_ context.Context, tenantID, groupID string, status uint8) error {
	key := tenantID + groupID
	value, ok := f.modifierGroups[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.modifierGroups[key] = value
	return nil
}
func (f *catalogHTTPRepository) ListModifierGroups(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogModifierGroupPage, error) {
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
func (f *catalogHTTPRepository) UpdateModifier(_ context.Context, value model.CatalogModifier) error {
	key := value.TenantID + value.ID
	if _, ok := f.modifiers[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.modifiers[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetModifierStatus(_ context.Context, tenantID, modifierID string, status uint8) error {
	key := tenantID + modifierID
	value, ok := f.modifiers[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.modifiers[key] = value
	return nil
}
func (f *catalogHTTPRepository) UpdateCombo(_ context.Context, value model.CatalogCombo) error {
	key := value.TenantID + value.ID
	if _, ok := f.combos[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.combos[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetComboStatus(_ context.Context, tenantID, comboID string, status uint8) error {
	key := tenantID + comboID
	value, ok := f.combos[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.combos[key] = value
	return nil
}
func (f *catalogHTTPRepository) ListCombos(_ context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogComboPage, error) {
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
func (f *catalogHTTPRepository) GetComboDetail(_ context.Context, tenantID, comboID string) (*model.CatalogComboDetail, error) {
	combo, ok := f.combos[tenantID+comboID]
	if !ok {
		return nil, nil
	}
	detail := &model.CatalogComboDetail{CatalogCombo: combo, Groups: []model.CatalogComboGroupDetail{}}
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
func (f *catalogHTTPRepository) UpdateComboGroup(_ context.Context, value model.CatalogComboGroup) error {
	key := value.TenantID + value.ID
	if _, ok := f.comboGroups[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.comboGroups[key] = value
	return nil
}
func (f *catalogHTTPRepository) UpdateComboOption(_ context.Context, value model.CatalogComboOption) error {
	key := value.TenantID + value.ID
	if _, ok := f.comboOptions[key]; !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	f.comboOptions[key] = value
	return nil
}
func (f *catalogHTTPRepository) SetComboOptionStatus(_ context.Context, tenantID, optionID string, status uint8) error {
	key := tenantID + optionID
	value, ok := f.comboOptions[key]
	if !ok {
		return gerror.NewCode(consts.CodeNotFound)
	}
	value.Status = status
	f.comboOptions[key] = value
	return nil
}
func (f *catalogHTTPRepository) ListComboOptionsByGroup(_ context.Context, tenantID, groupID string) ([]model.CatalogComboOption, error) {
	items := make([]model.CatalogComboOption, 0)
	for _, option := range f.comboOptions {
		if option.TenantID == tenantID && option.ComboGroupID == groupID {
			items = append(items, option)
		}
	}
	return items, nil
}
func (f *catalogHTTPRepository) ListComboOptionUsagesBySKU(_ context.Context, tenantID, skuID string) ([]catalogService.ComboOptionUsage, error) {
	items := make([]catalogService.ComboOptionUsage, 0)
	for _, option := range f.comboOptions {
		if option.TenantID != tenantID || option.SKUID != skuID {
			continue
		}
		group := f.comboGroups[tenantID+option.ComboGroupID]
		combo := f.combos[tenantID+group.ComboID]
		product := f.products[tenantID+combo.ProductID]
		items = append(items, catalogService.ComboOptionUsage{Option: option, Group: group, Combo: combo, Product: product})
	}
	return items, nil
}
func (f *catalogHTTPRepository) ListSKUIDsByProduct(_ context.Context, tenantID, productID string) ([]string, error) {
	ids := make([]string, 0)
	for _, sku := range f.skus {
		if sku.TenantID == tenantID && sku.ProductID == productID {
			ids = append(ids, sku.ID)
		}
	}
	return ids, nil
}
func (f *catalogHTTPRepository) ListProductIDsByCategory(_ context.Context, tenantID, categoryID string) ([]string, error) {
	ids := make([]string, 0)
	for _, product := range f.products {
		if product.TenantID == tenantID && product.CategoryID == categoryID {
			ids = append(ids, product.ID)
		}
	}
	return ids, nil
}
func (f *catalogHTTPRepository) GetComboByProductID(_ context.Context, tenantID, productID string) (*model.CatalogCombo, error) {
	for _, combo := range f.combos {
		if combo.TenantID == tenantID && combo.ProductID == productID {
			value := combo
			return &value, nil
		}
	}
	return nil, nil
}
func (f *catalogHTTPRepository) ListPublications(_ context.Context, tenantID, storeID string, page, pageSize int) (model.MenuPublicationPage, error) {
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
func (f *catalogHTTPRepository) GetPublicationByVersion(_ context.Context, tenantID, storeID string, version uint64) (*model.MenuPublication, error) {
	for _, publication := range f.publications {
		if publication.TenantID == tenantID && publication.StoreID == storeID && publication.Version == version {
			value := publication
			return &value, nil
		}
	}
	return nil, nil
}
func (f *catalogHTTPRepository) skuViews(tenantID, storeID, productID string) []model.CatalogSKUView {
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

func containsKeyword(keyword string, parts ...string) bool {
	needle := strings.ToLower(keyword)
	for _, part := range parts {
		if strings.Contains(strings.ToLower(part), needle) {
			return true
		}
	}
	return false
}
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
func paginateCategories(items []model.CatalogCategory, query model.CatalogListQuery) model.CatalogCategoryPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogCategoryPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}
func paginateProducts(items []model.CatalogProductListItem, query model.CatalogListQuery) model.CatalogProductPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogProductPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}
func paginateSpecGroups(items []model.CatalogSpecGroupDetail, query model.CatalogListQuery) model.CatalogSpecGroupPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogSpecGroupPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}
func paginateModifierGroups(items []model.CatalogModifierGroupDetail, query model.CatalogListQuery) model.CatalogModifierGroupPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogModifierGroupPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}
func paginateCombos(items []model.CatalogComboDetail, query model.CatalogListQuery) model.CatalogComboPage {
	sliced, total := paginateSlice(items, query.Page, query.PageSize)
	return model.CatalogComboPage{Items: sliced, Page: query.Page, PageSize: query.PageSize, Total: total}
}
