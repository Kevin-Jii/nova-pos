package catalog

import (
	"context"
	"database/sql"
	"errors"

	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
)

// CreateUnit 创建单位主数据。
func (r *MySQLRepository) CreateUnit(ctx context.Context, unit model.CatalogUnit) error {
	_, err := dao.CatalogUnits.Ctx(ctx).Data(do.CatalogUnits{
		Id: unit.ID, TenantId: unit.TenantID, Code: unit.Code, Name: unit.Name,
		SortOrder: unit.SortOrder, Status: unit.Status,
	}).Insert()
	return catalogWriteError(err, "创建商品单位")
}

// GetUnit 按 ID 查询单位，不存在时返回空。
func (r *MySQLRepository) GetUnit(ctx context.Context, tenantID, unitID string) (*model.CatalogUnit, error) {
	var row entity.CatalogUnits
	err := dao.CatalogUnits.Ctx(ctx).Where(do.CatalogUnits{TenantId: tenantID, Id: unitID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品单位")
	}
	return unitFromEntity(row), nil
}

// ListUnits 列出全部单位（含停用），按排序、名称排列。
func (r *MySQLRepository) ListUnits(ctx context.Context, tenantID string) ([]model.CatalogUnit, error) {
	var rows []entity.CatalogUnits
	err := dao.CatalogUnits.Ctx(ctx).Where(do.CatalogUnits{TenantId: tenantID}).
		OrderAsc(dao.CatalogUnits.Columns().SortOrder).OrderAsc(dao.CatalogUnits.Columns().Name).Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品单位列表")
	}
	units := make([]model.CatalogUnit, 0, len(rows))
	for _, row := range rows {
		units = append(units, *unitFromEntity(row))
	}
	return units, nil
}

// UpdateUnit 更新单位名称与排序，并同步引用该单位的商品展示快照 unit_name。
func (r *MySQLRepository) UpdateUnit(ctx context.Context, unit model.CatalogUnit) error {
	return dao.CatalogUnits.Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		_, err := dao.CatalogUnits.Ctx(ctx).Data(do.CatalogUnits{
			Name: unit.Name, SortOrder: unit.SortOrder,
		}).Where(do.CatalogUnits{TenantId: unit.TenantID, Id: unit.ID}).Update()
		if err != nil {
			return catalogWriteError(err, "更新商品单位")
		}
		_, err = dao.CatalogProducts.Ctx(ctx).Data(do.CatalogProducts{UnitName: unit.Name}).
			Where(do.CatalogProducts{TenantId: unit.TenantID, UnitId: unit.ID}).Update()
		if err != nil {
			return catalogWriteError(err, "同步商品单位名称")
		}
		return nil
	})
}

// SetUnitStatus 更新单位的启用状态。
func (r *MySQLRepository) SetUnitStatus(ctx context.Context, tenantID, unitID string, status uint8) error {
	_, err := dao.CatalogUnits.Ctx(ctx).Data(do.CatalogUnits{Status: status}).
		Where(do.CatalogUnits{TenantId: tenantID, Id: unitID}).Update()
	return catalogWriteError(err, "更新商品单位状态")
}

// DeleteUnit 删除单位。
func (r *MySQLRepository) DeleteUnit(ctx context.Context, tenantID, unitID string) error {
	_, err := dao.CatalogUnits.Ctx(ctx).Where(do.CatalogUnits{TenantId: tenantID, Id: unitID}).Delete()
	return catalogWriteError(err, "删除商品单位")
}

// CountProductsUsingUnit 统计引用指定单位的商品数量。
func (r *MySQLRepository) CountProductsUsingUnit(ctx context.Context, tenantID, unitID string) (int, error) {
	total, err := dao.CatalogProducts.Ctx(ctx).Where(do.CatalogProducts{TenantId: tenantID, UnitId: unitID}).Count()
	if err != nil {
		return 0, gerror.Wrap(err, "统计单位引用")
	}
	return total, nil
}

// unitFromEntity 把单位数据实体转换为业务模型。
func unitFromEntity(row entity.CatalogUnits) *model.CatalogUnit {
	return &model.CatalogUnit{
		ID: row.Id, TenantID: row.TenantId, Code: row.Code, Name: row.Name,
		SortOrder: row.SortOrder, Status: uint8(row.Status),
	}
}
