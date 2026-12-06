package catalog

import (
	"context"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type SetSKUStockInput struct {
	TrackStock bool
	StockQty   float64
	WarnQty    *float64
	Remark     string
	// DefaultQty 为 nil 时保留原有默认库存；指向 0 时清除；大于 0 时更新。
	DefaultQty *float64
	// AutoRefill 为 nil 时保留原有自动补满开关。
	AutoRefill *bool
}

// systemDefaultStockQty 是系统统一的默认库存：每个商品（SKU）默认 88 份，开启自动补满而未单独设置默认库存时套用。
const systemDefaultStockQty = 88.0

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
	if !validStockQty(input.StockQty) || (input.WarnQty != nil && !validStockQty(*input.WarnQty)) ||
		(input.DefaultQty != nil && !validStockQty(*input.DefaultQty)) || utf8.RuneCountInString(remark) > 255 {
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
	// 默认库存与自动补满开关：未传（nil）时保留原值，避免旧入口保存库存时把新设置冲掉。
	var defaultQty *float64
	var autoRefill bool
	var lastRefilledOn string
	if current != nil {
		defaultQty = current.DefaultQty
		autoRefill = current.AutoRefill
		lastRefilledOn = current.LastRefilledOn
	}
	if input.DefaultQty != nil {
		if *input.DefaultQty == 0 {
			defaultQty = nil
		} else {
			value := *input.DefaultQty
			defaultQty = &value
		}
	}
	if input.AutoRefill != nil {
		autoRefill = *input.AutoRefill
	}
	if autoRefill && defaultQty == nil {
		// 未单独设置默认库存时套用系统默认值：每个商品默认库存 88 份。
		value := systemDefaultStockQty
		defaultQty = &value
	}
	stock := model.CatalogSKUStock{
		ID: stockID, TenantID: actor.TenantID, StoreID: storeID, SKUID: skuID,
		TrackStock: input.TrackStock, StockQty: input.StockQty, WarnQty: input.WarnQty,
		DefaultQty: defaultQty, AutoRefill: autoRefill, LastRefilledOn: lastRefilledOn,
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

// RunAutoStockRefill 执行一轮次日自动补满：把开启自动补满、当日尚未补满的库存补齐到默认库存。
// 数量已达到默认库存时只更新补满日期不写流水；返回本轮实际调整数量的库存条数。系统任务调用，不走门店授权。
func (s *Service) RunAutoStockRefill(ctx context.Context) (int, error) {
	if err := s.requireStocks(); err != nil {
		return 0, err
	}
	today := s.now().Format("2006-01-02")
	due, err := s.stocks.ListAutoRefillDue(ctx, today)
	if err != nil {
		return 0, preserveCode(err, "查询待补满库存")
	}
	refilled := 0
	for _, stock := range due {
		if stock.DefaultQty == nil {
			continue
		}
		before := stock.StockQty
		target := *stock.DefaultQty
		stock.StockQty = target
		stock.LastRefilledOn = today
		var movement *model.CatalogStockMovement
		if before != target {
			movement = &model.CatalogStockMovement{
				ID: s.newID(), TenantID: stock.TenantID, StoreID: stock.StoreID, SKUID: stock.SKUID,
				MovementType: "refill", ChangeQty: target - before,
				BeforeQty: before, AfterQty: target, Remark: "次日自动补满",
			}
		}
		if err := s.stocks.ApplyAutoRefill(ctx, stock, movement); err != nil {
			return refilled, preserveCode(err, "自动补满库存")
		}
		if movement != nil {
			refilled++
		}
	}
	return refilled, nil
}

// StartAutoRefillJob 启动库存自动补满的后台任务：启动时先跑一轮（覆盖停机跨日），之后每 15 分钟检查一次。
func StartAutoRefillJob(ctx context.Context, service *Service) {
	go func() {
		run := func() {
			count, err := service.RunAutoStockRefill(ctx)
			if err != nil {
				g.Log().Warningf(ctx, "库存自动补满失败：%v", err)
				return
			}
			if count > 0 {
				g.Log().Infof(ctx, "库存自动补满完成：%d 条", count)
			}
		}
		run()
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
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
