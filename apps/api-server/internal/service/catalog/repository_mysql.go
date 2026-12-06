package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

const activeCatalogStatus = 1

type MySQLRepository struct{}

// NewMySQLRepository 构造商品目录模块的 MySQL 仓储。
func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

// CreateCategory 插入一条商品分类记录，空的上级分类写入 SQL NULL。
func (r *MySQLRepository) CreateCategory(ctx context.Context, value model.CatalogCategory) error {
	parentID := any(nil)
	if value.ParentID != "" {
		parentID = value.ParentID
	}
	_, err := dao.CatalogCategories.Ctx(ctx).Data(do.CatalogCategories{
		Id: value.ID, TenantId: value.TenantID, ParentId: parentID, Code: value.Code,
		Name: value.Name, Description: value.Description, SortOrder: value.SortOrder, Status: value.Status,
	}).Insert()
	return catalogWriteError(err, "写入商品分类")
}

// GetCategory 按租户和 ID 查询商品分类，不存在时返回空。
func (r *MySQLRepository) GetCategory(ctx context.Context, tenantID, categoryID string) (*model.CatalogCategory, error) {
	var row entity.CatalogCategories
	err := dao.CatalogCategories.Ctx(ctx).Where(do.CatalogCategories{TenantId: tenantID, Id: categoryID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品分类")
	}
	return categoryFromEntity(row), nil
}

// CreateProduct 插入一条商品记录。
func (r *MySQLRepository) CreateProduct(ctx context.Context, value model.CatalogProduct) error {
	_, err := dao.CatalogProducts.Ctx(ctx).Data(do.CatalogProducts{
		Id: value.ID, TenantId: value.TenantID, CategoryId: value.CategoryID, Code: value.Code,
		Name: value.Name, Description: value.Description, ImageUrl: value.ImageURL,
		ProductType: value.ProductType, UnitName: value.UnitName, UnitId: value.UnitID, SortOrder: value.SortOrder, Status: value.Status,
	}).Insert()
	return catalogWriteError(err, "写入商品")
}

// GetProduct 按租户和 ID 查询商品，不存在时返回空。
func (r *MySQLRepository) GetProduct(ctx context.Context, tenantID, productID string) (*model.CatalogProduct, error) {
	var row entity.CatalogProducts
	err := dao.CatalogProducts.Ctx(ctx).Where(do.CatalogProducts{TenantId: tenantID, Id: productID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品")
	}
	return productFromEntity(row), nil
}

// CreateSKU 插入一条 SKU 记录，空的成本和条码写入 SQL NULL。
func (r *MySQLRepository) CreateSKU(ctx context.Context, value model.CatalogSKU) error {
	var cost any
	if value.CostAmount != nil {
		cost = *value.CostAmount
	}
	barcode := any(nil)
	if value.Barcode != "" {
		barcode = value.Barcode
	}
	var quantity any
	if value.QuantityValue != nil {
		quantity = *value.QuantityValue
	}
	var unitID any
	if value.UnitID != "" {
		unitID = value.UnitID
	}
	_, err := dao.CatalogSkus.Ctx(ctx).Data(do.CatalogSkus{
		Id: value.ID, TenantId: value.TenantID, ProductId: value.ProductID, Code: value.Code,
		Name: value.Name, QuantityValue: quantity, UnitId: unitID, UnitName: value.UnitName, Barcode: barcode, PriceAmount: value.PriceAmount, CostAmount: cost,
		IsDefault: value.IsDefault, SortOrder: value.SortOrder, Status: value.Status,
	}).Insert()
	return catalogWriteError(err, "写入商品 SKU")
}

// GetSKU 按租户和 ID 查询 SKU，不存在时返回空。
func (r *MySQLRepository) GetSKU(ctx context.Context, tenantID, skuID string) (*model.CatalogSKU, error) {
	var row struct {
		Id            string   `orm:"id"`
		TenantId      string   `orm:"tenant_id"`
		ProductId     string   `orm:"product_id"`
		Code          string   `orm:"code"`
		Name          string   `orm:"name"`
		QuantityValue *float64 `orm:"quantity_value"`
		UnitId        *string  `orm:"unit_id"`
		UnitName      string   `orm:"unit_name"`
		Barcode       *string  `orm:"barcode"`
		PriceAmount   int64    `orm:"price_amount"`
		CostAmount    *int64   `orm:"cost_amount"`
		IsDefault     int      `orm:"is_default"`
		SortOrder     int      `orm:"sort_order"`
		Status        uint     `orm:"status"`
	}
	err := dao.CatalogSkus.Ctx(ctx).Where(do.CatalogSkus{TenantId: tenantID, Id: skuID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品 SKU")
	}
	barcode := ""
	if row.Barcode != nil {
		barcode = *row.Barcode
	}
	unitID := ""
	if row.UnitId != nil {
		unitID = *row.UnitId
	}
	return &model.CatalogSKU{ID: row.Id, TenantID: row.TenantId, ProductID: row.ProductId, Code: row.Code,
		Name: row.Name, Barcode: barcode, QuantityValue: row.QuantityValue, UnitID: unitID, UnitName: row.UnitName, PriceAmount: row.PriceAmount, CostAmount: row.CostAmount,
		IsDefault: row.IsDefault == 1, SortOrder: row.SortOrder, Status: uint8(row.Status)}, nil
}

// CreateSpecGroup 插入一条规格组记录。
func (r *MySQLRepository) CreateSpecGroup(ctx context.Context, value model.CatalogSpecGroup) error {
	_, err := dao.CatalogSpecGroups.Ctx(ctx).Data(do.CatalogSpecGroups{
		Id: value.ID, TenantId: value.TenantID, Code: value.Code, Name: value.Name,
		SelectionMode: value.SelectionMode, MinSelect: value.MinSelect, MaxSelect: value.MaxSelect,
		SortOrder: value.SortOrder, Status: value.Status,
	}).Insert()
	return catalogWriteError(err, "写入商品规格组")
}

// GetSpecGroup 按租户和 ID 查询规格组，不存在时返回空。
func (r *MySQLRepository) GetSpecGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogSpecGroup, error) {
	var row entity.CatalogSpecGroups
	err := dao.CatalogSpecGroups.Ctx(ctx).Where(do.CatalogSpecGroups{TenantId: tenantID, Id: groupID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品规格组")
	}
	return specGroupFromEntity(row), nil
}

// CreateSpecValue 插入一条规格值记录。
func (r *MySQLRepository) CreateSpecValue(ctx context.Context, value model.CatalogSpecValue) error {
	_, err := dao.CatalogSpecValues.Ctx(ctx).Data(do.CatalogSpecValues{
		Id: value.ID, TenantId: value.TenantID, SpecGroupId: value.SpecGroupID,
		Code: value.Code, Name: value.Name, SortOrder: value.SortOrder, Status: value.Status,
	}).Insert()
	return catalogWriteError(err, "写入商品规格值")
}

// GetSpecValue 按租户和 ID 查询规格值，不存在时返回空。
func (r *MySQLRepository) GetSpecValue(ctx context.Context, tenantID, valueID string) (*model.CatalogSpecValue, error) {
	var row entity.CatalogSpecValues
	err := dao.CatalogSpecValues.Ctx(ctx).Where(do.CatalogSpecValues{TenantId: tenantID, Id: valueID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品规格值")
	}
	return specValueFromEntity(row), nil
}

// BindProductSpecGroup 插入商品与规格组的绑定关系。
func (r *MySQLRepository) BindProductSpecGroup(ctx context.Context, value model.CatalogProductSpecGroup) error {
	_, err := dao.CatalogProductSpecGroups.Ctx(ctx).Data(do.CatalogProductSpecGroups{
		TenantId: value.TenantID, ProductId: value.ProductID,
		SpecGroupId: value.SpecGroupID, SortOrder: value.SortOrder,
	}).Insert()
	return catalogWriteError(err, "写入商品规格组绑定关系")
}

// BindSKUSpecValue 在事务中校验 SKU 与规格组归属后绑定规格值，并处理单选冲突。
func (r *MySQLRepository) BindSKUSpecValue(ctx context.Context, value model.CatalogSKUSpecValue) error {
	return dao.CatalogSkuSpecValues.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var target struct {
			ProductId     string `orm:"product_id"`
			SpecGroupId   string `orm:"spec_group_id"`
			SelectionMode string `orm:"selection_mode"`
		}
		err := tx.Ctx(ctx).GetScan(&target,
			"SELECT s.product_id,v.spec_group_id,g.selection_mode FROM catalog_skus s "+
				"JOIN catalog_spec_values v ON v.tenant_id=s.tenant_id AND v.id=? "+
				"JOIN catalog_spec_groups g ON g.tenant_id=v.tenant_id AND g.id=v.spec_group_id "+
				"JOIN catalog_product_spec_groups pg ON pg.tenant_id=s.tenant_id AND pg.product_id=s.product_id AND pg.spec_group_id=v.spec_group_id "+
				"WHERE s.tenant_id=? AND s.id=? FOR UPDATE",
			value.SpecValueID, value.TenantID, value.SKUID)
		if errors.Is(err, sql.ErrNoRows) || target.ProductId == "" {
			return fail(consts.CodeNotFound, "未找到 SKU、规格值或商品规格绑定关系")
		}
		if err != nil {
			return gerror.Wrap(err, "校验 SKU 规格值绑定关系")
		}
		if target.SelectionMode == "single" {
			var existing struct {
				SpecValueId string `orm:"spec_value_id"`
			}
			err = tx.Ctx(ctx).GetScan(&existing,
				"SELECT sv.spec_value_id FROM catalog_sku_spec_values sv "+
					"JOIN catalog_spec_values v ON v.tenant_id=sv.tenant_id AND v.id=sv.spec_value_id "+
					"WHERE sv.tenant_id=? AND sv.sku_id=? AND v.spec_group_id=? LIMIT 1 FOR UPDATE",
				value.TenantID, value.SKUID, target.SpecGroupId)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return gerror.Wrap(err, "检查现有 SKU 规格值")
			}
			if existing.SpecValueId != "" && existing.SpecValueId != value.SpecValueID {
				return fail(consts.CodeConflict, "单选规格组不能为同一 SKU 绑定多个规格值")
			}
		}
		_, err = tx.Model(dao.CatalogSkuSpecValues.Table()).Safe().Ctx(ctx).Data(do.CatalogSkuSpecValues{
			TenantId: value.TenantID, SkuId: value.SKUID, SpecValueId: value.SpecValueID,
		}).Insert()
		return catalogWriteError(err, "写入 SKU 规格值绑定关系")
	})
}

// CreateModifierGroup 插入一条加料分组记录。
func (r *MySQLRepository) CreateModifierGroup(ctx context.Context, value model.CatalogModifierGroup) error {
	_, err := dao.CatalogModifierGroups.Ctx(ctx).Data(do.CatalogModifierGroups{
		Id: value.ID, TenantId: value.TenantID, Code: value.Code, Name: value.Name,
		MinSelect: value.MinSelect, MaxSelect: value.MaxSelect, AllowRepeat: value.AllowRepeat,
		SortOrder: value.SortOrder, Status: value.Status,
	}).Insert()
	return catalogWriteError(err, "写入商品加料组")
}

// GetModifierGroup 按租户和 ID 查询加料分组，不存在时返回空。
func (r *MySQLRepository) GetModifierGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogModifierGroup, error) {
	var row entity.CatalogModifierGroups
	err := dao.CatalogModifierGroups.Ctx(ctx).Where(do.CatalogModifierGroups{TenantId: tenantID, Id: groupID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品加料组")
	}
	return modifierGroupFromEntity(row), nil
}

// CreateModifier 插入一条加料项记录。
func (r *MySQLRepository) CreateModifier(ctx context.Context, value model.CatalogModifier) error {
	_, err := dao.CatalogModifiers.Ctx(ctx).Data(do.CatalogModifiers{
		Id: value.ID, TenantId: value.TenantID, ModifierGroupId: value.ModifierGroupID,
		Code: value.Code, Name: value.Name, PriceAmount: value.PriceAmount,
		SortOrder: value.SortOrder, Status: value.Status,
	}).Insert()
	return catalogWriteError(err, "写入商品加料项")
}

// GetModifier 按租户和 ID 查询加料项，不存在时返回空。
func (r *MySQLRepository) GetModifier(ctx context.Context, tenantID, modifierID string) (*model.CatalogModifier, error) {
	var row entity.CatalogModifiers
	err := dao.CatalogModifiers.Ctx(ctx).Where(do.CatalogModifiers{TenantId: tenantID, Id: modifierID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品加料项")
	}
	return modifierFromEntity(row), nil
}

// BindProductModifierGroup 在事务中校验加料分组后绑定到指定商品。
func (r *MySQLRepository) BindProductModifierGroup(ctx context.Context, value model.CatalogProductModifierGroup) error {
	return dao.CatalogProductModifierGroups.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var group entity.CatalogModifierGroups
		err := tx.Ctx(ctx).GetScan(&group,
			"SELECT id,tenant_id,min_select,max_select FROM catalog_modifier_groups WHERE tenant_id=? AND id=? FOR UPDATE",
			value.TenantID, value.ModifierGroupID)
		if errors.Is(err, sql.ErrNoRows) || group.Id == "" {
			return fail(consts.CodeNotFound, "未找到加料组")
		}
		if err != nil {
			return gerror.Wrap(err, "查询加料组默认配置")
		}
		effectiveMin, effectiveMax := group.MinSelect, group.MaxSelect
		var minSelect, maxSelect any
		if value.MinSelect != nil {
			effectiveMin = *value.MinSelect
			minSelect = *value.MinSelect
		}
		if value.MaxSelect != nil {
			effectiveMax = *value.MaxSelect
			maxSelect = *value.MaxSelect
		}
		if effectiveMax < effectiveMin {
			return fail(consts.CodeInvalidRequest, "加料有效选择范围无效")
		}
		_, err = tx.Model(dao.CatalogProductModifierGroups.Table()).Safe().Ctx(ctx).Data(do.CatalogProductModifierGroups{
			TenantId: value.TenantID, ProductId: value.ProductID, ModifierGroupId: value.ModifierGroupID,
			MinSelect: minSelect, MaxSelect: maxSelect, SortOrder: value.SortOrder,
		}).Insert()
		return catalogWriteError(err, "写入商品加料组绑定关系")
	})
}

// CreateCombo 在事务中确认商品为套餐类型后插入套餐记录。
func (r *MySQLRepository) CreateCombo(ctx context.Context, value model.CatalogCombo) error {
	return dao.CatalogCombos.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var product struct {
			ID          string `orm:"id"`
			ProductType string `orm:"product_type"`
		}
		err := tx.Ctx(ctx).GetScan(&product,
			"SELECT id,product_type FROM catalog_products WHERE tenant_id=? AND id=? FOR UPDATE",
			value.TenantID, value.ProductID)
		if errors.Is(err, sql.ErrNoRows) || product.ID == "" {
			return fail(consts.CodeNotFound, "未找到套餐商品")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定套餐商品")
		}
		if product.ProductType != "combo" {
			return fail(consts.CodeInvalidRequest, "套餐商品的 product_type 必须为 combo")
		}
		_, err = tx.Model(dao.CatalogCombos.Table()).Safe().Ctx(ctx).Data(do.CatalogCombos{
			Id: value.ID, TenantId: value.TenantID, ProductId: value.ProductID,
			Code: value.Code, Name: value.Name, PriceAmount: value.PriceAmount, Status: value.Status,
		}).Insert()
		return catalogWriteError(err, "写入商品套餐")
	})
}

// GetCombo 按租户和 ID 查询套餐，不存在时返回空。
func (r *MySQLRepository) GetCombo(ctx context.Context, tenantID, comboID string) (*model.CatalogCombo, error) {
	var row entity.CatalogCombos
	err := dao.CatalogCombos.Ctx(ctx).Where(do.CatalogCombos{TenantId: tenantID, Id: comboID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品套餐")
	}
	return comboFromEntity(row), nil
}

// CreateComboGroup 在事务中确认套餐存在后插入套餐分组。
func (r *MySQLRepository) CreateComboGroup(ctx context.Context, value model.CatalogComboGroup) error {
	return dao.CatalogComboGroups.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var combo struct {
			ID string `orm:"id"`
		}
		err := tx.Ctx(ctx).GetScan(&combo,
			"SELECT id FROM catalog_combos WHERE tenant_id=? AND id=? FOR UPDATE",
			value.TenantID, value.ComboID)
		if errors.Is(err, sql.ErrNoRows) || combo.ID == "" {
			return fail(consts.CodeNotFound, "未找到套餐")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定套餐")
		}
		_, err = tx.Model(dao.CatalogComboGroups.Table()).Safe().Ctx(ctx).Data(do.CatalogComboGroups{
			Id: value.ID, TenantId: value.TenantID, ComboId: value.ComboID, Name: value.Name,
			MinSelect: value.MinSelect, MaxSelect: value.MaxSelect, SortOrder: value.SortOrder,
		}).Insert()
		return catalogWriteError(err, "写入商品套餐组")
	})
}

// GetComboGroup 按租户和 ID 查询套餐分组，不存在时返回空。
func (r *MySQLRepository) GetComboGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogComboGroup, error) {
	var row entity.CatalogComboGroups
	err := dao.CatalogComboGroups.Ctx(ctx).Where(do.CatalogComboGroups{TenantId: tenantID, Id: groupID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品套餐组")
	}
	return comboGroupFromEntity(row), nil
}

// CreateComboOption 在事务中确认分组和 SKU 有效后插入套餐选项。
func (r *MySQLRepository) CreateComboOption(ctx context.Context, value model.CatalogComboOption) error {
	return dao.CatalogComboOptions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 先锁定完整的 group -> combo 关系链，并限定租户作用域。
		var group struct {
			ID      string `orm:"id"`
			ComboID string `orm:"combo_id"`
		}
		err := tx.Ctx(ctx).GetScan(&group,
			"SELECT g.id,g.combo_id FROM catalog_combo_groups g "+
				"JOIN catalog_combos c ON c.tenant_id=g.tenant_id AND c.id=g.combo_id "+
				"WHERE g.tenant_id=? AND g.id=? FOR UPDATE",
			value.TenantID, value.ComboGroupID)
		if errors.Is(err, sql.ErrNoRows) || group.ID == "" || group.ComboID == "" {
			return fail(consts.CodeNotFound, "未找到套餐组或套餐")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定套餐组及套餐")
		}
		var sku struct {
			ID string `orm:"id"`
		}
		err = tx.Ctx(ctx).GetScan(&sku,
			"SELECT id FROM catalog_skus WHERE tenant_id=? AND id=? FOR UPDATE",
			value.TenantID, value.SKUID)
		if errors.Is(err, sql.ErrNoRows) || sku.ID == "" {
			return fail(consts.CodeNotFound, "未找到套餐选项 SKU")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定套餐选项 SKU")
		}
		_, err = tx.Model(dao.CatalogComboOptions.Table()).Safe().Ctx(ctx).Data(do.CatalogComboOptions{
			Id: value.ID, TenantId: value.TenantID, ComboGroupId: value.ComboGroupID,
			SkuId: value.SKUID, PriceDeltaAmount: value.PriceDeltaAmount, IsDefault: value.IsDefault,
			SortOrder: value.SortOrder, Status: value.Status,
		}).Insert()
		return catalogWriteError(err, "写入商品套餐选项")
	})
}

// GetComboOption 按租户和 ID 查询套餐选项，不存在时返回空。
func (r *MySQLRepository) GetComboOption(ctx context.Context, tenantID, optionID string) (*model.CatalogComboOption, error) {
	var row entity.CatalogComboOptions
	err := dao.CatalogComboOptions.Ctx(ctx).Where(do.CatalogComboOptions{TenantId: tenantID, Id: optionID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询商品套餐选项")
	}
	return comboOptionFromEntity(row), nil
}

// GetStoreSKUOverride 查询门店对指定 SKU 的价格或可售覆盖，不存在时返回空。
func (r *MySQLRepository) GetStoreSKUOverride(ctx context.Context, tenantID, storeID, skuID string) (*model.StoreSKUOverride, error) {
	var row struct {
		TenantID    string `orm:"tenant_id"`
		StoreID     string `orm:"store_id"`
		SKUID       string `orm:"sku_id"`
		PriceAmount *int64 `orm:"price_amount"`
		IsAvailable *int   `orm:"is_available"`
	}
	err := dao.StoreSkuOverrides.Ctx(ctx).
		Where(do.StoreSkuOverrides{TenantId: tenantID, StoreId: storeID, SkuId: skuID}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.SKUID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询门店 SKU 覆盖配置")
	}
	var available *bool
	if row.IsAvailable != nil {
		value := *row.IsAvailable != 0
		available = &value
	}
	return &model.StoreSKUOverride{
		TenantID: row.TenantID, StoreID: row.StoreID, SKUID: row.SKUID,
		PriceAmount: row.PriceAmount, IsAvailable: available,
	}, nil
}

// PutStoreSKUOverride 在事务中校验门店和 SKU 后新增或更新门店覆盖配置。
func (r *MySQLRepository) PutStoreSKUOverride(ctx context.Context, value model.StoreSKUOverride) error {
	return dao.StoreSkuOverrides.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var store struct {
			ID string `orm:"id"`
		}
		err := tx.Ctx(ctx).GetScan(&store,
			"SELECT id FROM stores WHERE tenant_id=? AND id=? FOR UPDATE", value.TenantID, value.StoreID)
		if errors.Is(err, sql.ErrNoRows) || store.ID == "" {
			return fail(consts.CodeNotFound, "未找到门店")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定覆盖配置关联门店")
		}
		var sku struct {
			ID string `orm:"id"`
		}
		err = tx.Ctx(ctx).GetScan(&sku,
			"SELECT id FROM catalog_skus WHERE tenant_id=? AND id=? FOR UPDATE", value.TenantID, value.SKUID)
		if errors.Is(err, sql.ErrNoRows) || sku.ID == "" {
			return fail(consts.CodeNotFound, "未找到 SKU")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定覆盖配置关联 SKU")
		}
		if value.PriceAmount == nil && value.IsAvailable == nil {
			_, err = tx.Model(dao.StoreSkuOverrides.Table()).Safe().Ctx(ctx).
				Where(do.StoreSkuOverrides{TenantId: value.TenantID, StoreId: value.StoreID, SkuId: value.SKUID}).Delete()
			return catalogWriteError(err, "删除门店 SKU 覆盖配置")
		}
		var priceAmount, isAvailable any
		if value.PriceAmount != nil {
			priceAmount = *value.PriceAmount
		}
		if value.IsAvailable != nil {
			isAvailable = *value.IsAvailable
		}
		_, err = tx.Ctx(ctx).Exec(
			"INSERT INTO store_sku_overrides (tenant_id,store_id,sku_id,price_amount,is_available) "+
				"VALUES (?,?,?,?,?) ON DUPLICATE KEY UPDATE price_amount=VALUES(price_amount),is_available=VALUES(is_available)",
			value.TenantID, value.StoreID, value.SKUID, priceAmount, isAvailable)
		return catalogWriteError(err, "写入或更新门店 SKU 覆盖配置")
	})
}

type draftMenuRow struct {
	CategoryId        string   `orm:"category_id"`
	CategoryCode      string   `orm:"category_code"`
	CategoryName      string   `orm:"category_name"`
	CategorySort      int      `orm:"category_sort"`
	ProductId         *string  `orm:"product_id"`
	ProductCode       *string  `orm:"product_code"`
	ProductName       *string  `orm:"product_name"`
	ProductType       *string  `orm:"product_type"`
	ProductUnit       *string  `orm:"product_unit"`
	ProductSort       *int     `orm:"product_sort"`
	SkuId             *string  `orm:"sku_id"`
	SkuCode           *string  `orm:"sku_code"`
	SkuName           *string  `orm:"sku_name"`
	SkuQuantity       *float64 `orm:"sku_quantity"`
	SkuUnit           *string  `orm:"sku_unit"`
	SkuSort           *int     `orm:"sku_sort"`
	SkuPrice          *int64   `orm:"sku_price"`
	SkuIsDefault      *int     `orm:"sku_is_default"`
	OverridePrice     *int64   `orm:"override_price"`
	OverrideAvailable *int     `orm:"override_available"`
	StockTrack        *int     `orm:"stock_track"`
	StockQty          *float64 `orm:"stock_qty"`
}

type menuProductLocation struct{ category, product int }
type menuSKULocation struct{ category, product, sku int }

// FindDraftMenu 在事务中组装当前门店的草稿菜单。
func (r *MySQLRepository) FindDraftMenu(ctx context.Context, tenantID, storeID string) (menu model.DraftMenu, err error) {
	err = dao.CatalogCategories.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		menu, err = findDraftMenu(ctx, tx, tenantID, storeID)
		return err
	})
	return
}

type rawModeler interface {
	// Raw 按原始 SQL 创建查询模型。
	Raw(rawSQL string, args ...interface{}) *gdb.Model
}

// findDraftMenu 查询启用中的分类和商品，并加载规格、加料和套餐以组装草稿菜单。
func findDraftMenu(ctx context.Context, db rawModeler, tenantID, storeID string) (model.DraftMenu, error) {
	menu := model.DraftMenu{SchemaVersion: 2, StoreID: storeID, Categories: make([]model.DraftMenuCategory, 0)}
	var rows []draftMenuRow
	query := "SELECT c.id category_id,c.code category_code,c.name category_name,c.sort_order category_sort," +
		"p.id product_id,p.code product_code,p.name product_name,p.product_type,p.unit_name product_unit,p.sort_order product_sort," +
		"s.id sku_id,s.code sku_code,s.name sku_name,s.quantity_value sku_quantity,s.unit_name sku_unit,s.sort_order sku_sort,s.price_amount sku_price,s.is_default sku_is_default," +
		"o.price_amount override_price,o.is_available override_available,stk.track_stock stock_track,stk.stock_qty stock_qty " +
		"FROM catalog_categories c " +
		"LEFT JOIN catalog_products p ON p.tenant_id=c.tenant_id AND p.category_id=c.id AND p.status=? " +
		"LEFT JOIN catalog_skus s ON s.tenant_id=p.tenant_id AND s.product_id=p.id AND s.status=? " +
		"LEFT JOIN store_sku_overrides o ON o.tenant_id=s.tenant_id AND o.store_id=? AND o.sku_id=s.id " +
		"LEFT JOIN catalog_sku_stocks stk ON stk.tenant_id=s.tenant_id AND stk.store_id=? AND stk.sku_id=s.id " +
		"WHERE c.tenant_id=? AND c.status=? AND EXISTS (SELECT 1 FROM stores st WHERE st.tenant_id=c.tenant_id AND st.id=?) " +
		"ORDER BY c.sort_order,c.id,p.sort_order,p.id,s.sort_order,s.id"
	if err := db.Raw(query, activeCatalogStatus, activeCatalogStatus, storeID, storeID, tenantID, activeCatalogStatus, storeID).Ctx(ctx).Scan(&rows); err != nil {
		return model.DraftMenu{}, gerror.Wrap(err, "查询门店草稿菜单基础树")
	}
	categoryIndexes := make(map[string]int)
	productIndexes := make(map[string]menuProductLocation)
	skuIndexes := make(map[string]menuSKULocation)
	for _, row := range rows {
		ci, ok := categoryIndexes[row.CategoryId]
		if !ok {
			ci = len(menu.Categories)
			categoryIndexes[row.CategoryId] = ci
			menu.Categories = append(menu.Categories, model.DraftMenuCategory{ID: row.CategoryId, Code: row.CategoryCode, Name: row.CategoryName, SortOrder: row.CategorySort, Products: make([]model.DraftMenuProduct, 0)})
		}
		if row.ProductId == nil {
			continue
		}
		location, ok := productIndexes[*row.ProductId]
		if !ok {
			location = menuProductLocation{category: ci, product: len(menu.Categories[ci].Products)}
			productIndexes[*row.ProductId] = location
			menu.Categories[ci].Products = append(menu.Categories[ci].Products, model.DraftMenuProduct{
				ID: *row.ProductId, Code: stringValue(row.ProductCode), Name: stringValue(row.ProductName), ProductType: stringValue(row.ProductType), UnitName: stringValue(row.ProductUnit), SortOrder: intValue(row.ProductSort),
				SKUs: make([]model.DraftMenuSKU, 0), SpecGroups: make([]model.DraftMenuSpecGroup, 0), ModifierGroups: make([]model.DraftMenuModifierGroup, 0),
			})
		}
		if row.SkuId == nil {
			continue
		}
		price := int64Value(row.SkuPrice)
		if row.OverridePrice != nil {
			price = *row.OverridePrice
		}
		available := row.OverrideAvailable == nil || *row.OverrideAvailable != 0
		trackStock := row.StockTrack != nil && *row.StockTrack != 0
		var stockQty *float64
		if trackStock {
			qty := float64(0)
			if row.StockQty != nil {
				qty = *row.StockQty
			}
			stockQty = &qty
			if qty <= 0 {
				available = false
			}
		}
		product := &menu.Categories[location.category].Products[location.product]
		skuIndexes[*row.SkuId] = menuSKULocation{category: location.category, product: location.product, sku: len(product.SKUs)}
		skuUnitName := stringValue(row.SkuUnit)
		if skuUnitName == "" {
			skuUnitName = stringValue(row.ProductUnit)
		}
		product.SKUs = append(product.SKUs, model.DraftMenuSKU{
			ID: *row.SkuId, Code: stringValue(row.SkuCode), Name: stringValue(row.SkuName), FinalPriceAmount: price, Available: available,
			IsDefault: intValue(row.SkuIsDefault) != 0, SortOrder: intValue(row.SkuSort), SpecValueIDs: make([]string, 0),
			TrackStock: trackStock, StockQty: stockQty, QuantityValue: row.SkuQuantity, UnitName: skuUnitName,
		})
	}
	if err := loadDraftSpecGroups(ctx, db, tenantID, storeID, &menu, productIndexes); err != nil {
		return model.DraftMenu{}, err
	}
	if err := loadDraftSKUSpecValues(ctx, db, tenantID, storeID, &menu, skuIndexes); err != nil {
		return model.DraftMenu{}, err
	}
	if err := loadDraftModifierGroups(ctx, db, tenantID, storeID, &menu, productIndexes); err != nil {
		return model.DraftMenu{}, err
	}
	if err := loadDraftCombos(ctx, db, tenantID, storeID, &menu, productIndexes); err != nil {
		return model.DraftMenu{}, err
	}
	// 套餐商品在菜单中只暴露承载套餐价的一个 SKU（默认 SKU，无默认时取第一个），
	// 其余 SKU 属于历史或误建数据，不进入菜单。
	for ci := range menu.Categories {
		for pi := range menu.Categories[ci].Products {
			product := &menu.Categories[ci].Products[pi]
			if product.ProductType != "combo" || len(product.SKUs) <= 1 {
				continue
			}
			anchor := 0
			for si := range product.SKUs {
				if product.SKUs[si].IsDefault {
					anchor = si
					break
				}
			}
			product.SKUs = []model.DraftMenuSKU{product.SKUs[anchor]}
		}
	}
	return menu, nil
}

// loadDraftSpecGroups 为草稿菜单加载商品规格组及其规格值。
func loadDraftSpecGroups(ctx context.Context, db rawModeler, tenantID, storeID string, menu *model.DraftMenu, products map[string]menuProductLocation) error {
	var rows []struct {
		ProductID, GroupID, Code, Name, SelectionMode string
		MinSelect, MaxSelect                          uint
		GroupSort                                     int
		ValueID, ValueCode, ValueName                 *string
		ValueSort                                     *int
	}
	query := "SELECT p.id product_id,g.id group_id,g.code,g.name,g.selection_mode,g.min_select,g.max_select,pg.sort_order group_sort," +
		"v.id value_id,v.code value_code,v.name value_name,v.sort_order value_sort " +
		"FROM catalog_products p JOIN catalog_categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id AND c.status=? " +
		"JOIN catalog_product_spec_groups pg ON pg.tenant_id=p.tenant_id AND pg.product_id=p.id " +
		"JOIN catalog_spec_groups g ON g.tenant_id=pg.tenant_id AND g.id=pg.spec_group_id AND g.status=? " +
		"LEFT JOIN catalog_spec_values v ON v.tenant_id=g.tenant_id AND v.spec_group_id=g.id AND v.status=? " +
		"WHERE p.tenant_id=? AND p.status=? AND EXISTS (SELECT 1 FROM stores st WHERE st.tenant_id=p.tenant_id AND st.id=?) " +
		"ORDER BY p.id,pg.sort_order,g.id,v.sort_order,v.id"
	if err := db.Raw(query, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, tenantID, activeCatalogStatus, storeID).Ctx(ctx).Scan(&rows); err != nil {
		return gerror.Wrap(err, "查询草稿规格组")
	}
	groupIndexes := make(map[string]int)
	for _, row := range rows {
		location, ok := products[row.ProductID]
		if !ok {
			continue
		}
		product := &menu.Categories[location.category].Products[location.product]
		gi, ok := groupIndexes[row.ProductID+"\x00"+row.GroupID]
		if !ok {
			gi = len(product.SpecGroups)
			groupIndexes[row.ProductID+"\x00"+row.GroupID] = gi
			product.SpecGroups = append(product.SpecGroups, model.DraftMenuSpecGroup{ID: row.GroupID, Code: row.Code, Name: row.Name, SelectionMode: row.SelectionMode, MinSelect: row.MinSelect, MaxSelect: row.MaxSelect, SortOrder: row.GroupSort, Values: make([]model.DraftMenuSpecValue, 0)})
		}
		if row.ValueID != nil {
			product.SpecGroups[gi].Values = append(product.SpecGroups[gi].Values, model.DraftMenuSpecValue{ID: *row.ValueID, Code: stringValue(row.ValueCode), Name: stringValue(row.ValueName), SortOrder: intValue(row.ValueSort)})
		}
	}
	return nil
}

// loadDraftSKUSpecValues 为草稿菜单加载 SKU 已绑定的规格值。
func loadDraftSKUSpecValues(ctx context.Context, db rawModeler, tenantID, storeID string, menu *model.DraftMenu, skus map[string]menuSKULocation) error {
	var rows []struct{ SKUID, ValueID string }
	query := "SELECT s.id sku_id,v.id value_id FROM catalog_skus s " +
		"JOIN catalog_products p ON p.tenant_id=s.tenant_id AND p.id=s.product_id AND p.status=? " +
		"JOIN catalog_categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id AND c.status=? " +
		"JOIN catalog_sku_spec_values sv ON sv.tenant_id=s.tenant_id AND sv.sku_id=s.id " +
		"JOIN catalog_spec_values v ON v.tenant_id=sv.tenant_id AND v.id=sv.spec_value_id AND v.status=? " +
		"JOIN catalog_spec_groups g ON g.tenant_id=v.tenant_id AND g.id=v.spec_group_id AND g.status=? " +
		"JOIN catalog_product_spec_groups pg ON pg.tenant_id=p.tenant_id AND pg.product_id=p.id AND pg.spec_group_id=g.id " +
		"WHERE s.tenant_id=? AND s.status=? AND EXISTS (SELECT 1 FROM stores st WHERE st.tenant_id=s.tenant_id AND st.id=?) " +
		"ORDER BY s.id,pg.sort_order,g.id,v.sort_order,v.id"
	if err := db.Raw(query, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, tenantID, activeCatalogStatus, storeID).Ctx(ctx).Scan(&rows); err != nil {
		return gerror.Wrap(err, "查询草稿 SKU 规格值")
	}
	for _, row := range rows {
		if location, ok := skus[row.SKUID]; ok {
			sku := &menu.Categories[location.category].Products[location.product].SKUs[location.sku]
			sku.SpecValueIDs = append(sku.SpecValueIDs, row.ValueID)
		}
	}
	return nil
}

// loadDraftModifierGroups 为草稿菜单加载商品加料分组及其加料项。
func loadDraftModifierGroups(ctx context.Context, db rawModeler, tenantID, storeID string, menu *model.DraftMenu, products map[string]menuProductLocation) error {
	var rows []struct {
		ProductID, GroupID, Code, Name string
		MinSelect, MaxSelect           uint
		AllowRepeat                    int
		GroupSort                      int
		ModifierID, ModifierCode       *string
		ModifierName                   *string
		PriceAmount                    *int64
		ModifierSort                   *int
	}
	query := "SELECT p.id product_id,g.id group_id,g.code,g.name,COALESCE(pg.min_select,g.min_select) min_select," +
		"COALESCE(pg.max_select,g.max_select) max_select,g.allow_repeat,pg.sort_order group_sort," +
		"m.id modifier_id,m.code modifier_code,m.name modifier_name,m.price_amount,m.sort_order modifier_sort " +
		"FROM catalog_products p JOIN catalog_categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id AND c.status=? " +
		"JOIN catalog_product_modifier_groups pg ON pg.tenant_id=p.tenant_id AND pg.product_id=p.id " +
		"JOIN catalog_modifier_groups g ON g.tenant_id=pg.tenant_id AND g.id=pg.modifier_group_id AND g.status=? " +
		"LEFT JOIN catalog_modifiers m ON m.tenant_id=g.tenant_id AND m.modifier_group_id=g.id AND m.status=? " +
		"WHERE p.tenant_id=? AND p.status=? AND EXISTS (SELECT 1 FROM stores st WHERE st.tenant_id=p.tenant_id AND st.id=?) " +
		"ORDER BY p.id,pg.sort_order,g.id,m.sort_order,m.id"
	if err := db.Raw(query, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, tenantID, activeCatalogStatus, storeID).Ctx(ctx).Scan(&rows); err != nil {
		return gerror.Wrap(err, "查询草稿加料组")
	}
	groupIndexes := make(map[string]int)
	for _, row := range rows {
		location, ok := products[row.ProductID]
		if !ok {
			continue
		}
		product := &menu.Categories[location.category].Products[location.product]
		key := row.ProductID + "\x00" + row.GroupID
		gi, ok := groupIndexes[key]
		if !ok {
			gi = len(product.ModifierGroups)
			groupIndexes[key] = gi
			product.ModifierGroups = append(product.ModifierGroups, model.DraftMenuModifierGroup{ID: row.GroupID, Code: row.Code, Name: row.Name, MinSelect: row.MinSelect, MaxSelect: row.MaxSelect, AllowRepeat: row.AllowRepeat != 0, SortOrder: row.GroupSort, Modifiers: make([]model.DraftMenuModifier, 0)})
		}
		if row.ModifierID != nil {
			product.ModifierGroups[gi].Modifiers = append(product.ModifierGroups[gi].Modifiers, model.DraftMenuModifier{ID: *row.ModifierID, Code: stringValue(row.ModifierCode), Name: stringValue(row.ModifierName), PriceAmount: int64Value(row.PriceAmount), SortOrder: intValue(row.ModifierSort)})
		}
	}
	return nil
}

// loadDraftCombos 为草稿菜单加载套餐定义、分组和选项。
func loadDraftCombos(ctx context.Context, db rawModeler, tenantID, storeID string, menu *model.DraftMenu, products map[string]menuProductLocation) error {
	var comboRows []struct {
		ProductID, ComboID, ComboCode, ComboName string
		PriceAmount                              int64
		GroupID, GroupName                       *string
		MinSelect, MaxSelect                     *uint
		GroupSort                                *int
	}
	query := "SELECT p.id product_id,co.id combo_id,co.code combo_code,co.name combo_name,co.price_amount," +
		"g.id group_id,g.name group_name,g.min_select,g.max_select,g.sort_order group_sort " +
		"FROM catalog_products p JOIN catalog_categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id AND c.status=? " +
		"JOIN catalog_combos co ON co.tenant_id=p.tenant_id AND co.product_id=p.id AND co.status=? " +
		"LEFT JOIN catalog_combo_groups g ON g.tenant_id=co.tenant_id AND g.combo_id=co.id " +
		"WHERE p.tenant_id=? AND p.status=? AND EXISTS (SELECT 1 FROM stores st WHERE st.tenant_id=p.tenant_id AND st.id=?) " +
		"ORDER BY p.id,g.sort_order,g.id"
	if err := db.Raw(query, activeCatalogStatus, activeCatalogStatus, tenantID, activeCatalogStatus, storeID).Ctx(ctx).Scan(&comboRows); err != nil {
		return gerror.Wrap(err, "查询草稿套餐")
	}
	groupLocations := make(map[string]struct {
		product menuProductLocation
		group   int
	})
	for _, row := range comboRows {
		location, ok := products[row.ProductID]
		if !ok {
			continue
		}
		product := &menu.Categories[location.category].Products[location.product]
		if product.Combo == nil {
			product.Combo = &model.DraftMenuCombo{ID: row.ComboID, Code: row.ComboCode, Name: row.ComboName, PriceAmount: row.PriceAmount, Items: make([]model.DraftMenuComboItem, 0), Groups: make([]model.DraftMenuComboGroup, 0)}
		}
		if row.GroupID != nil {
			groupLocations[*row.GroupID] = struct {
				product menuProductLocation
				group   int
			}{location, len(product.Combo.Groups)}
			product.Combo.Groups = append(product.Combo.Groups, model.DraftMenuComboGroup{ID: *row.GroupID, Name: stringValue(row.GroupName), MinSelect: uintValue(row.MinSelect), MaxSelect: uintValue(row.MaxSelect), SortOrder: intValue(row.GroupSort), Options: make([]model.DraftMenuComboOption, 0)})
		}
	}
	var optionRows []struct {
		GroupID, OptionID, SKUID, SKUCode, SKUName, ProductID, ProductCode, ProductName string
		PriceDeltaAmount                                                                int64
		IsDefault, OverrideAvailable                                                    int
		SortOrder                                                                       int
	}
	optionQuery := "SELECT g.id group_id,o.id option_id,s.id sku_id,s.code sku_code,s.name sku_name," +
		"p.id product_id,p.code product_code,p.name product_name,o.price_delta_amount,o.is_default,o.sort_order," +
		"COALESCE(so.is_available,1) override_available FROM catalog_combo_groups g " +
		"JOIN catalog_combos co ON co.tenant_id=g.tenant_id AND co.id=g.combo_id AND co.status=? " +
		"JOIN catalog_products owner ON owner.tenant_id=co.tenant_id AND owner.id=co.product_id AND owner.status=? " +
		"JOIN catalog_categories owner_c ON owner_c.tenant_id=owner.tenant_id AND owner_c.id=owner.category_id AND owner_c.status=? " +
		"JOIN catalog_combo_options o ON o.tenant_id=g.tenant_id AND o.combo_group_id=g.id AND o.status=? " +
		"JOIN catalog_skus s ON s.tenant_id=o.tenant_id AND s.id=o.sku_id AND s.status=? " +
		"JOIN catalog_products p ON p.tenant_id=s.tenant_id AND p.id=s.product_id AND p.status=? " +
		"JOIN catalog_categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id AND c.status=? " +
		"LEFT JOIN store_sku_overrides so ON so.tenant_id=s.tenant_id AND so.store_id=? AND so.sku_id=s.id " +
		"WHERE g.tenant_id=? AND EXISTS (SELECT 1 FROM stores st WHERE st.tenant_id=g.tenant_id AND st.id=?) " +
		"ORDER BY g.id,o.sort_order,o.id"
	if err := db.Raw(optionQuery, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, activeCatalogStatus, storeID, tenantID, storeID).Ctx(ctx).Scan(&optionRows); err != nil {
		return gerror.Wrap(err, "查询草稿套餐选项")
	}
	for _, row := range optionRows {
		location, ok := groupLocations[row.GroupID]
		if !ok {
			continue
		}
		group := &menu.Categories[location.product.category].Products[location.product.product].Combo.Groups[location.group]
		group.Options = append(group.Options, model.DraftMenuComboOption{ID: row.OptionID, SKUID: row.SKUID, Code: row.SKUCode, Name: row.SKUName, ProductID: row.ProductID, ProductCode: row.ProductCode, ProductName: row.ProductName, Available: row.OverrideAvailable != 0, PriceDeltaAmount: row.PriceDeltaAmount, IsDefault: row.IsDefault != 0, SortOrder: row.SortOrder})
	}
	if err := loadDraftComboItems(ctx, db, tenantID, storeID, menu, products); err != nil {
		return err
	}
	return nil
}

// loadDraftComboItems 为草稿菜单加载固定打包套餐的组成项。
// 组成项不按启用状态过滤：停用的组成会以 Active=false 进入快照，由发布校验拦截；
// 任一组成当前不可售（停用、沽清或库存为 0）时，承载套餐价的 SKU 同步不可售。
func loadDraftComboItems(ctx context.Context, db rawModeler, tenantID, storeID string, menu *model.DraftMenu, products map[string]menuProductLocation) error {
	var itemRows []struct {
		ProductID, ComboID, ItemID, SKUID, SKUCode, SKUName       string
		ItemProductID, ItemProductCode, ItemProductName, UnitName string
		Quantity                                                  uint
		SortOrder                                                 int
		SKUStatus, ProductStatus                                  int
		OverrideAvailable                                         *int
		StockTrack                                                *int
		StockQty                                                  *float64
	}
	itemQuery := "SELECT p.id product_id,co.id combo_id,i.id item_id,s.id sku_id,s.code sku_code,s.name sku_name," +
		"ip.id item_product_id,ip.code item_product_code,ip.name item_product_name,ip.unit_name,s.status sku_status,ip.status product_status," +
		"i.quantity,i.sort_order,so.is_available override_available,stk.track_stock stock_track,stk.stock_qty stock_qty " +
		"FROM catalog_products p JOIN catalog_categories c ON c.tenant_id=p.tenant_id AND c.id=p.category_id AND c.status=? " +
		"JOIN catalog_combos co ON co.tenant_id=p.tenant_id AND co.product_id=p.id AND co.status=? " +
		"JOIN catalog_combo_items i ON i.tenant_id=co.tenant_id AND i.combo_id=co.id " +
		"JOIN catalog_skus s ON s.tenant_id=i.tenant_id AND s.id=i.sku_id " +
		"JOIN catalog_products ip ON ip.tenant_id=s.tenant_id AND ip.id=s.product_id " +
		"LEFT JOIN store_sku_overrides so ON so.tenant_id=s.tenant_id AND so.store_id=? AND so.sku_id=s.id " +
		"LEFT JOIN catalog_sku_stocks stk ON stk.tenant_id=s.tenant_id AND stk.store_id=? AND stk.sku_id=s.id " +
		"WHERE p.tenant_id=? AND p.status=? AND EXISTS (SELECT 1 FROM stores st WHERE st.tenant_id=p.tenant_id AND st.id=?) " +
		"ORDER BY p.id,i.sort_order,i.id"
	if err := db.Raw(itemQuery, activeCatalogStatus, activeCatalogStatus, storeID, storeID, tenantID, activeCatalogStatus, storeID).Ctx(ctx).Scan(&itemRows); err != nil {
		return gerror.Wrap(err, "查询草稿套餐组成")
	}
	for _, row := range itemRows {
		location, ok := products[row.ProductID]
		if !ok {
			continue
		}
		product := &menu.Categories[location.category].Products[location.product]
		if product.Combo == nil || product.Combo.ID != row.ComboID {
			continue
		}
		active := row.SKUStatus == activeCatalogStatus && row.ProductStatus == activeCatalogStatus
		available := active && (row.OverrideAvailable == nil || *row.OverrideAvailable != 0)
		if row.StockTrack != nil && *row.StockTrack != 0 {
			qty := float64(0)
			if row.StockQty != nil {
				qty = *row.StockQty
			}
			if qty <= 0 {
				available = false
			}
		}
		product.Combo.Items = append(product.Combo.Items, model.DraftMenuComboItem{
			ID: row.ItemID, SKUID: row.SKUID, Code: row.SKUCode, Name: row.SKUName,
			ProductID: row.ItemProductID, ProductCode: row.ItemProductCode, ProductName: row.ItemProductName, UnitName: row.UnitName,
			Quantity: row.Quantity, Available: available, Active: active, SortOrder: row.SortOrder,
		})
		if !available {
			for si := range product.SKUs {
				product.SKUs[si].Available = false
			}
		}
	}
	return nil
}

// FindLatestPublication 查询门店版本号最大的已发布菜单，不存在时返回空。
func (r *MySQLRepository) FindLatestPublication(ctx context.Context, tenantID, storeID string) (*model.MenuPublication, error) {
	var row entity.StoreMenuPublications
	c := dao.StoreMenuPublications.Columns()
	err := dao.StoreMenuPublications.Ctx(ctx).Where(do.StoreMenuPublications{TenantId: tenantID, StoreId: storeID}).OrderDesc(c.Version).Limit(1).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询最新门店菜单发布记录")
	}
	return publicationFromEntity(row), nil
}

// WithinPublishTransaction 在门店菜单状态事务中执行发布回调。
func (r *MySQLRepository) WithinPublishTransaction(ctx context.Context, tenantID, storeID string, fn func(MenuPublishTransaction) error) error {
	return dao.StoreMenuStates.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		return fn(&mysqlPublishTransaction{tx: tx, tenantID: tenantID, storeID: storeID})
	})
}

type mysqlPublishTransaction struct {
	tx                gdb.TX
	tenantID, storeID string
}

// FindPublicationByIdempotency 按幂等键查找已有发布记录，用于回放。
func (t *mysqlPublishTransaction) FindPublicationByIdempotency(ctx context.Context, key string) (*model.MenuPublication, error) {
	var row entity.StoreMenuPublications
	err := t.tx.Model(dao.StoreMenuPublications.Table()).Safe().Ctx(ctx).Where(do.StoreMenuPublications{TenantId: t.tenantID, StoreId: t.storeID, IdempotencyKey: key}).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询幂等菜单发布记录")
	}
	return publicationFromEntity(row), nil
}

// LockCurrentVersion 初始化或锁定门店菜单状态，并返回当前版本号。
func (t *mysqlPublishTransaction) LockCurrentVersion(ctx context.Context) (uint64, error) {
	_, err := t.tx.Model(dao.StoreMenuStates.Table()).Safe().Ctx(ctx).Data(do.StoreMenuStates{TenantId: t.tenantID, StoreId: t.storeID, CurrentVersion: 0}).InsertIgnore()
	if err != nil {
		return 0, catalogWriteError(err, "初始化门店菜单状态")
	}
	var row entity.StoreMenuStates
	err = t.tx.Ctx(ctx).GetScan(&row, "SELECT tenant_id,store_id,current_version,updated_at FROM store_menu_states WHERE tenant_id=? AND store_id=? FOR UPDATE", t.tenantID, t.storeID)
	if errors.Is(err, sql.ErrNoRows) || row.StoreId == "" {
		return 0, fail(consts.CodeNotFound)
	}
	if err != nil {
		return 0, gerror.Wrap(err, "锁定门店菜单状态")
	}
	return row.CurrentVersion, nil
}

// FindDraftMenu 在发布事务中组装当前门店的草稿菜单。
func (t *mysqlPublishTransaction) FindDraftMenu(ctx context.Context) (model.DraftMenu, error) {
	return findDraftMenu(ctx, t.tx, t.tenantID, t.storeID)
}

// InsertPublication 写入一条菜单发布记录，发布者 ID 为空时写入 SQL NULL。
func (t *mysqlPublishTransaction) InsertPublication(ctx context.Context, p model.MenuPublication) error {
	var tenantPublisher, platformPublisher any
	if p.PublishedBy != "" {
		tenantPublisher = p.PublishedBy
	}
	if p.PlatformPublishedBy != "" {
		platformPublisher = p.PlatformPublishedBy
	}
	_, err := t.tx.Model(dao.StoreMenuPublications.Table()).Safe().Ctx(ctx).Data(do.StoreMenuPublications{
		Id: p.ID, TenantId: p.TenantID, StoreId: p.StoreID, Version: p.Version,
		IdempotencyKey: p.IdempotencyKey, Snapshot: string(p.Snapshot), SnapshotSha256: p.SnapshotSHA256,
		PublishedBy: tenantPublisher, PlatformPublishedBy: platformPublisher, PublishedAt: gtime.New(p.PublishedAt),
	}).Insert()
	return catalogWriteError(err, "写入门店菜单发布记录")
}

// InsertPlatformPublishAudit 写入平台管理员发布菜单的审计事件。
func (t *mysqlPublishTransaction) InsertPlatformPublishAudit(ctx context.Context, p model.MenuPublication) error {
	details, err := json.Marshal(map[string]any{"storeId": p.StoreID, "version": p.Version, "idempotencyKey": p.IdempotencyKey})
	if err != nil {
		return gerror.Wrap(err, "编码平台菜单发布审计")
	}
	_, err = t.tx.Ctx(ctx).Exec(
		"INSERT INTO platform_audit_events (id,platform_admin_id,target_tenant_id,action,resource_type,resource_id,request_id,details) VALUES (?,?,?,?,?,?,?,?)",
		p.ID, p.PlatformPublishedBy, p.TenantID, "catalog.menu.publish", "store_menu_publication", p.ID, "", string(details),
	)
	return catalogWriteError(err, "写入平台菜单发布审计")
}

// SetCurrentVersion 更新门店菜单状态中的当前发布版本。
func (t *mysqlPublishTransaction) SetCurrentVersion(ctx context.Context, version uint64) error {
	result, err := t.tx.Model(dao.StoreMenuStates.Table()).Safe().Ctx(ctx).Where(do.StoreMenuStates{TenantId: t.tenantID, StoreId: t.storeID}).Data(do.StoreMenuStates{CurrentVersion: version}).Update()
	if err != nil {
		return gerror.Wrap(err, "更新门店菜单版本")
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return gerror.Wrap(err, "读取菜单版本更新结果")
	}
	if rows != 1 {
		return fail(consts.CodeConflict)
	}
	return nil
}

// catalogWriteError 把 MySQL 唯一冲突等错误映射为对应业务错误。
func catalogWriteError(err error, operation string) error {
	if err == nil {
		return nil
	}
	var mysqlErr *mysqlDriver.MySQLError
	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {
		case 1062:
			return gerror.WrapCode(consts.CodeConflict, err, operation)
		case 1451, 1452:
			return gerror.WrapCode(consts.CodeNotFound, err, operation)
		case 3819:
			return gerror.WrapCode(consts.CodeInvalidRequest, err, operation)
		}
	}
	return gerror.Wrap(err, operation)
}

// categoryFromEntity 把分类数据实体转换为业务模型。
func categoryFromEntity(row entity.CatalogCategories) *model.CatalogCategory {
	return &model.CatalogCategory{ID: row.Id, TenantID: row.TenantId, ParentID: row.ParentId, Code: row.Code, Name: row.Name, Description: row.Description, SortOrder: row.SortOrder, Status: uint8(row.Status)}
}

// productFromEntity 把商品数据实体转换为业务模型。
func productFromEntity(row entity.CatalogProducts) *model.CatalogProduct {
	return &model.CatalogProduct{ID: row.Id, TenantID: row.TenantId, CategoryID: row.CategoryId, Code: row.Code, Name: row.Name, Description: row.Description, ImageURL: row.ImageUrl, ProductType: row.ProductType, UnitName: row.UnitName, UnitID: row.UnitId, SortOrder: row.SortOrder, Status: uint8(row.Status)}
}

// specGroupFromEntity 把规格组数据实体转换为业务模型。
func specGroupFromEntity(row entity.CatalogSpecGroups) *model.CatalogSpecGroup {
	return &model.CatalogSpecGroup{ID: row.Id, TenantID: row.TenantId, Code: row.Code, Name: row.Name, SelectionMode: row.SelectionMode, MinSelect: row.MinSelect, MaxSelect: row.MaxSelect, SortOrder: row.SortOrder, Status: uint8(row.Status)}
}

// specValueFromEntity 把规格值数据实体转换为业务模型。
func specValueFromEntity(row entity.CatalogSpecValues) *model.CatalogSpecValue {
	return &model.CatalogSpecValue{ID: row.Id, TenantID: row.TenantId, SpecGroupID: row.SpecGroupId, Code: row.Code, Name: row.Name, SortOrder: row.SortOrder, Status: uint8(row.Status)}
}

// modifierGroupFromEntity 把加料分组数据实体转换为业务模型。
func modifierGroupFromEntity(row entity.CatalogModifierGroups) *model.CatalogModifierGroup {
	return &model.CatalogModifierGroup{ID: row.Id, TenantID: row.TenantId, Code: row.Code, Name: row.Name, MinSelect: row.MinSelect, MaxSelect: row.MaxSelect, AllowRepeat: row.AllowRepeat != 0, SortOrder: row.SortOrder, Status: uint8(row.Status)}
}

// modifierFromEntity 把加料项数据实体转换为业务模型。
func modifierFromEntity(row entity.CatalogModifiers) *model.CatalogModifier {
	return &model.CatalogModifier{ID: row.Id, TenantID: row.TenantId, ModifierGroupID: row.ModifierGroupId, Code: row.Code, Name: row.Name, PriceAmount: row.PriceAmount, SortOrder: row.SortOrder, Status: uint8(row.Status)}
}

// comboFromEntity 把套餐数据实体转换为业务模型。
func comboFromEntity(row entity.CatalogCombos) *model.CatalogCombo {
	return &model.CatalogCombo{ID: row.Id, TenantID: row.TenantId, ProductID: row.ProductId, Code: row.Code, Name: row.Name, PriceAmount: row.PriceAmount, Status: uint8(row.Status)}
}

// comboItemFromEntity 把套餐组成项数据实体转换为业务模型。
func comboItemFromEntity(row entity.CatalogComboItems) *model.CatalogComboItem {
	return &model.CatalogComboItem{ID: row.Id, TenantID: row.TenantId, ComboID: row.ComboId, SKUID: row.SkuId, Quantity: row.Quantity, SortOrder: row.SortOrder}
}

// comboGroupFromEntity 把套餐分组数据实体转换为业务模型。
func comboGroupFromEntity(row entity.CatalogComboGroups) *model.CatalogComboGroup {
	return &model.CatalogComboGroup{ID: row.Id, TenantID: row.TenantId, ComboID: row.ComboId, Name: row.Name, MinSelect: row.MinSelect, MaxSelect: row.MaxSelect, SortOrder: row.SortOrder}
}

// comboOptionFromEntity 把套餐选项数据实体转换为业务模型。
func comboOptionFromEntity(row entity.CatalogComboOptions) *model.CatalogComboOption {
	return &model.CatalogComboOption{ID: row.Id, TenantID: row.TenantId, ComboGroupID: row.ComboGroupId, SKUID: row.SkuId, PriceDeltaAmount: row.PriceDeltaAmount, IsDefault: row.IsDefault != 0, SortOrder: row.SortOrder, Status: uint8(row.Status)}
}

// publicationFromEntity 把菜单发布记录实体转换为业务模型。
func publicationFromEntity(row entity.StoreMenuPublications) *model.MenuPublication {
	p := &model.MenuPublication{ID: row.Id, TenantID: row.TenantId, StoreID: row.StoreId, Version: row.Version, IdempotencyKey: row.IdempotencyKey, Snapshot: []byte(row.Snapshot), SnapshotSHA256: row.SnapshotSha256, PublishedBy: row.PublishedBy, PlatformPublishedBy: row.PlatformPublishedBy}
	if row.PublishedAt != nil {
		p.PublishedAt = row.PublishedAt.Time
	}
	return p
}

// stringValue 把字符串指针转为字符串，空指针返回空串。
func stringValue(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// intValue 把整型指针转为 int，空指针返回 0。
func intValue(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

// int64Value 把 int64 指针转为 int64，空指针返回 0。
func int64Value(v *int64) int64 {
	if v == nil {
		return 0
	}
	return *v
}

// uintValue 把无符号整型指针转为 uint，空指针返回 0。
func uintValue(v *uint) uint {
	if v == nil {
		return 0
	}
	return *v
}

var (
	_ Repository                 = (*MySQLRepository)(nil)
	_ CatalogDetailsRepository   = (*MySQLRepository)(nil)
	_ CatalogComboRepository     = (*MySQLRepository)(nil)
	_ StoreSKUOverrideRepository = (*MySQLRepository)(nil)
)
