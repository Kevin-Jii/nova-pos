package catalog

import (
	"context"

	"api-server/api/platform/catalog/v1"
)

// ICatalogV1 暴露平台管理员在可信目标租户和门店下的目录操作。
// 菜单发布使用独立 platform publisher 字段，不会伪装成租户用户。
type ICatalogV1 interface {
	// CreateCategory 以平台管理员身份，在目标租户下创建商品分类。
	CreateCategory(context.Context, *v1.CreateCategoryReq) (*v1.CreateCategoryRes, error)
	// GetCategory 以平台管理员身份，在目标租户下获取指定商品分类。
	GetCategory(context.Context, *v1.GetCategoryReq) (*v1.GetCategoryRes, error)
	// CreateUnit 以平台管理员身份，在目标租户下创建商品单位。
	CreateUnit(context.Context, *v1.CreateUnitReq) (*v1.CreateUnitRes, error)
	// ListUnits 以平台管理员身份，在目标租户下列出商品单位。
	ListUnits(context.Context, *v1.ListUnitsReq) (*v1.ListUnitsRes, error)
	// CreateProduct 以平台管理员身份，在目标租户下创建商品。
	CreateProduct(context.Context, *v1.CreateProductReq) (*v1.CreateProductRes, error)
	// GetProduct 以平台管理员身份，在目标租户下获取指定商品。
	GetProduct(context.Context, *v1.GetProductReq) (*v1.GetProductRes, error)
	// CreateSKU 以平台管理员身份，在目标租户下为商品创建 SKU。
	CreateSKU(context.Context, *v1.CreateSKUReq) (*v1.CreateSKURes, error)
	// GetSKU 以平台管理员身份，在目标租户下获取指定 SKU。
	GetSKU(context.Context, *v1.GetSKUReq) (*v1.GetSKURes, error)
	// CreateSpecGroup 以平台管理员身份，在目标租户下创建规格组。
	CreateSpecGroup(context.Context, *v1.CreateSpecGroupReq) (*v1.CreateSpecGroupRes, error)
	// GetSpecGroup 以平台管理员身份，在目标租户下获取指定规格组。
	GetSpecGroup(context.Context, *v1.GetSpecGroupReq) (*v1.GetSpecGroupRes, error)
	// CreateSpecValue 以平台管理员身份，在目标租户下在规格组下创建规格值。
	CreateSpecValue(context.Context, *v1.CreateSpecValueReq) (*v1.CreateSpecValueRes, error)
	// GetSpecValue 以平台管理员身份，在目标租户下获取指定规格值。
	GetSpecValue(context.Context, *v1.GetSpecValueReq) (*v1.GetSpecValueRes, error)
	// BindProductSpecGroup 以平台管理员身份，在目标租户下把规格组绑定到商品。
	BindProductSpecGroup(context.Context, *v1.BindProductSpecGroupReq) (*v1.BindProductSpecGroupRes, error)
	// BindSKUSpecValue 以平台管理员身份，在目标租户下把规格值绑定到 SKU。
	BindSKUSpecValue(context.Context, *v1.BindSKUSpecValueReq) (*v1.BindSKUSpecValueRes, error)
	// CreateModifierGroup 以平台管理员身份，在目标租户下创建加料组。
	CreateModifierGroup(context.Context, *v1.CreateModifierGroupReq) (*v1.CreateModifierGroupRes, error)
	// GetModifierGroup 以平台管理员身份，在目标租户下获取指定加料组。
	GetModifierGroup(context.Context, *v1.GetModifierGroupReq) (*v1.GetModifierGroupRes, error)
	// CreateModifier 以平台管理员身份，在目标租户下在加料组下创建加料项。
	CreateModifier(context.Context, *v1.CreateModifierReq) (*v1.CreateModifierRes, error)
	// GetModifier 以平台管理员身份，在目标租户下获取指定加料项。
	GetModifier(context.Context, *v1.GetModifierReq) (*v1.GetModifierRes, error)
	// BindProductModifierGroup 以平台管理员身份，在目标租户下把加料组绑定到商品。
	BindProductModifierGroup(context.Context, *v1.BindProductModifierGroupReq) (*v1.BindProductModifierGroupRes, error)
	// CreateCombo 以平台管理员身份，在目标租户下创建套餐。
	CreateCombo(context.Context, *v1.CreateComboReq) (*v1.CreateComboRes, error)
	// CreateComboItem 以平台管理员身份，在目标租户下为套餐添加固定打包组成。
	CreateComboItem(context.Context, *v1.CreateComboItemReq) (*v1.CreateComboItemRes, error)
	// ListComboItems 以平台管理员身份，在目标租户下查询套餐的固定打包组成。
	ListComboItems(context.Context, *v1.ListComboItemsReq) (*v1.ListComboItemsRes, error)
	// GetCombo 以平台管理员身份，在目标租户下获取指定套餐。
	GetCombo(context.Context, *v1.GetComboReq) (*v1.GetComboRes, error)
	// CreateComboGroup 以平台管理员身份，在目标租户下为套餐创建分组。
	CreateComboGroup(context.Context, *v1.CreateComboGroupReq) (*v1.CreateComboGroupRes, error)
	// GetComboGroup 以平台管理员身份，在目标租户下获取指定套餐分组。
	GetComboGroup(context.Context, *v1.GetComboGroupReq) (*v1.GetComboGroupRes, error)
	// CreateComboOption 以平台管理员身份，在目标租户下在套餐分组下创建选项。
	CreateComboOption(context.Context, *v1.CreateComboOptionReq) (*v1.CreateComboOptionRes, error)
	// GetComboOption 以平台管理员身份，在目标租户下获取指定套餐选项。
	GetComboOption(context.Context, *v1.GetComboOptionReq) (*v1.GetComboOptionRes, error)
	// GetStoreSKUOverride 以平台管理员身份，在目标租户下获取门店对指定 SKU 的覆盖设置。
	GetStoreSKUOverride(context.Context, *v1.GetStoreSKUOverrideReq) (*v1.GetStoreSKUOverrideRes, error)
	// PutStoreSKUOverride 以平台管理员身份，在目标租户下设置门店对指定 SKU 的覆盖，例如售价或可售状态。
	PutStoreSKUOverride(context.Context, *v1.PutStoreSKUOverrideReq) (*v1.PutStoreSKUOverrideRes, error)
	// GetDraftMenu 以平台管理员身份，在目标租户下获取尚未发布的草稿菜单。
	GetDraftMenu(context.Context, *v1.GetDraftMenuReq) (*v1.GetDraftMenuRes, error)
	// PublishMenu 以平台管理员身份，在目标租户下将菜单发布到指定门店并生成发布版本。
	PublishMenu(context.Context, *v1.PublishMenuReq) (*v1.PublishMenuRes, error)
	// GetLatestPublishedMenu 以平台管理员身份，在目标租户下获取门店最新已发布的菜单。
	GetLatestPublishedMenu(context.Context, *v1.GetLatestPublishedMenuReq) (*v1.GetLatestPublishedMenuRes, error)

	// ListCategories 以平台管理员身份，在目标租户下列出商品分类。
	ListCategories(context.Context, *v1.ListCategoriesReq) (*v1.ListCategoriesRes, error)
	// UpdateCategory 以平台管理员身份，在目标租户下更新商品分类。
	UpdateCategory(context.Context, *v1.UpdateCategoryReq) (*v1.UpdateCategoryRes, error)
	// SetCategoryStatus 以平台管理员身份，在目标租户下更新商品分类的启用状态。
	SetCategoryStatus(context.Context, *v1.SetCategoryStatusReq) (*v1.SetCategoryStatusRes, error)
	// DeleteCategory 以平台管理员身份，在目标租户下删除商品分类。
	DeleteCategory(context.Context, *v1.DeleteCategoryReq) (*v1.DeleteCategoryRes, error)
	// UpdateUnit 以平台管理员身份，在目标租户下更新商品单位。
	UpdateUnit(context.Context, *v1.UpdateUnitReq) (*v1.UpdateUnitRes, error)
	// SetUnitStatus 以平台管理员身份，在目标租户下更新商品单位的启用状态。
	SetUnitStatus(context.Context, *v1.SetUnitStatusReq) (*v1.SetUnitStatusRes, error)
	// DeleteUnit 以平台管理员身份，在目标租户下删除商品单位。
	DeleteUnit(context.Context, *v1.DeleteUnitReq) (*v1.DeleteUnitRes, error)
	// ListProducts 以平台管理员身份，在目标租户下列出商品。
	ListProducts(context.Context, *v1.ListProductsReq) (*v1.ListProductsRes, error)
	// GetProductDetail 以平台管理员身份，在目标租户下获取商品详情，含规格和加料等绑定信息。
	GetProductDetail(context.Context, *v1.GetProductDetailReq) (*v1.GetProductDetailRes, error)
	// UpdateProduct 以平台管理员身份，在目标租户下更新商品资料。
	UpdateProduct(context.Context, *v1.UpdateProductReq) (*v1.UpdateProductRes, error)
	// SetProductStatus 以平台管理员身份，在目标租户下更新商品启用状态。
	SetProductStatus(context.Context, *v1.SetProductStatusReq) (*v1.SetProductStatusRes, error)
	// DeleteProduct 以平台管理员身份，在目标租户下删除指定商品。
	DeleteProduct(context.Context, *v1.DeleteProductReq) (*v1.DeleteProductRes, error)
	// UpdateSKU 以平台管理员身份，在目标租户下更新 SKU 资料与价格。
	UpdateSKU(context.Context, *v1.UpdateSKUReq) (*v1.UpdateSKURes, error)
	// SetSKUStatus 以平台管理员身份，在目标租户下更新 SKU 启用状态。
	SetSKUStatus(context.Context, *v1.SetSKUStatusReq) (*v1.SetSKUStatusRes, error)
	// ListSpecGroups 以平台管理员身份，在目标租户下列出规格组。
	ListSpecGroups(context.Context, *v1.ListSpecGroupsReq) (*v1.ListSpecGroupsRes, error)
	// UpdateSpecGroup 以平台管理员身份，在目标租户下更新规格组。
	UpdateSpecGroup(context.Context, *v1.UpdateSpecGroupReq) (*v1.UpdateSpecGroupRes, error)
	// SetSpecGroupStatus 以平台管理员身份，在目标租户下更新规格组启用状态。
	SetSpecGroupStatus(context.Context, *v1.SetSpecGroupStatusReq) (*v1.SetSpecGroupStatusRes, error)
	// UpdateSpecValue 以平台管理员身份，在目标租户下更新规格值。
	UpdateSpecValue(context.Context, *v1.UpdateSpecValueReq) (*v1.UpdateSpecValueRes, error)
	// SetSpecValueStatus 以平台管理员身份，在目标租户下更新规格值启用状态。
	SetSpecValueStatus(context.Context, *v1.SetSpecValueStatusReq) (*v1.SetSpecValueStatusRes, error)
	// ListModifierGroups 以平台管理员身份，在目标租户下列出加料组。
	ListModifierGroups(context.Context, *v1.ListModifierGroupsReq) (*v1.ListModifierGroupsRes, error)
	// UpdateModifierGroup 以平台管理员身份，在目标租户下更新加料组。
	UpdateModifierGroup(context.Context, *v1.UpdateModifierGroupReq) (*v1.UpdateModifierGroupRes, error)
	// SetModifierGroupStatus 以平台管理员身份，在目标租户下更新加料组启用状态。
	SetModifierGroupStatus(context.Context, *v1.SetModifierGroupStatusReq) (*v1.SetModifierGroupStatusRes, error)
	// UpdateModifier 以平台管理员身份，在目标租户下更新加料项。
	UpdateModifier(context.Context, *v1.UpdateModifierReq) (*v1.UpdateModifierRes, error)
	// SetModifierStatus 以平台管理员身份，在目标租户下更新加料项启用状态。
	SetModifierStatus(context.Context, *v1.SetModifierStatusReq) (*v1.SetModifierStatusRes, error)
	// ListCombos 以平台管理员身份，在目标租户下列出套餐。
	ListCombos(context.Context, *v1.ListCombosReq) (*v1.ListCombosRes, error)
	// GetComboDetail 以平台管理员身份，在目标租户下获取套餐详情，含分组和选项。
	GetComboDetail(context.Context, *v1.GetComboDetailReq) (*v1.GetComboDetailRes, error)
	// UpdateCombo 以平台管理员身份，在目标租户下更新套餐资料。
	UpdateCombo(context.Context, *v1.UpdateComboReq) (*v1.UpdateComboRes, error)
	// SetComboStatus 以平台管理员身份，在目标租户下更新套餐启用状态。
	SetComboStatus(context.Context, *v1.SetComboStatusReq) (*v1.SetComboStatusRes, error)
	// UpdateComboGroup 以平台管理员身份，在目标租户下更新套餐分组。
	UpdateComboGroup(context.Context, *v1.UpdateComboGroupReq) (*v1.UpdateComboGroupRes, error)
	// UpdateComboOption 以平台管理员身份，在目标租户下更新套餐选项。
	UpdateComboOption(context.Context, *v1.UpdateComboOptionReq) (*v1.UpdateComboOptionRes, error)
	// SetComboOptionStatus 以平台管理员身份，在目标租户下更新套餐选项启用状态。
	SetComboOptionStatus(context.Context, *v1.SetComboOptionStatusReq) (*v1.SetComboOptionStatusRes, error)
	// UpdateComboItem 以平台管理员身份，在目标租户下更新套餐的固定打包组成。
	UpdateComboItem(context.Context, *v1.UpdateComboItemReq) (*v1.UpdateComboItemRes, error)
	// DeleteComboItem 以平台管理员身份，在目标租户下删除套餐的固定打包组成。
	DeleteComboItem(context.Context, *v1.DeleteComboItemReq) (*v1.DeleteComboItemRes, error)
	// GetSKUStock 以平台管理员身份，在目标租户下获取门店 SKU 库存。
	GetSKUStock(context.Context, *v1.GetSKUStockReq) (*v1.GetSKUStockRes, error)
	// SetSKUStock 以平台管理员身份，在目标租户下设置门店 SKU 库存。
	SetSKUStock(context.Context, *v1.SetSKUStockReq) (*v1.SetSKUStockRes, error)
	// ListStockMovements 以平台管理员身份，在目标租户下分页查询 SKU 库存流水。
	ListStockMovements(context.Context, *v1.ListStockMovementsReq) (*v1.ListStockMovementsRes, error)
	// MarkStoreSKUSoldOut 以平台管理员身份，在目标租户下将门店中的指定 SKU 标记为售罄。
	MarkStoreSKUSoldOut(context.Context, *v1.MarkStoreSKUSoldOutReq) (*v1.MarkStoreSKUSoldOutRes, error)
	// RestoreStoreSKUAvailability 以平台管理员身份，在目标租户下恢复门店中指定 SKU 的可售状态。
	RestoreStoreSKUAvailability(context.Context, *v1.RestoreStoreSKUAvailabilityReq) (*v1.RestoreStoreSKUAvailabilityRes, error)
	// ListMenuPublications 以平台管理员身份，在目标租户下列出菜单发布记录。
	ListMenuPublications(context.Context, *v1.ListMenuPublicationsReq) (*v1.ListMenuPublicationsRes, error)
	// GetPublishedMenuVersion 以平台管理员身份，在目标租户下获取指定版本的已发布菜单。
	GetPublishedMenuVersion(context.Context, *v1.GetPublishedMenuVersionReq) (*v1.GetPublishedMenuVersionRes, error)
}
