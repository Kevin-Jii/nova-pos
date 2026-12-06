package catalog

import (
	"context"
	"encoding/json"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	catalogStatusActive   uint8 = 1
	catalogStatusDisabled uint8 = 2
)

type UpdateCategoryInput struct {
	ParentID    string
	Code        string
	Name        string
	Description string
	SortOrder   int
}

type UpdateProductInput struct {
	CategoryID  string
	Code        string
	Name        string
	Description string
	ImageURL    string
	ProductType string
	UnitName    string
	UnitID      string
	SortOrder   int
}

type UpdateSKUInput struct {
	Code          string
	Name          string
	Barcode       string
	QuantityValue *float64
	UnitID        string
	PriceAmount   int64
	CostAmount    *int64
	IsDefault     bool
	SortOrder     int
}

type UpdateSpecGroupInput struct {
	Code          string
	Name          string
	SelectionMode string
	MinSelect     uint
	MaxSelect     uint
	SortOrder     int
}

type UpdateSpecValueInput struct {
	Code      string
	Name      string
	SortOrder int
}

type UpdateModifierGroupInput struct {
	Code        string
	Name        string
	MinSelect   uint
	MaxSelect   uint
	AllowRepeat bool
	SortOrder   int
}

type UpdateModifierInput struct {
	Code        string
	Name        string
	PriceAmount int64
	SortOrder   int
}

type UpdateComboInput struct {
	Code        string
	Name        string
	PriceAmount *int64
}

type UpdateComboGroupInput struct {
	Name      string
	MinSelect uint
	MaxSelect uint
	SortOrder int
}

type UpdateComboOptionInput struct {
	SKUID            string
	PriceDeltaAmount int64
	IsDefault        bool
	SortOrder        int
}

// requireManagement 确认目录管理仓储可用，否则返回内部错误。
func (s *Service) requireManagement() error {
	if s.management == nil {
		return fail(consts.CodeInternal, "商品管理存储库不可用")
	}
	return nil
}

// normalizeListQuery 规范化列表查询的关键字、分类和分页参数。
func normalizeListQuery(query model.CatalogListQuery) model.CatalogListQuery {
	query.Keyword = strings.TrimSpace(query.Keyword)
	query.CategoryID = strings.TrimSpace(query.CategoryID)
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PageSize < 1 {
		query.PageSize = 20
	}
	if query.PageSize > 100 {
		query.PageSize = 100
	}
	return query
}

// validCatalogStatus 判断状态是否为启用或停用。
func validCatalogStatus(status uint8) bool {
	return status == catalogStatusActive || status == catalogStatusDisabled
}

// ListCategories 校验读权限后分页列出商品分类。
func (s *Service) ListCategories(ctx context.Context, actor Actor, storeID string, query model.CatalogListQuery) (model.CatalogCategoryPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.CatalogCategoryPage{}, err
	}
	if err := s.requireManagement(); err != nil {
		return model.CatalogCategoryPage{}, err
	}
	page, err := s.management.ListCategories(ctx, actor.TenantID, normalizeListQuery(query))
	if err != nil {
		return model.CatalogCategoryPage{}, preserveCode(err, "查询商品分类列表")
	}
	if page.Items == nil {
		page.Items = []model.CatalogCategory{}
	}
	return page, nil
}

// UpdateCategory 校验写权限后更新分类名称、排序和上级，并防止形成循环。
func (s *Service) UpdateCategory(ctx context.Context, actor Actor, storeID, categoryID string, input UpdateCategoryInput) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	category, err := s.repository.GetCategory(ctx, actor.TenantID, categoryID)
	if err != nil {
		return nil, preserveCode(err, "获取商品分类")
	}
	if category == nil {
		return nil, fail(consts.CodeNotFound)
	}
	code, name := strings.TrimSpace(input.Code), strings.TrimSpace(input.Name)
	if code == "" || name == "" {
		return nil, fail(consts.CodeInvalidRequest, "分类编码和名称不能为空")
	}
	parentID := strings.TrimSpace(input.ParentID)
	if parentID == category.ID {
		return nil, fail(consts.CodeInvalidRequest, "分类不能将自己设为上级")
	}
	if err = s.ensureCategoryParentAcyclic(ctx, actor.TenantID, category.ID, parentID); err != nil {
		return nil, err
	}
	category.ParentID = parentID
	category.Code = code
	category.Name = name
	category.Description = input.Description
	category.SortOrder = input.SortOrder
	if err = s.management.UpdateCategory(ctx, *category); err != nil {
		return nil, preserveCode(err, "更新商品分类")
	}
	return category, nil
}

// ensureCategoryParentAcyclic 沿上级链路检查分类不会形成循环引用。
func (s *Service) ensureCategoryParentAcyclic(ctx context.Context, tenantID, categoryID, parentID string) error {
	seen := map[string]struct{}{categoryID: {}}
	current := parentID
	for current != "" {
		if _, ok := seen[current]; ok {
			return fail(consts.CodeInvalidRequest, "分类上下级不能形成循环")
		}
		seen[current] = struct{}{}
		parent, err := s.repository.GetCategory(ctx, tenantID, current)
		if err != nil {
			return preserveCode(err, "校验分类上级")
		}
		if parent == nil {
			return fail(consts.CodeInvalidRequest, "上级分类不存在")
		}
		current = parent.ParentID
	}
	return nil
}

// SetCategoryStatus 校验写权限后将分类设置为启用或停用。
func (s *Service) SetCategoryStatus(ctx context.Context, actor Actor, storeID, categoryID string, status uint8) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "分类状态无效")
	}
	category, err := s.repository.GetCategory(ctx, actor.TenantID, categoryID)
	if err != nil {
		return nil, preserveCode(err, "获取商品分类")
	}
	if category == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if status == catalogStatusDisabled {
		productIDs, err := s.management.ListProductIDsByCategory(ctx, actor.TenantID, categoryID)
		if err != nil {
			return nil, preserveCode(err, "检查分类下的商品")
		}
		if err = s.ensureProductsNotRequiredByCombos(ctx, actor.TenantID, productIDs, "停用该分类会使套餐选项不足，请先调整套餐后再停用"); err != nil {
			return nil, err
		}
	}
	if err = s.management.SetCategoryStatus(ctx, actor.TenantID, categoryID, status); err != nil {
		return nil, preserveCode(err, "更新商品分类状态")
	}
	category.Status = status
	return category, nil
}

// DeleteCategory 校验写权限后删除分类；存在子分类或分类下还有商品时拒绝删除。
func (s *Service) DeleteCategory(ctx context.Context, actor Actor, storeID, categoryID string) error {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return err
	}
	if err := s.requireManagement(); err != nil {
		return err
	}
	category, err := s.repository.GetCategory(ctx, actor.TenantID, categoryID)
	if err != nil {
		return preserveCode(err, "获取商品分类")
	}
	if category == nil {
		return fail(consts.CodeNotFound)
	}
	for pageNo := 1; ; pageNo++ {
		page, err := s.management.ListCategories(ctx, actor.TenantID, model.CatalogListQuery{Page: pageNo, PageSize: 100})
		if err != nil {
			return preserveCode(err, "检查子分类")
		}
		for _, item := range page.Items {
			if item.ParentID == categoryID {
				return fail(consts.CodeConflict, "该分类下还有子分类，不能删除")
			}
		}
		if len(page.Items) == 0 || pageNo*100 >= page.Total {
			break
		}
	}
	productIDs, err := s.management.ListProductIDsByCategory(ctx, actor.TenantID, categoryID)
	if err != nil {
		return preserveCode(err, "检查分类下的商品")
	}
	if len(productIDs) > 0 {
		return fail(consts.CodeConflict, "该分类下还有商品，不能删除，请先将商品移到其他分类或删除商品")
	}
	if err = s.management.DeleteCategory(ctx, actor.TenantID, categoryID); err != nil {
		return preserveCode(err, "删除商品分类")
	}
	return nil
}

// ListProducts 校验读权限后按关键字和分类分页列出商品。
func (s *Service) ListProducts(ctx context.Context, actor Actor, storeID string, query model.CatalogListQuery) (model.CatalogProductPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.CatalogProductPage{}, err
	}
	if err := s.requireManagement(); err != nil {
		return model.CatalogProductPage{}, err
	}
	page, err := s.management.ListProducts(ctx, actor.TenantID, storeID, normalizeListQuery(query))
	if err != nil {
		return model.CatalogProductPage{}, preserveCode(err, "查询商品列表")
	}
	if page.Items == nil {
		page.Items = []model.CatalogProductListItem{}
	}
	for i := range page.Items {
		if page.Items[i].SKUs == nil {
			page.Items[i].SKUs = []model.CatalogSKUView{}
		}
	}
	return page, nil
}

// GetProductDetail 校验读权限后查询商品的完整管理详情。
func (s *Service) GetProductDetail(ctx context.Context, actor Actor, storeID, productID string) (*model.CatalogProductDetail, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	detail, err := s.management.GetProductDetail(ctx, actor.TenantID, storeID, productID)
	if err != nil {
		return nil, preserveCode(err, "获取商品详情")
	}
	if detail == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if detail.SKUs == nil {
		detail.SKUs = []model.CatalogSKUView{}
	}
	if detail.SpecGroups == nil {
		detail.SpecGroups = []model.CatalogProductSpecGroupDetail{}
	}
	if detail.ModifierGroups == nil {
		detail.ModifierGroups = []model.CatalogProductModifierGroupDetail{}
	}
	return detail, nil
}

// UpdateProduct 校验写权限后更新商品名称、分类和基础信息。
func (s *Service) UpdateProduct(ctx context.Context, actor Actor, storeID, productID string, input UpdateProductInput) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	product, err := s.repository.GetProduct(ctx, actor.TenantID, productID)
	if err != nil {
		return nil, preserveCode(err, "获取商品")
	}
	if product == nil {
		return nil, fail(consts.CodeNotFound)
	}
	productType := strings.TrimSpace(input.ProductType)
	if productType == "" {
		productType = product.ProductType
	}
	if strings.TrimSpace(input.CategoryID) == "" || strings.TrimSpace(input.Name) == "" || (productType != "standard" && productType != "combo") {
		return nil, fail(consts.CodeInvalidRequest, "商品无效")
	}
	if product.ProductType == "combo" && productType == "standard" {
		combo, err := s.management.GetComboByProductID(ctx, actor.TenantID, product.ID)
		if err != nil {
			return nil, preserveCode(err, "检查商品套餐")
		}
		if combo != nil {
			return nil, fail(consts.CodeConflict, "已关联套餐的商品不能改为普通商品")
		}
	}
	unitID, unitName, err := s.resolveUnit(ctx, actor.TenantID, input.UnitID, input.UnitName)
	if err != nil {
		return nil, err
	}
	product.CategoryID = strings.TrimSpace(input.CategoryID)
	if code := strings.TrimSpace(input.Code); code != "" {
		// 编码由服务端生成，前端不再维护；仅当调用方显式传入时才更新。
		product.Code = code
	}
	product.Name = strings.TrimSpace(input.Name)
	product.Description = input.Description
	product.ImageURL = input.ImageURL
	product.ProductType = productType
	product.UnitName = unitName
	product.UnitID = unitID
	product.SortOrder = input.SortOrder
	if err = s.management.UpdateProduct(ctx, *product); err != nil {
		return nil, preserveCode(err, "更新商品")
	}
	return product, nil
}

// SetProductStatus 校验写权限后将商品设置为启用或停用。
func (s *Service) SetProductStatus(ctx context.Context, actor Actor, storeID, productID string, status uint8) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "商品状态无效")
	}
	product, err := s.repository.GetProduct(ctx, actor.TenantID, productID)
	if err != nil {
		return nil, preserveCode(err, "获取商品")
	}
	if product == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if status == catalogStatusDisabled {
		if err = s.ensureProductsNotRequiredByCombos(ctx, actor.TenantID, []string{product.ID}, "停用该商品会使套餐选项不足，请先调整套餐后再停用"); err != nil {
			return nil, err
		}
	}
	if err = s.management.SetProductStatus(ctx, actor.TenantID, productID, status); err != nil {
		return nil, preserveCode(err, "更新商品状态")
	}
	product.Status = status
	return product, nil
}

// DeleteProduct 校验写权限后删除商品；若仍被套餐引用则拒绝。
func (s *Service) DeleteProduct(ctx context.Context, actor Actor, storeID, productID string) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	product, err := s.repository.GetProduct(ctx, actor.TenantID, productID)
	if err != nil {
		return nil, preserveCode(err, "获取商品")
	}
	if product == nil {
		return nil, fail(consts.CodeNotFound)
	}
	skuIDs, err := s.management.ListSKUIDsByProduct(ctx, actor.TenantID, productID)
	if err != nil {
		return nil, preserveCode(err, "检查商品 SKU")
	}
	orderCount, err := s.management.CountOrderItemsBySKUs(ctx, actor.TenantID, skuIDs)
	if err != nil {
		return nil, preserveCode(err, "检查订单引用")
	}
	if orderCount > 0 {
		return nil, fail(consts.CodeConflict, "该商品已被订单引用，无法删除。如需下架，请改为停用。")
	}
	for _, skuID := range skuIDs {
		usages, err := s.management.ListComboOptionUsagesBySKU(ctx, actor.TenantID, skuID)
		if err != nil {
			return nil, preserveCode(err, "检查套餐选项引用")
		}
		for _, usage := range usages {
			if usage.Product.ID != productID {
				return nil, fail(consts.CodeConflict, "该商品的规格已被其他套餐引用，无法删除。请先从套餐中移除相关选项，或改为停用商品。")
			}
		}
		if s.comboItems != nil {
			items, err := s.comboItems.ListComboItemsBySKU(ctx, actor.TenantID, skuID)
			if err != nil {
				return nil, preserveCode(err, "检查套餐组成引用")
			}
			for _, item := range items {
				combo, err := s.catalogCombos.GetCombo(ctx, actor.TenantID, item.ComboID)
				if err != nil {
					return nil, preserveCode(err, "检查套餐组成引用")
				}
				if combo != nil && combo.ProductID != productID {
					return nil, fail(consts.CodeConflict, "该商品已被套餐打包引用，无法删除。请先从套餐中移除该商品，或改为停用商品。")
				}
			}
		}
	}
	if err = s.management.DeleteProduct(ctx, actor.TenantID, productID); err != nil {
		return nil, preserveCode(err, "删除商品")
	}
	return product, nil
}

// UpdateSKU 校验写权限后更新 SKU 的名称、价格等信息。
func (s *Service) UpdateSKU(ctx context.Context, actor Actor, storeID, skuID string, input UpdateSKUInput) (*model.CatalogSKU, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if input.PriceAmount < 0 || (input.CostAmount != nil && *input.CostAmount < 0) {
		return nil, fail(consts.CodeInvalidRequest, "SKU 无效")
	}
	quantity, err := normalizeQuantityValue(input.QuantityValue)
	if err != nil {
		return nil, err
	}
	// 编码、条码、名称不由用户维护：编码留空时保留原值；条码留空时保留原值，原值也没有时自动生成；
	// 名称留空时按「数量 + SKU 单位」重新拼出。用户只需维护数量、单位、售价和成本价。
	if code := strings.TrimSpace(input.Code); code != "" {
		sku.Code = code
	}
	if barcode := strings.TrimSpace(input.Barcode); barcode != "" {
		sku.Barcode = barcode
	} else if sku.Barcode == "" {
		generated, gerr := randomSKUBarcode()
		if gerr != nil {
			return nil, preserveCode(gerr, "生成 SKU 条码")
		}
		sku.Barcode = generated
	}
	// SKU 单位：传了 UnitID 时切换到该单位；未传时沿用 SKU 已有单位，为空再继承商品单位。
	if strings.TrimSpace(input.UnitID) != "" {
		unitID, unitName, uerr := s.resolveUnit(ctx, actor.TenantID, input.UnitID, "")
		if uerr != nil {
			return nil, uerr
		}
		sku.UnitID, sku.UnitName = unitID, unitName
	} else if sku.UnitName == "" {
		if product, perr := s.repository.GetProduct(ctx, actor.TenantID, sku.ProductID); perr == nil && product != nil {
			sku.UnitID, sku.UnitName = product.UnitID, product.UnitName
		}
	}
	if name := strings.TrimSpace(input.Name); name != "" {
		sku.Name = name
	} else {
		sku.Name = deriveSKUName(quantity, sku.UnitName)
	}
	sku.QuantityValue = quantity
	sku.PriceAmount = input.PriceAmount
	sku.CostAmount = input.CostAmount
	sku.IsDefault = input.IsDefault
	sku.SortOrder = input.SortOrder
	if err = s.management.UpdateSKU(ctx, *sku); err != nil {
		return nil, preserveCode(err, "更新商品 SKU")
	}
	return sku, nil
}

// SetSKUStatus 校验写权限后将 SKU 设置为启用或停用；被套餐引用时拒绝停用。
func (s *Service) SetSKUStatus(ctx context.Context, actor Actor, storeID, skuID string, status uint8) (*model.CatalogSKU, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "SKU 状态无效")
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if status == catalogStatusDisabled {
		if err = s.ensureSKUsNotRequiredByCombos(ctx, actor.TenantID, []string{sku.ID}, "停用该 SKU 会使套餐选项不足，请先调整套餐后再停用"); err != nil {
			return nil, err
		}
	}
	if err = s.management.SetSKUStatus(ctx, actor.TenantID, skuID, status); err != nil {
		return nil, preserveCode(err, "更新商品 SKU 状态")
	}
	sku.Status = status
	return sku, nil
}

// ListSpecGroups 校验读权限后分页列出规格组。
func (s *Service) ListSpecGroups(ctx context.Context, actor Actor, storeID string, query model.CatalogListQuery) (model.CatalogSpecGroupPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.CatalogSpecGroupPage{}, err
	}
	if err := s.requireManagement(); err != nil {
		return model.CatalogSpecGroupPage{}, err
	}
	page, err := s.management.ListSpecGroups(ctx, actor.TenantID, normalizeListQuery(query))
	if err != nil {
		return model.CatalogSpecGroupPage{}, preserveCode(err, "查询规格组列表")
	}
	if page.Items == nil {
		page.Items = []model.CatalogSpecGroupDetail{}
	}
	return page, nil
}

// UpdateSpecGroup 校验写权限后更新规格组名称和选择方式。
func (s *Service) UpdateSpecGroup(ctx context.Context, actor Actor, storeID, groupID string, input UpdateSpecGroupInput) (*model.CatalogSpecGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	group, err := s.catalogDetails.GetSpecGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "获取规格组")
	}
	if group == nil {
		return nil, fail(consts.CodeNotFound)
	}
	mode := strings.TrimSpace(input.SelectionMode)
	if mode == "" {
		mode = group.SelectionMode
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || (mode != "single" && mode != "multiple") {
		return nil, fail(consts.CodeInvalidRequest, "规格组无效")
	}
	group.Code = strings.TrimSpace(input.Code)
	group.Name = strings.TrimSpace(input.Name)
	group.SelectionMode = mode
	group.MinSelect = input.MinSelect
	group.MaxSelect = input.MaxSelect
	group.SortOrder = input.SortOrder
	if err = s.management.UpdateSpecGroup(ctx, *group); err != nil {
		return nil, preserveCode(err, "更新规格组")
	}
	return group, nil
}

// SetSpecGroupStatus 校验写权限后将规格组设置为启用或停用。
func (s *Service) SetSpecGroupStatus(ctx context.Context, actor Actor, storeID, groupID string, status uint8) (*model.CatalogSpecGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "规格组状态无效")
	}
	group, err := s.catalogDetails.GetSpecGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "获取规格组")
	}
	if group == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.management.SetSpecGroupStatus(ctx, actor.TenantID, groupID, status); err != nil {
		return nil, preserveCode(err, "更新规格组状态")
	}
	group.Status = status
	return group, nil
}

// UpdateSpecValue 校验写权限后更新规格值名称和排序。
func (s *Service) UpdateSpecValue(ctx context.Context, actor Actor, storeID, valueID string, input UpdateSpecValueInput) (*model.CatalogSpecValue, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	value, err := s.catalogDetails.GetSpecValue(ctx, actor.TenantID, valueID)
	if err != nil {
		return nil, preserveCode(err, "获取规格值")
	}
	if value == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, fail(consts.CodeInvalidRequest, "规格值无效")
	}
	value.Code = strings.TrimSpace(input.Code)
	value.Name = strings.TrimSpace(input.Name)
	value.SortOrder = input.SortOrder
	if err = s.management.UpdateSpecValue(ctx, *value); err != nil {
		return nil, preserveCode(err, "更新规格值")
	}
	return value, nil
}

// SetSpecValueStatus 校验写权限后将规格值设置为启用或停用。
func (s *Service) SetSpecValueStatus(ctx context.Context, actor Actor, storeID, valueID string, status uint8) (*model.CatalogSpecValue, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "规格值状态无效")
	}
	value, err := s.catalogDetails.GetSpecValue(ctx, actor.TenantID, valueID)
	if err != nil {
		return nil, preserveCode(err, "获取规格值")
	}
	if value == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.management.SetSpecValueStatus(ctx, actor.TenantID, valueID, status); err != nil {
		return nil, preserveCode(err, "更新规格值状态")
	}
	value.Status = status
	return value, nil
}

// ListModifierGroups 校验读权限后分页列出加料分组。
func (s *Service) ListModifierGroups(ctx context.Context, actor Actor, storeID string, query model.CatalogListQuery) (model.CatalogModifierGroupPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.CatalogModifierGroupPage{}, err
	}
	if err := s.requireManagement(); err != nil {
		return model.CatalogModifierGroupPage{}, err
	}
	page, err := s.management.ListModifierGroups(ctx, actor.TenantID, normalizeListQuery(query))
	if err != nil {
		return model.CatalogModifierGroupPage{}, preserveCode(err, "查询加料组列表")
	}
	if page.Items == nil {
		page.Items = []model.CatalogModifierGroupDetail{}
	}
	return page, nil
}

// UpdateModifierGroup 校验写权限后更新加料分组名称和选择规则。
func (s *Service) UpdateModifierGroup(ctx context.Context, actor Actor, storeID, groupID string, input UpdateModifierGroupInput) (*model.CatalogModifierGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	group, err := s.catalogDetails.GetModifierGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "获取加料组")
	}
	if group == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, fail(consts.CodeInvalidRequest, "加料组无效")
	}
	group.Code = strings.TrimSpace(input.Code)
	group.Name = strings.TrimSpace(input.Name)
	group.MinSelect = input.MinSelect
	group.MaxSelect = input.MaxSelect
	group.AllowRepeat = input.AllowRepeat
	group.SortOrder = input.SortOrder
	if err = s.management.UpdateModifierGroup(ctx, *group); err != nil {
		return nil, preserveCode(err, "更新加料组")
	}
	return group, nil
}

// SetModifierGroupStatus 校验写权限后将加料分组设置为启用或停用。
func (s *Service) SetModifierGroupStatus(ctx context.Context, actor Actor, storeID, groupID string, status uint8) (*model.CatalogModifierGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "加料组状态无效")
	}
	group, err := s.catalogDetails.GetModifierGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "获取加料组")
	}
	if group == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.management.SetModifierGroupStatus(ctx, actor.TenantID, groupID, status); err != nil {
		return nil, preserveCode(err, "更新加料组状态")
	}
	group.Status = status
	return group, nil
}

// UpdateModifier 校验写权限后更新加料项名称和加价。
func (s *Service) UpdateModifier(ctx context.Context, actor Actor, storeID, modifierID string, input UpdateModifierInput) (*model.CatalogModifier, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	modifier, err := s.catalogDetails.GetModifier(ctx, actor.TenantID, modifierID)
	if err != nil {
		return nil, preserveCode(err, "获取加料项")
	}
	if modifier == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || input.PriceAmount < 0 {
		return nil, fail(consts.CodeInvalidRequest, "加料项无效")
	}
	modifier.Code = strings.TrimSpace(input.Code)
	modifier.Name = strings.TrimSpace(input.Name)
	modifier.PriceAmount = input.PriceAmount
	modifier.SortOrder = input.SortOrder
	if err = s.management.UpdateModifier(ctx, *modifier); err != nil {
		return nil, preserveCode(err, "更新加料项")
	}
	return modifier, nil
}

// SetModifierStatus 校验写权限后将加料项设置为启用或停用。
func (s *Service) SetModifierStatus(ctx context.Context, actor Actor, storeID, modifierID string, status uint8) (*model.CatalogModifier, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "加料项状态无效")
	}
	modifier, err := s.catalogDetails.GetModifier(ctx, actor.TenantID, modifierID)
	if err != nil {
		return nil, preserveCode(err, "获取加料项")
	}
	if modifier == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.management.SetModifierStatus(ctx, actor.TenantID, modifierID, status); err != nil {
		return nil, preserveCode(err, "更新加料项状态")
	}
	modifier.Status = status
	return modifier, nil
}

// ListCombos 校验读权限后分页列出套餐。
func (s *Service) ListCombos(ctx context.Context, actor Actor, storeID string, query model.CatalogListQuery) (model.CatalogComboPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.CatalogComboPage{}, err
	}
	if err := s.requireManagement(); err != nil {
		return model.CatalogComboPage{}, err
	}
	page, err := s.management.ListCombos(ctx, actor.TenantID, normalizeListQuery(query))
	if err != nil {
		return model.CatalogComboPage{}, preserveCode(err, "查询套餐列表")
	}
	if page.Items == nil {
		page.Items = []model.CatalogComboDetail{}
	}
	for i := range page.Items {
		if page.Items[i].Items == nil {
			page.Items[i].Items = []model.CatalogComboItemDetail{}
		}
		if page.Items[i].Groups == nil {
			page.Items[i].Groups = []model.CatalogComboGroupDetail{}
		}
	}
	return page, nil
}

// GetComboDetail 校验读权限后查询套餐的完整管理详情。
func (s *Service) GetComboDetail(ctx context.Context, actor Actor, storeID, comboID string) (*model.CatalogComboDetail, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	detail, err := s.management.GetComboDetail(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "获取套餐详情")
	}
	if detail == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if detail.Items == nil {
		detail.Items = []model.CatalogComboItemDetail{}
	}
	if detail.Groups == nil {
		detail.Groups = []model.CatalogComboGroupDetail{}
	}
	return detail, nil
}

// UpdateCombo 校验写权限后更新套餐基础信息。
func (s *Service) UpdateCombo(ctx context.Context, actor Actor, storeID, comboID string, input UpdateComboInput) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	combo, err := s.catalogCombos.GetCombo(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐")
	}
	if combo == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || (input.PriceAmount != nil && *input.PriceAmount < 0) {
		return nil, fail(consts.CodeInvalidRequest, "套餐无效")
	}
	combo.Code = strings.TrimSpace(input.Code)
	combo.Name = strings.TrimSpace(input.Name)
	if input.PriceAmount != nil {
		combo.PriceAmount = *input.PriceAmount
	}
	if err = s.management.UpdateCombo(ctx, *combo); err != nil {
		return nil, preserveCode(err, "更新商品套餐")
	}
	if input.PriceAmount != nil {
		if err = s.syncComboPriceAnchor(ctx, actor.TenantID, combo); err != nil {
			return nil, err
		}
	}
	return combo, nil
}

// SetComboStatus 校验写权限后将套餐设置为启用或停用。
func (s *Service) SetComboStatus(ctx context.Context, actor Actor, storeID, comboID string, status uint8) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "套餐状态无效")
	}
	combo, err := s.catalogCombos.GetCombo(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐")
	}
	if combo == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if status == catalogStatusDisabled {
		product, err := s.repository.GetProduct(ctx, actor.TenantID, combo.ProductID)
		if err != nil {
			return nil, preserveCode(err, "检查套餐商品")
		}
		if product != nil && product.Status == catalogStatusActive && product.ProductType == "combo" {
			return nil, fail(consts.CodeConflict, "启用中的套餐商品必须保留一个启用套餐，请先停用商品或调整套餐")
		}
	}
	if err = s.management.SetComboStatus(ctx, actor.TenantID, comboID, status); err != nil {
		return nil, preserveCode(err, "更新商品套餐状态")
	}
	combo.Status = status
	return combo, nil
}

// UpdateComboGroup 校验写权限后更新套餐分组名称和选择规则。
func (s *Service) UpdateComboGroup(ctx context.Context, actor Actor, storeID, groupID string, input UpdateComboGroupInput) (*model.CatalogComboGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	group, err := s.catalogCombos.GetComboGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "获取套餐选项组")
	}
	if group == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if strings.TrimSpace(input.Name) == "" || input.MaxSelect < input.MinSelect {
		return nil, fail(consts.CodeInvalidRequest, "套餐选项组无效")
	}
	group.Name = strings.TrimSpace(input.Name)
	group.MinSelect = input.MinSelect
	group.MaxSelect = input.MaxSelect
	group.SortOrder = input.SortOrder
	if err = s.management.UpdateComboGroup(ctx, *group); err != nil {
		return nil, preserveCode(err, "更新套餐选项组")
	}
	return group, nil
}

// UpdateComboOption 校验写权限后更新套餐选项的加价和默认标记。
func (s *Service) UpdateComboOption(ctx context.Context, actor Actor, storeID, optionID string, input UpdateComboOptionInput) (*model.CatalogComboOption, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	option, err := s.catalogCombos.GetComboOption(ctx, actor.TenantID, optionID)
	if err != nil {
		return nil, preserveCode(err, "获取套餐选项")
	}
	if option == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if strings.TrimSpace(input.SKUID) == "" {
		return nil, fail(consts.CodeInvalidRequest, "套餐选项无效")
	}
	option.SKUID = strings.TrimSpace(input.SKUID)
	option.PriceDeltaAmount = input.PriceDeltaAmount
	option.IsDefault = input.IsDefault
	option.SortOrder = input.SortOrder
	if err = s.management.UpdateComboOption(ctx, *option); err != nil {
		return nil, preserveCode(err, "更新套餐选项")
	}
	return option, nil
}

// SetComboOptionStatus 校验写权限后启用或停用套餐选项，并保证分组规则仍然成立。
func (s *Service) SetComboOptionStatus(ctx context.Context, actor Actor, storeID, optionID string, status uint8) (*model.CatalogComboOption, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "套餐选项状态无效")
	}
	option, err := s.catalogCombos.GetComboOption(ctx, actor.TenantID, optionID)
	if err != nil {
		return nil, preserveCode(err, "获取套餐选项")
	}
	if option == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if status == catalogStatusDisabled {
		if err = s.ensureComboGroupValidAfterOptionChange(ctx, actor.TenantID, option, false); err != nil {
			return nil, err
		}
	}
	if err = s.management.SetComboOptionStatus(ctx, actor.TenantID, optionID, status); err != nil {
		return nil, preserveCode(err, "更新套餐选项状态")
	}
	option.Status = status
	return option, nil
}

// SetStoreSKUAvailability 校验写权限后设置门店指定 SKU 的可售状态覆盖。
func (s *Service) SetStoreSKUAvailability(ctx context.Context, actor Actor, storeID, skuID string, available bool) (*model.StoreSKUOverride, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.storeSKUOverrides == nil {
		return nil, fail(consts.CodeInternal, "门店 SKU 覆盖配置存储库不可用")
	}
	if strings.TrimSpace(skuID) == "" {
		return nil, fail(consts.CodeInvalidRequest, "SKU 不能为空")
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return nil, fail(consts.CodeNotFound, "SKU 不存在")
	}
	existing, err := s.storeSKUOverrides.GetStoreSKUOverride(ctx, actor.TenantID, storeID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取门店 SKU 覆盖配置")
	}
	override := model.StoreSKUOverride{TenantID: actor.TenantID, StoreID: storeID, SKUID: skuID, IsAvailable: &available}
	if existing != nil {
		override.PriceAmount = existing.PriceAmount
	}
	if err = s.storeSKUOverrides.PutStoreSKUOverride(ctx, override); err != nil {
		return nil, preserveCode(err, "保存门店沽清状态")
	}
	return &override, nil
}

// ListMenuPublications 校验读权限后分页列出已发布的菜单版本。
func (s *Service) ListMenuPublications(ctx context.Context, actor Actor, storeID string, page, pageSize int) (model.MenuPublicationPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.MenuPublicationPage{}, err
	}
	if err := s.requireManagement(); err != nil {
		return model.MenuPublicationPage{}, err
	}
	page, pageSize = normalizePage(page, pageSize)
	result, err := s.management.ListPublications(ctx, actor.TenantID, storeID, page, pageSize)
	if err != nil {
		return model.MenuPublicationPage{}, preserveCode(err, "查询菜单发布记录")
	}
	if result.Items == nil {
		result.Items = []model.MenuPublicationSummary{}
	}
	return result, nil
}

// GetPublishedMenuVersion 校验读权限后查询指定版本的已发布菜单，并套用门店实时可售覆盖。
func (s *Service) GetPublishedMenuVersion(ctx context.Context, actor Actor, storeID string, version uint64) (*model.MenuPublication, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireManagement(); err != nil {
		return nil, err
	}
	if version < 1 {
		return nil, fail(consts.CodeInvalidRequest, "菜单版本无效")
	}
	result, err := s.management.GetPublicationByVersion(ctx, actor.TenantID, storeID, version)
	if err != nil {
		return nil, preserveCode(err, "获取历史发布菜单")
	}
	if result == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return result, nil
}

// normalizePage 把页码和每页条数规范到合法范围。
func normalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

// ensureProductsNotRequiredByCombos 确认待删除或停用的商品及其 SKU 没有被套餐选项必需引用。
func (s *Service) ensureProductsNotRequiredByCombos(ctx context.Context, tenantID string, productIDs []string, message string) error {
	var skuIDs []string
	for _, productID := range productIDs {
		ids, err := s.management.ListSKUIDsByProduct(ctx, tenantID, productID)
		if err != nil {
			return preserveCode(err, "检查商品 SKU")
		}
		skuIDs = append(skuIDs, ids...)
	}
	return s.ensureSKUsNotRequiredByCombos(ctx, tenantID, skuIDs, message)
}

// ensureSKUsNotRequiredByCombos 确认指定 SKU 不是套餐分组中不可缺少的选项。
func (s *Service) ensureSKUsNotRequiredByCombos(ctx context.Context, tenantID string, skuIDs []string, message string) error {
	disabled := make(map[string]struct{}, len(skuIDs))
	for _, id := range skuIDs {
		disabled[id] = struct{}{}
	}
	for _, skuID := range skuIDs {
		usages, err := s.management.ListComboOptionUsagesBySKU(ctx, tenantID, skuID)
		if err != nil {
			return preserveCode(err, "检查套餐选项引用")
		}
		for _, usage := range usages {
			if usage.Combo.Status != catalogStatusActive || usage.Product.Status != catalogStatusActive || usage.Product.ProductType != "combo" || usage.Option.Status != catalogStatusActive {
				continue
			}
			options, err := s.management.ListComboOptionsByGroup(ctx, tenantID, usage.Group.ID)
			if err != nil {
				return preserveCode(err, "检查套餐选项组")
			}
			if err = validateComboGroupAfterDisabling(usage.Group, options, disabled); err != nil {
				if message != "" {
					return fail(consts.CodeConflict, message)
				}
				return err
			}
		}
	}
	return nil
}

// ensureComboGroupValidAfterOptionChange 在套餐选项变更后重新校验分组的可选数量和默认项规则。
func (s *Service) ensureComboGroupValidAfterOptionChange(ctx context.Context, tenantID string, option *model.CatalogComboOption, remainingEnabled bool) error {
	if s.catalogCombos == nil {
		return fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	group, err := s.catalogCombos.GetComboGroup(ctx, tenantID, option.ComboGroupID)
	if err != nil {
		return preserveCode(err, "获取套餐选项组")
	}
	if group == nil {
		return fail(consts.CodeNotFound)
	}
	options, err := s.management.ListComboOptionsByGroup(ctx, tenantID, group.ID)
	if err != nil {
		return preserveCode(err, "检查套餐选项组")
	}
	disabled := map[string]struct{}{}
	if !remainingEnabled {
		disabled[option.SKUID] = struct{}{}
		disabled[option.ID] = struct{}{}
	}
	return validateComboGroupAfterDisabling(*group, options, disabled)
}

// validateComboGroupAfterDisabling 在部分选项停用后检查分组是否仍满足最少选择和默认项要求。
func validateComboGroupAfterDisabling(group model.CatalogComboGroup, options []model.CatalogComboOption, disabled map[string]struct{}) error {
	enabled, defaults := uint(0), uint(0)
	for _, option := range options {
		if option.Status != catalogStatusActive {
			continue
		}
		if _, ok := disabled[option.ID]; ok {
			continue
		}
		if _, ok := disabled[option.SKUID]; ok {
			continue
		}
		enabled++
		if option.IsDefault {
			defaults++
		}
	}
	if enabled < group.MinSelect {
		return failf(consts.CodeConflict, "套餐组 %s 的启用选项数量少于最少可选数", group.Name)
	}
	if defaults < group.MinSelect || defaults > group.MaxSelect {
		return failf(consts.CodeConflict, "套餐组 %s 的默认选项数量超出可选范围", group.Name)
	}
	return nil
}

// applyLiveAvailability 把门店 SKU 可售覆盖与实时库存应用到已发布菜单快照。
// 快照本身不可变，这里只调整本次响应中的可售状态与库存数量，订单仍按快照校验。
func (s *Service) applyLiveAvailability(ctx context.Context, tenantID, storeID string, publication *model.MenuPublication) error {
	if publication == nil || len(publication.Snapshot) == 0 {
		return nil
	}
	availability := make(map[string]*bool)
	if s.storeSKUOverrides != nil {
		overrides, err := s.storeSKUOverrides.ListStoreSKUOverrides(ctx, tenantID, storeID)
		if err != nil {
			return preserveCode(err, "加载门店沽清状态")
		}
		for _, override := range overrides {
			if override.IsAvailable != nil {
				value := *override.IsAvailable
				availability[override.SKUID] = &value
			}
		}
	}
	var stocks []model.CatalogSKUStock
	if s.stocks != nil {
		var err error
		stocks, err = s.stocks.ListSKUStocksByStore(ctx, tenantID, storeID)
		if err != nil {
			return preserveCode(err, "加载门店库存")
		}
	}
	if len(availability) == 0 && len(stocks) == 0 {
		return nil
	}
	var snapshot model.MenuSnapshot
	if err := json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return gerror.WrapCode(consts.CodeInternal, err, "解析已发布菜单快照")
	}
	changed := false
	if len(availability) > 0 {
		changed = applyAvailabilityToSnapshot(&snapshot, availability) || changed
	}
	if len(stocks) > 0 {
		changed = applyStocksToSnapshot(&snapshot, stocks) || changed
	}
	if !changed {
		return nil
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return gerror.WrapCode(consts.CodeInternal, err, "编码已发布菜单快照")
	}
	publication.Snapshot = encoded
	return nil
}

// applyStocksToSnapshot 把实时库存写入快照：跟踪库存且数量为 0 的 SKU 不可售；
// 套餐任一组成项不可售时，承载套餐价的 SKU 同步不可售。有变更时返回 true。
func applyStocksToSnapshot(snapshot *model.MenuSnapshot, stocks []model.CatalogSKUStock) bool {
	bySKU := make(map[string]model.CatalogSKUStock, len(stocks))
	for _, stock := range stocks {
		bySKU[stock.SKUID] = stock
	}
	soldOut := func(skuID string) bool {
		stock, ok := bySKU[skuID]
		return ok && stock.TrackStock && stock.StockQty <= 0
	}
	changed := false
	for ci := range snapshot.Categories {
		for pi := range snapshot.Categories[ci].Products {
			product := &snapshot.Categories[ci].Products[pi]
			for si := range product.SKUs {
				sku := &product.SKUs[si]
				if stock, ok := bySKU[sku.ID]; ok {
					qty := stock.StockQty
					if sku.TrackStock != stock.TrackStock || sku.StockQty == nil || *sku.StockQty != qty {
						sku.TrackStock = stock.TrackStock
						sku.StockQty = &qty
						changed = true
					}
					if stock.TrackStock && stock.StockQty <= 0 && sku.Available {
						sku.Available = false
						changed = true
					}
				}
			}
			if product.Combo == nil {
				continue
			}
			comboBlocked := false
			for ii := range product.Combo.Items {
				item := &product.Combo.Items[ii]
				if soldOut(item.SKUID) && item.Available {
					item.Available = false
					changed = true
				}
				if !item.Available {
					comboBlocked = true
				}
			}
			if comboBlocked {
				for si := range product.SKUs {
					if product.SKUs[si].Available {
						product.SKUs[si].Available = false
						changed = true
					}
				}
			}
		}
	}
	return changed
}

// applyAvailabilityToSnapshot 按覆盖表更新快照中 SKU 的可售状态，有变更时返回 true。
func applyAvailabilityToSnapshot(snapshot *model.MenuSnapshot, availability map[string]*bool) bool {
	changed := false
	for ci := range snapshot.Categories {
		for pi := range snapshot.Categories[ci].Products {
			product := &snapshot.Categories[ci].Products[pi]
			for si := range product.SKUs {
				sku := &product.SKUs[si]
				if available, ok := availability[sku.ID]; ok && available != nil && sku.Available != *available {
					sku.Available = *available
					changed = true
				}
			}
			if product.Combo == nil {
				continue
			}
			comboBlocked := false
			for ii := range product.Combo.Items {
				item := &product.Combo.Items[ii]
				if available, ok := availability[item.SKUID]; ok && available != nil && !*available && item.Available {
					item.Available = false
					changed = true
				}
				if !item.Available {
					comboBlocked = true
				}
			}
			if comboBlocked {
				for si := range product.SKUs {
					if product.SKUs[si].Available {
						product.SKUs[si].Available = false
						changed = true
					}
				}
			}
			for gi := range product.Combo.Groups {
				for oi := range product.Combo.Groups[gi].Options {
					option := &product.Combo.Groups[gi].Options[oi]
					if available, ok := availability[option.SKUID]; ok && available != nil && option.Available != *available {
						option.Available = *available
						changed = true
					}
				}
			}
		}
	}
	return changed
}
