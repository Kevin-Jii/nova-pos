package catalog

import (
	"context"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// CatalogUnitRepository 是单位主数据的可选仓储接口。
//
// 单位是租户级主数据（克/瓶/杯/份…），商品通过 UnitID 引用；
// catalog_products.unit_name 只作展示快照，保存商品时按单位主数据同步。
type CatalogUnitRepository interface {
	// CreateUnit 创建单位。
	CreateUnit(ctx context.Context, unit model.CatalogUnit) error
	// GetUnit 按 ID 查询单位。
	GetUnit(ctx context.Context, tenantID, unitID string) (*model.CatalogUnit, error)
	// ListUnits 列出全部单位（含停用），按排序与名称排列。
	ListUnits(ctx context.Context, tenantID string) ([]model.CatalogUnit, error)
	// UpdateUnit 更新单位的名称与排序。
	UpdateUnit(ctx context.Context, unit model.CatalogUnit) error
	// SetUnitStatus 更新单位的启用状态。
	SetUnitStatus(ctx context.Context, tenantID, unitID string, status uint8) error
	// DeleteUnit 删除单位。
	DeleteUnit(ctx context.Context, tenantID, unitID string) error
	// CountProductsUsingUnit 统计引用指定单位的商品数量。
	CountProductsUsingUnit(ctx context.Context, tenantID, unitID string) (int, error)
}

// unitRepositoryOrNil 若仓储实现了单位接口则返回该实现，否则返回空。
func unitRepositoryOrNil(repository Repository) CatalogUnitRepository {
	units, _ := repository.(CatalogUnitRepository)
	return units
}

// requireUnits 确认单位仓储可用，否则返回内部错误。
func (s *Service) requireUnits() error {
	if s.units == nil {
		return fail(consts.CodeInternal, "商品单位存储库不可用")
	}
	return nil
}

// resolveUnit 解析商品保存时的单位：传了 UnitID 时以主数据为准（必须存在且启用），
// 名称取主数据名称写入展示快照；未传 UnitID 时沿用自由文本名称（兼容旧调用方）。
func (s *Service) resolveUnit(ctx context.Context, tenantID, unitID, unitName string) (string, string, error) {
	unitID = strings.TrimSpace(unitID)
	if unitID != "" {
		if err := s.requireUnits(); err != nil {
			return "", "", err
		}
		unit, err := s.units.GetUnit(ctx, tenantID, unitID)
		if err != nil {
			return "", "", preserveCode(err, "获取商品单位")
		}
		if unit == nil {
			return "", "", fail(consts.CodeInvalidRequest, "商品单位不存在")
		}
		if unit.Status != catalogStatusActive {
			return "", "", fail(consts.CodeInvalidRequest, "商品单位已停用")
		}
		return unit.ID, unit.Name, nil
	}
	name := strings.TrimSpace(unitName)
	if utf8.RuneCountInString(name) > 32 {
		return "", "", fail(consts.CodeInvalidRequest, "商品单位不能超过 32 个字符")
	}
	return "", name, nil
}

type CreateUnitInput struct {
	Name      string
	SortOrder int
}

type UpdateUnitInput struct {
	Name      string
	SortOrder int
}

// ListUnits 校验读权限后列出全部单位。
func (s *Service) ListUnits(ctx context.Context, actor Actor, storeID string) ([]model.CatalogUnit, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireUnits(); err != nil {
		return nil, err
	}
	units, err := s.units.ListUnits(ctx, actor.TenantID)
	if err != nil {
		return nil, preserveCode(err, "查询商品单位列表")
	}
	if units == nil {
		units = []model.CatalogUnit{}
	}
	return units, nil
}

// CreateUnit 校验写权限后创建单位，编码由服务端自动生成。
func (s *Service) CreateUnit(ctx context.Context, actor Actor, storeID string, input CreateUnitInput) (*model.CatalogUnit, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireUnits(); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 32 {
		return nil, fail(consts.CodeInvalidRequest, "单位名称无效")
	}
	unitID := s.newID()
	unit := model.CatalogUnit{
		ID: unitID, TenantID: actor.TenantID,
		Code: "unit-" + autoCodeSuffix(unitID), Name: name,
		SortOrder: input.SortOrder, Status: catalogStatusActive,
	}
	if err := s.units.CreateUnit(ctx, unit); err != nil {
		return nil, preserveCode(err, "创建商品单位")
	}
	return &unit, nil
}

// UpdateUnit 校验写权限后更新单位名称与排序；改名会同步引用该单位的商品展示快照。
func (s *Service) UpdateUnit(ctx context.Context, actor Actor, storeID, unitID string, input UpdateUnitInput) (*model.CatalogUnit, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireUnits(); err != nil {
		return nil, err
	}
	unit, err := s.units.GetUnit(ctx, actor.TenantID, unitID)
	if err != nil {
		return nil, preserveCode(err, "获取商品单位")
	}
	if unit == nil {
		return nil, fail(consts.CodeNotFound)
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 32 {
		return nil, fail(consts.CodeInvalidRequest, "单位名称无效")
	}
	unit.Name = name
	unit.SortOrder = input.SortOrder
	if err = s.units.UpdateUnit(ctx, *unit); err != nil {
		return nil, preserveCode(err, "更新商品单位")
	}
	return unit, nil
}

// SetUnitStatus 校验写权限后启用或停用单位。
func (s *Service) SetUnitStatus(ctx context.Context, actor Actor, storeID, unitID string, status uint8) (*model.CatalogUnit, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireUnits(); err != nil {
		return nil, err
	}
	if !validCatalogStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "单位状态无效")
	}
	unit, err := s.units.GetUnit(ctx, actor.TenantID, unitID)
	if err != nil {
		return nil, preserveCode(err, "获取商品单位")
	}
	if unit == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.units.SetUnitStatus(ctx, actor.TenantID, unitID, status); err != nil {
		return nil, preserveCode(err, "更新商品单位状态")
	}
	unit.Status = status
	return unit, nil
}

// DeleteUnit 校验写权限后删除单位；仍被商品引用时拒绝删除。
func (s *Service) DeleteUnit(ctx context.Context, actor Actor, storeID, unitID string) error {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return err
	}
	if err := s.requireUnits(); err != nil {
		return err
	}
	unit, err := s.units.GetUnit(ctx, actor.TenantID, unitID)
	if err != nil {
		return preserveCode(err, "获取商品单位")
	}
	if unit == nil {
		return fail(consts.CodeNotFound)
	}
	count, err := s.units.CountProductsUsingUnit(ctx, actor.TenantID, unitID)
	if err != nil {
		return preserveCode(err, "检查单位引用")
	}
	if count > 0 {
		return fail(consts.CodeConflict, "该单位仍被商品使用，不能删除，请先修改商品的单位或停用该单位")
	}
	if err = s.units.DeleteUnit(ctx, actor.TenantID, unitID); err != nil {
		return preserveCode(err, "删除商品单位")
	}
	return nil
}
