package platformcatalog

import (
	"context"

	"api-server/api/platform/catalog/v1"
	"api-server/internal/consts"
	"api-server/internal/model"
	catalogService "api-server/internal/service/catalog"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/frame/g"
)

// CreateCategory 以平台目标租户身份创建商品分类。
func (c *ControllerV1) CreateCategory(ctx context.Context, req *v1.CreateCategoryReq) (*v1.CreateCategoryRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateCategory(ctx, actor, actor.StoreID, catalogService.CreateCategoryInput{ParentID: req.ParentID, Code: req.Code, Name: req.Name, Description: req.Description, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateCategoryRes(*value)
	return &result, nil
}

// CreateUnit 以平台目标租户身份创建商品单位。
func (c *ControllerV1) CreateUnit(ctx context.Context, req *v1.CreateUnitReq) (*v1.CreateUnitRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateUnit(ctx, actor, actor.StoreID, catalogService.CreateUnitInput{Name: req.Name, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateUnitRes(*value)
	return &result, nil
}

// ListUnits 以平台目标租户身份列出商品单位。
func (c *ControllerV1) ListUnits(ctx context.Context, req *v1.ListUnitsReq) (*v1.ListUnitsRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListUnits(ctx, actor, actor.StoreID)
	if err != nil {
		return nil, err
	}
	return &v1.ListUnitsRes{Items: items}, nil
}

// GetCategory 以平台目标租户身份获取指定商品分类。
func (c *ControllerV1) GetCategory(ctx context.Context, req *v1.GetCategoryReq) (*v1.GetCategoryRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetCategory(ctx, actor, actor.StoreID, req.CategoryID)
	if err != nil {
		return nil, err
	}
	result := v1.GetCategoryRes(*value)
	return &result, nil
}

// CreateProduct 以平台目标租户身份创建商品。
func (c *ControllerV1) CreateProduct(ctx context.Context, req *v1.CreateProductReq) (*v1.CreateProductRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateProduct(ctx, actor, actor.StoreID, catalogService.CreateProductInput{CategoryID: req.CategoryID, Code: req.Code, Name: req.Name, Description: req.Description, ImageURL: req.ImageURL, ProductType: req.ProductType, UnitName: req.UnitName, UnitID: req.UnitID, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateProductRes(*value)
	return &result, nil
}

// GetProduct 以平台目标租户身份获取指定商品。
func (c *ControllerV1) GetProduct(ctx context.Context, req *v1.GetProductReq) (*v1.GetProductRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetProduct(ctx, actor, actor.StoreID, req.ProductID)
	if err != nil {
		return nil, err
	}
	result := v1.GetProductRes(*value)
	return &result, nil
}

// CreateSKU 以平台目标租户身份为商品创建 SKU。
func (c *ControllerV1) CreateSKU(ctx context.Context, req *v1.CreateSKUReq) (*v1.CreateSKURes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateSKU(ctx, actor, actor.StoreID, catalogService.CreateSKUInput{ProductID: req.ProductID, Code: req.Code, Name: req.Name, Barcode: req.Barcode, QuantityValue: req.QuantityValue, UnitID: req.UnitID, PriceAmount: req.PriceAmount, CostAmount: req.CostAmount, IsDefault: req.IsDefault, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateSKURes(*value)
	return &result, nil
}

// GetSKU 以平台目标租户身份获取指定 SKU。
func (c *ControllerV1) GetSKU(ctx context.Context, req *v1.GetSKUReq) (*v1.GetSKURes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetSKU(ctx, actor, actor.StoreID, req.SKUID)
	if err != nil {
		return nil, err
	}
	result := v1.GetSKURes(*value)
	return &result, nil
}

// CreateSpecGroup 以平台目标租户身份创建规格组。
func (c *ControllerV1) CreateSpecGroup(ctx context.Context, req *v1.CreateSpecGroupReq) (*v1.CreateSpecGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateSpecGroup(ctx, actor, actor.StoreID, catalogService.CreateSpecGroupInput{Code: req.Code, Name: req.Name, SelectionMode: req.SelectionMode, MinSelect: req.MinSelect, MaxSelect: req.MaxSelect, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateSpecGroupRes(*value)
	return &result, nil
}

// GetSpecGroup 以平台目标租户身份获取指定规格组。
func (c *ControllerV1) GetSpecGroup(ctx context.Context, req *v1.GetSpecGroupReq) (*v1.GetSpecGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetSpecGroup(ctx, actor, actor.StoreID, req.SpecGroupID)
	if err != nil {
		return nil, err
	}
	result := v1.GetSpecGroupRes(*value)
	return &result, nil
}

// CreateSpecValue 以平台目标租户身份在规格组下创建规格值。
func (c *ControllerV1) CreateSpecValue(ctx context.Context, req *v1.CreateSpecValueReq) (*v1.CreateSpecValueRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateSpecValue(ctx, actor, actor.StoreID, catalogService.CreateSpecValueInput{SpecGroupID: req.SpecGroupID, Code: req.Code, Name: req.Name, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateSpecValueRes(*value)
	return &result, nil
}

// GetSpecValue 以平台目标租户身份获取指定规格值。
func (c *ControllerV1) GetSpecValue(ctx context.Context, req *v1.GetSpecValueReq) (*v1.GetSpecValueRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetSpecValue(ctx, actor, actor.StoreID, req.SpecValueID)
	if err != nil {
		return nil, err
	}
	result := v1.GetSpecValueRes(*value)
	return &result, nil
}

// BindProductSpecGroup 以平台目标租户身份把规格组绑定到商品。
func (c *ControllerV1) BindProductSpecGroup(ctx context.Context, req *v1.BindProductSpecGroupReq) (*v1.BindProductSpecGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.BindProductSpecGroup(ctx, actor, actor.StoreID, catalogService.BindProductSpecGroupInput{ProductID: req.ProductID, SpecGroupID: req.SpecGroupID, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.BindProductSpecGroupRes(*value)
	return &result, nil
}

// BindSKUSpecValue 以平台目标租户身份把规格值绑定到 SKU。
func (c *ControllerV1) BindSKUSpecValue(ctx context.Context, req *v1.BindSKUSpecValueReq) (*v1.BindSKUSpecValueRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.BindSKUSpecValue(ctx, actor, actor.StoreID, catalogService.BindSKUSpecValueInput{SKUID: req.SKUID, SpecValueID: req.SpecValueID})
	if err != nil {
		return nil, err
	}
	result := v1.BindSKUSpecValueRes(*value)
	return &result, nil
}

// CreateModifierGroup 以平台目标租户身份创建加料组。
func (c *ControllerV1) CreateModifierGroup(ctx context.Context, req *v1.CreateModifierGroupReq) (*v1.CreateModifierGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateModifierGroup(ctx, actor, actor.StoreID, catalogService.CreateModifierGroupInput{Code: req.Code, Name: req.Name, MinSelect: req.MinSelect, MaxSelect: req.MaxSelect, AllowRepeat: req.AllowRepeat, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateModifierGroupRes(*value)
	return &result, nil
}

// GetModifierGroup 以平台目标租户身份获取指定加料组。
func (c *ControllerV1) GetModifierGroup(ctx context.Context, req *v1.GetModifierGroupReq) (*v1.GetModifierGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetModifierGroup(ctx, actor, actor.StoreID, req.ModifierGroupID)
	if err != nil {
		return nil, err
	}
	result := v1.GetModifierGroupRes(*value)
	return &result, nil
}

// CreateModifier 以平台目标租户身份在加料组下创建加料项。
func (c *ControllerV1) CreateModifier(ctx context.Context, req *v1.CreateModifierReq) (*v1.CreateModifierRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateModifier(ctx, actor, actor.StoreID, catalogService.CreateModifierInput{ModifierGroupID: req.ModifierGroupID, Code: req.Code, Name: req.Name, PriceAmount: req.PriceAmount, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateModifierRes(*value)
	return &result, nil
}

// GetModifier 以平台目标租户身份获取指定加料项。
func (c *ControllerV1) GetModifier(ctx context.Context, req *v1.GetModifierReq) (*v1.GetModifierRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetModifier(ctx, actor, actor.StoreID, req.ModifierID)
	if err != nil {
		return nil, err
	}
	result := v1.GetModifierRes(*value)
	return &result, nil
}

// BindProductModifierGroup 以平台目标租户身份把加料组绑定到商品。
func (c *ControllerV1) BindProductModifierGroup(ctx context.Context, req *v1.BindProductModifierGroupReq) (*v1.BindProductModifierGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.BindProductModifierGroup(ctx, actor, actor.StoreID, catalogService.BindProductModifierGroupInput{ProductID: req.ProductID, ModifierGroupID: req.ModifierGroupID, MinSelect: req.MinSelect, MaxSelect: req.MaxSelect, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.BindProductModifierGroupRes(*value)
	return &result, nil
}

// CreateCombo 以平台目标租户身份创建套餐。
func (c *ControllerV1) CreateCombo(ctx context.Context, req *v1.CreateComboReq) (*v1.CreateComboRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateCombo(ctx, actor, actor.StoreID, catalogService.CreateComboInput{ProductID: req.ProductID, Code: req.Code, Name: req.Name, PriceAmount: req.PriceAmount})
	if err != nil {
		return nil, err
	}
	result := v1.CreateComboRes(*value)
	return &result, nil
}

// GetCombo 以平台目标租户身份获取指定套餐。
func (c *ControllerV1) GetCombo(ctx context.Context, req *v1.GetComboReq) (*v1.GetComboRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetCombo(ctx, actor, actor.StoreID, req.ComboID)
	if err != nil {
		return nil, err
	}
	result := v1.GetComboRes(*value)
	return &result, nil
}

// CreateComboItem 以平台目标租户身份为套餐添加固定打包组成。
func (c *ControllerV1) CreateComboItem(ctx context.Context, req *v1.CreateComboItemReq) (*v1.CreateComboItemRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateComboItem(ctx, actor, actor.StoreID, catalogService.CreateComboItemInput{ComboID: req.ComboID, SKUID: req.SKUID, Quantity: req.Quantity, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateComboItemRes(*value)
	return &result, nil
}

// ListComboItems 以平台目标租户身份查询套餐的固定打包组成。
func (c *ControllerV1) ListComboItems(ctx context.Context, req *v1.ListComboItemsReq) (*v1.ListComboItemsRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	items, err := c.service.ListComboItems(ctx, actor, actor.StoreID, req.ComboID)
	if err != nil {
		return nil, err
	}
	return &v1.ListComboItemsRes{Items: items}, nil
}

// CreateComboGroup 以平台目标租户身份为套餐创建分组。
func (c *ControllerV1) CreateComboGroup(ctx context.Context, req *v1.CreateComboGroupReq) (*v1.CreateComboGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateComboGroup(ctx, actor, actor.StoreID, catalogService.CreateComboGroupInput{ComboID: req.ComboID, Name: req.Name, MinSelect: req.MinSelect, MaxSelect: req.MaxSelect, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateComboGroupRes(*value)
	return &result, nil
}

// GetComboGroup 以平台目标租户身份获取指定套餐分组。
func (c *ControllerV1) GetComboGroup(ctx context.Context, req *v1.GetComboGroupReq) (*v1.GetComboGroupRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetComboGroup(ctx, actor, actor.StoreID, req.ComboGroupID)
	if err != nil {
		return nil, err
	}
	result := v1.GetComboGroupRes(*value)
	return &result, nil
}

// CreateComboOption 以平台目标租户身份在套餐分组下创建选项。
func (c *ControllerV1) CreateComboOption(ctx context.Context, req *v1.CreateComboOptionReq) (*v1.CreateComboOptionRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.CreateComboOption(ctx, actor, actor.StoreID, catalogService.CreateComboOptionInput{ComboGroupID: req.ComboGroupID, SKUID: req.SKUID, PriceDeltaAmount: req.PriceDeltaAmount, IsDefault: req.IsDefault, SortOrder: req.SortOrder})
	if err != nil {
		return nil, err
	}
	result := v1.CreateComboOptionRes(*value)
	return &result, nil
}

// GetComboOption 以平台目标租户身份获取指定套餐选项。
func (c *ControllerV1) GetComboOption(ctx context.Context, req *v1.GetComboOptionReq) (*v1.GetComboOptionRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetComboOption(ctx, actor, actor.StoreID, req.ComboOptionID)
	if err != nil {
		return nil, err
	}
	result := v1.GetComboOptionRes(*value)
	return &result, nil
}

// GetStoreSKUOverride 以平台目标租户身份获取门店对指定 SKU 的覆盖设置。
func (c *ControllerV1) GetStoreSKUOverride(ctx context.Context, req *v1.GetStoreSKUOverrideReq) (*v1.GetStoreSKUOverrideRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetStoreSKUOverride(ctx, actor, req.StoreID, req.SKUID)
	if err != nil {
		return nil, err
	}
	result := v1.GetStoreSKUOverrideRes(*value)
	return &result, nil
}

// PutStoreSKUOverride 以平台目标租户身份设置门店对指定 SKU 的覆盖，例如售价或可售状态。
func (c *ControllerV1) PutStoreSKUOverride(ctx context.Context, req *v1.PutStoreSKUOverrideReq) (*v1.PutStoreSKUOverrideRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.PutStoreSKUOverride(ctx, actor, req.StoreID, req.SKUID, catalogService.PutStoreSKUOverrideInput{PriceAmount: req.PriceAmount, IsAvailable: req.IsAvailable})
	if err != nil {
		return nil, err
	}
	result := v1.PutStoreSKUOverrideRes(*value)
	return &result, nil
}

// GetDraftMenu 以平台目标租户身份获取尚未发布的草稿菜单。
func (c *ControllerV1) GetDraftMenu(ctx context.Context, req *v1.GetDraftMenuReq) (*v1.GetDraftMenuRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetDraftMenu(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	result := v1.GetDraftMenuRes(value)
	return &result, nil
}

// PublishMenu 以平台目标租户身份将菜单发布到指定门店并生成发布版本。
func (c *ControllerV1) PublishMenu(ctx context.Context, req *v1.PublishMenuReq) (*v1.PublishMenuRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.PublishMenu(ctx, actor, req.StoreID, g.RequestFromCtx(ctx).Header.Get("Idempotency-Key"))
	if err != nil {
		return nil, err
	}
	result := v1.PublishMenuRes(publicationResponse(*value))
	return &result, nil
}

// GetLatestPublishedMenu 以平台目标租户身份获取门店最新已发布的菜单。
func (c *ControllerV1) GetLatestPublishedMenu(ctx context.Context, req *v1.GetLatestPublishedMenuReq) (*v1.GetLatestPublishedMenuRes, error) {
	actor, err := c.selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetLatestPublishedMenu(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	result := v1.GetLatestPublishedMenuRes(publicationResponse(*value))
	return &result, nil
}

// selectedActor 从平台管理员与已启用的目标租户上下文解析可操作的门店执行者；门店无效时拒绝。
func (c *ControllerV1) selectedActor(ctx context.Context) (catalogService.Actor, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok {
		return catalogService.Actor{}, fail(consts.CodeUnauthenticated)
	}
	tenant, ok := appMiddleware.TargetTenantFromContext(ctx)
	if !ok || tenant.ID == "" || tenant.Status != 1 {
		return catalogService.Actor{}, fail(consts.CodeForbidden, "未建立可信目标租户上下文")
	}
	request := g.RequestFromCtx(ctx)
	storeID := request.GetRouter("storeId").String()
	store, err := c.management.ResolveActiveStore(ctx, tenant.ID, storeID)
	if err != nil {
		return catalogService.Actor{}, err
	}
	return catalogService.Actor{TenantID: tenant.ID, PlatformAdminID: claims.PlatformAdminID, StoreID: store.ID}, nil
}

// publicationResponse 把内部菜单发布记录转换成接口响应结构。
func publicationResponse(value model.MenuPublication) v1.MenuPublication {
	return v1.MenuPublication{ID: value.ID, StoreID: value.StoreID, Version: value.Version, IdempotencyKey: value.IdempotencyKey, Snapshot: value.Snapshot, SnapshotSHA256: value.SnapshotSHA256, PublishedBy: value.PublishedBy, PlatformPublishedBy: value.PlatformPublishedBy, PublishedAt: value.PublishedAt}
}
