package catalog

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

func TestMySQLCatalogRepositoryVerticalSlice(t *testing.T) {
	dsn := os.Getenv("NOVA_POS_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("NOVA_POS_TEST_DATABASE_DSN is not set")
	}
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	ctx := context.Background()
	if err := dao.CatalogCategories.DB().PingMaster(); err != nil {
		t.Fatal(err)
	}
	var (
		tenantID              = ulid.Make().String()
		foreignTenantID       = ulid.Make().String()
		storeID               = ulid.Make().String()
		foreignStoreID        = ulid.Make().String()
		userID                = ulid.Make().String()
		categoryOneID         = ulid.Make().String()
		categoryTwoID         = ulid.Make().String()
		disabledCategoryID    = ulid.Make().String()
		productOneID          = ulid.Make().String()
		productTwoID          = ulid.Make().String()
		comboProductID        = ulid.Make().String()
		disabledProductID     = ulid.Make().String()
		foreignCategoryID     = ulid.Make().String()
		foreignProductID      = ulid.Make().String()
		skuOneID              = ulid.Make().String()
		skuTwoID              = ulid.Make().String()
		comboProductSKUID     = ulid.Make().String()
		disabledSKUID         = ulid.Make().String()
		foreignSKUID          = ulid.Make().String()
		comboID               = ulid.Make().String()
		comboGroupID          = ulid.Make().String()
		comboOptionID         = ulid.Make().String()
		disabledComboOptionID = ulid.Make().String()
		specGroupID           = ulid.Make().String()
		specValueOneID        = ulid.Make().String()
		specValueTwoID        = ulid.Make().String()
		disabledSpecGroupID   = ulid.Make().String()
		disabledSpecValueID   = ulid.Make().String()
		unboundSpecGroupID    = ulid.Make().String()
		unboundSpecValueID    = ulid.Make().String()
		foreignSpecGroupID    = ulid.Make().String()
		foreignSpecValueID    = ulid.Make().String()
		modifierGroupID       = ulid.Make().String()
		modifierID            = ulid.Make().String()
		disabledModifierID    = ulid.Make().String()
		overrideModifierGroup = ulid.Make().String()
		overrideModifierID    = ulid.Make().String()
		disabledModifierGroup = ulid.Make().String()
		foreignModifierGroup  = ulid.Make().String()
	)
	t.Cleanup(func() {
		tenantIDs := []string{tenantID, foreignTenantID}
		_, _ = dao.StoreMenuPublications.Ctx(ctx).Where(do.StoreMenuPublications{TenantId: tenantID}).Delete()
		_, _ = dao.StoreMenuStates.Ctx(ctx).Where(do.StoreMenuStates{TenantId: tenantID}).Delete()
		_, _ = dao.StoreSkuOverrides.Ctx(ctx).WhereIn(dao.StoreSkuOverrides.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogComboOptions.Ctx(ctx).WhereIn(dao.CatalogComboOptions.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogComboGroups.Ctx(ctx).WhereIn(dao.CatalogComboGroups.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogCombos.Ctx(ctx).WhereIn(dao.CatalogCombos.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogSkuSpecValues.Ctx(ctx).WhereIn(dao.CatalogSkuSpecValues.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogProductSpecGroups.Ctx(ctx).WhereIn(dao.CatalogProductSpecGroups.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogSpecValues.Ctx(ctx).WhereIn(dao.CatalogSpecValues.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogSpecGroups.Ctx(ctx).WhereIn(dao.CatalogSpecGroups.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogProductModifierGroups.Ctx(ctx).WhereIn(dao.CatalogProductModifierGroups.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogModifiers.Ctx(ctx).WhereIn(dao.CatalogModifiers.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogModifierGroups.Ctx(ctx).WhereIn(dao.CatalogModifierGroups.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogSkus.Ctx(ctx).WhereIn(dao.CatalogSkus.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogProducts.Ctx(ctx).WhereIn(dao.CatalogProducts.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogCategories.Ctx(ctx).WhereIn(dao.CatalogCategories.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.Users.Ctx(ctx).Where(do.Users{TenantId: tenantID}).Delete()
		_, _ = dao.Stores.Ctx(ctx).WhereIn(dao.Stores.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.Tenants.Ctx(ctx).WhereIn(dao.Tenants.Columns().Id, tenantIDs).Delete()
	})
	mustInsertCatalog(t)(dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: tenantID, Code: "cat-" + tenantID, Name: "Catalog tenant", Status: 1}).Insert())
	mustInsertCatalog(t)(dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: foreignTenantID, Code: "foreign-" + foreignTenantID, Name: "Foreign tenant", Status: 1}).Insert())
	mustInsertCatalog(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: storeID, TenantId: tenantID, Code: "S1", Name: "Store", Status: 1}).Insert())
	mustInsertCatalog(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: foreignStoreID, TenantId: foreignTenantID, Code: "F1", Name: "Foreign store", Status: 1}).Insert())
	passwordHash, err := identity.HashPassword("integration-password")
	if err != nil {
		t.Fatal(err)
	}
	mustInsertCatalog(t)(dao.Users.Ctx(ctx).Data(do.Users{Id: userID, TenantId: tenantID, Username: "publisher", DisplayName: "Publisher", PasswordHash: passwordHash, Status: 1, TokenVersion: 1}).Insert())
	repository := NewMySQLRepository()
	if err = repository.CreateCategory(ctx, model.CatalogCategory{ID: categoryOneID, TenantID: tenantID, Code: "drinks", Name: "Drinks", SortOrder: 2, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateCategory(ctx, model.CatalogCategory{ID: categoryTwoID, TenantID: tenantID, Code: "food", Name: "Food", SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	mustInsertCatalog(t)(dao.CatalogCategories.Ctx(ctx).Data(do.CatalogCategories{Id: disabledCategoryID, TenantId: tenantID, Code: "disabled", Name: "Disabled", Status: 2}).Insert())
	loaded, err := repository.GetCategory(ctx, tenantID, categoryOneID)
	if err != nil || loaded == nil || loaded.Code != "drinks" {
		t.Fatalf("get category: %#v %v", loaded, err)
	}
	foreign, err := repository.GetCategory(ctx, foreignTenantID, categoryOneID)
	if err != nil || foreign != nil {
		t.Fatalf("tenant leak: %#v %v", foreign, err)
	}
	err = repository.CreateCategory(ctx, model.CatalogCategory{ID: ulid.Make().String(), TenantID: tenantID, ParentID: ulid.Make().String(), Code: "orphan", Name: "Orphan", Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("parent FK code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.CreateCategory(ctx, model.CatalogCategory{ID: ulid.Make().String(), TenantID: tenantID, Code: "drinks", Name: "Duplicate", Status: 1})
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("duplicate code=%v err=%v", gerror.Code(err), err)
	}
	if err = repository.CreateProduct(ctx, model.CatalogProduct{ID: productOneID, TenantID: tenantID, CategoryID: categoryOneID, Code: "tea", Name: "Tea", ProductType: "standard", SortOrder: 2, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateProduct(ctx, model.CatalogProduct{ID: productTwoID, TenantID: tenantID, CategoryID: categoryTwoID, Code: "rice", Name: "Rice", ProductType: "standard", SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateProduct(ctx, model.CatalogProduct{ID: comboProductID, TenantID: tenantID, CategoryID: categoryOneID, Code: "tea-set", Name: "Tea Set", ProductType: "combo", SortOrder: 3, Status: 1}); err != nil {
		t.Fatal(err)
	}
	mustInsertCatalog(t)(dao.CatalogProducts.Ctx(ctx).Data(do.CatalogProducts{Id: disabledProductID, TenantId: tenantID, CategoryId: categoryOneID, Code: "disabled", Name: "Disabled", ProductType: "standard", Status: 2}).Insert())
	mustInsertCatalog(t)(dao.CatalogCategories.Ctx(ctx).Data(do.CatalogCategories{Id: foreignCategoryID, TenantId: foreignTenantID, Code: "foreign", Name: "Foreign", Status: 1}).Insert())
	mustInsertCatalog(t)(dao.CatalogProducts.Ctx(ctx).Data(do.CatalogProducts{Id: foreignProductID, TenantId: foreignTenantID, CategoryId: foreignCategoryID, Code: "foreign-product", Name: "Foreign product", ProductType: "standard", Status: 1}).Insert())
	err = repository.CreateProduct(ctx, model.CatalogProduct{ID: ulid.Make().String(), TenantID: tenantID, CategoryID: ulid.Make().String(), Code: "orphan-product", Name: "Orphan", ProductType: "standard", Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("category FK code=%v err=%v", gerror.Code(err), err)
	}
	cost := int64(400)
	if err = repository.CreateSKU(ctx, model.CatalogSKU{ID: skuOneID, TenantID: tenantID, ProductID: productOneID, Code: "tea-large", Name: "Large", Barcode: "barcode-1", PriceAmount: 1200, CostAmount: &cost, SortOrder: 2, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateSKU(ctx, model.CatalogSKU{ID: skuTwoID, TenantID: tenantID, ProductID: productTwoID, Code: "rice-one", Name: "Rice", PriceAmount: 800, SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateSKU(ctx, model.CatalogSKU{ID: comboProductSKUID, TenantID: tenantID, ProductID: comboProductID, Code: "tea-set-one", Name: "Tea Set", PriceAmount: 1800, SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	mustInsertCatalog(t)(dao.CatalogSkus.Ctx(ctx).Data(do.CatalogSkus{Id: disabledSKUID, TenantId: tenantID, ProductId: productOneID, Code: "disabled", Name: "Disabled", PriceAmount: 1, Status: 2}).Insert())
	mustInsertCatalog(t)(dao.CatalogSkus.Ctx(ctx).Data(do.CatalogSkus{Id: foreignSKUID, TenantId: foreignTenantID, ProductId: foreignProductID, Code: "foreign-sku", Name: "Foreign SKU", PriceAmount: 1, Status: 1}).Insert())
	sku, err := repository.GetSKU(ctx, tenantID, skuOneID)
	if err != nil || sku == nil || sku.CostAmount == nil || *sku.CostAmount != cost {
		t.Fatalf("get sku: %#v %v", sku, err)
	}
	err = repository.CreateSKU(ctx, model.CatalogSKU{ID: ulid.Make().String(), TenantID: tenantID, ProductID: ulid.Make().String(), Code: "orphan-sku", Name: "Orphan", PriceAmount: 1, Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("product FK code=%v err=%v", gerror.Code(err), err)
	}

	err = repository.CreateCombo(ctx, model.CatalogCombo{ID: ulid.Make().String(), TenantID: tenantID, ProductID: productOneID, Code: "invalid-standard", Name: "Invalid Standard", Status: 1})
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("standard product combo code=%v err=%v", gerror.Code(err), err)
	}
	if err = repository.CreateCombo(ctx, model.CatalogCombo{ID: comboID, TenantID: tenantID, ProductID: comboProductID, Code: "tea-set", Name: "Tea Set", Status: 1}); err != nil {
		t.Fatal(err)
	}
	loadedCombo, err := repository.GetCombo(ctx, tenantID, comboID)
	if err != nil || loadedCombo == nil || loadedCombo.ProductID != comboProductID || loadedCombo.Code != "tea-set" {
		t.Fatalf("get combo: %#v %v", loadedCombo, err)
	}
	err = repository.CreateCombo(ctx, model.CatalogCombo{ID: ulid.Make().String(), TenantID: tenantID, ProductID: comboProductID, Code: "duplicate-product", Name: "Duplicate Product", Status: 1})
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("duplicate combo product code=%v err=%v", gerror.Code(err), err)
	}
	if err = repository.CreateComboGroup(ctx, model.CatalogComboGroup{ID: comboGroupID, TenantID: tenantID, ComboID: comboID, Name: "Drink", MinSelect: 1, MaxSelect: 1, SortOrder: 1}); err != nil {
		t.Fatal(err)
	}
	loadedComboGroup, err := repository.GetComboGroup(ctx, tenantID, comboGroupID)
	if err != nil || loadedComboGroup == nil || loadedComboGroup.ComboID != comboID || loadedComboGroup.MinSelect != 1 || loadedComboGroup.MaxSelect != 1 {
		t.Fatalf("get combo group: %#v %v", loadedComboGroup, err)
	}
	if err = repository.CreateComboOption(ctx, model.CatalogComboOption{ID: comboOptionID, TenantID: tenantID, ComboGroupID: comboGroupID, SKUID: skuOneID, PriceDeltaAmount: -250, IsDefault: true, SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	mustInsertCatalog(t)(dao.CatalogComboOptions.Ctx(ctx).Data(do.CatalogComboOptions{Id: disabledComboOptionID, TenantId: tenantID, ComboGroupId: comboGroupID, SkuId: skuTwoID, PriceDeltaAmount: 100, SortOrder: 2, Status: 2}).Insert())
	loadedOption, err := repository.GetComboOption(ctx, tenantID, comboOptionID)
	if err != nil || loadedOption == nil || loadedOption.PriceDeltaAmount != -250 || !loadedOption.IsDefault || loadedOption.SKUID != skuOneID {
		t.Fatalf("get combo option: %#v %v", loadedOption, err)
	}
	err = repository.CreateComboOption(ctx, model.CatalogComboOption{ID: ulid.Make().String(), TenantID: tenantID, ComboGroupID: comboGroupID, SKUID: skuOneID, Status: 1})
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("duplicate combo group SKU code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.CreateComboOption(ctx, model.CatalogComboOption{ID: ulid.Make().String(), TenantID: tenantID, ComboGroupID: comboGroupID, SKUID: foreignSKUID, Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant combo option SKU code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.CreateComboOption(ctx, model.CatalogComboOption{ID: ulid.Make().String(), TenantID: tenantID, ComboGroupID: comboGroupID, SKUID: ulid.Make().String(), Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("missing combo option SKU code=%v err=%v", gerror.Code(err), err)
	}

	if err = repository.CreateSpecGroup(ctx, model.CatalogSpecGroup{ID: specGroupID, TenantID: tenantID, Code: "size", Name: "Size", SelectionMode: "single", MinSelect: 1, MaxSelect: 1, SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	for _, value := range []model.CatalogSpecValue{
		{ID: specValueOneID, TenantID: tenantID, SpecGroupID: specGroupID, Code: "large", Name: "Large", SortOrder: 1, Status: 1},
		{ID: specValueTwoID, TenantID: tenantID, SpecGroupID: specGroupID, Code: "small", Name: "Small", SortOrder: 2, Status: 1},
		{ID: disabledSpecValueID, TenantID: tenantID, SpecGroupID: specGroupID, Code: "disabled-size", Name: "Disabled Size", SortOrder: 3, Status: 2},
	} {
		if err = repository.CreateSpecValue(ctx, value); err != nil {
			t.Fatal(err)
		}
	}
	loadedSpecGroup, err := repository.GetSpecGroup(ctx, tenantID, specGroupID)
	if err != nil || loadedSpecGroup == nil || loadedSpecGroup.SelectionMode != "single" {
		t.Fatalf("get specification group: %#v %v", loadedSpecGroup, err)
	}
	loadedSpecValue, err := repository.GetSpecValue(ctx, tenantID, specValueOneID)
	if err != nil || loadedSpecValue == nil || loadedSpecValue.SpecGroupID != specGroupID {
		t.Fatalf("get specification value: %#v %v", loadedSpecValue, err)
	}
	foreignRead, err := repository.GetSpecGroup(ctx, foreignTenantID, specGroupID)
	if err != nil || foreignRead != nil {
		t.Fatalf("specification group tenant leak: %#v %v", foreignRead, err)
	}
	if err = repository.BindProductSpecGroup(ctx, model.CatalogProductSpecGroup{TenantID: tenantID, ProductID: productOneID, SpecGroupID: specGroupID, SortOrder: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.BindSKUSpecValue(ctx, model.CatalogSKUSpecValue{TenantID: tenantID, SKUID: skuOneID, SpecValueID: specValueOneID}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateSpecGroup(ctx, model.CatalogSpecGroup{ID: disabledSpecGroupID, TenantID: tenantID, Code: "disabled-spec", Name: "Disabled Spec", SelectionMode: "single", MaxSelect: 1, SortOrder: 2, Status: 2}); err != nil {
		t.Fatal(err)
	}
	if err = repository.BindProductSpecGroup(ctx, model.CatalogProductSpecGroup{TenantID: tenantID, ProductID: productOneID, SpecGroupID: disabledSpecGroupID, SortOrder: 2}); err != nil {
		t.Fatal(err)
	}
	err = repository.BindSKUSpecValue(ctx, model.CatalogSKUSpecValue{TenantID: tenantID, SKUID: skuOneID, SpecValueID: specValueTwoID})
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("single specification second value code=%v err=%v", gerror.Code(err), err)
	}
	if err = repository.CreateSpecGroup(ctx, model.CatalogSpecGroup{ID: unboundSpecGroupID, TenantID: tenantID, Code: "temperature", Name: "Temperature", SelectionMode: "multiple", MaxSelect: 2, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateSpecValue(ctx, model.CatalogSpecValue{ID: unboundSpecValueID, TenantID: tenantID, SpecGroupID: unboundSpecGroupID, Code: "hot", Name: "Hot", Status: 1}); err != nil {
		t.Fatal(err)
	}
	err = repository.BindSKUSpecValue(ctx, model.CatalogSKUSpecValue{TenantID: tenantID, SKUID: skuOneID, SpecValueID: unboundSpecValueID})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("missing product specification binding code=%v err=%v", gerror.Code(err), err)
	}
	if err = repository.CreateSpecGroup(ctx, model.CatalogSpecGroup{ID: foreignSpecGroupID, TenantID: foreignTenantID, Code: "foreign-size", Name: "Foreign size", SelectionMode: "single", MaxSelect: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateSpecValue(ctx, model.CatalogSpecValue{ID: foreignSpecValueID, TenantID: foreignTenantID, SpecGroupID: foreignSpecGroupID, Code: "foreign-large", Name: "Foreign large", Status: 1}); err != nil {
		t.Fatal(err)
	}
	err = repository.CreateSpecValue(ctx, model.CatalogSpecValue{ID: ulid.Make().String(), TenantID: tenantID, SpecGroupID: ulid.Make().String(), Code: "orphan-value", Name: "Orphan", Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("missing specification group code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.CreateSpecValue(ctx, model.CatalogSpecValue{ID: ulid.Make().String(), TenantID: tenantID, SpecGroupID: foreignSpecGroupID, Code: "cross-tenant-value", Name: "Cross tenant", Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant specification value group code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.BindProductSpecGroup(ctx, model.CatalogProductSpecGroup{TenantID: tenantID, ProductID: productOneID, SpecGroupID: foreignSpecGroupID})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant specification group binding code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.BindSKUSpecValue(ctx, model.CatalogSKUSpecValue{TenantID: tenantID, SKUID: skuOneID, SpecValueID: foreignSpecValueID})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant specification value binding code=%v err=%v", gerror.Code(err), err)
	}

	if err = repository.CreateModifierGroup(ctx, model.CatalogModifierGroup{ID: modifierGroupID, TenantID: tenantID, Code: "toppings", Name: "Toppings", MinSelect: 0, MaxSelect: 2, AllowRepeat: true, SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateModifier(ctx, model.CatalogModifier{ID: modifierID, TenantID: tenantID, ModifierGroupID: modifierGroupID, Code: "pearl", Name: "Pearl", PriceAmount: 200, SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	mustInsertCatalog(t)(dao.CatalogModifiers.Ctx(ctx).Data(do.CatalogModifiers{Id: disabledModifierID, TenantId: tenantID, ModifierGroupId: modifierGroupID, Code: "disabled-modifier", Name: "Disabled Modifier", PriceAmount: 999, SortOrder: 2, Status: 2}).Insert())
	loadedModifierGroup, err := repository.GetModifierGroup(ctx, tenantID, modifierGroupID)
	if err != nil || loadedModifierGroup == nil || !loadedModifierGroup.AllowRepeat {
		t.Fatalf("get modifier group: %#v %v", loadedModifierGroup, err)
	}
	loadedModifier, err := repository.GetModifier(ctx, tenantID, modifierID)
	if err != nil || loadedModifier == nil || loadedModifier.PriceAmount != 200 {
		t.Fatalf("get modifier: %#v %v", loadedModifier, err)
	}
	if err = repository.BindProductModifierGroup(ctx, model.CatalogProductModifierGroup{TenantID: tenantID, ProductID: productOneID, ModifierGroupID: modifierGroupID, SortOrder: 1}); err != nil {
		t.Fatal(err)
	}
	var nullableOverride struct {
		MinSelect *uint `orm:"min_select"`
		MaxSelect *uint `orm:"max_select"`
	}
	if err = dao.CatalogProductModifierGroups.Ctx(ctx).
		Fields(dao.CatalogProductModifierGroups.Columns().MinSelect, dao.CatalogProductModifierGroups.Columns().MaxSelect).
		Where(do.CatalogProductModifierGroups{TenantId: tenantID, ProductId: productOneID, ModifierGroupId: modifierGroupID}).
		Scan(&nullableOverride); err != nil {
		t.Fatal(err)
	}
	if nullableOverride.MinSelect != nil || nullableOverride.MaxSelect != nil {
		t.Fatalf("modifier binding defaults must remain nullable: %#v", nullableOverride)
	}
	if err = repository.CreateModifierGroup(ctx, model.CatalogModifierGroup{ID: overrideModifierGroup, TenantID: tenantID, Code: "sauces", Name: "Sauces", MinSelect: 0, MaxSelect: 3, Status: 1}); err != nil {
		t.Fatal(err)
	}
	if err = repository.CreateModifier(ctx, model.CatalogModifier{ID: overrideModifierID, TenantID: tenantID, ModifierGroupID: overrideModifierGroup, Code: "chili", Name: "Chili", PriceAmount: 50, SortOrder: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	minOverride, maxOverride := uint(1), uint(2)
	if err = repository.BindProductModifierGroup(ctx, model.CatalogProductModifierGroup{TenantID: tenantID, ProductID: productOneID, ModifierGroupID: overrideModifierGroup, MinSelect: &minOverride, MaxSelect: &maxOverride, SortOrder: 2}); err != nil {
		t.Fatal(err)
	}
	var explicitOverride struct {
		MinSelect *uint `orm:"min_select"`
		MaxSelect *uint `orm:"max_select"`
	}
	if err = dao.CatalogProductModifierGroups.Ctx(ctx).
		Fields(dao.CatalogProductModifierGroups.Columns().MinSelect, dao.CatalogProductModifierGroups.Columns().MaxSelect).
		Where(do.CatalogProductModifierGroups{TenantId: tenantID, ProductId: productOneID, ModifierGroupId: overrideModifierGroup}).
		Scan(&explicitOverride); err != nil {
		t.Fatal(err)
	}
	if explicitOverride.MinSelect == nil || *explicitOverride.MinSelect != minOverride || explicitOverride.MaxSelect == nil || *explicitOverride.MaxSelect != maxOverride {
		t.Fatalf("modifier binding overrides: %#v", explicitOverride)
	}
	if err = repository.CreateModifierGroup(ctx, model.CatalogModifierGroup{ID: disabledModifierGroup, TenantID: tenantID, Code: "disabled-group", Name: "Disabled Group", MaxSelect: 1, Status: 2}); err != nil {
		t.Fatal(err)
	}
	if err = repository.BindProductModifierGroup(ctx, model.CatalogProductModifierGroup{TenantID: tenantID, ProductID: productOneID, ModifierGroupID: disabledModifierGroup, SortOrder: 3}); err != nil {
		t.Fatal(err)
	}
	err = repository.CreateModifier(ctx, model.CatalogModifier{ID: ulid.Make().String(), TenantID: tenantID, ModifierGroupID: ulid.Make().String(), Code: "orphan-modifier", Name: "Orphan", Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("missing modifier group code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.BindProductModifierGroup(ctx, model.CatalogProductModifierGroup{TenantID: tenantID, ProductID: ulid.Make().String(), ModifierGroupID: modifierGroupID})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("missing product modifier binding code=%v err=%v", gerror.Code(err), err)
	}
	if err = repository.CreateModifierGroup(ctx, model.CatalogModifierGroup{ID: foreignModifierGroup, TenantID: foreignTenantID, Code: "foreign-toppings", Name: "Foreign toppings", MaxSelect: 1, Status: 1}); err != nil {
		t.Fatal(err)
	}
	err = repository.CreateModifier(ctx, model.CatalogModifier{ID: ulid.Make().String(), TenantID: tenantID, ModifierGroupID: foreignModifierGroup, Code: "cross-tenant-modifier", Name: "Cross tenant", Status: 1})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant modifier group code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.BindProductModifierGroup(ctx, model.CatalogProductModifierGroup{TenantID: tenantID, ProductID: productOneID, ModifierGroupID: foreignModifierGroup})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant modifier group binding code=%v err=%v", gerror.Code(err), err)
	}

	zeroPrice, unavailable := int64(0), false
	if err = repository.PutStoreSKUOverride(ctx, model.StoreSKUOverride{TenantID: tenantID, StoreID: storeID, SKUID: skuOneID, PriceAmount: &zeroPrice, IsAvailable: &unavailable}); err != nil {
		t.Fatal(err)
	}
	loadedOverride, err := repository.GetStoreSKUOverride(ctx, tenantID, storeID, skuOneID)
	if err != nil || loadedOverride == nil || loadedOverride.PriceAmount == nil || *loadedOverride.PriceAmount != 0 || loadedOverride.IsAvailable == nil || *loadedOverride.IsAvailable {
		t.Fatalf("explicit zero/false override: %#v %v", loadedOverride, err)
	}
	overriddenMenu, err := repository.FindDraftMenu(ctx, tenantID, storeID)
	if err != nil {
		t.Fatal(err)
	}
	projected := overriddenMenu.Categories[1].Products[0].SKUs
	if len(projected) != 1 || projected[0].FinalPriceAmount != 0 || projected[0].Available {
		t.Fatalf("zero/false override draft projection: %#v", projected)
	}
	updatedPrice := int64(1500)
	if err = repository.PutStoreSKUOverride(ctx, model.StoreSKUOverride{TenantID: tenantID, StoreID: storeID, SKUID: skuOneID, PriceAmount: &updatedPrice}); err != nil {
		t.Fatal(err)
	}
	loadedOverride, err = repository.GetStoreSKUOverride(ctx, tenantID, storeID, skuOneID)
	if err != nil || loadedOverride == nil || loadedOverride.PriceAmount == nil || *loadedOverride.PriceAmount != updatedPrice || loadedOverride.IsAvailable != nil {
		t.Fatalf("single-field repeated PUT override: %#v %v", loadedOverride, err)
	}
	if err = repository.PutStoreSKUOverride(ctx, model.StoreSKUOverride{TenantID: tenantID, StoreID: storeID, SKUID: skuOneID}); err != nil {
		t.Fatal(err)
	}
	loadedOverride, err = repository.GetStoreSKUOverride(ctx, tenantID, storeID, skuOneID)
	if err != nil || loadedOverride != nil {
		t.Fatalf("two-nil override must delete row: %#v %v", loadedOverride, err)
	}
	err = repository.PutStoreSKUOverride(ctx, model.StoreSKUOverride{TenantID: tenantID, StoreID: foreignStoreID, SKUID: skuOneID, PriceAmount: &updatedPrice})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant override store code=%v err=%v", gerror.Code(err), err)
	}
	err = repository.PutStoreSKUOverride(ctx, model.StoreSKUOverride{TenantID: tenantID, StoreID: storeID, SKUID: foreignSKUID, PriceAmount: &updatedPrice})
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("cross-tenant override SKU code=%v err=%v", gerror.Code(err), err)
	}
	if err = repository.PutStoreSKUOverride(ctx, model.StoreSKUOverride{TenantID: tenantID, StoreID: storeID, SKUID: skuOneID, PriceAmount: &updatedPrice, IsAvailable: &unavailable}); err != nil {
		t.Fatal(err)
	}
	foreignMenu, err := repository.FindDraftMenu(ctx, tenantID, foreignStoreID)
	if err != nil || len(foreignMenu.Categories) != 0 {
		t.Fatalf("foreign store draft leaked tenant catalog: %#v %v", foreignMenu, err)
	}
	menu, err := repository.FindDraftMenu(ctx, tenantID, storeID)
	if err != nil {
		t.Fatal(err)
	}
	if menu.SchemaVersion != 2 || len(menu.Categories) != 2 || menu.Categories[0].ID != categoryTwoID || menu.Categories[1].ID != categoryOneID {
		t.Fatalf("schema/category filtering: %#v", menu)
	}
	if len(menu.Categories[0].Products) != 1 || menu.Categories[0].Products[0].ID != productTwoID || len(menu.Categories[1].Products) != 2 || menu.Categories[1].Products[1].ID != comboProductID {
		t.Fatalf("product filtering: %#v", menu)
	}
	standardProduct := menu.Categories[1].Products[0]
	if len(standardProduct.SKUs) != 1 || standardProduct.SKUs[0].ID != skuOneID || standardProduct.SKUs[0].FinalPriceAmount != 1500 || standardProduct.SKUs[0].Available ||
		len(standardProduct.SKUs[0].SpecValueIDs) != 1 || standardProduct.SKUs[0].SpecValueIDs[0] != specValueOneID {
		t.Fatalf("SKU override/spec projection: %#v", standardProduct.SKUs)
	}
	if len(standardProduct.SpecGroups) != 1 || standardProduct.SpecGroups[0].ID != specGroupID || len(standardProduct.SpecGroups[0].Values) != 2 ||
		standardProduct.SpecGroups[0].Values[0].ID != specValueOneID || standardProduct.SpecGroups[0].Values[1].ID != specValueTwoID {
		t.Fatalf("specification projection/filtering: %#v", standardProduct.SpecGroups)
	}
	if len(standardProduct.ModifierGroups) != 2 || standardProduct.ModifierGroups[0].ID != modifierGroupID || len(standardProduct.ModifierGroups[0].Modifiers) != 1 ||
		standardProduct.ModifierGroups[0].Modifiers[0].ID != modifierID || standardProduct.ModifierGroups[1].ID != overrideModifierGroup ||
		standardProduct.ModifierGroups[1].MinSelect != minOverride || standardProduct.ModifierGroups[1].MaxSelect != maxOverride ||
		len(standardProduct.ModifierGroups[1].Modifiers) != 1 || standardProduct.ModifierGroups[1].Modifiers[0].ID != overrideModifierID {
		t.Fatalf("modifier projection/override/filtering: %#v", standardProduct.ModifierGroups)
	}
	comboProduct := menu.Categories[1].Products[1]
	if comboProduct.Combo == nil || comboProduct.Combo.ID != comboID || len(comboProduct.Combo.Groups) != 1 || comboProduct.Combo.Groups[0].ID != comboGroupID ||
		len(comboProduct.Combo.Groups[0].Options) != 1 || comboProduct.Combo.Groups[0].Options[0].ID != comboOptionID ||
		comboProduct.Combo.Groups[0].Options[0].SKUID != skuOneID || comboProduct.Combo.Groups[0].Options[0].ID == skuOneID || comboProduct.Combo.Groups[0].Options[0].ProductID != productOneID ||
		comboProduct.Combo.Groups[0].Options[0].Available || comboProduct.Combo.Groups[0].Options[0].PriceDeltaAmount != -250 || !comboProduct.Combo.Groups[0].Options[0].IsDefault {
		t.Fatalf("combo projection/availability/filtering: %#v", comboProduct.Combo)
	}
	stableMenu, err := repository.FindDraftMenu(ctx, tenantID, storeID)
	if err != nil || !reflect.DeepEqual(menu, stableMenu) {
		t.Fatalf("draft structure is not stable: first=%#v second=%#v err=%v", menu, stableMenu, err)
	}
	authorization := &fakeAuthorization{result: identity.Authorization{Permissions: []string{PermissionPublish, PermissionRead}, Stores: []model.StoreScope{{StoreID: storeID}}}}
	service, err := NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	service.now = func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	actor := Actor{TenantID: tenantID, UserID: userID, StoreID: storeID}
	first, err := service.PublishMenu(ctx, actor, storeID, "integration-publish")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.PublishMenu(ctx, actor, storeID, "integration-publish")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || first.Version != 1 {
		t.Fatalf("idempotency: first=%#v second=%#v", first, second)
	}
	third, err := service.PublishMenu(ctx, actor, storeID, "integration-publish-2")
	if err != nil || third.Version != 2 || third.ID == first.ID {
		t.Fatalf("next version: %#v %v", third, err)
	}
	latest, err := repository.FindLatestPublication(ctx, tenantID, storeID)
	if err != nil || latest == nil || latest.ID != third.ID {
		t.Fatalf("latest: %#v %v", latest, err)
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(latest.Snapshot, &snapshot); err != nil {
		t.Fatal(err)
	}
	snapshotStandard := snapshot.Categories[1].Products[0]
	snapshotCombo := snapshot.Categories[1].Products[1]
	if snapshot.SchemaVersion != 2 || snapshot.Version != 2 || snapshotStandard.SKUs[0].Available ||
		len(snapshotStandard.SKUs[0].SpecValueIDs) != 1 || snapshotStandard.SKUs[0].SpecValueIDs[0] != specValueOneID ||
		snapshotStandard.SpecGroups[0].Values[0].ID != specValueOneID || snapshotStandard.ModifierGroups[1].MinSelect != minOverride ||
		snapshotStandard.ModifierGroups[1].Modifiers[0].ID != overrideModifierID || snapshotCombo.Combo == nil ||
		snapshotCombo.Combo.Groups[0].Options[0].ID != comboOptionID || snapshotCombo.Combo.Groups[0].Options[0].Available {
		t.Fatalf("nested v2 snapshot=%#v", snapshot)
	}
}

func mustInsertCatalog(t *testing.T) func(interface{}, error) {
	t.Helper()
	return func(_ interface{}, err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
}
