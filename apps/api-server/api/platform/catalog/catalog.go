package catalog

import (
	"context"

	"api-server/api/platform/catalog/v1"
)

// ICatalogV1 暴露平台管理员在可信目标租户和门店下的目录操作。
// 菜单发布使用独立 platform publisher 字段，不会伪装成租户用户。
type ICatalogV1 interface {
	CreateCategory(context.Context, *v1.CreateCategoryReq) (*v1.CreateCategoryRes, error)
	GetCategory(context.Context, *v1.GetCategoryReq) (*v1.GetCategoryRes, error)
	CreateProduct(context.Context, *v1.CreateProductReq) (*v1.CreateProductRes, error)
	GetProduct(context.Context, *v1.GetProductReq) (*v1.GetProductRes, error)
	CreateSKU(context.Context, *v1.CreateSKUReq) (*v1.CreateSKURes, error)
	GetSKU(context.Context, *v1.GetSKUReq) (*v1.GetSKURes, error)
	CreateSpecGroup(context.Context, *v1.CreateSpecGroupReq) (*v1.CreateSpecGroupRes, error)
	GetSpecGroup(context.Context, *v1.GetSpecGroupReq) (*v1.GetSpecGroupRes, error)
	CreateSpecValue(context.Context, *v1.CreateSpecValueReq) (*v1.CreateSpecValueRes, error)
	GetSpecValue(context.Context, *v1.GetSpecValueReq) (*v1.GetSpecValueRes, error)
	BindProductSpecGroup(context.Context, *v1.BindProductSpecGroupReq) (*v1.BindProductSpecGroupRes, error)
	BindSKUSpecValue(context.Context, *v1.BindSKUSpecValueReq) (*v1.BindSKUSpecValueRes, error)
	CreateModifierGroup(context.Context, *v1.CreateModifierGroupReq) (*v1.CreateModifierGroupRes, error)
	GetModifierGroup(context.Context, *v1.GetModifierGroupReq) (*v1.GetModifierGroupRes, error)
	CreateModifier(context.Context, *v1.CreateModifierReq) (*v1.CreateModifierRes, error)
	GetModifier(context.Context, *v1.GetModifierReq) (*v1.GetModifierRes, error)
	BindProductModifierGroup(context.Context, *v1.BindProductModifierGroupReq) (*v1.BindProductModifierGroupRes, error)
	CreateCombo(context.Context, *v1.CreateComboReq) (*v1.CreateComboRes, error)
	GetCombo(context.Context, *v1.GetComboReq) (*v1.GetComboRes, error)
	CreateComboGroup(context.Context, *v1.CreateComboGroupReq) (*v1.CreateComboGroupRes, error)
	GetComboGroup(context.Context, *v1.GetComboGroupReq) (*v1.GetComboGroupRes, error)
	CreateComboOption(context.Context, *v1.CreateComboOptionReq) (*v1.CreateComboOptionRes, error)
	GetComboOption(context.Context, *v1.GetComboOptionReq) (*v1.GetComboOptionRes, error)
	GetStoreSKUOverride(context.Context, *v1.GetStoreSKUOverrideReq) (*v1.GetStoreSKUOverrideRes, error)
	PutStoreSKUOverride(context.Context, *v1.PutStoreSKUOverrideReq) (*v1.PutStoreSKUOverrideRes, error)
	GetDraftMenu(context.Context, *v1.GetDraftMenuReq) (*v1.GetDraftMenuRes, error)
	PublishMenu(context.Context, *v1.PublishMenuReq) (*v1.PublishMenuRes, error)
	GetLatestPublishedMenu(context.Context, *v1.GetLatestPublishedMenuReq) (*v1.GetLatestPublishedMenuRes, error)
}
