package catalog

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

// GetSKUStock 查询门店内指定 SKU 的库存，不存在时返回空。
func (r *MySQLRepository) GetSKUStock(ctx context.Context, tenantID, storeID, skuID string) (*model.CatalogSKUStock, error) {
	var row entity.CatalogSkuStocks
	err := dao.CatalogSkuStocks.Ctx(ctx).Where(do.CatalogSkuStocks{TenantId: tenantID, StoreId: storeID, SkuId: skuID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询 SKU 库存")
	}
	return stockFromEntity(row), nil
}

// ListSKUStocksByStore 列出门店的全部库存记录。
func (r *MySQLRepository) ListSKUStocksByStore(ctx context.Context, tenantID, storeID string) ([]model.CatalogSKUStock, error) {
	var rows []entity.CatalogSkuStocks
	err := dao.CatalogSkuStocks.Ctx(ctx).Where(do.CatalogSkuStocks{TenantId: tenantID, StoreId: storeID}).Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询门店库存")
	}
	stocks := make([]model.CatalogSKUStock, 0, len(rows))
	for _, row := range rows {
		stocks = append(stocks, *stockFromEntity(row))
	}
	return stocks, nil
}

// ApplySKUStock 在一个事务内按（门店，SKU）新增或更新库存设置；movement 非空时同时追加库存流水。
func (r *MySQLRepository) ApplySKUStock(ctx context.Context, stock model.CatalogSKUStock, movement *model.CatalogStockMovement) error {
	return dao.CatalogSkuStocks.Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		var warn any
		if stock.WarnQty != nil {
			warn = *stock.WarnQty
		}
		var defaultQty any
		if stock.DefaultQty != nil {
			defaultQty = *stock.DefaultQty
		}
		track := 0
		if stock.TrackStock {
			track = 1
		}
		refill := 0
		if stock.AutoRefill {
			refill = 1
		}
		_, err := dao.CatalogSkuStocks.Ctx(ctx).Data(do.CatalogSkuStocks{
			Id: stock.ID, TenantId: stock.TenantID, StoreId: stock.StoreID, SkuId: stock.SKUID,
			TrackStock: track, StockQty: stock.StockQty, WarnQty: warn,
			DefaultQty: defaultQty, AutoRefill: refill,
		}).OnDuplicate(do.CatalogSkuStocks{
			TrackStock: track, StockQty: stock.StockQty, WarnQty: warn,
			DefaultQty: defaultQty, AutoRefill: refill,
		}).Save()
		if err != nil {
			return catalogWriteError(err, "写入 SKU 库存")
		}
		if movement != nil {
			_, err = dao.CatalogStockMovements.Ctx(ctx).Data(do.CatalogStockMovements{
				Id: movement.ID, TenantId: movement.TenantID, StoreId: movement.StoreID, SkuId: movement.SKUID,
				MovementType: movement.MovementType, ChangeQty: movement.ChangeQty,
				BeforeQty: movement.BeforeQty, AfterQty: movement.AfterQty, Remark: movement.Remark,
				CreatedBy: movement.CreatedBy, PlatformCreatedBy: movement.PlatformCreatedBy,
			}).Insert()
			if err != nil {
				return catalogWriteError(err, "写入库存流水")
			}
		}
		return nil
	})
}

// ListStockMovements 按时间倒序分页查询门店内指定 SKU 的库存流水。
func (r *MySQLRepository) ListStockMovements(ctx context.Context, tenantID, storeID, skuID string, page, pageSize int) (model.CatalogStockMovementPage, error) {
	where := do.CatalogStockMovements{TenantId: tenantID, StoreId: storeID, SkuId: skuID}
	total, err := dao.CatalogStockMovements.Ctx(ctx).Where(where).Count()
	if err != nil {
		return model.CatalogStockMovementPage{}, gerror.Wrap(err, "统计库存流水")
	}
	var rows []entity.CatalogStockMovements
	err = dao.CatalogStockMovements.Ctx(ctx).Where(where).
		OrderDesc(dao.CatalogStockMovements.Columns().CreatedAt).OrderDesc(dao.CatalogStockMovements.Columns().Id).
		Page(page, pageSize).Scan(&rows)
	if err != nil {
		return model.CatalogStockMovementPage{}, gerror.Wrap(err, "查询库存流水")
	}
	items := make([]model.CatalogStockMovement, 0, len(rows))
	for _, row := range rows {
		items = append(items, *stockMovementFromEntity(row))
	}
	return model.CatalogStockMovementPage{Items: items, Page: page, PageSize: pageSize, Total: total}, nil
}

// ListAutoRefillDue 跨租户列出开启自动补满、已设默认库存且当日尚未补满的库存。
func (r *MySQLRepository) ListAutoRefillDue(ctx context.Context, today string) ([]model.CatalogSKUStock, error) {
	columns := dao.CatalogSkuStocks.Columns()
	var rows []entity.CatalogSkuStocks
	err := dao.CatalogSkuStocks.Ctx(ctx).
		Where(columns.AutoRefill, 1).
		Where(columns.TrackStock, 1).
		WhereNotNull(columns.DefaultQty).
		Where("(last_refilled_on IS NULL OR last_refilled_on < ?)", today).
		Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询待补满库存")
	}
	stocks := make([]model.CatalogSKUStock, 0, len(rows))
	for _, row := range rows {
		stocks = append(stocks, *stockFromEntity(row))
	}
	return stocks, nil
}

// ApplyAutoRefill 在一个事务内把库存更新为补满后的状态（数量与补满日期）；movement 非空时追加 refill 流水。
func (r *MySQLRepository) ApplyAutoRefill(ctx context.Context, stock model.CatalogSKUStock, movement *model.CatalogStockMovement) error {
	return dao.CatalogSkuStocks.Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		_, err := dao.CatalogSkuStocks.Ctx(ctx).
			Where(do.CatalogSkuStocks{Id: stock.ID}).
			Data(do.CatalogSkuStocks{StockQty: stock.StockQty, LastRefilledOn: gtime.NewFromStr(stock.LastRefilledOn)}).
			Update()
		if err != nil {
			return catalogWriteError(err, "写入自动补满库存")
		}
		if movement != nil {
			_, err = dao.CatalogStockMovements.Ctx(ctx).Data(do.CatalogStockMovements{
				Id: movement.ID, TenantId: movement.TenantID, StoreId: movement.StoreID, SkuId: movement.SKUID,
				MovementType: movement.MovementType, ChangeQty: movement.ChangeQty,
				BeforeQty: movement.BeforeQty, AfterQty: movement.AfterQty, Remark: movement.Remark,
				CreatedBy: movement.CreatedBy, PlatformCreatedBy: movement.PlatformCreatedBy,
			}).Insert()
			if err != nil {
				return catalogWriteError(err, "写入库存流水")
			}
		}
		return nil
	})
}

// stockFromEntity 把库存数据实体转换为业务模型。warn_qty 为 SQL NULL 时 WarnQty 为空。
func stockFromEntity(row entity.CatalogSkuStocks) *model.CatalogSKUStock {
	stock := &model.CatalogSKUStock{
		ID: row.Id, TenantID: row.TenantId, StoreID: row.StoreId, SKUID: row.SkuId,
		TrackStock: row.TrackStock != 0, StockQty: row.StockQty, AutoRefill: row.AutoRefill != 0,
	}
	// 实体层把可空 DECIMAL 映射为 float64，无法区分 NULL 与 0；预警值为 0 视为未设置。
	if row.WarnQty > 0 {
		warn := row.WarnQty
		stock.WarnQty = &warn
	}
	// 默认库存同理：0 视为未设置。
	if row.DefaultQty > 0 {
		defaultQty := row.DefaultQty
		stock.DefaultQty = &defaultQty
	}
	if row.LastRefilledOn != nil {
		stock.LastRefilledOn = row.LastRefilledOn.Format("Y-m-d")
	}
	if row.UpdatedAt != nil {
		updated := row.UpdatedAt.Time
		stock.UpdatedAt = &updated
	}
	return stock
}

// stockMovementFromEntity 把库存流水数据实体转换为业务模型。
func stockMovementFromEntity(row entity.CatalogStockMovements) *model.CatalogStockMovement {
	movement := &model.CatalogStockMovement{
		ID: row.Id, TenantID: row.TenantId, StoreID: row.StoreId, SKUID: row.SkuId,
		MovementType: row.MovementType, ChangeQty: row.ChangeQty,
		BeforeQty: row.BeforeQty, AfterQty: row.AfterQty, Remark: row.Remark,
		CreatedBy: row.CreatedBy, PlatformCreatedBy: row.PlatformCreatedBy,
	}
	if row.CreatedAt != nil {
		movement.CreatedAt = row.CreatedAt.Time
	} else {
		movement.CreatedAt = time.Time{}
	}
	return movement
}
