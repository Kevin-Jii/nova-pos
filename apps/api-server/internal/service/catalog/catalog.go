// Package catalog 实现租户商品目录编辑和门店菜单发布。持久化能力封装在接口之后，待数据库结构应用后，
// 即可根据真实 MySQL 数据库生成 GoFrame DAO/DO/entity 文件。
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
	TenantID        string
	UserID          string
	PlatformAdminID string
	StoreID         string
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

// PutStoreSKUOverrideInput 保留为操作专用别名。
type PutStoreSKUOverrideInput = StoreSKUOverrideInput

type AuthorizationProvider interface {
	GetAuthorization(ctx context.Context, tenantID, userID string) (identity.Authorization, error)
}

// Repository 方法必须始终按 tenantID 限制读写。Get 方法返回 nil 表示未找到；具体仓储遇到重复业务键时
// 应返回 CodeConflict。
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

// CatalogDetailsRepository 包含规格和加料项持久化能力。该接口保持独立，以便实现早期商品目录核心契约的
// 仓储仍保持源码兼容。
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

// CatalogComboRepository 独立于核心和详情契约，使旧仓储替身在接入套餐功能时仍可构造 Service。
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
	ListStoreSKUOverrides(ctx context.Context, tenantID, storeID string) ([]model.StoreSKUOverride, error)
}

// ComboOptionUsage 用于停用校验：定位某个 SKU 在启用套餐选项中的引用。
type ComboOptionUsage struct {
	Option  model.CatalogComboOption
	Group   model.CatalogComboGroup
	Combo   model.CatalogCombo
	Product model.CatalogProduct
}

// CatalogManagementRepository 提供列表、更新、停用和发布版本查询。独立于早期核心契约，
// 以便旧仓储替身在未实现管理能力时仍可构造 Service。
type CatalogManagementRepository interface {
	UpdateCategory(ctx context.Context, category model.CatalogCategory) error
	SetCategoryStatus(ctx context.Context, tenantID, categoryID string, status uint8) error
	ListCategories(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogCategoryPage, error)
	UpdateProduct(ctx context.Context, product model.CatalogProduct) error
	SetProductStatus(ctx context.Context, tenantID, productID string, status uint8) error
	CountOrderItemsBySKUs(ctx context.Context, tenantID string, skuIDs []string) (int, error)
	DeleteProduct(ctx context.Context, tenantID, productID string) error
	ListProducts(ctx context.Context, tenantID, storeID string, query model.CatalogListQuery) (model.CatalogProductPage, error)
	GetProductDetail(ctx context.Context, tenantID, storeID, productID string) (*model.CatalogProductDetail, error)
	UpdateSKU(ctx context.Context, sku model.CatalogSKU) error
	SetSKUStatus(ctx context.Context, tenantID, skuID string, status uint8) error
	UpdateSpecGroup(ctx context.Context, group model.CatalogSpecGroup) error
	SetSpecGroupStatus(ctx context.Context, tenantID, groupID string, status uint8) error
	ListSpecGroups(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogSpecGroupPage, error)
	UpdateSpecValue(ctx context.Context, value model.CatalogSpecValue) error
	SetSpecValueStatus(ctx context.Context, tenantID, valueID string, status uint8) error
	UpdateModifierGroup(ctx context.Context, group model.CatalogModifierGroup) error
	SetModifierGroupStatus(ctx context.Context, tenantID, groupID string, status uint8) error
	ListModifierGroups(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogModifierGroupPage, error)
	UpdateModifier(ctx context.Context, modifier model.CatalogModifier) error
	SetModifierStatus(ctx context.Context, tenantID, modifierID string, status uint8) error
	UpdateCombo(ctx context.Context, combo model.CatalogCombo) error
	SetComboStatus(ctx context.Context, tenantID, comboID string, status uint8) error
	ListCombos(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogComboPage, error)
	GetComboDetail(ctx context.Context, tenantID, comboID string) (*model.CatalogComboDetail, error)
	UpdateComboGroup(ctx context.Context, group model.CatalogComboGroup) error
	UpdateComboOption(ctx context.Context, option model.CatalogComboOption) error
	SetComboOptionStatus(ctx context.Context, tenantID, optionID string, status uint8) error
	ListComboOptionsByGroup(ctx context.Context, tenantID, groupID string) ([]model.CatalogComboOption, error)
	ListComboOptionUsagesBySKU(ctx context.Context, tenantID, skuID string) ([]ComboOptionUsage, error)
	ListSKUIDsByProduct(ctx context.Context, tenantID, productID string) ([]string, error)
	ListProductIDsByCategory(ctx context.Context, tenantID, categoryID string) ([]string, error)
	GetComboByProductID(ctx context.Context, tenantID, productID string) (*model.CatalogCombo, error)
	ListPublications(ctx context.Context, tenantID, storeID string, page, pageSize int) (model.MenuPublicationPage, error)
	GetPublicationByVersion(ctx context.Context, tenantID, storeID string, version uint64) (*model.MenuPublication, error)
}

// MenuPublishTransaction 仅在 WithinPublishTransaction 回调期间有效。LockCurrentVersion 必须在需要时
// 创建状态行，并使用 SELECT ... FOR UPDATE 锁定。InsertPublication 和 SetCurrentVersion 必须使用
// 同一事务。
type MenuPublishTransaction interface {
	FindPublicationByIdempotency(ctx context.Context, idempotencyKey string) (*model.MenuPublication, error)
	LockCurrentVersion(ctx context.Context) (uint64, error)
	FindDraftMenu(ctx context.Context) (model.DraftMenu, error)
	InsertPublication(ctx context.Context, publication model.MenuPublication) error
	InsertPlatformPublishAudit(ctx context.Context, publication model.MenuPublication) error
	SetCurrentVersion(ctx context.Context, version uint64) error
}

type Service struct {
	repository        Repository
	catalogDetails    CatalogDetailsRepository
	catalogCombos     CatalogComboRepository
	storeSKUOverrides StoreSKUOverrideRepository
	management        CatalogManagementRepository
	authorization     AuthorizationProvider
	now               func() time.Time
	newID             func() string
}

func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("商品存储库和授权提供方不能为空")
	}
	return &Service{
		repository: repository, catalogDetails: detailsRepositoryOrNil(repository),
		catalogCombos: comboRepositoryOrNil(repository), storeSKUOverrides: storeSKUOverrideRepositoryOrNil(repository),
		management: managementRepositoryOrNil(repository),
		authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() },
	}, nil
}

func (s *Service) CreateCategory(ctx context.Context, actor Actor, storeID string, input CreateCategoryInput) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "分类编码和名称不能为空")
	}
	category := model.CatalogCategory{
		ID: s.newID(), TenantID: actor.TenantID, ParentID: input.ParentID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		Description: input.Description, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateCategory(ctx, category); err != nil {
		return nil, preserveCode(err, "创建商品分类")
	}
	return &category, nil
}

func (s *Service) GetCategory(ctx context.Context, actor Actor, storeID, categoryID string) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	category, err := s.repository.GetCategory(ctx, actor.TenantID, categoryID)
	if err != nil {
		return nil, preserveCode(err, "获取商品分类")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "商品无效")
	}
	product := model.CatalogProduct{
		ID: s.newID(), TenantID: actor.TenantID, CategoryID: input.CategoryID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		Description: input.Description, ImageURL: input.ImageURL, ProductType: productType,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateProduct(ctx, product); err != nil {
		return nil, preserveCode(err, "创建商品")
	}
	return &product, nil
}

func (s *Service) GetProduct(ctx context.Context, actor Actor, storeID, productID string) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	product, err := s.repository.GetProduct(ctx, actor.TenantID, productID)
	if err != nil {
		return nil, preserveCode(err, "获取商品")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "SKU 无效")
	}
	sku := model.CatalogSKU{
		ID: s.newID(), TenantID: actor.TenantID, ProductID: input.ProductID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name), Barcode: strings.TrimSpace(input.Barcode),
		PriceAmount: input.PriceAmount, CostAmount: input.CostAmount, IsDefault: input.IsDefault,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateSKU(ctx, sku); err != nil {
		return nil, preserveCode(err, "创建商品 SKU")
	}
	return &sku, nil
}

func (s *Service) GetSKU(ctx context.Context, actor Actor, storeID, skuID string) (*model.CatalogSKU, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取商品 SKU")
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

func managementRepositoryOrNil(repository Repository) CatalogManagementRepository {
	management, _ := repository.(CatalogManagementRepository)
	return management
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "规格组无效")
	}
	group := model.CatalogSpecGroup{
		ID: s.newID(), TenantID: actor.TenantID, Code: strings.TrimSpace(input.Code),
		Name: strings.TrimSpace(input.Name), SelectionMode: mode, MinSelect: input.MinSelect,
		MaxSelect: input.MaxSelect, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateSpecGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "创建商品规格组")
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
		return nil, preserveCode(err, "获取商品规格组")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "规格值无效")
	}
	value := model.CatalogSpecValue{
		ID: s.newID(), TenantID: actor.TenantID, SpecGroupID: input.SpecGroupID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateSpecValue(ctx, value); err != nil {
		return nil, preserveCode(err, "创建商品规格值")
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
		return nil, preserveCode(err, "获取商品规格值")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "商品和规格组不能为空")
	}
	binding := model.CatalogProductSpecGroup{TenantID: actor.TenantID, ProductID: input.ProductID, SpecGroupID: input.SpecGroupID, SortOrder: input.SortOrder}
	if err := s.catalogDetails.BindProductSpecGroup(ctx, binding); err != nil {
		return nil, preserveCode(err, "绑定商品规格组")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "SKU 和规格值不能为空")
	}
	binding := model.CatalogSKUSpecValue{TenantID: actor.TenantID, SKUID: input.SKUID, SpecValueID: input.SpecValueID}
	if err := s.catalogDetails.BindSKUSpecValue(ctx, binding); err != nil {
		return nil, preserveCode(err, "绑定 SKU 规格值")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "加料组无效")
	}
	group := model.CatalogModifierGroup{
		ID: s.newID(), TenantID: actor.TenantID, Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name),
		MinSelect: input.MinSelect, MaxSelect: input.MaxSelect, AllowRepeat: input.AllowRepeat, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateModifierGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "创建商品加料组")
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
		return nil, preserveCode(err, "获取商品加料组")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "加料项无效")
	}
	modifier := model.CatalogModifier{
		ID: s.newID(), TenantID: actor.TenantID, ModifierGroupID: input.ModifierGroupID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name), PriceAmount: input.PriceAmount,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateModifier(ctx, modifier); err != nil {
		return nil, preserveCode(err, "创建商品加料项")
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
		return nil, preserveCode(err, "获取商品加料项")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "商品加料组绑定关系无效")
	}
	binding := model.CatalogProductModifierGroup{
		TenantID: actor.TenantID, ProductID: input.ProductID, ModifierGroupID: input.ModifierGroupID,
		MinSelect: input.MinSelect, MaxSelect: input.MaxSelect, SortOrder: input.SortOrder,
	}
	if err := s.catalogDetails.BindProductModifierGroup(ctx, binding); err != nil {
		return nil, preserveCode(err, "绑定商品加料组")
	}
	return &binding, nil
}

func (s *Service) requireCatalogDetails() error {
	if s.catalogDetails == nil {
		return gerror.NewCode(consts.CodeInternal, "商品详情存储库不可用")
	}
	return nil
}

func (s *Service) CreateCombo(ctx context.Context, actor Actor, storeID string, input CreateComboInput) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "套餐无效")
	}
	combo := model.CatalogCombo{
		ID: s.newID(), TenantID: actor.TenantID, ProductID: input.ProductID,
		Code: strings.TrimSpace(input.Code), Name: strings.TrimSpace(input.Name), Status: 1,
	}
	if err := s.catalogCombos.CreateCombo(ctx, combo); err != nil {
		return nil, preserveCode(err, "创建商品套餐")
	}
	return &combo, nil
}

func (s *Service) GetCombo(ctx context.Context, actor Actor, storeID, comboID string) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "商品套餐存储库不可用")
	}
	combo, err := s.catalogCombos.GetCombo(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐")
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
		return nil, gerror.NewCode(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if strings.TrimSpace(input.ComboID) == "" || strings.TrimSpace(input.Name) == "" || input.MaxSelect < input.MinSelect {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "套餐组无效")
	}
	group := model.CatalogComboGroup{
		ID: s.newID(), TenantID: actor.TenantID, ComboID: input.ComboID,
		Name: strings.TrimSpace(input.Name), MinSelect: input.MinSelect,
		MaxSelect: input.MaxSelect, SortOrder: input.SortOrder,
	}
	if err := s.catalogCombos.CreateComboGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "创建商品套餐组")
	}
	return &group, nil
}

func (s *Service) GetComboGroup(ctx context.Context, actor Actor, storeID, groupID string) (*model.CatalogComboGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "商品套餐存储库不可用")
	}
	group, err := s.catalogCombos.GetComboGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐组")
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
		return nil, gerror.NewCode(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if strings.TrimSpace(input.ComboGroupID) == "" || strings.TrimSpace(input.SKUID) == "" {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "套餐选项无效")
	}
	option := model.CatalogComboOption{
		ID: s.newID(), TenantID: actor.TenantID, ComboGroupID: input.ComboGroupID,
		SKUID: input.SKUID, PriceDeltaAmount: input.PriceDeltaAmount, IsDefault: input.IsDefault,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogCombos.CreateComboOption(ctx, option); err != nil {
		return nil, preserveCode(err, "创建商品套餐选项")
	}
	return &option, nil
}

func (s *Service) GetComboOption(ctx context.Context, actor Actor, storeID, optionID string) (*model.CatalogComboOption, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "商品套餐存储库不可用")
	}
	option, err := s.catalogCombos.GetComboOption(ctx, actor.TenantID, optionID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐选项")
	}
	if option == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return option, nil
}

func (s *Service) GetStoreSKUOverride(ctx context.Context, actor Actor, storeID, skuID string) (*model.StoreSKUOverride, error) {
	// 授权按设计使用路径中的 storeID，而不是调用方在请求体中提供的值。
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.storeSKUOverrides == nil {
		return nil, gerror.NewCode(consts.CodeInternal, "门店 SKU 覆盖配置存储库不可用")
	}
	override, err := s.storeSKUOverrides.GetStoreSKUOverride(ctx, actor.TenantID, storeID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取门店 SKU 覆盖配置")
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
		return nil, gerror.NewCode(consts.CodeInternal, "门店 SKU 覆盖配置存储库不可用")
	}
	if strings.TrimSpace(skuID) == "" || (input.PriceAmount != nil && *input.PriceAmount < 0) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "门店 SKU 覆盖配置无效")
	}
	override := model.StoreSKUOverride{
		TenantID: actor.TenantID, StoreID: storeID, SKUID: skuID,
		PriceAmount: input.PriceAmount, IsAvailable: input.IsAvailable,
	}
	if err := s.storeSKUOverrides.PutStoreSKUOverride(ctx, override); err != nil {
		return nil, preserveCode(err, "保存门店 SKU 覆盖配置")
	}
	return &override, nil
}

func (s *Service) GetDraftMenu(ctx context.Context, actor Actor, storeID string) (model.DraftMenu, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return model.DraftMenu{}, err
	}
	menu, err := s.repository.FindDraftMenu(ctx, actor.TenantID, storeID)
	if err != nil {
		return model.DraftMenu{}, preserveCode(err, "获取门店草稿菜单")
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
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "幂等键不能为空且不能超过 128 个字符")
	}

	var result *model.MenuPublication
	err := s.repository.WithinPublishTransaction(ctx, actor.TenantID, storeID, func(tx MenuPublishTransaction) error {
		// 读取幂等记录前先加锁。在 MySQL REPEATABLE READ 下，否则较早的一致性读可能固定某个快照，导致状态行锁
		// 释放后仍无法观察到并发发布者。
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
			return gerror.Wrap(err, "编码菜单快照")
		}
		digest := sha256.Sum256(snapshotJSON)
		publication := model.MenuPublication{
			ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID,
			Version: snapshot.Version, IdempotencyKey: idempotencyKey,
			Snapshot: snapshotJSON, SnapshotSHA256: hex.EncodeToString(digest[:]),
			PublishedBy: actor.UserID, PlatformPublishedBy: actor.PlatformAdminID, PublishedAt: publishedAt,
		}
		if err = tx.InsertPublication(ctx, publication); err != nil {
			return err
		}
		if actor.PlatformAdminID != "" {
			if err = tx.InsertPlatformPublishAudit(ctx, publication); err != nil {
				return err
			}
		}
		if err = tx.SetCurrentVersion(ctx, publication.Version); err != nil {
			return err
		}
		result = &publication
		return nil
	})
	if err != nil {
		return nil, preserveCode(err, "发布门店菜单")
	}
	return result, nil
}

func (s *Service) GetLatestPublishedMenu(ctx context.Context, actor Actor, storeID string) (*model.MenuPublication, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	result, err := s.repository.FindLatestPublication(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "获取最新发布菜单")
	}
	if result == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	if err = s.applyLiveAvailability(ctx, actor.TenantID, storeID, result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return gerror.NewCode(consts.CodeForbidden)
	}
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if !isTenantUser && !isPlatformAdmin {
		return gerror.NewCode(consts.CodeForbidden)
	}
	if isPlatformAdmin {
		return nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "加载最新授权信息")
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
				return gerror.NewCodef(consts.CodeConflict, "套餐商品 %s 必须关联一个至少包含一个分组的启用套餐", product.Code)
			}
			for _, group := range product.Combo.Groups {
				if uint(len(group.Options)) < group.MinSelect {
					return gerror.NewCodef(consts.CodeConflict, "套餐组 %s 的启用选项数量少于 minSelect", group.Name)
				}
				defaults := uint(0)
				for _, option := range group.Options {
					if option.IsDefault {
						defaults++
					}
				}
				if defaults < group.MinSelect || defaults > group.MaxSelect {
					return gerror.NewCodef(consts.CodeConflict, "套餐组 %s 的默认选项数量超出可选范围", group.Name)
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
