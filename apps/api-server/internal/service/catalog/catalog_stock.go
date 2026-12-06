package catalog

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
)

type SetSKUStockInput struct {
	TrackStock bool
	StockQty   float64
	WarnQty    *float64
	Remark     string
}

// validStockQty 校验库存数量：非负、有限且最多 3 位小数（与 DECIMAL(12,3) 对齐）。
func validStockQty(value float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 999999999.999 {
		return false
	}
	return math.Abs(value*1000-math.Round(value*1000)) < 1e-6
}

// normalizeQuantityValue 规范化 SKU 数量值（如 80/160 克）：空或 0 视为未设置，其余须为合法的正数。
func normalizeQuantityValue(value *float64) (*float64, error) {
	if value == nil || *value == 0 {
		return nil, nil
	}
	if !validStockQty(*value) {
		return nil, fail(consts.CodeInvalidRequest, "数量值无效")
	}
	normalized := *value
	return &normalized, nil
}

// GetSKUStock 校验读权限后查询门店内指定 SKU 的库存；未建库存记录时返回未跟踪的零值。
func (s *Service) GetSKUStock(ctx context.Context, actor Actor, storeID, skuID string) (*model.CatalogSKUStock, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireStocks(); err != nil {
		return nil, err
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return nil, fail(consts.CodeNotFound)
	}
	stock, err := s.stocks.GetSKUStock(ctx, actor.TenantID, storeID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取 SKU 库存")
	}
	if stock == nil {
		return &model.CatalogSKUStock{TenantID: actor.TenantID, StoreID: storeID, SKUID: skuID}, nil
	}
	return stock, nil
}

// SetSKUStock 校验写权限后设置门店内指定 SKU 的库存。数量发生变化时在同一事务内追加一条流水：
// 首次建账为 init，之后为 adjust；只改跟踪开关或预警值时不记流水。
func (s *Service) SetSKUStock(ctx context.Context, actor Actor, storeID, skuID string, input SetSKUStockInput) (*model.CatalogSKUStock, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireStocks(); err != nil {
		return nil, err
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return nil, fail(consts.CodeNotFound)
	}
	remark := strings.TrimSpace(input.Remark)
	if !validStockQty(input.StockQty) || (input.WarnQty != nil && !validStockQty(*input.WarnQty)) || utf8.RuneCountInString(remark) > 255 {
		return nil, fail(consts.CodeInvalidRequest, "库存数量无效")
	}
	current, err := s.stocks.GetSKUStock(ctx, actor.TenantID, storeID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取 SKU 库存")
	}
	var before float64
	if current != nil {
		before = current.StockQty
	}
	stockID := s.newID()
	if current != nil && current.ID != "" {
		stockID = current.ID
	}
	stock := model.CatalogSKUStock{
		ID: stockID, TenantID: actor.TenantID, StoreID: storeID, SKUID: skuID,
		TrackStock: input.TrackStock, StockQty: input.StockQty, WarnQty: input.WarnQty,
	}
	var movement *model.CatalogStockMovement
	if current == nil || before != input.StockQty {
		movementType := "adjust"
		if current == nil {
			movementType = "init"
		}
		movement = &model.CatalogStockMovement{
			ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, SKUID: skuID,
			MovementType: movementType, ChangeQty: input.StockQty - before,
			BeforeQty: before, AfterQty: input.StockQty, Remark: remark,
			CreatedBy: actor.UserID, PlatformCreatedBy: actor.PlatformAdminID,
		}
	}
	if err = s.stocks.ApplySKUStock(ctx, stock, movement); err != nil {
		return nil, preserveCode(err, "设置 SKU 库存")
	}
	now := s.now().UTC()
	stock.UpdatedAt = &now
	return &stock, nil
}

// ListStockMovements 校验读权限后分页查询门店内指定 SKU 的库存流水。
func (s *Service) ListStockMovements(ctx context.Context, actor Actor, storeID, skuID string, page, pageSize int) (model.CatalogStockMovementPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.CatalogStockMovementPage{}, err
	}
	if err := s.requireStocks(); err != nil {
		return model.CatalogStockMovementPage{}, err
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return model.CatalogStockMovementPage{}, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return model.CatalogStockMovementPage{}, fail(consts.CodeNotFound)
	}
	page, pageSize = normalizePage(page, pageSize)
	result, err := s.stocks.ListStockMovements(ctx, actor.TenantID, storeID, skuID, page, pageSize)
	if err != nil {
		return model.CatalogStockMovementPage{}, preserveCode(err, "查询库存流水")
	}
	if result.Items == nil {
		result.Items = []model.CatalogStockMovement{}
	}
	return result, nil
}
