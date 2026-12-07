package catalog

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// PublicStoreRepository 是公开菜单所需的门店校验可选仓储接口。
type PublicStoreRepository interface {
	// FindPublicStoreBrief 校验租户与门店均启用且门店属于该租户，返回门店名称；
	// 任一不满足返回空串（不区分原因，避免向未认证调用方泄露租户结构）。
	FindPublicStoreBrief(ctx context.Context, tenantID, storeID string) (string, error)
}

// publicStoreRepositoryOrNil 若仓储实现了公开门店接口则返回该实现，否则返回空。
func publicStoreRepositoryOrNil(repository Repository) PublicStoreRepository {
	stores, _ := repository.(PublicStoreRepository)
	return stores
}

// GetPublicMenu 返回顾客端公开菜单（免登录）：门店校验 → 最新已发布快照 → 叠加实时
// 沽清/库存 → 映射为小程序契约。价格全部来自服务端快照，菜单版本与桌码解析返回的
// menuVersion 同源（store_menu_publications 的版本号）。
func (s *Service) GetPublicMenu(ctx context.Context, tenantID, storeID string) (*model.PublicMenu, error) {
	tenantID, storeID = strings.TrimSpace(tenantID), strings.TrimSpace(storeID)
	if tenantID == "" || storeID == "" {
		return nil, fail(consts.CodeNotFound)
	}
	if s.publicStores == nil {
		return nil, fail(consts.CodeInternal)
	}
	storeName, err := s.publicStores.FindPublicStoreBrief(ctx, tenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "校验公开门店")
	}
	if storeName == "" {
		return nil, fail(consts.CodeNotFound)
	}
	publication, err := s.repository.FindLatestPublication(ctx, tenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "获取最新发布菜单")
	}
	if publication == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.applyLiveAvailability(ctx, tenantID, storeID, publication); err != nil {
		return nil, err
	}
	var snapshot model.MenuSnapshot
	if err := json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		return nil, gerror.WrapCode(consts.CodeInternal, err, "解析已发布菜单快照")
	}
	return publicMenuFromSnapshot(snapshot, model.PublicBrief{ID: storeID, Name: storeName}), nil
}

// publicMenuFromSnapshot 把发布快照（分类树）映射为顾客端契约（分类与商品平铺）。
func publicMenuFromSnapshot(snapshot model.MenuSnapshot, store model.PublicBrief) *model.PublicMenu {
	menu := &model.PublicMenu{
		Store:      store,
		Version:    strconv.FormatUint(snapshot.Version, 10),
		Categories: make([]model.PublicMenuCategory, 0, len(snapshot.Categories)),
		Products:   make([]model.PublicMenuProduct, 0),
	}
	for _, category := range snapshot.Categories {
		menu.Categories = append(menu.Categories, model.PublicMenuCategory{ID: category.ID, Name: category.Name, Sort: category.SortOrder})
		for _, product := range category.Products {
			menu.Products = append(menu.Products, publicProductFromSnapshot(category.ID, product))
		}
	}
	return menu
}

func publicProductFromSnapshot(categoryID string, product model.DraftMenuProduct) model.PublicMenuProduct {
	out := model.PublicMenuProduct{
		ID:             product.ID,
		Name:           product.Name,
		CategoryID:     categoryID,
		Type:           "single",
		SKUs:           make([]model.PublicMenuSKU, 0, len(product.SKUs)),
		SpecGroups:     make([]model.PublicMenuSpecGroup, 0, len(product.SpecGroups)),
		ModifierGroups: make([]model.PublicMenuModifierGroup, 0, len(product.ModifierGroups)),
	}
	if product.ProductType == "combo" {
		out.Type = "combo"
	}
	availableCount := 0
	for _, sku := range product.SKUs {
		available := sku.Available
		if sku.TrackStock && sku.StockQty != nil && *sku.StockQty <= 0 {
			available = false
		}
		if available {
			availableCount++
		}
		unitName := sku.UnitName
		if unitName == "" {
			unitName = product.UnitName
		}
		item := model.PublicMenuSKU{
			ID:            sku.ID,
			Name:          sku.Name,
			UnitName:      unitName,
			QuantityValue: sku.QuantityValue,
			Price:         sku.FinalPriceAmount,
			IsDefault:     sku.IsDefault,
			Available:     available,
		}
		if sku.TrackStock {
			item.Stock = sku.StockQty
		}
		out.SKUs = append(out.SKUs, item)
	}
	out.SoldOut = len(product.SKUs) == 0 || availableCount == 0
	for _, group := range product.SpecGroups {
		mapped := model.PublicMenuSpecGroup{ID: group.ID, Name: group.Name, Required: group.MinSelect > 0, Options: make([]model.PublicMenuSpecOption, 0, len(group.Values))}
		for _, value := range group.Values {
			mapped.Options = append(mapped.Options, model.PublicMenuSpecOption{ID: value.ID, Name: value.Name})
		}
		out.SpecGroups = append(out.SpecGroups, mapped)
	}
	for _, group := range product.ModifierGroups {
		mapped := model.PublicMenuModifierGroup{ID: group.ID, Name: group.Name, MaxSelect: group.MaxSelect, Items: make([]model.PublicMenuModifier, 0, len(group.Modifiers))}
		for _, modifier := range group.Modifiers {
			mapped.Items = append(mapped.Items, model.PublicMenuModifier{ID: modifier.ID, Name: modifier.Name, Price: modifier.PriceAmount})
		}
		out.ModifierGroups = append(out.ModifierGroups, mapped)
	}
	if product.Combo != nil {
		for _, item := range product.Combo.Items {
			out.ComboItems = append(out.ComboItems, model.PublicMenuComboItem{ProductName: item.ProductName, SKUName: item.Name, Qty: item.Quantity})
		}
	}
	return out
}
