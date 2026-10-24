// Package catalog implements tenant catalog authoring and store menu publishing.
// Persistence is behind interfaces until the schema has been applied and
// GoFrame DAO/DO/entity files can be generated from the real MySQL database.
package catalog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	PermissionRead    = "catalog.read"
	PermissionWrite   = "catalog.write"
	PermissionPublish = "catalog.publish"
)

type Actor struct {
	TenantID string
	UserID   string
	StoreID  string
}

type CreateCategoryInput struct {
	ParentID    string
	Code        string
	Name        string
	Description string
	SortOrder   int
}

type CreateProductInput struct {
	CategoryID  string
	Code        string
	Name        string
	Description string
	ImageURL    string
	ProductType string
	SortOrder   int
}

type CreateSKUInput struct {
	ProductID   string
	Code        string
	Name        string
	Barcode     string
	PriceAmount int64
	CostAmount  *int64
	IsDefault   bool
	SortOrder   int
}

type CreateSpecGroupInput struct {
	Code          string
	Name          string
	SelectionMode string
	MinSelect     uint
	MaxSelect     uint
	SortOrder     int
}

type CreateSpecValueInput struct {
	SpecGroupID string
	Code        string
	Name        string
	SortOrder   int
}

type BindProductSpecGroupInput struct {
	ProductID   string
	SpecGroupID string
	SortOrder   int
}

type BindSKUSpecValueInput struct {
	SKUID       string
	SpecValueID string
}

type CreateModifierGroupInput struct {
	Code        string
	Name        string
	MinSelect   uint
	MaxSelect   uint
	AllowRepeat bool
	SortOrder   int
}

type CreateModifierInput struct {
	ModifierGroupID string
	Code            string
	Name            string
	PriceAmount     int64
	SortOrder       int
}

type BindProductModifierGroupInput struct {
	ProductID       string
	ModifierGroupID string
	MinSelect       *uint
	MaxSelect       *uint
	SortOrder       int
}

type CreateComboInput struct {
	ProductID string
	Code      string
	Name      string
}

type CreateComboGroupInput struct {
	ComboID   string
	Name      string
	MinSelect uint
	MaxSelect uint
	SortOrder int
}

type CreateComboOptionInput struct {
	ComboGroupID     string
	SKUID            string
	PriceDeltaAmount int64
	IsDefault        bool
	SortOrder        int
}

type StoreSKUOverrideInput struct {
	PriceAmount *int64
	IsAvailable *bool
}

// PutStoreSKUOverrideInput is retained as an operation-specific alias.
type PutStoreSKUOverrideInput = StoreSKUOverrideInput

type AuthorizationProvider interface {
	GetAuthorization(ctx context.Context, tenantID, userID string) (identity.Authorization, error)
}

// Repository methods must always constrain reads and writes by tenantID. A nil
// result from a Get method means not found. Duplicate business keys should be
// returned with CodeConflict by the concrete repository.
type Repository interface {
	CreateCategory(ctx context.Context, category model.CatalogCategory) error
	GetCategory(ctx context.Context, tenantID, categoryID string) (*model.CatalogCategory, error)
	CreateProduct(ctx context.Context, product model.CatalogProduct) error
	GetProduct(ctx context.Context, tenantID, productID string) (*model.CatalogProduct, error)
	CreateSKU(ctx context.Context, sku model.CatalogSKU) error
	GetSKU(ctx context.Context, tenantID, skuID string) (*model.CatalogSKU, error)
	FindDraftMenu(ctx context.Context, tenantID, storeID string) (model.DraftMenu, error)
	FindLatestPublication(ctx context.Context, tenantID, storeID string) (*model.MenuPublication, error)
	WithinPublishTransaction(ctx context.Context, tenantID, storeID string, fn func(MenuPublishTransaction) error) error
}

// CatalogDetailsRepository contains specification and modifier persistence.
// It is kept separate so repositories implementing the earlier catalog core
// contract remain source-compatible.
type CatalogDetailsRepository interface {
	CreateSpecGroup(ctx context.Context, group model.CatalogSpecGroup) error
	GetSpecGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogSpecGroup, error)
	CreateSpecValue(ctx context.Context, value model.CatalogSpecValue) error
	GetSpecValue(ctx context.Context, tenantID, valueID string) (*model.CatalogSpecValue, error)
	BindProductSpecGroup(ctx context.Context, binding model.CatalogProductSpecGroup) error
	BindSKUSpecValue(ctx context.Context, binding model.CatalogSKUSpecValue) error
	CreateModifierGroup(ctx context.Context, group model.CatalogModifierGroup) error
	GetModifierGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogModifierGroup, error)
	CreateModifier(ctx context.Context, modifier model.CatalogModifier) error
	GetModifier(ctx context.Context, tenantID, modifierID string) (*model.CatalogModifier, error)
	BindProductModifierGroup(ctx context.Context, binding model.CatalogProductModifierGroup) error
}

// CatalogComboRepository is separate from the core/details contracts so older
// repository fakes can continue to construct a Service while adopting combos.
type CatalogComboRepository interface {
	CreateCombo(ctx context.Context, combo model.CatalogCombo) error
	GetCombo(ctx context.Context, tenantID, comboID string) (*model.CatalogCombo, error)
	CreateComboGroup(ctx context.Context, group model.CatalogComboGroup) error
	GetComboGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogComboGroup, error)
	CreateComboOption(ctx context.Context, option model.CatalogComboOption) error
	GetComboOption(ctx context.Context, tenantID, optionID string) (*model.CatalogComboOption, error)
}

type StoreSKUOverrideRepository interface {
	GetStoreSKUOverride(ctx context.Context, tenantID, storeID, skuID string) (*model.StoreSKUOverride, error)
	PutStoreSKUOverride(ctx context.Context, override model.StoreSKUOverride) error
}

// MenuPublishTransaction is valid only during the WithinPublishTransaction
// callback. LockCurrentVersion must create the state row if needed and lock it
// with SELECT ... FOR UPDATE. InsertPublication and SetCurrentVersion must use
// the same transaction.
type MenuPublishTransaction interface {
	FindPublicationByIdempotency(ctx context.Context, idempotencyKey string) (*model.MenuPublication, error)
	LockCurrentVersion(ctx context.Context) (uint64, error)
	FindDraftMenu(ctx context.Context) (model.DraftMenu, error)
	InsertPublication(ctx context.Context, publication model.MenuPublication) error
	SetCurrentVersion(ctx context.Context, version uint64) error
}

type Service struct {
	repository        Repository
	catalogDetails    CatalogDetailsRepository
	catalogCombos     CatalogComboRepository
	storeSKUOverrides StoreSKUOverrideRepository
	authorization     AuthorizationProvider
	now               func() time.Time
	newID             func() string
}

func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("catalog repository and authorization provider are required")
	}
	return &Service{
		repository: repository, catalogDetails: detailsRepositoryOrNil(repository),
		catalogCombos: comboRepositoryOrNil(repository), storeSKUOverrides: storeSKUOverrideRepositoryOrNil(repository),
		authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() },
	}, nil
}

func (s *Service) CreateCategory(ctx context.Context, actor Actor, storeID string, input CreateCategoryInput) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "category code and name are required")
	}
	category := model.CatalogCategory{
		ID: s.newID(), TenantID: actor.TenantID, ParentID: input.ParentID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		Description: input.Description, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateCategory(ctx, category); err != nil {
		return nil, preserveCode(err, "create catalog category")
	}
	return &category, nil
}

func (s *Service) GetCategory(ctx context.Context, actor Actor, storeID, categoryID string) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	category, err := s.repository.GetCategory(ctx, actor.TenantID, categoryID)
	if err != nil {
		return nil, preserveCode(err, "get catalog category")
	}
	if category == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return category, nil
}

func (s *Service) CreateProduct(ctx context.Context, actor Actor, storeID string, input CreateProductInput) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	productType := strings.TrimSpace(input.ProductType)
	if productType == "" {
		productType = "standard"
	}
	if strings.TrimSpace(input.CategoryID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || (productType != "standard" && productType != "combo") {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid product")
	}
	product := model.CatalogProduct{
		ID: s.newID(), TenantID: actor.TenantID, CategoryID: input.CategoryID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		Description: input.Description, ImageURL: input.ImageURL, ProductType: productType,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateProduct(ctx, product); err != nil {
		return nil, preserveCode(err, "create catalog product")
	}
	return &product, nil
}

func (s *Service) GetProduct(ctx context.Context, actor Actor, storeID, productID string) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	product, err := s.repository.GetProduct(ctx, actor.TenantID, productID)
	if err != nil {
		return nil, preserveCode(err, "get catalog product")
	}
	if product == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return product, nil
}

func (s *Service) CreateSKU(ctx context.Context, actor Actor, storeID string, input CreateSKUInput) (*model.CatalogSKU, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || input.PriceAmount < 0 || (input.CostAmount != nil && *input.CostAmount < 0) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid SKU")
	}
	sku := model.CatalogSKU{
		ID: s.newID(), TenantID: actor.TenantID, ProductID: input.ProductID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name), Barcode: strings.TrimSpace(input.Barcode),
		PriceAmount: input.PriceAmount, CostAmount: input.CostAmount, IsDefault: input.IsDefault,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateSKU(ctx, sku); err != nil {
		return nil, preserveCode(err, "create catalog SKU")
	}
	return &sku, nil
}

func (s *Service) GetSKU(ctx context.Context, actor Actor, storeID, skuID string) (*model.CatalogSKU, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "get catalog SKU")
	}
	if sku == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return sku, nil
}

func detailsRepositoryOrNil(repository Repository) CatalogDetailsRepository {
	details, _ := repository.(CatalogDetailsRepository)
	return details
}

func comboRepositoryOrNil(repository Repository) CatalogComboRepository {
	combos, _ := repository.(CatalogComboRepository)
	return combos
}

func storeSKUOverrideRepositoryOrNil(repository Repository) StoreSKUOverrideRepository {
	overrides, _ := repository.(StoreSKUOverrideRepository)
	return overrides
}

func (s *Service) CreateSpecGroup(ctx context.Context, actor Actor, storeID string, input CreateSpecGroupInput) (*model.CatalogSpecGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	mode := strings.TrimSpace(input.SelectionMode)
	if mode == "" {
		mode = "single"
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" ||
		(mode != "single" && mode != "multiple") || input.MaxSelect < input.MinSelect ||
		(mode == "single" && input.MaxSelect > 1) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid specification group")
	}
	group := model.CatalogSpecGroup{
		ID: s.newID(), TenantID: actor.TenantID, Code: strings.TrimSpace(input.Code),
		Name: strings.TrimSpace(input.Name), SelectionMode: mode, MinSelect: input.MinSelect,
		MaxSelect: input.MaxSelect, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateSpecGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "create catalog specification group")
	}
	return &group, nil
}

func (s *Service) GetSpecGroup(ctx context.Context, actor Actor, storeID, groupID string) (*model.CatalogSpecGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	group, err := s.catalogDetails.GetSpecGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "get catalog specification group")
	}
	if group == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return group, nil
}

func (s *Service) CreateSpecValue(ctx context.Context, actor Actor, storeID string, input CreateSpecValueInput) (*model.CatalogSpecValue, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.SpecGroupID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid specification value")
	}
	value := model.CatalogSpecValue{
		ID: s.newID(), TenantID: actor.TenantID, SpecGroupID: input.SpecGroupID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateSpecValue(ctx, value); err != nil {
		return nil, preserveCode(err, "create catalog specification value")
	}
	return &value, nil
}

func (s *Service) GetSpecValue(ctx context.Context, actor Actor, storeID, valueID string) (*model.CatalogSpecValue, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	value, err := s.catalogDetails.GetSpecValue(ctx, actor.TenantID, valueID)
	if err != nil {
		return nil, preserveCode(err, "get catalog specification value")
	}
	if value == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return value, nil
}

func (s *Service) BindProductSpecGroup(ctx context.Context, actor Actor, storeID string, input BindProductSpecGroupInput) (*model.CatalogProductSpecGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.SpecGroupID) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "product and specification group are required")
	}
	binding := model.CatalogProductSpecGroup{TenantID: actor.TenantID, ProductID: input.ProductID, SpecGroupID: input.SpecGroupID, SortOrder: input.SortOrder}
	if err := s.catalogDetails.BindProductSpecGroup(ctx, binding); err != nil {
		return nil, preserveCode(err, "bind product specification group")
	}
	return &binding, nil
}

func (s *Service) BindSKUSpecValue(ctx context.Context, actor Actor, storeID string, input BindSKUSpecValueInput) (*model.CatalogSKUSpecValue, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.SKUID) == "" || strings.TrimSpace(input.SpecValueID) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "SKU and specification value are required")
	}
	binding := model.CatalogSKUSpecValue{TenantID: actor.TenantID, SKUID: input.SKUID, SpecValueID: input.SpecValueID}
	if err := s.catalogDetails.BindSKUSpecValue(ctx, binding); err != nil {
		return nil, preserveCode(err, "bind SKU specification value")
	}
	return &binding, nil
}

func (s *Service) CreateModifierGroup(ctx context.Context, actor Actor, storeID string, input CreateModifierGroupInput) (*model.CatalogModifierGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || input.MaxSelect < input.MinSelect {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid modifier group")
	}
	group := model.CatalogModifierGroup{
		ID: s.newID(), TenantID: actor.TenantID, Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		MinSelect: input.MinSelect, MaxSelect: input.MaxSelect, AllowRepeat: input.AllowRepeat, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateModifierGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "create catalog modifier group")
	}
	return &group, nil
}

func (s *Service) GetModifierGroup(ctx context.Context, actor Actor, storeID, groupID string) (*model.CatalogModifierGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	group, err := s.catalogDetails.GetModifierGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "get catalog modifier group")
	}
	if group == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return group, nil
}

func (s *Service) CreateModifier(ctx context.Context, actor Actor, storeID string, input CreateModifierInput) (*model.CatalogModifier, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ModifierGroupID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || input.PriceAmount < 0 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid modifier")
	}
	modifier := model.CatalogModifier{
		ID: s.newID(), TenantID: actor.TenantID, ModifierGroupID: input.ModifierGroupID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name), PriceAmount: input.PriceAmount,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateModifier(ctx, modifier); err != nil {
		return nil, preserveCode(err, "create catalog modifier")
	}
	return &modifier, nil
}

func (s *Service) GetModifier(ctx context.Context, actor Actor, storeID, modifierID string) (*model.CatalogModifier, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	modifier, err := s.catalogDetails.GetModifier(ctx, actor.TenantID, modifierID)
	if err != nil {
		return nil, preserveCode(err, "get catalog modifier")
	}
	if modifier == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return modifier, nil
}

func (s *Service) BindProductModifierGroup(ctx context.Context, actor Actor, storeID string, input BindProductModifierGroupInput) (*model.CatalogProductModifierGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.ModifierGroupID) == "" ||
		(input.MinSelect != nil && input.MaxSelect != nil && *input.MaxSelect < *input.MinSelect) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid product modifier group binding")
	}
	binding := model.CatalogProductModifierGroup{
		TenantID: actor.TenantID, ProductID: input.ProductID, ModifierGroupID: input.ModifierGroupID,
		MinSelect: input.MinSelect, MaxSelect: input.MaxSelect, SortOrder: input.SortOrder,
	}
	if err := s.catalogDetails.BindProductModifierGroup(ctx, binding); err != nil {
		return nil, preserveCode(err, "bind product modifier group")
	}
	return &binding, nil
}

func (s *Service) requireCatalogDetails() error {
	if s.catalogDetails == nil {
		return gerror.NewCode(consts.CodeInternal, "catalog details repository is unavailable")
	}
	return nil
}

func (s *Service) CreateCombo(ctx context.Context, actor Actor, storeID string, input CreateComboInput) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "catalog combo repository is unavailable")
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid combo")
	}
	combo := model.CatalogCombo{
		ID: s.newID(), TenantID: actor.TenantID, ProductID: input.ProductID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name), Status: 1,
	}
	if err := s.catalogCombos.CreateCombo(ctx, combo); err != nil {
		return nil, preserveCode(err, "create catalog combo")
	}
	return &combo, nil
}

func (s *Service) GetCombo(ctx context.Context, actor Actor, storeID, comboID string) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "catalog combo repository is unavailable")
	}
	combo, err := s.catalogCombos.GetCombo(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "get catalog combo")
	}
	if combo == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return combo, nil
}

func (s *Service) CreateComboGroup(ctx context.Context, actor Actor, storeID string, input CreateComboGroupInput) (*model.CatalogComboGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "catalog combo repository is unavailable")
	}
	if strings.TrimSpace(input.ComboID) == "" || strings.TrimSpace(input.Name) == "" || input.MaxSelect < input.MinSelect {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid combo group")
	}
	group := model.CatalogComboGroup{
		ID: s.newID(), TenantID: actor.TenantID, ComboID: input.ComboID,
		Name: strings.TrimSpace(input.Name), MinSelect: input.MinSelect,
		MaxSelect: input.MaxSelect, SortOrder: input.SortOrder,
	}
	if err := s.catalogCombos.CreateComboGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "create catalog combo group")
	}
	return &group, nil
}

func (s *Service) GetComboGroup(ctx context.Context, actor Actor, storeID, groupID string) (*model.CatalogComboGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "catalog combo repository is unavailable")
	}
	group, err := s.catalogCombos.GetComboGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "get catalog combo group")
	}
	if group == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return group, nil
}

func (s *Service) CreateComboOption(ctx context.Context, actor Actor, storeID string, input CreateComboOptionInput) (*model.CatalogComboOption, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "catalog combo repository is unavailable")
	}
	if strings.TrimSpace(input.ComboGroupID) == "" || strings.TrimSpace(input.SKUID) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid combo option")
	}
	option := model.CatalogComboOption{
		ID: s.newID(), TenantID: actor.TenantID, ComboGroupID: input.ComboGroupID,
		SKUID: input.SKUID, PriceDeltaAmount: input.PriceDeltaAmount, IsDefault: input.IsDefault,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogCombos.CreateComboOption(ctx, option); err != nil {
		return nil, preserveCode(err, "create catalog combo option")
	}
	return &option, nil
}

func (s *Service) GetComboOption(ctx context.Context, actor Actor, storeID, optionID string) (*model.CatalogComboOption, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "catalog combo repository is unavailable")
	}
	option, err := s.catalogCombos.GetComboOption(ctx, actor.TenantID, optionID)
	if err != nil {
		return nil, preserveCode(err, "get catalog combo option")
	}
	if option == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return option, nil
}

func (s *Service) GetStoreSKUOverride(ctx context.Context, actor Actor, storeID, skuID string) (*model.StoreSKUOverride, error) {
	// The path storeID is deliberately used for authorization rather than any
	// value supplied by the caller in a body.
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.storeSKUOverrides == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "store SKU override repository is unavailable")
	}
	override, err := s.storeSKUOverrides.GetStoreSKUOverride(ctx, actor.TenantID, storeID, skuID)
	if err != nil {
		return nil, preserveCode(err, "get store SKU override")
	}
	if override == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return override, nil
}

func (s *Service) PutStoreSKUOverride(ctx context.Context, actor Actor, storeID, skuID string, input PutStoreSKUOverrideInput) (*model.StoreSKUOverride, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.storeSKUOverrides == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "store SKU override repository is unavailable")
	}
	if strings.TrimSpace(skuID) == "" || (input.PriceAmount != nil && *input.PriceAmount < 0) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "invalid store SKU override")
	}
	override := model.StoreSKUOverride{
		TenantID: actor.TenantID, StoreID: storeID, SKUID: skuID,
		PriceAmount: input.PriceAmount, IsAvailable: input.IsAvailable,
	}
	if err := s.storeSKUOverrides.PutStoreSKUOverride(ctx, override); err != nil {
		return nil, preserveCode(err, "put store SKU override")
	}
	return &override, nil
}

func (s *Service) GetDraftMenu(ctx context.Context, actor Actor, storeID string) (model.DraftMenu, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.DraftMenu{}, err
	}
	menu, err := s.repository.FindDraftMenu(ctx, actor.TenantID, storeID)
	if err != nil {
		return model.DraftMenu{}, preserveCode(err, "get store draft menu")
	}
	normalizeDraftMenu(&menu)
	return menu, nil
}

func (s *Service) PublishMenu(ctx context.Context, actor Actor, storeID, idempotencyKey string) (*model.MenuPublication, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionPublish); err != nil {
		return nil, err
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" || len(idempotencyKey) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "idempotency key is required and must not exceed 128 characters")
	}

	var result *model.MenuPublication
	err := s.repository.WithinPublishTransaction(ctx, actor.TenantID, storeID, func(tx MenuPublishTransaction) error {
		// Lock before reading idempotency. Under MySQL REPEATABLE READ an earlier
		// consistent read can otherwise pin a snapshot that cannot observe a
		// concurrent publisher after its state-row lock is released.
		currentVersion, err := tx.LockCurrentVersion(ctx)
		if err != nil {
			return err
		}
		existing, err := tx.FindPublicationByIdempotency(ctx, idempotencyKey)
		if err != nil {
			return err
		}
		if existing != nil {
			result = existing
			return nil
		}
		draft, err := tx.FindDraftMenu(ctx)
		if err != nil {
			return err
		}
		normalizeDraftMenu(&draft)
		if err = validatePublishableMenu(draft); err != nil {
			return err
		}
		publishedAt := s.now().UTC()
		snapshot := model.MenuSnapshot{
			SchemaVersion: 2, StoreID: storeID, Version: currentVersion + 1,
			PublishedAt: publishedAt, Categories: draft.Categories,
		}
		snapshotJSON, err := json.Marshal(snapshot)
		if err != nil {
			return gerror.Wrap(err, "encode menu snapshot")
		}
		digest := sha256.Sum256(snapshotJSON)
		publication := model.MenuPublication{
			ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID,
			Version: snapshot.Version, IdempotencyKey: idempotencyKey,
			Snapshot: snapshotJSON, SnapshotSHA256: hex.EncodeToString(digest[:]),
			PublishedBy: actor.UserID, PublishedAt: publishedAt,
		}
		if err = tx.InsertPublication(ctx, publication); err != nil {
			return err
		}
		if err = tx.SetCurrentVersion(ctx, publication.Version); err != nil {
			return err
		}
		result = &publication
		return nil
	})
	if err != nil {
		return nil, preserveCode(err, "publish store menu")
	}
	return result, nil
}

func (s *Service) GetLatestPublishedMenu(ctx context.Context, actor Actor, storeID string) (*model.MenuPublication, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	result, err := s.repository.FindLatestPublication(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "get latest published menu")
	}
	if result == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return result, nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.UserID == "" || actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return gerror.NewCode(consts.CodeForbidden)
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "load fresh authorization")
	}
	var canAccessStore bool
	for _, store := range authorization.Stores {
		if store.StoreID == storeID {
			canAccessStore = true
			break
		}
	}
	if !canAccessStore || !contains(authorization.Permissions, permission) {
		return gerror.NewCode(consts.CodeForbidden)
	}
	return nil
}

func normalizeDraftMenu(menu *model.DraftMenu) {
	menu.SchemaVersion = 2
	if menu.Categories == nil {
		menu.Categories = make([]model.DraftMenuCategory, 0)
	}
	for ci := range menu.Categories {
		category := &menu.Categories[ci]
		if category.Products == nil {
			category.Products = make([]model.DraftMenuProduct, 0)
		}
		for pi := range category.Products {
			product := &category.Products[pi]
			if product.SKUs == nil {
				product.SKUs = make([]model.DraftMenuSKU, 0)
			}
			for si := range product.SKUs {
				if product.SKUs[si].SpecValueIDs == nil {
					product.SKUs[si].SpecValueIDs = make([]string, 0)
				}
			}
			if product.SpecGroups == nil {
				product.SpecGroups = make([]model.DraftMenuSpecGroup, 0)
			}
			for gi := range product.SpecGroups {
				if product.SpecGroups[gi].Values == nil {
					product.SpecGroups[gi].Values = make([]model.DraftMenuSpecValue, 0)
				}
			}
			if product.ModifierGroups == nil {
				product.ModifierGroups = make([]model.DraftMenuModifierGroup, 0)
			}
			for gi := range product.ModifierGroups {
				if product.ModifierGroups[gi].Modifiers == nil {
					product.ModifierGroups[gi].Modifiers = make([]model.DraftMenuModifier, 0)
				}
			}
			if product.Combo != nil {
				if product.Combo.Groups == nil {
					product.Combo.Groups = make([]model.DraftMenuComboGroup, 0)
				}
				for gi := range product.Combo.Groups {
					if product.Combo.Groups[gi].Options == nil {
						product.Combo.Groups[gi].Options = make([]model.DraftMenuComboOption, 0)
					}
				}
			}
		}
	}
}

func validatePublishableMenu(menu model.DraftMenu) error {
	for _, category := range menu.Categories {
		for _, product := range category.Products {
			if product.ProductType != "combo" {
				continue
			}
			if product.Combo == nil || len(product.Combo.Groups) == 0 {
				return gerror.NewCodef(consts.CodeConflict, "combo product %s must have an active combo with at least one group", product.Code)
			}
			for _, group := range product.Combo.Groups {
				if uint(len(group.Options)) < group.MinSelect {
					return gerror.NewCodef(consts.CodeConflict, "combo group %s has fewer active options than minSelect", group.Name)
				}
				defaults := uint(0)
				for _, option := range group.Options {
					if option.IsDefault {
						defaults++
					}
				}
				if defaults < group.MinSelect || defaults > group.MaxSelect {
					return gerror.NewCodef(consts.CodeConflict, "combo group %s default option count is outside its selection range", group.Name)
				}
			}
		}
	}
	return nil
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func preserveCode(err error, message string) error {
	if err == nil {
		return nil
	}
	switch gerror.Code(err).Code() {
	case consts.CodeInvalidRequest.Code(), consts.CodeUnauthenticated.Code(), consts.CodeForbidden.Code(), consts.CodeNotFound.Code(), consts.CodeConflict.Code():
		return err
	default:
		return gerror.WrapCode(consts.CodeInternal, err, message)
	}
}
