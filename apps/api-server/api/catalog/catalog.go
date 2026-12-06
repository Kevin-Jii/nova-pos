package catalog

import (
	"context"

	"api-server/api/catalog/v1"
)

type ICatalogV1 interface {
	// CreateCategory 创建商品分类。
	CreateCategory(context.Context, *v1.CreateCategoryReq) (*v1.CreateCategoryRes, error)
	// GetCategory 获取指定商品分类。
	GetCategory(context.Context, *v1.GetCategoryReq) (*v1.GetCategoryRes, error)
	// CreateUnit 创建商品单位。
	CreateUnit(context.Context, *v1.CreateUnitReq) (*v1.CreateUnitRes, error)
	// ListUnits 列出商品单位。
	ListUnits(context.Context, *v1.ListUnitsReq) (*v1.ListUnitsRes, error)
	// CreateProduct 创建商品。
	CreateProduct(context.Context, *v1.CreateProductReq) (*v1.CreateProductRes, error)
	// GetProduct 获取指定商品。
	GetProduct(context.Context, *v1.GetProductReq) (*v1.GetProductRes, error)
	// CreateSKU 为商品创建 SKU。
	CreateSKU(context.Context, *v1.CreateSKUReq) (*v1.CreateSKURes, error)
	// GetSKU 获取指定 SKU。
	GetSKU(context.Context, *v1.GetSKUReq) (*v1.GetSKURes, error)
	// CreateSpecGroup 创建规格组。
	CreateSpecGroup(context.Context, *v1.CreateSpecGroupReq) (*v1.CreateSpecGroupRes, error)
	// GetSpecGroup 获取指定规格组。
	GetSpecGroup(context.Context, *v1.GetSpecGroupReq) (*v1.GetSpecGroupRes, error)
	// CreateSpecValue 在规格组下创建规格值。
	CreateSpecValue(context.Context, *v1.CreateSpecValueReq) (*v1.CreateSpecValueRes, error)
	// GetSpecValue 获取指定规格值。
	GetSpecValue(context.Context, *v1.GetSpecValueReq) (*v1.GetSpecValueRes, error)
	// BindProductSpecGroup 把规格组绑定到商品。
	BindProductSpecGroup(context.Context, *v1.BindProductSpecGroupReq) (*v1.BindProductSpecGroupRes, error)
	// BindSKUSpecValue 把规格值绑定到 SKU。
	BindSKUSpecValue(context.Context, *v1.BindSKUSpecValueReq) (*v1.BindSKUSpecValueRes, error)
	// CreateModifierGroup 创建加料组。
	CreateModifierGroup(context.Context, *v1.CreateModifierGroupReq) (*v1.CreateModifierGroupRes, error)
	// GetModifierGroup 获取指定加料组。
	GetModifierGroup(context.Context, *v1.GetModifierGroupReq) (*v1.GetModifierGroupRes, error)
	// CreateModifier 在加料组下创建加料项。
	CreateModifier(context.Context, *v1.CreateModifierReq) (*v1.CreateModifierRes, error)
	// GetModifier 获取指定加料项。
	GetModifier(context.Context, *v1.GetModifierReq) (*v1.GetModifierRes, error)
	// BindProductModifierGroup 把加料组绑定到商品。
	BindProductModifierGroup(context.Context, *v1.BindProductModifierGroupReq) (*v1.BindProductModifierGroupRes, error)
	// CreateCombo 创建套餐。
	CreateCombo(context.Context, *v1.CreateComboReq) (*v1.CreateComboRes, error)
	// GetCombo 获取指定套餐。
	GetCombo(context.Context, *v1.GetComboReq) (*v1.GetComboRes, error)
	// CreateComboGroup 为套餐创建分组。
	CreateComboGroup(context.Context, *v1.CreateComboGroupReq) (*v1.CreateComboGroupRes, error)
	// GetComboGroup 获取指定套餐分组。
	GetComboGroup(context.Context, *v1.GetComboGroupReq) (*v1.GetComboGroupRes, error)
	// CreateComboOption 在套餐分组下创建选项。
	CreateComboOption(context.Context, *v1.CreateComboOptionReq) (*v1.CreateComboOptionRes, error)
	// GetComboOption 获取指定套餐选项。
	GetComboOption(context.Context, *v1.GetComboOptionReq) (*v1.GetComboOptionRes, error)
	// GetStoreSKUOverride 获取门店对指定 SKU 的覆盖设置。
	GetStoreSKUOverride(context.Context, *v1.GetStoreSKUOverrideReq) (*v1.GetStoreSKUOverrideRes, error)
	// PutStoreSKUOverride 设置门店对指定 SKU 的覆盖，例如售价或可售状态。
	PutStoreSKUOverride(context.Context, *v1.PutStoreSKUOverrideReq) (*v1.PutStoreSKUOverrideRes, error)
	// GetDraftMenu 获取尚未发布的草稿菜单。
	GetDraftMenu(context.Context, *v1.GetDraftMenuReq) (*v1.GetDraftMenuRes, error)
	// PublishMenu 将菜单发布到指定门店并生成发布版本。
	PublishMenu(context.Context, *v1.PublishMenuReq) (*v1.PublishMenuRes, error)
	// GetLatestPublishedMenu 获取门店最新已发布的菜单。
	GetLatestPublishedMenu(context.Context, *v1.GetLatestPublishedMenuReq) (*v1.GetLatestPublishedMenuRes, error)

	// ListCategories 列出商品分类。
	ListCategories(context.Context, *v1.ListCategoriesReq) (*v1.ListCategoriesRes, error)
	// UpdateCategory 更新商品分类。
	UpdateCategory(context.Context, *v1.UpdateCategoryReq) (*v1.UpdateCategoryRes, error)
	// SetCategoryStatus 更新商品分类的启用状态。
	SetCategoryStatus(context.Context, *v1.SetCategoryStatusReq) (*v1.SetCategoryStatusRes, error)
	// DeleteCategory 删除商品分类。
	DeleteCategory(context.Context, *v1.DeleteCategoryReq) (*v1.DeleteCategoryRes, error)
	// UpdateUnit 更新商品单位。
	UpdateUnit(context.Context, *v1.UpdateUnitReq) (*v1.UpdateUnitRes, error)
	// SetUnitStatus 更新商品单位的启用状态。
	SetUnitStatus(context.Context, *v1.SetUnitStatusReq) (*v1.SetUnitStatusRes, error)
	// DeleteUnit 删除商品单位。
	DeleteUnit(context.Context, *v1.DeleteUnitReq) (*v1.DeleteUnitRes, error)
	// ListProducts 列出商品。
	ListProducts(context.Context, *v1.ListProductsReq) (*v1.ListProductsRes, error)
	// GetProductDetail 获取商品详情，含规格和加料等绑定信息。
	GetProductDetail(context.Context, *v1.GetProductDetailReq) (*v1.GetProductDetailRes, error)
	// UpdateProduct 更新商品资料。
	UpdateProduct(context.Context, *v1.UpdateProductReq) (*v1.UpdateProductRes, error)
	// SetProductStatus 更新商品启用状态。
	SetProductStatus(context.Context, *v1.SetProductStatusReq) (*v1.SetProductStatusRes, error)
	// DeleteProduct 删除指定商品。
	DeleteProduct(context.Context, *v1.DeleteProductReq) (*v1.DeleteProductRes, error)
	// UpdateSKU 更新 SKU 资料与价格。
	UpdateSKU(context.Context, *v1.UpdateSKUReq) (*v1.UpdateSKURes, error)
	// SetSKUStatus 更新 SKU 启用状态。
	SetSKUStatus(context.Context, *v1.SetSKUStatusReq) (*v1.SetSKUStatusRes, error)
	// ListSpecGroups 列出规格组。
	ListSpecGroups(context.Context, *v1.ListSpecGroupsReq) (*v1.ListSpecGroupsRes, error)
	// UpdateSpecGroup 更新规格组。
	UpdateSpecGroup(context.Context, *v1.UpdateSpecGroupReq) (*v1.UpdateSpecGroupRes, error)
	// SetSpecGroupStatus 更新规格组启用状态。
	SetSpecGroupStatus(context.Context, *v1.SetSpecGroupStatusReq) (*v1.SetSpecGroupStatusRes, error)
	// UpdateSpecValue 更新规格值。
	UpdateSpecValue(context.Context, *v1.UpdateSpecValueReq) (*v1.UpdateSpecValueRes, error)
	// SetSpecValueStatus 更新规格值启用状态。
	SetSpecValueStatus(context.Context, *v1.SetSpecValueStatusReq) (*v1.SetSpecValueStatusRes, error)
	// ListModifierGroups 列出加料组。
	ListModifierGroups(context.Context, *v1.ListModifierGroupsReq) (*v1.ListModifierGroupsRes, error)
	// UpdateModifierGroup 更新加料组。
	UpdateModifierGroup(context.Context, *v1.UpdateModifierGroupReq) (*v1.UpdateModifierGroupRes, error)
	// SetModifierGroupStatus 更新加料组启用状态。
	SetModifierGroupStatus(context.Context, *v1.SetModifierGroupStatusReq) (*v1.SetModifierGroupStatusRes, error)
	// UpdateModifier 更新加料项。
	UpdateModifier(context.Context, *v1.UpdateModifierReq) (*v1.UpdateModifierRes, error)
	// SetModifierStatus 更新加料项启用状态。
	SetModifierStatus(context.Context, *v1.SetModifierStatusReq) (*v1.SetModifierStatusRes, error)
	// ListCombos 列出套餐。
	ListCombos(context.Context, *v1.ListCombosReq) (*v1.ListCombosRes, error)
	// GetComboDetail 获取套餐详情，含分组和选项。
	GetComboDetail(context.Context, *v1.GetComboDetailReq) (*v1.GetComboDetailRes, error)
	// UpdateCombo 更新套餐资料。
	UpdateCombo(context.Context, *v1.UpdateComboReq) (*v1.UpdateComboRes, error)
	// SetComboStatus 更新套餐启用状态。
	SetComboStatus(context.Context, *v1.SetComboStatusReq) (*v1.SetComboStatusRes, error)
	// UpdateComboGroup 更新套餐分组。
	UpdateComboGroup(context.Context, *v1.UpdateComboGroupReq) (*v1.UpdateComboGroupRes, error)
	// UpdateComboOption 更新套餐选项。
	UpdateComboOption(context.Context, *v1.UpdateComboOptionReq) (*v1.UpdateComboOptionRes, error)
	// SetComboOptionStatus 更新套餐选项启用状态。
	SetComboOptionStatus(context.Context, *v1.SetComboOptionStatusReq) (*v1.SetComboOptionStatusRes, error)
	// MarkStoreSKUSoldOut 将门店中的指定 SKU 标记为售罄。
	MarkStoreSKUSoldOut(context.Context, *v1.MarkStoreSKUSoldOutReq) (*v1.MarkStoreSKUSoldOutRes, error)
	// RestoreStoreSKUAvailability 恢复门店中指定 SKU 的可售状态。
	RestoreStoreSKUAvailability(context.Context, *v1.RestoreStoreSKUAvailabilityReq) (*v1.RestoreStoreSKUAvailabilityRes, error)
	// ListMenuPublications 列出菜单发布记录。
	ListMenuPublications(context.Context, *v1.ListMenuPublicationsReq) (*v1.ListMenuPublicationsRes, error)
	// GetPublishedMenuVersion 获取指定版本的已发布菜单。
	GetPublishedMenuVersion(context.Context, *v1.GetPublishedMenuVersionReq) (*v1.GetPublishedMenuVersionRes, error)
}
