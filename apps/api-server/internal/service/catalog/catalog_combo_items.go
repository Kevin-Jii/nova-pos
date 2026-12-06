package catalog

import (
	"context"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"
)

type CreateComboItemInput struct {
	ComboID   string
	SKUID     string
	Quantity  uint
	SortOrder int
}

type UpdateComboItemInput struct {
	SKUID     string
	Quantity  uint
	SortOrder int
}

// validateComboItemTarget 校验套餐组成项的引用：套餐必须存在，SKU 必须存在且所属商品不是套餐商品
// （套餐不能打包另一个套餐，也不能打包自身承载价格的 SKU）。
func (s *Service) validateComboItemTarget(ctx context.Context, tenantID, comboID, skuID string) (*model.CatalogCombo, *model.CatalogSKU, error) {
	combo, err := s.catalogCombos.GetCombo(ctx, tenantID, comboID)
	if err != nil {
		return nil, nil, preserveCode(err, "获取商品套餐")
	}
	if combo == nil {
		return nil, nil, fail(consts.CodeNotFound, "未找到套餐")
	}
	sku, err := s.repository.GetSKU(ctx, tenantID, skuID)
	if err != nil {
		return nil, nil, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return nil, nil, fail(consts.CodeInvalidRequest, "套餐组成 SKU 不存在")
	}
	product, err := s.repository.GetProduct(ctx, tenantID, sku.ProductID)
	if err != nil {
		return nil, nil, preserveCode(err, "获取商品")
	}
	if product != nil && product.ProductType == "combo" {
		return nil, nil, fail(consts.CodeInvalidRequest, "套餐不能打包套餐商品")
	}
	return combo, sku, nil
}

// CreateComboItem 校验写权限后为套餐添加一项固定打包组成。
func (s *Service) CreateComboItem(ctx context.Context, actor Actor, storeID string, input CreateComboItemInput) (*model.CatalogComboItem, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if err := s.requireComboItems(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ComboID) == "" || strings.TrimSpace(input.SKUID) == "" || input.Quantity == 0 {
		return nil, fail(consts.CodeInvalidRequest, "套餐组成无效")
	}
	if _, _, err := s.validateComboItemTarget(ctx, actor.TenantID, input.ComboID, input.SKUID); err != nil {
		return nil, err
	}
	item := model.CatalogComboItem{
		ID: s.newID(), TenantID: actor.TenantID, ComboID: input.ComboID, SKUID: input.SKUID,
		Quantity: input.Quantity, SortOrder: input.SortOrder,
	}
	if err := s.comboItems.CreateComboItem(ctx, item); err != nil {
		return nil, preserveCode(err, "创建套餐组成")
	}
	return &item, nil
}

// UpdateComboItem 校验写权限后更新套餐组成项的 SKU、数量和排序。
func (s *Service) UpdateComboItem(ctx context.Context, actor Actor, storeID, itemID string, input UpdateComboItemInput) (*model.CatalogComboItem, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if err := s.requireComboItems(); err != nil {
		return nil, err
	}
	item, err := s.comboItems.GetComboItem(ctx, actor.TenantID, itemID)
	if err != nil {
		return nil, preserveCode(err, "获取套餐组成")
	}
	if item == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if strings.TrimSpace(input.SKUID) == "" || input.Quantity == 0 {
		return nil, fail(consts.CodeInvalidRequest, "套餐组成无效")
	}
	if _, _, err = s.validateComboItemTarget(ctx, actor.TenantID, item.ComboID, input.SKUID); err != nil {
		return nil, err
	}
	item.SKUID = input.SKUID
	item.Quantity = input.Quantity
	item.SortOrder = input.SortOrder
	if err = s.comboItems.UpdateComboItem(ctx, *item); err != nil {
		return nil, preserveCode(err, "更新套餐组成")
	}
	return item, nil
}

// DeleteComboItem 校验写权限后删除套餐组成项。
func (s *Service) DeleteComboItem(ctx context.Context, actor Actor, storeID, itemID string) (*model.CatalogComboItem, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireComboItems(); err != nil {
		return nil, err
	}
	item, err := s.comboItems.GetComboItem(ctx, actor.TenantID, itemID)
	if err != nil {
		return nil, preserveCode(err, "获取套餐组成")
	}
	if item == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.comboItems.DeleteComboItem(ctx, actor.TenantID, itemID); err != nil {
		return nil, preserveCode(err, "删除套餐组成")
	}
	return item, nil
}

// ListComboItems 校验读权限后列出套餐的全部组成项，并附带 SKU 与商品展示信息。
func (s *Service) ListComboItems(ctx context.Context, actor Actor, storeID, comboID string) ([]model.CatalogComboItemDetail, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if err := s.requireComboItems(); err != nil {
		return nil, err
	}
	combo, err := s.catalogCombos.GetCombo(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐")
	}
	if combo == nil {
		return nil, fail(consts.CodeNotFound, "未找到套餐")
	}
	items, err := s.comboItems.ListComboItemsByCombo(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "查询套餐组成")
	}
	details := make([]model.CatalogComboItemDetail, 0, len(items))
	for _, item := range items {
		detail := model.CatalogComboItemDetail{CatalogComboItem: item}
		sku, err := s.repository.GetSKU(ctx, actor.TenantID, item.SKUID)
		if err != nil {
			return nil, preserveCode(err, "获取商品 SKU")
		}
		if sku != nil {
			detail.SKUCode = sku.Code
			detail.SKUName = sku.Name
			detail.ProductID = sku.ProductID
			product, err := s.repository.GetProduct(ctx, actor.TenantID, sku.ProductID)
			if err != nil {
				return nil, preserveCode(err, "获取商品")
			}
			if product != nil {
				detail.ProductCode = product.Code
				detail.ProductName = product.Name
				detail.UnitName = product.UnitName
			}
		}
		details = append(details, detail)
	}
	return details, nil
}
