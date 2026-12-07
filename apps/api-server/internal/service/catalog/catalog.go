// Package catalog 实现租户商品目录编辑和门店菜单发布。持久化能力封装在接口之后，待数据库结构应用后，
// 即可根据真实 MySQL 数据库生成 GoFrame DAO/DO/entity 文件。
package catalog

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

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
	UnitName    string
	UnitID      string
	SortOrder   int
}

type CreateSKUInput struct {
	ProductID     string
	Code          string
	Name          string
	Barcode       string
	QuantityValue *float64
	UnitID        string
	PriceAmount   int64
	CostAmount    *int64
	IsDefault     bool
	SortOrder     int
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
	ProductID   string
	Code        string
	Name        string
	PriceAmount int64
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
	// GetAuthorization 查询指定用户在租户下的授权结果。
	GetAuthorization(ctx context.Context, tenantID, userID string) (identity.Authorization, error)
}

// Repository 方法必须始终按 tenantID 限制读写。Get 方法返回 nil 表示未找到；具体仓储遇到重复业务键时
// 应返回 CodeConflict。
type Repository interface {
	// CreateCategory 创建商品分类。
	CreateCategory(ctx context.Context, category model.CatalogCategory) error
	// GetCategory 按 ID 查询商品分类。
	GetCategory(ctx context.Context, tenantID, categoryID string) (*model.CatalogCategory, error)
	// CreateProduct 创建商品。
	CreateProduct(ctx context.Context, product model.CatalogProduct) error
	// GetProduct 按 ID 查询商品。
	GetProduct(ctx context.Context, tenantID, productID string) (*model.CatalogProduct, error)
	// CreateSKU 创建商品 SKU。
	CreateSKU(ctx context.Context, sku model.CatalogSKU) error
	// GetSKU 按 ID 查询 SKU。
	GetSKU(ctx context.Context, tenantID, skuID string) (*model.CatalogSKU, error)
	// FindDraftMenu 组装当前门店的草稿菜单。
	FindDraftMenu(ctx context.Context, tenantID, storeID string) (model.DraftMenu, error)
	// FindLatestPublication 查询门店最新一次已发布菜单。
	FindLatestPublication(ctx context.Context, tenantID, storeID string) (*model.MenuPublication, error)
	// WithinPublishTransaction 在门店菜单状态事务中执行发布回调。
	WithinPublishTransaction(ctx context.Context, tenantID, storeID string, fn func(MenuPublishTransaction) error) error
}

// CatalogDetailsRepository 包含规格和加料项持久化能力。该接口保持独立，以便实现早期商品目录核心契约的
// 仓储仍保持源码兼容。
type CatalogDetailsRepository interface {
	// CreateSpecGroup 创建规格组。
	CreateSpecGroup(ctx context.Context, group model.CatalogSpecGroup) error
	// GetSpecGroup 按 ID 查询规格组。
	GetSpecGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogSpecGroup, error)
	// CreateSpecValue 创建规格值。
	CreateSpecValue(ctx context.Context, value model.CatalogSpecValue) error
	// GetSpecValue 按 ID 查询规格值。
	GetSpecValue(ctx context.Context, tenantID, valueID string) (*model.CatalogSpecValue, error)
	// BindProductSpecGroup 把规格组绑定到商品。
	BindProductSpecGroup(ctx context.Context, binding model.CatalogProductSpecGroup) error
	// BindSKUSpecValue 把规格值绑定到 SKU。
	BindSKUSpecValue(ctx context.Context, binding model.CatalogSKUSpecValue) error
	// CreateModifierGroup 创建加料分组。
	CreateModifierGroup(ctx context.Context, group model.CatalogModifierGroup) error
	// GetModifierGroup 按 ID 查询加料分组。
	GetModifierGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogModifierGroup, error)
	// CreateModifier 创建加料项。
	CreateModifier(ctx context.Context, modifier model.CatalogModifier) error
	// GetModifier 按 ID 查询加料项。
	GetModifier(ctx context.Context, tenantID, modifierID string) (*model.CatalogModifier, error)
	// BindProductModifierGroup 把加料分组绑定到商品。
	BindProductModifierGroup(ctx context.Context, binding model.CatalogProductModifierGroup) error
}

// CatalogComboRepository 独立于核心和详情契约，使旧仓储替身在接入套餐功能时仍可构造 Service。
type CatalogComboRepository interface {
	// CreateCombo 创建套餐。
	CreateCombo(ctx context.Context, combo model.CatalogCombo) error
	// GetCombo 按 ID 查询套餐。
	GetCombo(ctx context.Context, tenantID, comboID string) (*model.CatalogCombo, error)
	// CreateComboGroup 创建套餐分组。
	CreateComboGroup(ctx context.Context, group model.CatalogComboGroup) error
	// GetComboGroup 按 ID 查询套餐分组。
	GetComboGroup(ctx context.Context, tenantID, groupID string) (*model.CatalogComboGroup, error)
	// CreateComboOption 创建套餐选项。
	CreateComboOption(ctx context.Context, option model.CatalogComboOption) error
	// GetComboOption 按 ID 查询套餐选项。
	GetComboOption(ctx context.Context, tenantID, optionID string) (*model.CatalogComboOption, error)
}

// CatalogComboItemRepository 提供固定打包套餐组成项的持久化能力，独立于旧套餐分组契约，
// 以便旧仓储替身在未实现组成项时仍可构造 Service。
type CatalogComboItemRepository interface {
	// CreateComboItem 创建套餐组成项。
	CreateComboItem(ctx context.Context, item model.CatalogComboItem) error
	// GetComboItem 按 ID 查询套餐组成项。
	GetComboItem(ctx context.Context, tenantID, itemID string) (*model.CatalogComboItem, error)
	// UpdateComboItem 更新套餐组成项的 SKU、数量和排序。
	UpdateComboItem(ctx context.Context, item model.CatalogComboItem) error
	// DeleteComboItem 删除套餐组成项。
	DeleteComboItem(ctx context.Context, tenantID, itemID string) error
	// ListComboItemsByCombo 列出指定套餐的全部组成项。
	ListComboItemsByCombo(ctx context.Context, tenantID, comboID string) ([]model.CatalogComboItem, error)
	// ListComboItemsBySKU 列出引用指定 SKU 的全部套餐组成项。
	ListComboItemsBySKU(ctx context.Context, tenantID, skuID string) ([]model.CatalogComboItem, error)
}

// CatalogStockRepository 提供门店 SKU 库存与流水的持久化能力，独立于核心契约。
type CatalogStockRepository interface {
	// GetSKUStock 查询门店内指定 SKU 的库存，不存在时返回空。
	GetSKUStock(ctx context.Context, tenantID, storeID, skuID string) (*model.CatalogSKUStock, error)
	// ListSKUStocksByStore 列出门店的全部库存记录。
	ListSKUStocksByStore(ctx context.Context, tenantID, storeID string) ([]model.CatalogSKUStock, error)
	// ApplySKUStock 在一个事务内写入库存设置；movement 为空时只更新设置不记流水。
	ApplySKUStock(ctx context.Context, stock model.CatalogSKUStock, movement *model.CatalogStockMovement) error
	// ListStockMovements 分页查询门店内指定 SKU 的库存流水。
	ListStockMovements(ctx context.Context, tenantID, storeID, skuID string, page, pageSize int) (model.CatalogStockMovementPage, error)
	// ListAutoRefillDue 跨租户列出开启次日自动补满、已设默认库存且当日尚未补满的库存（系统任务用）。
	ListAutoRefillDue(ctx context.Context, today string) ([]model.CatalogSKUStock, error)
	// ApplyAutoRefill 在一个事务内把库存补齐到默认库存、标记补满日期；movement 非空时追加 refill 流水。
	ApplyAutoRefill(ctx context.Context, stock model.CatalogSKUStock, movement *model.CatalogStockMovement) error
}

type StoreSKUOverrideRepository interface {
	// GetStoreSKUOverride 查询门店对指定 SKU 的覆盖配置。
	GetStoreSKUOverride(ctx context.Context, tenantID, storeID, skuID string) (*model.StoreSKUOverride, error)
	// PutStoreSKUOverride 新增或更新门店对指定 SKU 的覆盖配置。
	PutStoreSKUOverride(ctx context.Context, override model.StoreSKUOverride) error
	// ListStoreSKUOverrides 列出指定门店的 SKU 覆盖配置。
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
	// UpdateCategory 校验已选门店后更新商品分类。
	UpdateCategory(ctx context.Context, category model.CatalogCategory) error
	// SetCategoryStatus 校验已选门店后更新商品分类的启用状态。
	SetCategoryStatus(ctx context.Context, tenantID, categoryID string, status uint8) error
	// ListCategories 校验已选门店后列出商品分类。
	ListCategories(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogCategoryPage, error)
	// UpdateProduct 校验已选门店后更新商品资料。
	UpdateProduct(ctx context.Context, product model.CatalogProduct) error
	// SetProductStatus 校验已选门店后更新商品启用状态。
	SetProductStatus(ctx context.Context, tenantID, productID string, status uint8) error
	// CountOrderItemsBySKUs 统计指定 SKU 在订单明细中出现的次数。
	CountOrderItemsBySKUs(ctx context.Context, tenantID string, skuIDs []string) (int, error)
	// DeleteProduct 校验已选门店后删除指定商品。
	DeleteProduct(ctx context.Context, tenantID, productID string) error
	// ListProducts 校验已选门店后列出商品。
	ListProducts(ctx context.Context, tenantID, storeID string, query model.CatalogListQuery) (model.CatalogProductPage, error)
	// GetProductDetail 校验已选门店后获取商品详情，含规格和加料等绑定信息。
	GetProductDetail(ctx context.Context, tenantID, storeID, productID string) (*model.CatalogProductDetail, error)
	// UpdateSKU 校验已选门店后更新 SKU 资料与价格。
	UpdateSKU(ctx context.Context, sku model.CatalogSKU) error
	// SetSKUStatus 校验已选门店后更新 SKU 启用状态。
	SetSKUStatus(ctx context.Context, tenantID, skuID string, status uint8) error
	// UpdateSpecGroup 校验已选门店后更新规格组。
	UpdateSpecGroup(ctx context.Context, group model.CatalogSpecGroup) error
	// SetSpecGroupStatus 校验已选门店后更新规格组启用状态。
	SetSpecGroupStatus(ctx context.Context, tenantID, groupID string, status uint8) error
	// ListSpecGroups 校验已选门店后列出规格组。
	ListSpecGroups(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogSpecGroupPage, error)
	// UpdateSpecValue 校验已选门店后更新规格值。
	UpdateSpecValue(ctx context.Context, value model.CatalogSpecValue) error
	// SetSpecValueStatus 校验已选门店后更新规格值启用状态。
	SetSpecValueStatus(ctx context.Context, tenantID, valueID string, status uint8) error
	// UpdateModifierGroup 校验已选门店后更新加料组。
	UpdateModifierGroup(ctx context.Context, group model.CatalogModifierGroup) error
	// SetModifierGroupStatus 校验已选门店后更新加料组启用状态。
	SetModifierGroupStatus(ctx context.Context, tenantID, groupID string, status uint8) error
	// ListModifierGroups 校验已选门店后列出加料组。
	ListModifierGroups(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogModifierGroupPage, error)
	// UpdateModifier 校验已选门店后更新加料项。
	UpdateModifier(ctx context.Context, modifier model.CatalogModifier) error
	// SetModifierStatus 校验已选门店后更新加料项启用状态。
	SetModifierStatus(ctx context.Context, tenantID, modifierID string, status uint8) error
	// UpdateCombo 校验已选门店后更新套餐资料。
	UpdateCombo(ctx context.Context, combo model.CatalogCombo) error
	// SetComboStatus 校验已选门店后更新套餐启用状态。
	SetComboStatus(ctx context.Context, tenantID, comboID string, status uint8) error
	// ListCombos 校验已选门店后列出套餐。
	ListCombos(ctx context.Context, tenantID string, query model.CatalogListQuery) (model.CatalogComboPage, error)
	// GetComboDetail 校验已选门店后获取套餐详情，含分组和选项。
	GetComboDetail(ctx context.Context, tenantID, comboID string) (*model.CatalogComboDetail, error)
	// UpdateComboGroup 校验已选门店后更新套餐分组。
	UpdateComboGroup(ctx context.Context, group model.CatalogComboGroup) error
	// UpdateComboOption 校验已选门店后更新套餐选项。
	UpdateComboOption(ctx context.Context, option model.CatalogComboOption) error
	// SetComboOptionStatus 校验已选门店后更新套餐选项启用状态。
	SetComboOptionStatus(ctx context.Context, tenantID, optionID string, status uint8) error
	// ListComboOptionsByGroup 列出指定套餐分组下的全部选项。
	ListComboOptionsByGroup(ctx context.Context, tenantID, groupID string) ([]model.CatalogComboOption, error)
	// ListComboOptionUsagesBySKU 列出指定 SKU 作为套餐选项时的分组引用情况。
	ListComboOptionUsagesBySKU(ctx context.Context, tenantID, skuID string) ([]ComboOptionUsage, error)
	// ListSKUIDsByProduct 列出指定商品下全部 SKU 的 ID。
	ListSKUIDsByProduct(ctx context.Context, tenantID, productID string) ([]string, error)
	// ListProductIDsByCategory 列出指定分类下全部商品的 ID。
	ListProductIDsByCategory(ctx context.Context, tenantID, categoryID string) ([]string, error)
	// GetComboByProductID 按商品 ID 查询对应套餐，不存在时返回空。
	GetComboByProductID(ctx context.Context, tenantID, productID string) (*model.CatalogCombo, error)
	// DeleteCategory 删除指定分类（服务层保证无子分类、无商品引用）。
	DeleteCategory(ctx context.Context, tenantID, categoryID string) error
	// ListPublications 分页查询门店的菜单发布记录。
	ListPublications(ctx context.Context, tenantID, storeID string, page, pageSize int) (model.MenuPublicationPage, error)
	// GetPublicationByVersion 按版本号查询已发布菜单，不存在时返回空。
	GetPublicationByVersion(ctx context.Context, tenantID, storeID string, version uint64) (*model.MenuPublication, error)
}

// MenuPublishTransaction 仅在 WithinPublishTransaction 回调期间有效。LockCurrentVersion 必须在需要时
// 创建状态行，并使用 SELECT ... FOR UPDATE 锁定。InsertPublication 和 SetCurrentVersion 必须使用
// 同一事务。
type MenuPublishTransaction interface {
	// FindPublicationByIdempotency 按幂等键查找已有发布记录。
	FindPublicationByIdempotency(ctx context.Context, idempotencyKey string) (*model.MenuPublication, error)
	// LockCurrentVersion 锁定门店菜单状态并返回当前版本号。
	LockCurrentVersion(ctx context.Context) (uint64, error)
	// FindDraftMenu 组装当前门店的草稿菜单。
	FindDraftMenu(ctx context.Context) (model.DraftMenu, error)
	// InsertPublication 写入一条菜单发布记录。
	InsertPublication(ctx context.Context, publication model.MenuPublication) error
	// InsertPlatformPublishAudit 写入平台管理员发布菜单的审计事件。
	InsertPlatformPublishAudit(ctx context.Context, publication model.MenuPublication) error
	// SetCurrentVersion 更新门店菜单状态中的当前发布版本。
	SetCurrentVersion(ctx context.Context, version uint64) error
}

type Service struct {
	repository        Repository
	catalogDetails    CatalogDetailsRepository
	catalogCombos     CatalogComboRepository
	comboItems        CatalogComboItemRepository
	stocks            CatalogStockRepository
	units             CatalogUnitRepository
	storeSKUOverrides StoreSKUOverrideRepository
	management        CatalogManagementRepository
	publicStores      PublicStoreRepository
	authorization     AuthorizationProvider
	now               func() time.Time
	newID             func() string
}

// NewService 构造商品目录服务，注入仓储与授权，并按需绑定详情、套餐、覆盖和管理仓储。
func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("商品存储库和授权提供方不能为空")
	}
	return &Service{
		repository: repository, catalogDetails: detailsRepositoryOrNil(repository),
		catalogCombos: comboRepositoryOrNil(repository), comboItems: comboItemRepositoryOrNil(repository),
		stocks: stockRepositoryOrNil(repository), units: unitRepositoryOrNil(repository), storeSKUOverrides: storeSKUOverrideRepositoryOrNil(repository),
		management: managementRepositoryOrNil(repository), publicStores: publicStoreRepositoryOrNil(repository),
		authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() },
	}, nil
}

// skuCodeAlphabet 是自动生成 SKU 编码的字符集（去掉易混淆的 0/O/1/I/L）。
const skuCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// randomSKUCode 生成 15 位随机 SKU 编码；租户内唯一由数据库唯一键兜底，冲突时由调用方换一组重试。
func randomSKUCode() (string, error) {
	var builder strings.Builder
	builder.Grow(15)
	for i := 0; i < 15; i++ {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(skuCodeAlphabet))))
		if err != nil {
			return "", err
		}
		builder.WriteByte(skuCodeAlphabet[index.Int64()])
	}
	return builder.String(), nil
}

// randomSKUBarcode 生成 13 位 EAN-13 条码：20 店内码前缀 + 10 位随机数字 + 校验位。
func randomSKUBarcode() (string, error) {
	digits := make([]byte, 0, 13)
	digits = append(digits, '2', '0')
	for i := 0; i < 10; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		digits = append(digits, byte('0'+n.Int64()))
	}
	sum := 0
	for i := 0; i < 12; i++ {
		d := int(digits[i] - '0')
		if i%2 == 0 {
			sum += d
		} else {
			sum += d * 3
		}
	}
	digits = append(digits, byte('0'+(10-sum%10)%10))
	return string(digits), nil
}

// formatQuantityValue 把数量值格式化为去掉尾随零的字符串（最多 3 位小数），如 80、80.5。
func formatQuantityValue(value float64) string {
	text := strconv.FormatFloat(value, 'f', 3, 64)
	text = strings.TrimRight(text, "0")
	return strings.TrimRight(text, ".")
}

// deriveSKUName 在用户未填 SKU 名称时按「单位 * 数量」拼出展示名，如「360g * 1」「500ml * 12」（每件规格 × 件数）；
// 只有单位时用单位本身，只有数量时用数量本身，两者皆无时为「默认规格」。
func deriveSKUName(quantity *float64, unitName string) string {
	unitName = strings.TrimSpace(unitName)
	if quantity != nil && unitName != "" {
		return unitName + " * " + formatQuantityValue(*quantity)
	}
	if unitName != "" {
		return unitName
	}
	if quantity != nil {
		return formatQuantityValue(*quantity)
	}
	return "默认规格"
}

// autoCodeSuffix 从新 ID 尾部取 8 位小写字符，作为自动生成编码的后缀（ID 租户内唯一，后缀冲突概率极低，仍有唯一键兜底）。
func autoCodeSuffix(id string) string {
	if len(id) > 8 {
		id = id[len(id)-8:]
	}
	return strings.ToLower(id)
}

// CreateCategory 校验写权限并校验编码名称后创建商品分类。
func (s *Service) CreateCategory(ctx context.Context, actor Actor, storeID string, input CreateCategoryInput) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Name) == "" {
		return nil, fail(consts.CodeInvalidRequest, "分类名称不能为空")
	}
	categoryID := s.newID()
	code := strings.TrimSpace(input.Code)
	if code == "" {
		// 编码未填写时由服务端自动生成：取新 ID 尾部 8 位，租户内唯一且可读。
		code = "cat-" + autoCodeSuffix(categoryID)
	}
	category := model.CatalogCategory{
		ID: categoryID, TenantID: actor.TenantID, ParentID: input.ParentID,
		Code: code, Name: strings.TrimSpace(input.Name),
		Description: input.Description, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateCategory(ctx, category); err != nil {
		return nil, preserveCode(err, "创建商品分类")
	}
	return &category, nil
}

// GetCategory 校验读权限后查询商品分类，不存在时返回未找到。
func (s *Service) GetCategory(ctx context.Context, actor Actor, storeID, categoryID string) (*model.CatalogCategory, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	category, err := s.repository.GetCategory(ctx, actor.TenantID, categoryID)
	if err != nil {
		return nil, preserveCode(err, "获取商品分类")
	}
	if category == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return category, nil
}

// CreateProduct 校验写权限后创建商品，未指定类型时默认为标准商品。
func (s *Service) CreateProduct(ctx context.Context, actor Actor, storeID string, input CreateProductInput) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	productType := strings.TrimSpace(input.ProductType)
	if productType == "" {
		productType = "standard"
	}
	if strings.TrimSpace(input.CategoryID) == "" || strings.TrimSpace(input.Name) == "" || (productType != "standard" && productType != "combo") {
		return nil, fail(consts.CodeInvalidRequest, "商品无效")
	}
	unitID, unitName, err := s.resolveUnit(ctx, actor.TenantID, input.UnitID, input.UnitName)
	if err != nil {
		return nil, err
	}
	productID := s.newID()
	code := strings.TrimSpace(input.Code)
	if code == "" {
		// 商品编码由服务端自动生成，前端不展示、不填写。
		code = "prod-" + autoCodeSuffix(productID)
	}
	product := model.CatalogProduct{
		ID: productID, TenantID: actor.TenantID, CategoryID: input.CategoryID,
		Code: code, Name: strings.TrimSpace(input.Name),
		Description: input.Description, ImageURL: input.ImageURL, ProductType: productType, UnitName: unitName, UnitID: unitID,
		SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.repository.CreateProduct(ctx, product); err != nil {
		return nil, preserveCode(err, "创建商品")
	}
	return &product, nil
}

// GetProduct 校验读权限后查询商品，不存在时返回未找到。
func (s *Service) GetProduct(ctx context.Context, actor Actor, storeID, productID string) (*model.CatalogProduct, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	product, err := s.repository.GetProduct(ctx, actor.TenantID, productID)
	if err != nil {
		return nil, preserveCode(err, "获取商品")
	}
	if product == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return product, nil
}

// CreateSKU 校验写权限后创建 SKU。编码、条码、名称均可留空：编码由服务端生成 15 位随机唯一编码，
// 条码生成 13 位 EAN-13，名称按「数量 + 商品单位」自动拼出；商品的第一个 SKU 自动设为默认 SKU。
// 用户只需维护数量、售价和成本价。
func (s *Service) CreateSKU(ctx context.Context, actor Actor, storeID string, input CreateSKUInput) (*model.CatalogSKU, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ProductID) == "" || input.PriceAmount < 0 || (input.CostAmount != nil && *input.CostAmount < 0) {
		return nil, fail(consts.CodeInvalidRequest, "SKU 无效")
	}
	quantity, err := normalizeQuantityValue(input.QuantityValue)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(input.Code)
	barcode := strings.TrimSpace(input.Barcode)
	name := strings.TrimSpace(input.Name)
	autoCode := code == ""
	autoBarcode := barcode == ""
	// SKU 单位与规格名一起维护：传了 UnitID 按单位主数据解析，未传时继承商品单位。
	unitID, unitName := "", ""
	if product, perr := s.repository.GetProduct(ctx, actor.TenantID, input.ProductID); perr == nil && product != nil {
		unitID, unitName = product.UnitID, product.UnitName
	}
	if strings.TrimSpace(input.UnitID) != "" {
		resolvedID, resolvedName, uerr := s.resolveUnit(ctx, actor.TenantID, input.UnitID, "")
		if uerr != nil {
			return nil, uerr
		}
		unitID, unitName = resolvedID, resolvedName
	}
	if name == "" {
		name = deriveSKUName(quantity, unitName)
	}
	isDefault := input.IsDefault
	if !isDefault && s.management != nil {
		if detail, derr := s.management.GetProductDetail(ctx, actor.TenantID, storeID, input.ProductID); derr == nil && detail != nil && len(detail.SKUs) == 0 {
			isDefault = true
		}
	}
	for attempt := 0; attempt < 5; attempt++ {
		if autoCode {
			if code, err = randomSKUCode(); err != nil {
				return nil, preserveCode(err, "生成 SKU 编码")
			}
		}
		if autoBarcode {
			if barcode, err = randomSKUBarcode(); err != nil {
				return nil, preserveCode(err, "生成 SKU 条码")
			}
		}
		sku := model.CatalogSKU{
			ID: s.newID(), TenantID: actor.TenantID, ProductID: input.ProductID,
			Code: code, Name: name, Barcode: barcode,
			QuantityValue: quantity, UnitID: unitID, UnitName: unitName,
			PriceAmount: input.PriceAmount, CostAmount: input.CostAmount, IsDefault: isDefault,
			SortOrder: input.SortOrder, Status: 1,
		}
		if err := s.repository.CreateSKU(ctx, sku); err != nil {
			if (autoCode || autoBarcode) && gerror.Code(err).Code() == consts.CodeConflict.Code() && attempt < 4 {
				continue
			}
			return nil, preserveCode(err, "创建商品 SKU")
		}
		return &sku, nil
	}
	return nil, fail(consts.CodeConflict, "SKU 编码生成冲突，请重试")
}

// GetSKU 校验读权限后查询 SKU，不存在时返回未找到。
func (s *Service) GetSKU(ctx context.Context, actor Actor, storeID, skuID string) (*model.CatalogSKU, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	sku, err := s.repository.GetSKU(ctx, actor.TenantID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取商品 SKU")
	}
	if sku == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return sku, nil
}

// detailsRepositoryOrNil 若仓储实现了详情接口则返回该实现，否则返回空。
func detailsRepositoryOrNil(repository Repository) CatalogDetailsRepository {
	details, _ := repository.(CatalogDetailsRepository)
	return details
}

// comboRepositoryOrNil 若仓储实现了套餐接口则返回该实现，否则返回空。
func comboRepositoryOrNil(repository Repository) CatalogComboRepository {
	combos, _ := repository.(CatalogComboRepository)
	return combos
}

// comboItemRepositoryOrNil 若仓储实现了套餐组成项接口则返回该实现，否则返回空。
func comboItemRepositoryOrNil(repository Repository) CatalogComboItemRepository {
	items, _ := repository.(CatalogComboItemRepository)
	return items
}

// stockRepositoryOrNil 若仓储实现了库存接口则返回该实现，否则返回空。
func stockRepositoryOrNil(repository Repository) CatalogStockRepository {
	stocks, _ := repository.(CatalogStockRepository)
	return stocks
}

// requireComboItems 确认套餐组成项仓储可用，否则返回内部错误。
func (s *Service) requireComboItems() error {
	if s.comboItems == nil {
		return fail(consts.CodeInternal, "套餐组成项存储库不可用")
	}
	return nil
}

// requireStocks 确认库存仓储可用，否则返回内部错误。
func (s *Service) requireStocks() error {
	if s.stocks == nil {
		return fail(consts.CodeInternal, "库存存储库不可用")
	}
	return nil
}

// storeSKUOverrideRepositoryOrNil 若仓储实现了门店 SKU 覆盖接口则返回该实现，否则返回空。
func storeSKUOverrideRepositoryOrNil(repository Repository) StoreSKUOverrideRepository {
	overrides, _ := repository.(StoreSKUOverrideRepository)
	return overrides
}

// managementRepositoryOrNil 若仓储实现了目录管理接口则返回该实现，否则返回空。
func managementRepositoryOrNil(repository Repository) CatalogManagementRepository {
	management, _ := repository.(CatalogManagementRepository)
	return management
}

// CreateSpecGroup 校验写权限并校验选择方式后创建规格组。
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
	if strings.TrimSpace(input.Name) == "" ||
		(mode != "single" && mode != "multiple") || input.MaxSelect < input.MinSelect ||
		(mode == "single" && input.MaxSelect > 1) {
		return nil, fail(consts.CodeInvalidRequest, "规格组无效")
	}
	groupID := s.newID()
	code := strings.TrimSpace(input.Code)
	if code == "" {
		// 编码未填写时由服务端自动生成：取新 ID 尾部 8 位，租户内唯一且可读。
		code = "spec-" + autoCodeSuffix(groupID)
	}
	group := model.CatalogSpecGroup{
		ID: groupID, TenantID: actor.TenantID, Code: code,
		Name: strings.TrimSpace(input.Name), SelectionMode: mode, MinSelect: input.MinSelect,
		MaxSelect: input.MaxSelect, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateSpecGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "创建商品规格组")
	}
	return &group, nil
}

// GetSpecGroup 校验读权限后查询规格组，不存在时返回未找到。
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
		return nil, fail(consts.CodeNotFound)
	}
	return group, nil
}

// CreateSpecValue 校验写权限并校验规格组、编码和名称后创建规格值。
func (s *Service) CreateSpecValue(ctx context.Context, actor Actor, storeID string, input CreateSpecValueInput) (*model.CatalogSpecValue, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.SpecGroupID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" {
		return nil, fail(consts.CodeInvalidRequest, "规格值无效")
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

// GetSpecValue 校验读权限后查询规格值，不存在时返回未找到。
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
		return nil, fail(consts.CodeNotFound)
	}
	return value, nil
}

// BindProductSpecGroup 校验写权限后把规格组绑定到指定商品。
func (s *Service) BindProductSpecGroup(ctx context.Context, actor Actor, storeID string, input BindProductSpecGroupInput) (*model.CatalogProductSpecGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.SpecGroupID) == "" {
		return nil, fail(consts.CodeInvalidRequest, "商品和规格组不能为空")
	}
	binding := model.CatalogProductSpecGroup{TenantID: actor.TenantID, ProductID: input.ProductID, SpecGroupID: input.SpecGroupID, SortOrder: input.SortOrder}
	if err := s.catalogDetails.BindProductSpecGroup(ctx, binding); err != nil {
		return nil, preserveCode(err, "绑定商品规格组")
	}
	return &binding, nil
}

// BindSKUSpecValue 校验写权限后把规格值绑定到指定 SKU。
func (s *Service) BindSKUSpecValue(ctx context.Context, actor Actor, storeID string, input BindSKUSpecValueInput) (*model.CatalogSKUSpecValue, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.SKUID) == "" || strings.TrimSpace(input.SpecValueID) == "" {
		return nil, fail(consts.CodeInvalidRequest, "SKU 和规格值不能为空")
	}
	binding := model.CatalogSKUSpecValue{TenantID: actor.TenantID, SKUID: input.SKUID, SpecValueID: input.SpecValueID}
	if err := s.catalogDetails.BindSKUSpecValue(ctx, binding); err != nil {
		return nil, preserveCode(err, "绑定 SKU 规格值")
	}
	return &binding, nil
}

// CreateModifierGroup 校验写权限并校验编码名称后创建加料分组。
func (s *Service) CreateModifierGroup(ctx context.Context, actor Actor, storeID string, input CreateModifierGroupInput) (*model.CatalogModifierGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Name) == "" || input.MaxSelect < input.MinSelect {
		return nil, fail(consts.CodeInvalidRequest, "加料组无效")
	}
	groupID := s.newID()
	code := strings.TrimSpace(input.Code)
	if code == "" {
		// 编码未填写时由服务端自动生成：取新 ID 尾部 8 位，租户内唯一且可读。
		code = "mod-" + autoCodeSuffix(groupID)
	}
	group := model.CatalogModifierGroup{
		ID: groupID, TenantID: actor.TenantID, Code: code, Name: strings.TrimSpace(input.Name),
		MinSelect: input.MinSelect, MaxSelect: input.MaxSelect, AllowRepeat: input.AllowRepeat, SortOrder: input.SortOrder, Status: 1,
	}
	if err := s.catalogDetails.CreateModifierGroup(ctx, group); err != nil {
		return nil, preserveCode(err, "创建商品加料组")
	}
	return &group, nil
}

// GetModifierGroup 校验读权限后查询加料分组，不存在时返回未找到。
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
		return nil, fail(consts.CodeNotFound)
	}
	return group, nil
}

// CreateModifier 校验写权限并校验分组、编码和名称后创建加料项。
func (s *Service) CreateModifier(ctx context.Context, actor Actor, storeID string, input CreateModifierInput) (*model.CatalogModifier, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ModifierGroupID) == "" || strings.TrimSpace(input.Code) == "" || strings.TrimSpace(input.Name) == "" || input.PriceAmount < 0 {
		return nil, fail(consts.CodeInvalidRequest, "加料项无效")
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

// GetModifier 校验读权限后查询加料项，不存在时返回未找到。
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
		return nil, fail(consts.CodeNotFound)
	}
	return modifier, nil
}

// BindProductModifierGroup 校验写权限后把加料分组绑定到指定商品。
func (s *Service) BindProductModifierGroup(ctx context.Context, actor Actor, storeID string, input BindProductModifierGroupInput) (*model.CatalogProductModifierGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if err := s.requireCatalogDetails(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.ModifierGroupID) == "" ||
		(input.MinSelect != nil && input.MaxSelect != nil && *input.MaxSelect < *input.MinSelect) {
		return nil, fail(consts.CodeInvalidRequest, "商品加料组绑定关系无效")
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

// requireCatalogDetails 确认详情仓储可用，否则返回内部错误。
func (s *Service) requireCatalogDetails() error {
	if s.catalogDetails == nil {
		return fail(consts.CodeInternal, "商品详情存储库不可用")
	}
	return nil
}

// CreateCombo 校验写权限并确认套餐仓储可用后，为指定商品创建套餐。
// 套餐价是独立售价：未传价格时沿用套餐商品默认 SKU 的价格；创建后同步承载套餐价的系统 SKU。
func (s *Service) CreateCombo(ctx context.Context, actor Actor, storeID string, input CreateComboInput) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if strings.TrimSpace(input.ProductID) == "" || strings.TrimSpace(input.Name) == "" || input.PriceAmount < 0 {
		return nil, fail(consts.CodeInvalidRequest, "套餐无效")
	}
	comboID := s.newID()
	comboCode := strings.TrimSpace(input.Code)
	if comboCode == "" {
		comboCode = "combo-" + autoCodeSuffix(comboID)
	}
	combo := model.CatalogCombo{
		ID: comboID, TenantID: actor.TenantID, ProductID: input.ProductID,
		Code: comboCode, Name: strings.TrimSpace(input.Name), PriceAmount: input.PriceAmount, Status: 1,
	}
	if combo.PriceAmount == 0 {
		if anchor, err := s.comboPriceAnchor(ctx, actor.TenantID, combo.ProductID); err == nil && anchor != nil {
			combo.PriceAmount = anchor.PriceAmount
		}
	}
	if err := s.catalogCombos.CreateCombo(ctx, combo); err != nil {
		return nil, preserveCode(err, "创建商品套餐")
	}
	if err := s.syncComboPriceAnchor(ctx, actor.TenantID, &combo); err != nil {
		return nil, err
	}
	return &combo, nil
}

// comboPriceAnchor 返回套餐商品承载价格的 SKU：优先默认 SKU，其次排序最靠前的启用 SKU。
// 商品或管理仓储不可用时返回空，调用方按无锚点处理。
func (s *Service) comboPriceAnchor(ctx context.Context, tenantID, productID string) (*model.CatalogSKU, error) {
	if s.management == nil {
		return nil, nil
	}
	skuIDs, err := s.management.ListSKUIDsByProduct(ctx, tenantID, productID)
	if err != nil {
		return nil, err
	}
	var firstActive, firstAny *model.CatalogSKU
	for _, skuID := range skuIDs {
		sku, err := s.repository.GetSKU(ctx, tenantID, skuID)
		if err != nil {
			return nil, err
		}
		if sku == nil {
			continue
		}
		if sku.IsDefault {
			return sku, nil
		}
		if firstAny == nil {
			firstAny = sku
		}
		if sku.Status == catalogStatusActive && firstActive == nil {
			firstActive = sku
		}
	}
	if firstActive != nil {
		return firstActive, nil
	}
	return firstAny, nil
}

// syncComboPriceAnchor 确保套餐商品有一个承载套餐价的默认 SKU，并把其价格同步为套餐价。
// 套餐商品不存在或管理仓储不可用时跳过（例如旧测试替身），不阻断套餐本身的写入。
func (s *Service) syncComboPriceAnchor(ctx context.Context, tenantID string, combo *model.CatalogCombo) error {
	if s.management == nil {
		return nil
	}
	product, err := s.repository.GetProduct(ctx, tenantID, combo.ProductID)
	if err != nil {
		return preserveCode(err, "检查套餐商品")
	}
	if product == nil || product.ProductType != "combo" {
		return nil
	}
	anchor, err := s.comboPriceAnchor(ctx, tenantID, product.ID)
	if err != nil {
		return preserveCode(err, "检查套餐价格 SKU")
	}
	if anchor == nil {
		code := product.Code
		if utf8.RuneCountInString(code) > 60 {
			code = string([]rune(code)[:60])
		}
		sku := model.CatalogSKU{
			ID: s.newID(), TenantID: tenantID, ProductID: product.ID,
			Code: code + "-SET", Name: product.Name, PriceAmount: combo.PriceAmount,
			IsDefault: true, SortOrder: 0, Status: catalogStatusActive,
		}
		if err = s.repository.CreateSKU(ctx, sku); err != nil {
			return preserveCode(err, "创建套餐价格 SKU")
		}
		return nil
	}
	if anchor.PriceAmount != combo.PriceAmount || !anchor.IsDefault {
		anchor.PriceAmount = combo.PriceAmount
		anchor.IsDefault = true
		if err = s.management.UpdateSKU(ctx, *anchor); err != nil {
			return preserveCode(err, "同步套餐价格 SKU")
		}
	}
	if anchor.Status != catalogStatusActive {
		if err = s.management.SetSKUStatus(ctx, tenantID, anchor.ID, catalogStatusActive); err != nil {
			return preserveCode(err, "启用套餐价格 SKU")
		}
	}
	return nil
}

// GetCombo 校验读权限后查询套餐，不存在时返回未找到。
func (s *Service) GetCombo(ctx context.Context, actor Actor, storeID, comboID string) (*model.CatalogCombo, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	combo, err := s.catalogCombos.GetCombo(ctx, actor.TenantID, comboID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐")
	}
	if combo == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return combo, nil
}

// CreateComboGroup 校验写权限并校验套餐和名称后创建套餐分组。
func (s *Service) CreateComboGroup(ctx context.Context, actor Actor, storeID string, input CreateComboGroupInput) (*model.CatalogComboGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if strings.TrimSpace(input.ComboID) == "" || strings.TrimSpace(input.Name) == "" || input.MaxSelect < input.MinSelect {
		return nil, fail(consts.CodeInvalidRequest, "套餐组无效")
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

// GetComboGroup 校验读权限后查询套餐分组，不存在时返回未找到。
func (s *Service) GetComboGroup(ctx context.Context, actor Actor, storeID, groupID string) (*model.CatalogComboGroup, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	group, err := s.catalogCombos.GetComboGroup(ctx, actor.TenantID, groupID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐组")
	}
	if group == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return group, nil
}

// CreateComboOption 校验写权限并校验分组和商品后创建套餐选项。
func (s *Service) CreateComboOption(ctx context.Context, actor Actor, storeID string, input CreateComboOptionInput) (*model.CatalogComboOption, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	if strings.TrimSpace(input.ComboGroupID) == "" || strings.TrimSpace(input.SKUID) == "" {
		return nil, fail(consts.CodeInvalidRequest, "套餐选项无效")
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

// GetComboOption 校验读权限后查询套餐选项，不存在时返回未找到。
func (s *Service) GetComboOption(ctx context.Context, actor Actor, storeID, optionID string) (*model.CatalogComboOption, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.catalogCombos == nil {
		return nil, fail(consts.CodeInternal, "商品套餐存储库不可用")
	}
	option, err := s.catalogCombos.GetComboOption(ctx, actor.TenantID, optionID)
	if err != nil {
		return nil, preserveCode(err, "获取商品套餐选项")
	}
	if option == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return option, nil
}

// GetStoreSKUOverride 校验读权限后查询门店对指定 SKU 的覆盖配置。
func (s *Service) GetStoreSKUOverride(ctx context.Context, actor Actor, storeID, skuID string) (*model.StoreSKUOverride, error) {
	// 授权按设计使用路径中的 storeID，而不是调用方在请求体中提供的值。
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.storeSKUOverrides == nil {
		return nil, fail(consts.CodeInternal, "门店 SKU 覆盖配置存储库不可用")
	}
	override, err := s.storeSKUOverrides.GetStoreSKUOverride(ctx, actor.TenantID, storeID, skuID)
	if err != nil {
		return nil, preserveCode(err, "获取门店 SKU 覆盖配置")
	}
	if override == nil {
		return nil, fail(consts.CodeNotFound)
	}
	return override, nil
}

// PutStoreSKUOverride 校验写权限后新增或更新门店对指定 SKU 的价格或可售覆盖。
func (s *Service) PutStoreSKUOverride(ctx context.Context, actor Actor, storeID, skuID string, input PutStoreSKUOverrideInput) (*model.StoreSKUOverride, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionWrite); err != nil {
		return nil, err
	}
	if s.storeSKUOverrides == nil {
		return nil, fail(consts.CodeInternal, "门店 SKU 覆盖配置存储库不可用")
	}
	if strings.TrimSpace(skuID) == "" || (input.PriceAmount != nil && *input.PriceAmount < 0) {
		return nil, fail(consts.CodeInvalidRequest, "门店 SKU 覆盖配置无效")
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

// GetDraftMenu 校验读权限后返回当前门店的草稿菜单。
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

// PublishMenu 校验发布权限并规范化校验草稿后发布菜单，支持幂等键回放。
func (s *Service) PublishMenu(ctx context.Context, actor Actor, storeID, idempotencyKey string) (*model.MenuPublication, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionPublish); err != nil {
		return nil, err
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" || len(idempotencyKey) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "幂等键不能为空且不能超过 128 个字符")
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

// GetLatestPublishedMenu 校验读权限后返回门店最新一次已发布菜单。
func (s *Service) GetLatestPublishedMenu(ctx context.Context, actor Actor, storeID string) (*model.MenuPublication, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	result, err := s.repository.FindLatestPublication(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "获取最新发布菜单")
	}
	if result == nil {
		return nil, fail(consts.CodeNotFound)
	}
	if err = s.applyLiveAvailability(ctx, actor.TenantID, storeID, result); err != nil {
		return nil, err
	}
	return result, nil
}

// authorize 校验门店一致且当前身份具备指定权限；平台管理员直接通过。
func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return fail(consts.CodeForbidden)
	}
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if !isTenantUser && !isPlatformAdmin {
		return fail(consts.CodeForbidden)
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
		return fail(consts.CodeForbidden)
	}
	return nil
}

// normalizeDraftMenu 把草稿菜单规范为 schema 第 2 版，并补齐空的分类、商品和附属切片。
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
				if product.Combo.Items == nil {
					product.Combo.Items = make([]model.DraftMenuComboItem, 0)
				}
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

// validatePublishableMenu 校验待发布菜单中套餐商品的定义完整性。
// 固定打包套餐（有组成项）要求独立套餐价大于 0、组成项齐全且都处于启用状态，并有承载价格的 SKU；
// 历史分组套餐（无组成项）沿用分组与默认选项的完整性校验。
func validatePublishableMenu(menu model.DraftMenu) error {
	for _, category := range menu.Categories {
		for _, product := range category.Products {
			if product.ProductType != "combo" {
				continue
			}
			if product.Combo == nil || (len(product.Combo.Items) == 0 && len(product.Combo.Groups) == 0) {
				return failf(consts.CodeConflict, "套餐商品 %s 必须关联一个至少包含一项组成的启用套餐", product.Code)
			}
			if len(product.SKUs) == 0 {
				return failf(consts.CodeConflict, "套餐商品 %s 缺少承载套餐价的 SKU", product.Code)
			}
			if len(product.Combo.Items) > 0 {
				if product.Combo.PriceAmount <= 0 {
					return failf(consts.CodeConflict, "套餐 %s 必须设置大于 0 的套餐价", product.Combo.Code)
				}
				for _, item := range product.Combo.Items {
					if !item.Active {
						return failf(consts.CodeConflict, "套餐 %s 的组成商品 %s 已停用，请先调整套餐组成", product.Combo.Code, item.ProductName)
					}
				}
				continue
			}
			for _, group := range product.Combo.Groups {
				if uint(len(group.Options)) < group.MinSelect {
					return failf(consts.CodeConflict, "套餐组 %s 的启用选项数量少于 minSelect", group.Name)
				}
				defaults := uint(0)
				for _, option := range group.Options {
					if option.IsDefault {
						defaults++
					}
				}
				if defaults < group.MinSelect || defaults > group.MaxSelect {
					return failf(consts.CodeConflict, "套餐组 %s 的默认选项数量超出可选范围", group.Name)
				}
			}
		}
	}
	return nil
}

// contains 判断字符串切片是否包含目标值。
func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

// preserveCode 包装错误时保留已有业务错误码，其余视为内部错误。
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
