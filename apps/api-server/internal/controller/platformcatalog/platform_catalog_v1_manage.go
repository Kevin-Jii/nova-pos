package platformcatalog

import (
	"context"

	"api-server/api/platform/catalog/v1"
	"api-server/internal/model"
	catalogService "api-server/internal/service/catalog"
)

// listQuery 把关键字、状态、分页和分类 ID 组装成目录列表查询条件。
func listQuery(keyword string, status uint, page, pageSize int, categoryID string) model.CatalogListQuery {
	return model.CatalogListQuery{Keyword: keyword, Status: uint8(status), Page: page, PageSize: pageSize, CategoryID: categoryID}
}

// ListCategories 以平台目标租户身份列出商品分类。
func (c *ControllerV1) ListCategories(ctx context.Context, req *v1.ListCategoriesReq) (*v1.ListCategoriesRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ListCategories(ctx, actor, actor.StoreID, listQuery(req.Keyword, req.Status, req.Page, req.PageSize, ""))
	if err != nil {
		return nil, err
	}
	result := v1.ListCategoriesRes(value)
	return &result, nil
}

// UpdateCategory 以平台目标租户身份更新商品分类。
func (c *ControllerV1) UpdateCategory(ctx context.Context, req *v1.UpdateCategoryReq) (*v1.UpdateCategoryRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateCategory(ctx, actor, actor.StoreID, req.CategoryID, catalogService.UpdateCategoryInput{ParentID: req.ParentID, Code: req.Code, Name: req.Name, Description: req.Description, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateCategoryRes(*value)
	return &result, nil
}

// SetCategoryStatus 以平台目标租户身份更新商品分类的启用状态。
func (c *ControllerV1) SetCategoryStatus(ctx context.Context, req *v1.SetCategoryStatusReq) (*v1.SetCategoryStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetCategoryStatus(ctx, actor, actor.StoreID, req.CategoryID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetCategoryStatusRes(*value)
	return &result, nil
}

// DeleteCategory 以平台目标租户身份删除商品分类。
func (c *ControllerV1) DeleteCategory(ctx context.Context, req *v1.DeleteCategoryReq) (*v1.DeleteCategoryRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.service.DeleteCategory(ctx, actor, actor.StoreID, req.CategoryID); err != nil {
		return nil, err
	}
	return &v1.DeleteCategoryRes{}, nil
}

// UpdateUnit 以平台目标租户身份更新商品单位。
func (c *ControllerV1) UpdateUnit(ctx context.Context, req *v1.UpdateUnitReq) (*v1.UpdateUnitRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateUnit(ctx, actor, actor.StoreID, req.UnitID, catalogService.UpdateUnitInput{Name: req.Name, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateUnitRes(*value)
	return &result, nil
}

// SetUnitStatus 以平台目标租户身份更新商品单位的启用状态。
func (c *ControllerV1) SetUnitStatus(ctx context.Context, req *v1.SetUnitStatusReq) (*v1.SetUnitStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetUnitStatus(ctx, actor, actor.StoreID, req.UnitID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetUnitStatusRes(*value)
	return &result, nil
}

// DeleteUnit 以平台目标租户身份删除商品单位。
func (c *ControllerV1) DeleteUnit(ctx context.Context, req *v1.DeleteUnitReq) (*v1.DeleteUnitRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.service.DeleteUnit(ctx, actor, actor.StoreID, req.UnitID); err != nil {
		return nil, err
	}
	return &v1.DeleteUnitRes{}, nil
}

// ListProducts 以平台目标租户身份列出商品。
func (c *ControllerV1) ListProducts(ctx context.Context, req *v1.ListProductsReq) (*v1.ListProductsRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ListProducts(ctx, actor, actor.StoreID, listQuery(req.Keyword, req.Status, req.Page, req.PageSize, req.CategoryID))
	if err != nil {
		return nil, err
	}
	result := v1.ListProductsRes(value)
	return &result, nil
}

// GetProductDetail 以平台目标租户身份获取商品详情，含规格和加料等绑定信息。
func (c *ControllerV1) GetProductDetail(ctx context.Context, req *v1.GetProductDetailReq) (*v1.GetProductDetailRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetProductDetail(ctx, actor, actor.StoreID, req.ProductID)
	if err != nil {
		return nil, err
	}
	result := v1.GetProductDetailRes(*value)
	return &result, nil
}

// UpdateProduct 以平台目标租户身份更新商品资料。
func (c *ControllerV1) UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (*v1.UpdateProductRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateProduct(ctx, actor, actor.StoreID, req.ProductID, catalogService.UpdateProductInput{CategoryID: req.CategoryID, Code: req.Code, Name: req.Name, Description: req.Description, ImageURL: req.ImageURL, ProductType: req.ProductType, UnitName: req.UnitName, UnitID: req.UnitID, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateProductRes(*value)
	return &result, nil
}

// SetProductStatus 以平台目标租户身份更新商品启用状态。
func (c *ControllerV1) SetProductStatus(ctx context.Context, req *v1.SetProductStatusReq) (*v1.SetProductStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetProductStatus(ctx, actor, actor.StoreID, req.ProductID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetProductStatusRes(*value)
	return &result, nil
}

// DeleteProduct 以平台目标租户身份删除指定商品。
func (c *ControllerV1) DeleteProduct(ctx context.Context, req *v1.DeleteProductReq) (*v1.DeleteProductRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.DeleteProduct(ctx, actor, actor.StoreID, req.ProductID)
	if err != nil {
		return nil, err
	}
	result := v1.DeleteProductRes(*value)
	return &result, nil
}

// UpdateSKU 以平台目标租户身份更新 SKU 资料与价格。
func (c *ControllerV1) UpdateSKU(ctx context.Context, req *v1.UpdateSKUReq) (*v1.UpdateSKURes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateSKU(ctx, actor, actor.StoreID, req.SKUID, catalogService.UpdateSKUInput{Code: req.Code, Name: req.Name, Barcode: req.Barcode, QuantityValue: req.QuantityValue, UnitID: req.UnitID, PriceAmount: req.PriceAmount, CostAmount: req.CostAmount, IsDefault: req.IsDefault, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateSKURes(*value)
	return &result, nil
}

// SetSKUStatus 以平台目标租户身份更新 SKU 启用状态。
func (c *ControllerV1) SetSKUStatus(ctx context.Context, req *v1.SetSKUStatusReq) (*v1.SetSKUStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetSKUStatus(ctx, actor, actor.StoreID, req.SKUID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetSKUStatusRes(*value)
	return &result, nil
}

// ListSpecGroups 以平台目标租户身份列出规格组。
func (c *ControllerV1) ListSpecGroups(ctx context.Context, req *v1.ListSpecGroupsReq) (*v1.ListSpecGroupsRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ListSpecGroups(ctx, actor, actor.StoreID, listQuery(req.Keyword, req.Status, req.Page, req.PageSize, ""))
	if err != nil {
		return nil, err
	}
	result := v1.ListSpecGroupsRes(value)
	return &result, nil
}

// UpdateSpecGroup 以平台目标租户身份更新规格组。
func (c *ControllerV1) UpdateSpecGroup(ctx context.Context, req *v1.UpdateSpecGroupReq) (*v1.UpdateSpecGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateSpecGroup(ctx, actor, actor.StoreID, req.SpecGroupID, catalogService.UpdateSpecGroupInput{Code: req.Code, Name: req.Name, SelectionMode: req.SelectionMode, MinSelect: req.MinSelect, MaxSelect: req.MaxSelect, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateSpecGroupRes(*value)
	return &result, nil
}

// SetSpecGroupStatus 以平台目标租户身份更新规格组启用状态。
func (c *ControllerV1) SetSpecGroupStatus(ctx context.Context, req *v1.SetSpecGroupStatusReq) (*v1.SetSpecGroupStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetSpecGroupStatus(ctx, actor, actor.StoreID, req.SpecGroupID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetSpecGroupStatusRes(*value)
	return &result, nil
}

// UpdateSpecValue 以平台目标租户身份更新规格值。
func (c *ControllerV1) UpdateSpecValue(ctx context.Context, req *v1.UpdateSpecValueReq) (*v1.UpdateSpecValueRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateSpecValue(ctx, actor, actor.StoreID, req.SpecValueID, catalogService.UpdateSpecValueInput{Code: req.Code, Name: req.Name, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateSpecValueRes(*value)
	return &result, nil
}

// SetSpecValueStatus 以平台目标租户身份更新规格值启用状态。
func (c *ControllerV1) SetSpecValueStatus(ctx context.Context, req *v1.SetSpecValueStatusReq) (*v1.SetSpecValueStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetSpecValueStatus(ctx, actor, actor.StoreID, req.SpecValueID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetSpecValueStatusRes(*value)
	return &result, nil
}

// ListModifierGroups 以平台目标租户身份列出加料组。
func (c *ControllerV1) ListModifierGroups(ctx context.Context, req *v1.ListModifierGroupsReq) (*v1.ListModifierGroupsRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ListModifierGroups(ctx, actor, actor.StoreID, listQuery(req.Keyword, req.Status, req.Page, req.PageSize, ""))
	if err != nil {
		return nil, err
	}
	result := v1.ListModifierGroupsRes(value)
	return &result, nil
}

// UpdateModifierGroup 以平台目标租户身份更新加料组。
func (c *ControllerV1) UpdateModifierGroup(ctx context.Context, req *v1.UpdateModifierGroupReq) (*v1.UpdateModifierGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateModifierGroup(ctx, actor, actor.StoreID, req.ModifierGroupID, catalogService.UpdateModifierGroupInput{Code: req.Code, Name: req.Name, MinSelect: req.MinSelect, MaxSelect: req.MaxSelect, AllowRepeat: req.AllowRepeat, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateModifierGroupRes(*value)
	return &result, nil
}

// SetModifierGroupStatus 以平台目标租户身份更新加料组启用状态。
func (c *ControllerV1) SetModifierGroupStatus(ctx context.Context, req *v1.SetModifierGroupStatusReq) (*v1.SetModifierGroupStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetModifierGroupStatus(ctx, actor, actor.StoreID, req.ModifierGroupID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetModifierGroupStatusRes(*value)
	return &result, nil
}

// UpdateModifier 以平台目标租户身份更新加料项。
func (c *ControllerV1) UpdateModifier(ctx context.Context, req *v1.UpdateModifierReq) (*v1.UpdateModifierRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateModifier(ctx, actor, actor.StoreID, req.ModifierID, catalogService.UpdateModifierInput{Code: req.Code, Name: req.Name, PriceAmount: req.PriceAmount, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateModifierRes(*value)
	return &result, nil
}

// SetModifierStatus 以平台目标租户身份更新加料项启用状态。
func (c *ControllerV1) SetModifierStatus(ctx context.Context, req *v1.SetModifierStatusReq) (*v1.SetModifierStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetModifierStatus(ctx, actor, actor.StoreID, req.ModifierID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetModifierStatusRes(*value)
	return &result, nil
}

// ListCombos 以平台目标租户身份列出套餐。
func (c *ControllerV1) ListCombos(ctx context.Context, req *v1.ListCombosReq) (*v1.ListCombosRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ListCombos(ctx, actor, actor.StoreID, listQuery(req.Keyword, req.Status, req.Page, req.PageSize, ""))
	if err != nil {
		return nil, err
	}
	result := v1.ListCombosRes(value)
	return &result, nil
}

// GetComboDetail 以平台目标租户身份获取套餐详情，含分组和选项。
func (c *ControllerV1) GetComboDetail(ctx context.Context, req *v1.GetComboDetailReq) (*v1.GetComboDetailRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetComboDetail(ctx, actor, actor.StoreID, req.ComboID)
	if err != nil {
		return nil, err
	}
	result := v1.GetComboDetailRes(*value)
	return &result, nil
}

// UpdateCombo 以平台目标租户身份更新套餐资料。
func (c *ControllerV1) UpdateCombo(ctx context.Context, req *v1.UpdateComboReq) (*v1.UpdateComboRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateCombo(ctx, actor, actor.StoreID, req.ComboID, catalogService.UpdateComboInput{Code: req.Code, Name: req.Name, PriceAmount: req.PriceAmount})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateComboRes(*value)
	return &result, nil
}

// SetComboStatus 以平台目标租户身份更新套餐启用状态。
func (c *ControllerV1) SetComboStatus(ctx context.Context, req *v1.SetComboStatusReq) (*v1.SetComboStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetComboStatus(ctx, actor, actor.StoreID, req.ComboID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetComboStatusRes(*value)
	return &result, nil
}

// UpdateComboGroup 以平台目标租户身份更新套餐分组。
func (c *ControllerV1) UpdateComboGroup(ctx context.Context, req *v1.UpdateComboGroupReq) (*v1.UpdateComboGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateComboGroup(ctx, actor, actor.StoreID, req.ComboGroupID, catalogService.UpdateComboGroupInput{Name: req.Name, MinSelect: req.MinSelect, MaxSelect: req.MaxSelect, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateComboGroupRes(*value)
	return &result, nil
}

// UpdateComboOption 以平台目标租户身份更新套餐选项。
func (c *ControllerV1) UpdateComboOption(ctx context.Context, req *v1.UpdateComboOptionReq) (*v1.UpdateComboOptionRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateComboOption(ctx, actor, actor.StoreID, req.ComboOptionID, catalogService.UpdateComboOptionInput{SKUID: req.SKUID, PriceDeltaAmount: req.PriceDeltaAmount, IsDefault: req.IsDefault, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateComboOptionRes(*value)
	return &result, nil
}

// SetComboOptionStatus 以平台目标租户身份更新套餐选项启用状态。
func (c *ControllerV1) SetComboOptionStatus(ctx context.Context, req *v1.SetComboOptionStatusReq) (*v1.SetComboOptionStatusRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetComboOptionStatus(ctx, actor, actor.StoreID, req.ComboOptionID, req.Status)
	if err != nil {
		return nil, err
	}
	result := v1.SetComboOptionStatusRes(*value)
	return &result, nil
}

// MarkStoreSKUSoldOut 以平台目标租户身份将门店中的指定 SKU 标记为售罄。
func (c *ControllerV1) MarkStoreSKUSoldOut(ctx context.Context, req *v1.MarkStoreSKUSoldOutReq) (*v1.MarkStoreSKUSoldOutRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetStoreSKUAvailability(ctx, actor, req.StoreID, req.SKUID, false)
	if err != nil {
		return nil, err
	}
	result := v1.MarkStoreSKUSoldOutRes(*value)
	return &result, nil
}

// RestoreStoreSKUAvailability 以平台目标租户身份恢复门店中指定 SKU 的可售状态。
func (c *ControllerV1) RestoreStoreSKUAvailability(ctx context.Context, req *v1.RestoreStoreSKUAvailabilityReq) (*v1.RestoreStoreSKUAvailabilityRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetStoreSKUAvailability(ctx, actor, req.StoreID, req.SKUID, true)
	if err != nil {
		return nil, err
	}
	result := v1.RestoreStoreSKUAvailabilityRes(*value)
	return &result, nil
}

// UpdateComboItem 以平台目标租户身份更新套餐的固定打包组成。
func (c *ControllerV1) UpdateComboItem(ctx context.Context, req *v1.UpdateComboItemReq) (*v1.UpdateComboItemRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.UpdateComboItem(ctx, actor, actor.StoreID, req.ItemID, catalogService.UpdateComboItemInput{SKUID: req.SKUID, Quantity: req.Quantity, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.UpdateComboItemRes(*value)
	return &result, nil
}

// DeleteComboItem 以平台目标租户身份删除套餐的固定打包组成。
func (c *ControllerV1) DeleteComboItem(ctx context.Context, req *v1.DeleteComboItemReq) (*v1.DeleteComboItemRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.DeleteComboItem(ctx, actor, actor.StoreID, req.ItemID)
	if err != nil {
		return nil, err
	}
	result := v1.DeleteComboItemRes(*value)
	return &result, nil
}

// GetSKUStock 以平台目标租户身份获取门店 SKU 库存。
func (c *ControllerV1) GetSKUStock(ctx context.Context, req *v1.GetSKUStockReq) (*v1.GetSKUStockRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetSKUStock(ctx, actor, req.StoreID, req.SKUID)
	if err != nil {
		return nil, err
	}
	result := v1.GetSKUStockRes(*value)
	return &result, nil
}

// SetSKUStock 以平台目标租户身份设置门店 SKU 库存。
func (c *ControllerV1) SetSKUStock(ctx context.Context, req *v1.SetSKUStockReq) (*v1.SetSKUStockRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SetSKUStock(ctx, actor, req.StoreID, req.SKUID, catalogService.SetSKUStockInput{TrackStock: req.TrackStock, StockQty: req.StockQty, WarnQty: req.WarnQty, Remark: req.Remark, DefaultQty: req.DefaultQty, AutoRefill: req.AutoRefill})
	if err != nil {
		return nil, err
	}
	result := v1.SetSKUStockRes(*value)
	return &result, nil
}

// ListStockMovements 以平台目标租户身份分页查询门店 SKU 库存流水。
func (c *ControllerV1) ListStockMovements(ctx context.Context, req *v1.ListStockMovementsReq) (*v1.ListStockMovementsRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ListStockMovements(ctx, actor, req.StoreID, req.SKUID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	result := v1.ListStockMovementsRes(value)
	return &result, nil
}

// ListMenuPublications 以平台目标租户身份列出菜单发布记录。
func (c *ControllerV1) ListMenuPublications(ctx context.Context, req *v1.ListMenuPublicationsReq) (*v1.ListMenuPublicationsRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.ListMenuPublications(ctx, actor, req.StoreID, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	result := v1.ListMenuPublicationsRes(value)
	return &result, nil
}

// GetPublishedMenuVersion 以平台目标租户身份获取指定版本的已发布菜单。
func (c *ControllerV1) GetPublishedMenuVersion(ctx context.Context, req *v1.GetPublishedMenuVersionReq) (*v1.GetPublishedMenuVersionRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetPublishedMenuVersion(ctx, actor, req.StoreID, req.Version)
	if err != nil {
		return nil, err
	}
	result := v1.GetPublishedMenuVersionRes(publicationResponse(*value))
	return &result, nil
}
