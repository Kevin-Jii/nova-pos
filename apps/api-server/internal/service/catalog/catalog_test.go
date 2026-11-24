package catalog

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeAuthorization struct {
	result identity.Authorization
	calls  int
}

func (f *fakeAuthorization) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	f.calls++
	return f.result, nil
}

type fakeRepository struct {
	categories            map[string]model.CatalogCategory
	products              map[string]model.CatalogProduct
	skus                  map[string]model.CatalogSKU
	specGroups            map[string]model.CatalogSpecGroup
	specValues            map[string]model.CatalogSpecValue
	productSpecGroups     []model.CatalogProductSpecGroup
	skuSpecValues         []model.CatalogSKUSpecValue
	modifierGroups        map[string]model.CatalogModifierGroup
	modifiers             map[string]model.CatalogModifier
	productModifierGroups []model.CatalogProductModifierGroup
	combos                map[string]model.CatalogCombo
	comboGroups           map[string]model.CatalogComboGroup
	comboOptions          map[string]model.CatalogComboOption
	storeSKUOverrides     map[string]model.StoreSKUOverride
	overrideWrites        int
	draft                 model.DraftMenu
	version               uint64
	publications          []model.MenuPublication
	platformAudits        []model.MenuPublication
	orderItemSKUs        map[string]int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		categories:        make(map[string]model.CatalogCategory),
		products:          make(map[string]model.CatalogProduct),
		skus:              make(map[string]model.CatalogSKU),
		specGroups:        make(map[string]model.CatalogSpecGroup),
		specValues:        make(map[string]model.CatalogSpecValue),
		modifierGroups:    make(map[string]model.CatalogModifierGroup),
		modifiers:         make(map[string]model.CatalogModifier),
		combos:            make(map[string]model.CatalogCombo),
		comboGroups:       make(map[string]model.CatalogComboGroup),
		comboOptions:      make(map[string]model.CatalogComboOption),
		storeSKUOverrides: make(map[string]model.StoreSKUOverride),
		orderItemSKUs:     make(map[string]int),
	}
}

func (f *fakeRepository) CreateCategory(_ context.Context, value model.CatalogCategory) error {
	f.categories[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetCategory(_ context.Context, tenantID, id string) (*model.CatalogCategory, error) {
	value, ok := f.categories[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) CreateProduct(_ context.Context, value model.CatalogProduct) error {
	f.products[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetProduct(_ context.Context, tenantID, id string) (*model.CatalogProduct, error) {
	value, ok := f.products[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) CreateSKU(_ context.Context, value model.CatalogSKU) error {
	f.skus[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetSKU(_ context.Context, tenantID, id string) (*model.CatalogSKU, error) {
	value, ok := f.skus[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) CreateSpecGroup(_ context.Context, value model.CatalogSpecGroup) error {
	f.specGroups[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetSpecGroup(_ context.Context, tenantID, id string) (*model.CatalogSpecGroup, error) {
	value, ok := f.specGroups[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) CreateSpecValue(_ context.Context, value model.CatalogSpecValue) error {
	f.specValues[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetSpecValue(_ context.Context, tenantID, id string) (*model.CatalogSpecValue, error) {
	value, ok := f.specValues[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) BindProductSpecGroup(_ context.Context, value model.CatalogProductSpecGroup) error {
	f.productSpecGroups = append(f.productSpecGroups, value)
	return nil
}
func (f *fakeRepository) BindSKUSpecValue(_ context.Context, value model.CatalogSKUSpecValue) error {
	f.skuSpecValues = append(f.skuSpecValues, value)
	return nil
}
func (f *fakeRepository) CreateModifierGroup(_ context.Context, value model.CatalogModifierGroup) error {
	f.modifierGroups[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetModifierGroup(_ context.Context, tenantID, id string) (*model.CatalogModifierGroup, error) {
	value, ok := f.modifierGroups[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) CreateModifier(_ context.Context, value model.CatalogModifier) error {
	f.modifiers[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetModifier(_ context.Context, tenantID, id string) (*model.CatalogModifier, error) {
	value, ok := f.modifiers[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) BindProductModifierGroup(_ context.Context, value model.CatalogProductModifierGroup) error {
	f.productModifierGroups = append(f.productModifierGroups, value)
	return nil
}
func (f *fakeRepository) CreateCombo(_ context.Context, value model.CatalogCombo) error {
	f.combos[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetCombo(_ context.Context, tenantID, id string) (*model.CatalogCombo, error) {
	value, ok := f.combos[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) CreateComboGroup(_ context.Context, value model.CatalogComboGroup) error {
	f.comboGroups[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetComboGroup(_ context.Context, tenantID, id string) (*model.CatalogComboGroup, error) {
	value, ok := f.comboGroups[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) CreateComboOption(_ context.Context, value model.CatalogComboOption) error {
	f.comboOptions[value.TenantID+value.ID] = value
	return nil
}
func (f *fakeRepository) GetComboOption(_ context.Context, tenantID, id string) (*model.CatalogComboOption, error) {
	value, ok := f.comboOptions[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) GetStoreSKUOverride(_ context.Context, tenantID, storeID, skuID string) (*model.StoreSKUOverride, error) {
	value, ok := f.storeSKUOverrides[tenantID+storeID+skuID]
	if !ok {
		return nil, nil
	}
	return &value, nil
}
func (f *fakeRepository) PutStoreSKUOverride(_ context.Context, value model.StoreSKUOverride) error {
	f.overrideWrites++
	f.storeSKUOverrides[value.TenantID+value.StoreID+value.SKUID] = value
	return nil
}
func (f *fakeRepository) FindDraftMenu(context.Context, string, string) (model.DraftMenu, error) {
	return f.draft, nil
}
func (f *fakeRepository) FindLatestPublication(context.Context, string, string) (*model.MenuPublication, error) {
	if len(f.publications) == 0 {
		return nil, nil
	}
	value := f.publications[len(f.publications)-1]
	return &value, nil
}
func (f *fakeRepository) WithinPublishTransaction(ctx context.Context, _, _ string, fn func(MenuPublishTransaction) error) error {
	return fn((*fakePublishTransaction)(f))
}

type fakePublishTransaction fakeRepository

func (f *fakePublishTransaction) FindPublicationByIdempotency(_ context.Context, key string) (*model.MenuPublication, error) {
	for _, publication := range f.publications {
		if publication.IdempotencyKey == key {
			value := publication
			return &value, nil
		}
	}
	return nil, nil
}
func (f *fakePublishTransaction) LockCurrentVersion(context.Context) (uint64, error) {
	return f.version, nil
}
func (f *fakePublishTransaction) FindDraftMenu(context.Context) (model.DraftMenu, error) {
	return f.draft, nil
}
func (f *fakePublishTransaction) InsertPublication(_ context.Context, value model.MenuPublication) error {
	f.publications = append(f.publications, value)
	return nil
}
func (f *fakePublishTransaction) InsertPlatformPublishAudit(_ context.Context, value model.MenuPublication) error {
	f.platformAudits = append(f.platformAudits, value)
	return nil
}
func (f *fakePublishTransaction) SetCurrentVersion(_ context.Context, version uint64) error {
	f.version = version
	return nil
}

func newAuthorizedService(t *testing.T, permissions ...string) (*Service, *fakeRepository, *fakeAuthorization) {
	t.Helper()
	repository := newFakeRepository()
	authorization := &fakeAuthorization{result: identity.Authorization{
		Permissions: permissions,
		Stores:      []model.StoreScope{{StoreID: "store-1"}},
	}}
	service, err := NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	ids := 0
	service.newID = func() string { ids++; return "id-" + string(rune('0'+ids)) }
	service.now = func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("CST", 8*60*60)) }
	return service, repository, authorization
}

func TestCatalogCreateReadUsesTenantAndFreshAuthorization(t *testing.T) {
	service, _, authorization := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	category, err := service.CreateCategory(context.Background(), actor, "store-1", CreateCategoryInput{Code: "food", Name: "Food"})
	if err != nil {
		t.Fatal(err)
	}
	if category.TenantID != actor.TenantID || category.Status != 1 {
		t.Fatalf("测试未通过：参数1=%+v", category)
	}
	read, err := service.GetCategory(context.Background(), actor, "store-1", category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if read.ID != category.ID {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", read.ID, category.ID)
	}
	if authorization.calls != 2 {
		t.Fatalf("测试未通过：参数1=%d", authorization.calls)
	}
}

func TestCatalogRejectsStoreClaimMismatchAndMissingPermission(t *testing.T) {
	service, _, _ := newAuthorizedService(t, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	_, err := service.GetDraftMenu(context.Background(), actor, "store-2")
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
	_, err = service.CreateCategory(context.Background(), actor, "store-1", CreateCategoryInput{Code: "x", Name: "X"})
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
}

func TestPlatformActorUsesTrustedTenantStoreWithoutTenantAuthorization(t *testing.T) {
	service, _, authorization := newAuthorizedService(t)
	actor := Actor{TenantID: "tenant-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-1"}
	category, err := service.CreateCategory(context.Background(), actor, "store-1", CreateCategoryInput{Code: "food", Name: "食品"})
	if err != nil {
		t.Fatal(err)
	}
	if category.TenantID != "tenant-1" || authorization.calls != 0 {
		t.Fatalf("平台目录授权边界错误：category=%+v authorizationCalls=%d", category, authorization.calls)
	}
}

func TestPlatformActorPublishesWithExplicitActorAndAudit(t *testing.T) {
	service, repository, authorization := newAuthorizedService(t)
	repository.draft = model.DraftMenu{}
	actor := Actor{TenantID: "tenant-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-1"}
	publication, err := service.PublishMenu(context.Background(), actor, "store-1", "request-1")
	if err != nil {
		t.Fatal(err)
	}
	if publication.PublishedBy != "" || publication.PlatformPublishedBy != actor.PlatformAdminID {
		t.Fatalf("平台发布者身份错误：%+v", publication)
	}
	if len(repository.platformAudits) != 1 || repository.platformAudits[0].ID != publication.ID {
		t.Fatalf("平台发布和审计必须在同一事务路径：%+v", repository.platformAudits)
	}
	if authorization.calls != 0 {
		t.Fatalf("平台发布不得伪装租户授权：calls=%d", authorization.calls)
	}
}

func TestCatalogActorIdentityBranchesAreStrictlyExclusive(t *testing.T) {
	service, _, authorization := newAuthorizedService(t, PermissionRead)
	tests := []Actor{
		{TenantID: "tenant-1", StoreID: "store-1"},
		{TenantID: "tenant-1", UserID: "user-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-1"},
		{TenantID: "tenant-1", PlatformAdminID: "short", StoreID: "store-1"},
		{TenantID: "tenant-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-2"},
	}
	for _, actor := range tests {
		_, err := service.GetDraftMenu(context.Background(), actor, "store-1")
		if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
			t.Fatalf("非法 actor 应被拒绝：actor=%+v err=%v", actor, err)
		}
	}
	if authorization.calls != 0 {
		t.Fatalf("非法平台 actor 不应进入租户授权：calls=%d", authorization.calls)
	}
}

func TestProductAndSKUCreateReadUseInt64Money(t *testing.T) {
	service, _, authorization := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	product, err := service.CreateProduct(context.Background(), actor, "store-1", CreateProductInput{
		CategoryID: "category-1", Code: "tea", Name: "Tea",
	})
	if err != nil {
		t.Fatal(err)
	}
	readProduct, err := service.GetProduct(context.Background(), actor, "store-1", product.ID)
	if err != nil {
		t.Fatal(err)
	}
	if readProduct.ID != product.ID || readProduct.ProductType != "standard" {
		t.Fatalf("测试未通过：参数1=%+v", readProduct)
	}

	sku, err := service.CreateSKU(context.Background(), actor, "store-1", CreateSKUInput{
		ProductID: product.ID, Code: "sku-1", Name: "Large", PriceAmount: 9_007_199_254_740_991,
	})
	if err != nil {
		t.Fatal(err)
	}
	readSKU, err := service.GetSKU(context.Background(), actor, "store-1", sku.ID)
	if err != nil {
		t.Fatal(err)
	}
	if readSKU.PriceAmount != 9_007_199_254_740_991 {
		t.Fatalf("测试未通过：参数1=%d", readSKU.PriceAmount)
	}
	_, err = service.CreateSKU(context.Background(), actor, "store-1", CreateSKUInput{ProductID: "p", Code: "bad", Name: "Bad", PriceAmount: -1})
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
	if authorization.calls != 5 {
		t.Fatalf("测试未通过：参数1=%d", authorization.calls)
	}
}

func TestSpecificationCreateReadBindAndValidation(t *testing.T) {
	service, repository, authorization := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}

	_, err := service.CreateSpecGroup(context.Background(), actor, "store-1", CreateSpecGroupInput{
		Code: "bad", Name: "Bad", SelectionMode: "single", MinSelect: 0, MaxSelect: 2,
	})
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
	group, err := service.CreateSpecGroup(context.Background(), actor, "store-1", CreateSpecGroupInput{
		Code: "size", Name: "Size", SelectionMode: "single", MinSelect: 1, MaxSelect: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	readGroup, err := service.GetSpecGroup(context.Background(), actor, "store-1", group.ID)
	if err != nil || readGroup.ID != group.ID || readGroup.TenantID != actor.TenantID {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", readGroup, err)
	}
	value, err := service.CreateSpecValue(context.Background(), actor, "store-1", CreateSpecValueInput{
		SpecGroupID: group.ID, Code: "large", Name: "Large",
	})
	if err != nil {
		t.Fatal(err)
	}
	readValue, err := service.GetSpecValue(context.Background(), actor, "store-1", value.ID)
	if err != nil || readValue.ID != value.ID {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", readValue, err)
	}
	if _, err = service.BindProductSpecGroup(context.Background(), actor, "store-1", BindProductSpecGroupInput{ProductID: "product-1", SpecGroupID: group.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err = service.BindSKUSpecValue(context.Background(), actor, "store-1", BindSKUSpecValueInput{SKUID: "sku-1", SpecValueID: value.ID}); err != nil {
		t.Fatal(err)
	}
	if len(repository.productSpecGroups) != 1 || repository.productSpecGroups[0].TenantID != actor.TenantID ||
		len(repository.skuSpecValues) != 1 || repository.skuSpecValues[0].SpecValueID != value.ID {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%+v", repository.productSpecGroups, repository.skuSpecValues)
	}
	if authorization.calls != 7 {
		t.Fatalf("测试未通过：参数1=%d", authorization.calls)
	}
}

func TestModifierCreateReadBindAndValidation(t *testing.T) {
	service, repository, authorization := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}

	_, err := service.CreateModifier(context.Background(), actor, "store-1", CreateModifierInput{
		ModifierGroupID: "group-1", Code: "bad", Name: "Bad", PriceAmount: -1,
	})
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
	min, max := uint(2), uint(1)
	_, err = service.BindProductModifierGroup(context.Background(), actor, "store-1", BindProductModifierGroupInput{
		ProductID: "product-1", ModifierGroupID: "group-1", MinSelect: &min, MaxSelect: &max,
	})
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
	group, err := service.CreateModifierGroup(context.Background(), actor, "store-1", CreateModifierGroupInput{
		Code: "topping", Name: "Topping", MinSelect: 0, MaxSelect: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	readGroup, err := service.GetModifierGroup(context.Background(), actor, "store-1", group.ID)
	if err != nil || readGroup.ID != group.ID {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", readGroup, err)
	}
	modifier, err := service.CreateModifier(context.Background(), actor, "store-1", CreateModifierInput{
		ModifierGroupID: group.ID, Code: "pearl", Name: "Pearl", PriceAmount: 200,
	})
	if err != nil {
		t.Fatal(err)
	}
	readModifier, err := service.GetModifier(context.Background(), actor, "store-1", modifier.ID)
	if err != nil || readModifier.PriceAmount != 200 {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", readModifier, err)
	}
	min, max = 0, 1
	binding, err := service.BindProductModifierGroup(context.Background(), actor, "store-1", BindProductModifierGroupInput{
		ProductID: "product-1", ModifierGroupID: group.ID, MinSelect: &min, MaxSelect: &max,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(repository.productModifierGroups) != 1 || binding.TenantID != actor.TenantID || *binding.MaxSelect != 1 {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%+v", binding, repository.productModifierGroups)
	}
	if authorization.calls != 7 {
		t.Fatalf("测试未通过：参数1=%d", authorization.calls)
	}
}

func TestComboCreateReadValidationAndFreshAuthorization(t *testing.T) {
	service, repository, authorization := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}

	combo, err := service.CreateCombo(context.Background(), actor, "store-1", CreateComboInput{
		ProductID: "product-1", Code: " lunch ", Name: " Lunch Combo ",
	})
	if err != nil {
		t.Fatal(err)
	}
	readCombo, err := service.GetCombo(context.Background(), actor, "store-1", combo.ID)
	if err != nil || readCombo.Code != "lunch" || readCombo.Status != 1 {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", readCombo, err)
	}

	_, err = service.CreateComboGroup(context.Background(), actor, "store-1", CreateComboGroupInput{
		ComboID: combo.ID, Name: "Invalid", MinSelect: 2, MaxSelect: 1,
	})
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || len(repository.comboGroups) != 0 {
		t.Fatalf("测试未通过：参数1=%v，参数2=%d", err, len(repository.comboGroups))
	}
	group, err := service.CreateComboGroup(context.Background(), actor, "store-1", CreateComboGroupInput{
		ComboID: combo.ID, Name: "Main", MinSelect: 1, MaxSelect: 1, SortOrder: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	readGroup, err := service.GetComboGroup(context.Background(), actor, "store-1", group.ID)
	if err != nil || readGroup.ComboID != combo.ID || readGroup.SortOrder != 2 {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", readGroup, err)
	}

	option, err := service.CreateComboOption(context.Background(), actor, "store-1", CreateComboOptionInput{
		ComboGroupID: group.ID, SKUID: "sku-1", PriceDeltaAmount: -250, IsDefault: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	readOption, err := service.GetComboOption(context.Background(), actor, "store-1", option.ID)
	if err != nil || readOption.PriceDeltaAmount != -250 || !readOption.IsDefault {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", readOption, err)
	}
	if authorization.calls != 7 {
		t.Fatalf("测试未通过：参数1=%d", authorization.calls)
	}
}

func TestStoreSKUOverrideNullableValuesValidationAndStoreAuthorization(t *testing.T) {
	service, repository, authorization := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}

	inherited, err := service.PutStoreSKUOverride(context.Background(), actor, "store-1", "sku-1", PutStoreSKUOverrideInput{})
	if err != nil || inherited.PriceAmount != nil || inherited.IsAvailable != nil {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", inherited, err)
	}
	zero := int64(0)
	unavailable := false
	override, err := service.PutStoreSKUOverride(context.Background(), actor, "store-1", "sku-1", PutStoreSKUOverrideInput{
		PriceAmount: &zero, IsAvailable: &unavailable,
	})
	if err != nil || override.PriceAmount == nil || *override.PriceAmount != 0 || override.IsAvailable == nil || *override.IsAvailable {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", override, err)
	}
	read, err := service.GetStoreSKUOverride(context.Background(), actor, "store-1", "sku-1")
	if err != nil || read.PriceAmount == nil || *read.PriceAmount != 0 || read.IsAvailable == nil || *read.IsAvailable {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%v", read, err)
	}

	negative := int64(-1)
	_, err = service.PutStoreSKUOverride(context.Background(), actor, "store-1", "sku-1", PutStoreSKUOverrideInput{PriceAmount: &negative})
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
	writesBeforeMismatch := repository.overrideWrites
	_, err = service.PutStoreSKUOverride(context.Background(), actor, "store-2", "sku-1", PutStoreSKUOverrideInput{PriceAmount: &zero})
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() || repository.overrideWrites != writesBeforeMismatch {
		t.Fatalf("测试未通过：参数1=%v，参数2=%d，参数3=%d", err, repository.overrideWrites, writesBeforeMismatch)
	}
	if authorization.calls != 4 {
		t.Fatalf("测试未通过：参数1=%d", authorization.calls)
	}
}

func validV2DraftMenu() model.DraftMenu {
	return model.DraftMenu{StoreID: "store-1", Categories: []model.DraftMenuCategory{{
		ID: "category-1", Code: "drink", Name: "Drinks", Products: []model.DraftMenuProduct{{
			ID: "product-1", Code: "tea", Name: "Tea", ProductType: "standard",
			SKUs:           []model.DraftMenuSKU{{ID: "sku-1", Code: "tea-large", Name: "Large", FinalPriceAmount: 1288, Available: true, SpecValueIDs: []string{"value-large"}}},
			SpecGroups:     []model.DraftMenuSpecGroup{{ID: "spec-size", Code: "size", Name: "Size", SelectionMode: "single", MinSelect: 1, MaxSelect: 1, Values: []model.DraftMenuSpecValue{{ID: "value-large", Code: "large", Name: "Large"}}}},
			ModifierGroups: []model.DraftMenuModifierGroup{{ID: "modifier-toppings", Code: "toppings", Name: "Toppings", MaxSelect: 1, Modifiers: []model.DraftMenuModifier{{ID: "modifier-pearl", Code: "pearl", Name: "Pearl", PriceAmount: 200}}}},
		}, {
			ID: "product-combo", Code: "tea-set", Name: "Tea Set", ProductType: "combo",
			SKUs: []model.DraftMenuSKU{{ID: "sku-combo", Code: "tea-set-one", Name: "Tea Set", FinalPriceAmount: 1800, Available: true}},
			Combo: &model.DraftMenuCombo{ID: "combo-1", Code: "tea-set", Name: "Tea Set", Groups: []model.DraftMenuComboGroup{{
				ID: "combo-group-1", Name: "Drink", MinSelect: 1, MaxSelect: 1, Options: []model.DraftMenuComboOption{{ID: "combo-option-1", SKUID: "sku-1", Code: "tea-large", Name: "Large", ProductID: "product-1", ProductCode: "tea", ProductName: "Tea", Available: true, IsDefault: true}},
			}}},
		}},
	}}}
}

func TestPublishMenuCreatesImmutableV2SnapshotAndIsIdempotent(t *testing.T) {
	service, repository, authorization := newAuthorizedService(t, PermissionPublish, PermissionRead)
	repository.draft = validV2DraftMenu()
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	first, err := service.PublishMenu(context.Background(), actor, "store-1", "request-1")
	if err != nil {
		t.Fatal(err)
	}

	// 已有幂等键必须先返回不可变的发布记录，
	// 而不是重新校验之后已变为无效的草稿。
	repository.draft.Categories[0].Products[1].Combo = nil
	second, err := service.PublishMenu(context.Background(), actor, "store-1", "request-1")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || first.Version != 1 || repository.version != 1 || len(repository.publications) != 1 {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%+v，参数3=%d，参数4=%d", first, second, repository.version, len(repository.publications))
	}
	if first.PublishedBy != actor.UserID || first.PlatformPublishedBy != "" || len(repository.platformAudits) != 0 {
		t.Fatalf("租户发布不得产生平台身份或平台审计：publication=%+v audits=%+v", first, repository.platformAudits)
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(first.Snapshot, &snapshot); err != nil {
		t.Fatal(err)
	}
	standard := snapshot.Categories[0].Products[0]
	combo := snapshot.Categories[0].Products[1]
	if snapshot.SchemaVersion != 2 || snapshot.StoreID != "store-1" || snapshot.Version != 1 ||
		standard.SKUs[0].FinalPriceAmount != 1288 || standard.SKUs[0].SpecValueIDs[0] != "value-large" ||
		standard.SpecGroups[0].Values[0].ID != "value-large" || standard.ModifierGroups[0].Modifiers[0].ID != "modifier-pearl" ||
		combo.Combo == nil || combo.Combo.Groups[0].Options[0].ID != "combo-option-1" {
		t.Fatalf("测试未通过：参数1=%+v", snapshot)
	}
	if len(first.SnapshotSHA256) != 64 {
		t.Fatalf("测试未通过：参数1=%d", len(first.SnapshotSHA256))
	}
	repository.draft.Categories[0].Products[0].SKUs[0].FinalPriceAmount = 9999
	var stored model.MenuSnapshot
	if err = json.Unmarshal(repository.publications[0].Snapshot, &stored); err != nil {
		t.Fatal(err)
	}
	if stored.Categories[0].Products[0].SKUs[0].FinalPriceAmount != 1288 {
		t.Fatal("测试未通过")
	}
	if authorization.calls != 2 {
		t.Fatalf("测试未通过：参数1=%d", authorization.calls)
	}
}

func TestPublishMenuRejectsIncompleteCombos(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*model.DraftMenuProduct)
	}{
		{name: "套餐没有定义", mutate: func(product *model.DraftMenuProduct) { product.Combo = nil }},
		{name: "套餐没有分组", mutate: func(product *model.DraftMenuProduct) { product.Combo.Groups = nil }},
		{name: "有效选项少于最小值", mutate: func(product *model.DraftMenuProduct) { product.Combo.Groups[0].MinSelect = 2 }},
		{name: "默认选项少于最小值", mutate: func(product *model.DraftMenuProduct) { product.Combo.Groups[0].Options[0].IsDefault = false }},
		{name: "默认选项多于最大值", mutate: func(product *model.DraftMenuProduct) {
			group := &product.Combo.Groups[0]
			group.Options = append(group.Options, model.DraftMenuComboOption{ID: "combo-option-2", Available: true, IsDefault: true})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, repository, _ := newAuthorizedService(t, PermissionPublish)
			repository.draft = validV2DraftMenu()
			tt.mutate(&repository.draft.Categories[0].Products[1])
			actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
			_, err := service.PublishMenu(context.Background(), actor, "store-1", "request-invalid")
			if gerror.Code(err).Code() != consts.CodeConflict.Code() {
				t.Fatalf("测试未通过：参数1=%v，参数2=%v", gerror.Code(err), err)
			}
			if repository.version != 0 || len(repository.publications) != 0 {
				t.Fatalf("测试未通过：参数1=%d，参数2=%d", repository.version, len(repository.publications))
			}
		})
	}
}

func TestLatestPublicationNotFound(t *testing.T) {
	service, _, _ := newAuthorizedService(t, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	_, err := service.GetLatestPublishedMenu(context.Background(), actor, "store-1")
	if gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
}
