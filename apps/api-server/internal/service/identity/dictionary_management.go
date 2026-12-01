package identity

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	PermissionDictionaryRead    = "dictionary.read"
	PermissionDictionaryCreate  = "dictionary.create"
	PermissionDictionaryUpdate  = "dictionary.update"
	PermissionDictionaryDisable = "dictionary.disable"

	DictionaryStatusEnabled  uint = 1
	DictionaryStatusDisabled uint = 0

	dictionaryListStatusAll      uint = 0
	dictionaryListStatusEnabled  uint = 1
	dictionaryListStatusDisabled uint = 2

	maxDictionaryLookupCodes = 50
)

var managedDictionaryCodePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

type ListManagedDictionaryTypesInput struct {
	Keyword        string
	Status         uint
	Page, PageSize int
}

type ListManagedDictionaryItemsInput struct {
	TypeID, Keyword string
	Status          uint
	Page, PageSize  int
}

type CreateManagedDictionaryTypeInput struct {
	Code, Name, Remark, RequestID string
	SortOrder                     int
}

type UpdateManagedDictionaryTypeInput struct {
	Name, Remark, RequestID string
	SortOrder               int
}

type CreateManagedDictionaryItemInput struct {
	TypeID, Code, Name, Value, Remark, RequestID string
	SortOrder                                    int
}

type UpdateManagedDictionaryItemInput struct {
	Name, Value, Remark, RequestID string
	SortOrder                      int
}

type DictionaryManagementRepository interface {
	// ListDictionaryTypes 按关键字和状态分页查询租户下的字典类型。
	ListDictionaryTypes(ctx context.Context, tenantID string, in ListManagedDictionaryTypesInput) (model.ManagedDictionaryTypePage, error)
	// GetDictionaryType 按 ID 查询字典类型，不存在时返回空。
	GetDictionaryType(ctx context.Context, tenantID, typeID string) (*model.ManagedDictionaryType, error)
	// GetDictionaryTypeByCode 按编码查询字典类型，不存在时返回空。
	GetDictionaryTypeByCode(ctx context.Context, tenantID, code string) (*model.ManagedDictionaryType, error)
	// CreateDictionaryType 写入字典类型并记审计。
	CreateDictionaryType(ctx context.Context, actor ManagementActor, value model.ManagedDictionaryType, requestID string) (*model.ManagedDictionaryType, error)
	// UpdateDictionaryType 更新字典类型名称、排序和备注，并记审计。
	UpdateDictionaryType(ctx context.Context, actor ManagementActor, typeID string, value model.ManagedDictionaryType, requestID string) (*model.ManagedDictionaryType, error)
	// SetDictionaryTypeStatus 更新字典类型启用状态，并记审计。
	SetDictionaryTypeStatus(ctx context.Context, actor ManagementActor, typeID string, status uint, requestID string) (*model.ManagedDictionaryType, error)
	// DeleteDictionaryType 删除字典类型并记审计。
	DeleteDictionaryType(ctx context.Context, actor ManagementActor, typeID, requestID string) error
	// CountDictionaryItems 统计指定字典类型下的字典项数量。
	CountDictionaryItems(ctx context.Context, tenantID, typeID string) (int, error)
	// ListDictionaryItems 按关键字和状态分页查询指定类型下的字典项。
	ListDictionaryItems(ctx context.Context, tenantID string, in ListManagedDictionaryItemsInput) (model.ManagedDictionaryItemPage, error)
	// ListEnabledDictionaryItems 查询指定类型下全部启用的字典项，按排序号和名称排列。
	ListEnabledDictionaryItems(ctx context.Context, tenantID, typeID string) ([]model.ManagedDictionaryItem, error)
	// GetDictionaryItem 按 ID 查询字典项，不存在时返回空。
	GetDictionaryItem(ctx context.Context, tenantID, itemID string) (*model.ManagedDictionaryItem, error)
	// GetDictionaryItemByCode 按类型和编码查询字典项，不存在时返回空。
	GetDictionaryItemByCode(ctx context.Context, tenantID, typeID, code string) (*model.ManagedDictionaryItem, error)
	// CreateDictionaryItem 写入字典项并记审计。
	CreateDictionaryItem(ctx context.Context, actor ManagementActor, value model.ManagedDictionaryItem, requestID string) (*model.ManagedDictionaryItem, error)
	// UpdateDictionaryItem 更新字典项名称、取值、排序和备注，并记审计。
	UpdateDictionaryItem(ctx context.Context, actor ManagementActor, itemID string, value model.ManagedDictionaryItem, requestID string) (*model.ManagedDictionaryItem, error)
	// SetDictionaryItemStatus 更新字典项启用状态，并记审计。
	SetDictionaryItemStatus(ctx context.Context, actor ManagementActor, itemID string, status uint, requestID string) (*model.ManagedDictionaryItem, error)
	// DeleteDictionaryItem 删除字典项并记审计。
	DeleteDictionaryItem(ctx context.Context, actor ManagementActor, itemID, requestID string) error
}

type DictionaryManagementService struct {
	repository    DictionaryManagementRepository
	authorization ManagementAuthorizationProvider
	newID         func() string
}

// NewDictionaryManagementService 构造数据字典管理服务，注入仓储与授权，并设置默认的 ID 生成器。
func NewDictionaryManagementService(repository DictionaryManagementRepository, authorization ManagementAuthorizationProvider) (*DictionaryManagementService, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("数据字典存储库和授权服务不能为空")
	}
	return &DictionaryManagementService{repository: repository, authorization: authorization, newID: func() string { return ulid.Make().String() }}, nil
}

// ListDictionaryTypes 校验读权限后分页查询本租户字典类型。
func (s *DictionaryManagementService) ListDictionaryTypes(ctx context.Context, actor ManagementActor, in ListManagedDictionaryTypesInput) (model.ManagedDictionaryTypePage, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryRead); err != nil {
		return model.ManagedDictionaryTypePage{}, err
	}
	in.Keyword = strings.TrimSpace(in.Keyword)
	if err := validateDictionaryListQuery(in.Keyword, in.Status, in.Page, in.PageSize); err != nil {
		return model.ManagedDictionaryTypePage{}, err
	}
	in.Page, in.PageSize = normalizeDictionaryPage(in.Page, in.PageSize)
	return s.repository.ListDictionaryTypes(ctx, actor.TenantID, in)
}

// GetDictionaryType 校验读权限后查询指定字典类型，不存在时返回未找到。
func (s *DictionaryManagementService) GetDictionaryType(ctx context.Context, actor ManagementActor, typeID string) (*model.ManagedDictionaryType, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryRead); err != nil {
		return nil, err
	}
	if !validManagedID(typeID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	item, err := s.repository.GetDictionaryType(ctx, actor.TenantID, typeID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, fail(consts.CodeNotFound, "字典类型不存在")
	}
	return item, nil
}

// CreateDictionaryType 校验创建权限后创建字典类型，并校验编码在租户内唯一。
func (s *DictionaryManagementService) CreateDictionaryType(ctx context.Context, actor ManagementActor, in CreateManagedDictionaryTypeInput) (*model.ManagedDictionaryType, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryCreate); err != nil {
		return nil, err
	}
	in.Code, in.Name, in.Remark, in.RequestID = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validDictionaryCode(in.Code) || !validText(in.Name, 1, 128) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	existing, err := s.repository.GetDictionaryTypeByCode(ctx, actor.TenantID, in.Code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fail(consts.CodeConflict, "字典类型编码已存在")
	}
	value := model.ManagedDictionaryType{
		ID:        s.newID(),
		Code:      in.Code,
		Name:      in.Name,
		SortOrder: in.SortOrder,
		Status:    DictionaryStatusEnabled,
		Remark:    in.Remark,
	}
	return s.repository.CreateDictionaryType(ctx, actor, value, in.RequestID)
}

// UpdateDictionaryType 校验更新权限后修改字典类型名称、排序和备注，编码保持不变。
func (s *DictionaryManagementService) UpdateDictionaryType(ctx context.Context, actor ManagementActor, typeID string, in UpdateManagedDictionaryTypeInput) (*model.ManagedDictionaryType, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryUpdate); err != nil {
		return nil, err
	}
	in.Name, in.Remark, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validManagedID(typeID) || !validText(in.Name, 1, 128) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDictionaryType(ctx, actor.TenantID, typeID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fail(consts.CodeNotFound, "字典类型不存在")
	}
	value := model.ManagedDictionaryType{Name: in.Name, SortOrder: in.SortOrder, Remark: in.Remark}
	return s.repository.UpdateDictionaryType(ctx, actor, typeID, value, in.RequestID)
}

// SetDictionaryTypeStatus 校验停用权限后启用或停用指定字典类型。
func (s *DictionaryManagementService) SetDictionaryTypeStatus(ctx context.Context, actor ManagementActor, typeID string, status uint, requestID string) (*model.ManagedDictionaryType, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(typeID) || !validDictionaryStatus(status) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDictionaryType(ctx, actor.TenantID, typeID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fail(consts.CodeNotFound, "字典类型不存在")
	}
	return s.repository.SetDictionaryTypeStatus(ctx, actor, typeID, status, requestID)
}

// DeleteDictionaryType 校验更新权限后删除指定字典类型，仍有字典项时拒绝删除。
func (s *DictionaryManagementService) DeleteDictionaryType(ctx context.Context, actor ManagementActor, typeID, requestID string) error {
	if err := s.authorize(ctx, actor, PermissionDictionaryUpdate); err != nil {
		return err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(typeID) || !validRequestID(requestID) {
		return fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDictionaryType(ctx, actor.TenantID, typeID)
	if err != nil {
		return err
	}
	if current == nil {
		return fail(consts.CodeNotFound, "字典类型不存在")
	}
	count, err := s.repository.CountDictionaryItems(ctx, actor.TenantID, typeID)
	if err != nil {
		return err
	}
	if count > 0 {
		return fail(consts.CodeConflict, "该字典类型下仍有字典项，无法删除")
	}
	return s.repository.DeleteDictionaryType(ctx, actor, typeID, requestID)
}

// ListDictionaryItems 校验读权限后分页查询指定字典类型下的字典项。
func (s *DictionaryManagementService) ListDictionaryItems(ctx context.Context, actor ManagementActor, in ListManagedDictionaryItemsInput) (model.ManagedDictionaryItemPage, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryRead); err != nil {
		return model.ManagedDictionaryItemPage{}, err
	}
	in.TypeID, in.Keyword = strings.TrimSpace(in.TypeID), strings.TrimSpace(in.Keyword)
	if !validManagedID(in.TypeID) {
		return model.ManagedDictionaryItemPage{}, fail(consts.CodeInvalidRequest)
	}
	if err := validateDictionaryListQuery(in.Keyword, in.Status, in.Page, in.PageSize); err != nil {
		return model.ManagedDictionaryItemPage{}, err
	}
	current, err := s.repository.GetDictionaryType(ctx, actor.TenantID, in.TypeID)
	if err != nil {
		return model.ManagedDictionaryItemPage{}, err
	}
	if current == nil {
		return model.ManagedDictionaryItemPage{}, fail(consts.CodeNotFound, "字典类型不存在")
	}
	in.Page, in.PageSize = normalizeDictionaryPage(in.Page, in.PageSize)
	return s.repository.ListDictionaryItems(ctx, actor.TenantID, in)
}

// GetDictionaryItem 校验读权限后查询指定字典项，不存在时返回未找到。
func (s *DictionaryManagementService) GetDictionaryItem(ctx context.Context, actor ManagementActor, itemID string) (*model.ManagedDictionaryItem, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryRead); err != nil {
		return nil, err
	}
	if !validManagedID(itemID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	item, err := s.repository.GetDictionaryItem(ctx, actor.TenantID, itemID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, fail(consts.CodeNotFound, "字典项不存在")
	}
	return item, nil
}

// CreateDictionaryItem 校验创建权限后在指定类型下创建字典项，并校验编码在类型内唯一。
func (s *DictionaryManagementService) CreateDictionaryItem(ctx context.Context, actor ManagementActor, in CreateManagedDictionaryItemInput) (*model.ManagedDictionaryItem, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryCreate); err != nil {
		return nil, err
	}
	in.TypeID, in.Code, in.Name, in.Value, in.Remark, in.RequestID = strings.TrimSpace(in.TypeID), strings.TrimSpace(in.Code), strings.TrimSpace(in.Name), strings.TrimSpace(in.Value), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validManagedID(in.TypeID) || !validDictionaryCode(in.Code) || !validText(in.Name, 1, 128) || !validText(in.Value, 0, 255) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	parent, err := s.repository.GetDictionaryType(ctx, actor.TenantID, in.TypeID)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, fail(consts.CodeNotFound, "字典类型不存在")
	}
	if parent.Status != DictionaryStatusEnabled {
		return nil, fail(consts.CodeConflict, "字典类型已停用，无法新增字典项")
	}
	existing, err := s.repository.GetDictionaryItemByCode(ctx, actor.TenantID, in.TypeID, in.Code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fail(consts.CodeConflict, "字典项编码已存在")
	}
	if in.Value == "" {
		in.Value = in.Code
	}
	value := model.ManagedDictionaryItem{
		ID:        s.newID(),
		TypeID:    in.TypeID,
		Code:      in.Code,
		Name:      in.Name,
		Value:     in.Value,
		SortOrder: in.SortOrder,
		Status:    DictionaryStatusEnabled,
		Remark:    in.Remark,
	}
	return s.repository.CreateDictionaryItem(ctx, actor, value, in.RequestID)
}

// UpdateDictionaryItem 校验更新权限后修改字典项名称、取值、排序和备注，编码保持不变。
func (s *DictionaryManagementService) UpdateDictionaryItem(ctx context.Context, actor ManagementActor, itemID string, in UpdateManagedDictionaryItemInput) (*model.ManagedDictionaryItem, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryUpdate); err != nil {
		return nil, err
	}
	in.Name, in.Value, in.Remark, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.Value), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validManagedID(itemID) || !validText(in.Name, 1, 128) || !validText(in.Value, 0, 255) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDictionaryItem(ctx, actor.TenantID, itemID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fail(consts.CodeNotFound, "字典项不存在")
	}
	parent, err := s.repository.GetDictionaryType(ctx, actor.TenantID, current.TypeID)
	if err != nil {
		return nil, err
	}
	if parent == nil {
		return nil, fail(consts.CodeNotFound, "字典类型不存在")
	}
	if parent.Status != DictionaryStatusEnabled {
		return nil, fail(consts.CodeConflict, "字典类型已停用，无法编辑字典项")
	}
	if in.Value == "" {
		in.Value = current.Code
	}
	value := model.ManagedDictionaryItem{Name: in.Name, Value: in.Value, SortOrder: in.SortOrder, Remark: in.Remark}
	return s.repository.UpdateDictionaryItem(ctx, actor, itemID, value, in.RequestID)
}

// SetDictionaryItemStatus 校验停用权限后启用或停用指定字典项。
func (s *DictionaryManagementService) SetDictionaryItemStatus(ctx context.Context, actor ManagementActor, itemID string, status uint, requestID string) (*model.ManagedDictionaryItem, error) {
	if err := s.authorize(ctx, actor, PermissionDictionaryDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(itemID) || !validDictionaryStatus(status) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDictionaryItem(ctx, actor.TenantID, itemID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fail(consts.CodeNotFound, "字典项不存在")
	}
	if status == DictionaryStatusEnabled {
		parent, parentErr := s.repository.GetDictionaryType(ctx, actor.TenantID, current.TypeID)
		if parentErr != nil {
			return nil, parentErr
		}
		if parent == nil {
			return nil, fail(consts.CodeNotFound, "字典类型不存在")
		}
		if parent.Status != DictionaryStatusEnabled {
			return nil, fail(consts.CodeConflict, "字典类型已停用，无法启用字典项")
		}
	}
	return s.repository.SetDictionaryItemStatus(ctx, actor, itemID, status, requestID)
}

// DeleteDictionaryItem 校验更新权限后删除指定字典项。
func (s *DictionaryManagementService) DeleteDictionaryItem(ctx context.Context, actor ManagementActor, itemID, requestID string) error {
	if err := s.authorize(ctx, actor, PermissionDictionaryUpdate); err != nil {
		return err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(itemID) || !validRequestID(requestID) {
		return fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDictionaryItem(ctx, actor.TenantID, itemID)
	if err != nil {
		return err
	}
	if current == nil {
		return fail(consts.CodeNotFound, "字典项不存在")
	}
	return s.repository.DeleteDictionaryItem(ctx, actor, itemID, requestID)
}

// GetDictionary 按类型编码查询单个启用字典及其启用项，只需登录同一租户。
func (s *DictionaryManagementService) GetDictionary(ctx context.Context, actor ManagementActor, typeCode string) (*model.DictionaryLookup, error) {
	if err := s.authorizeLookup(actor); err != nil {
		return nil, err
	}
	typeCode = strings.TrimSpace(typeCode)
	if !validDictionaryCode(typeCode) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDictionaryTypeByCode(ctx, actor.TenantID, typeCode)
	if err != nil {
		return nil, err
	}
	if current == nil || current.Status != DictionaryStatusEnabled {
		return nil, fail(consts.CodeNotFound, "字典不存在或已停用")
	}
	items, err := s.repository.ListEnabledDictionaryItems(ctx, actor.TenantID, current.ID)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []model.ManagedDictionaryItem{}
	}
	return &model.DictionaryLookup{Type: *current, Items: items}, nil
}

// QueryDictionaries 按多个类型编码批量查询启用字典及其启用项，只需登录同一租户。
func (s *DictionaryManagementService) QueryDictionaries(ctx context.Context, actor ManagementActor, codes []string) (model.DictionaryLookupMap, error) {
	if err := s.authorizeLookup(actor); err != nil {
		return model.DictionaryLookupMap{}, err
	}
	normalized, err := normalizeDictionaryLookupCodes(codes)
	if err != nil {
		return model.DictionaryLookupMap{}, err
	}
	out := model.DictionaryLookupMap{Items: map[string]model.DictionaryLookup{}}
	for _, code := range normalized {
		current, getErr := s.repository.GetDictionaryTypeByCode(ctx, actor.TenantID, code)
		if getErr != nil {
			return model.DictionaryLookupMap{}, getErr
		}
		if current == nil || current.Status != DictionaryStatusEnabled {
			continue
		}
		items, listErr := s.repository.ListEnabledDictionaryItems(ctx, actor.TenantID, current.ID)
		if listErr != nil {
			return model.DictionaryLookupMap{}, listErr
		}
		if items == nil {
			items = []model.ManagedDictionaryItem{}
		}
		out.Items[current.Code] = model.DictionaryLookup{Type: *current, Items: items}
	}
	return out, nil
}

// authorize 校验当前身份具备指定字典管理权限；平台管理员直接通过。
func (s *DictionaryManagementService) authorize(ctx context.Context, actor ManagementActor, permission string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return fail(consts.CodeUnauthenticated)
	}
	if actor.Platform {
		return nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return gerror.Wrap(err, "加载数据字典授权")
	}
	if authorization.DataScope != DataScopeTenant {
		return fail(consts.CodeForbidden)
	}
	for _, current := range authorization.Permissions {
		if current == permission {
			return nil
		}
	}
	return fail(consts.CodeForbidden)
}

// authorizeLookup 校验当前身份已登录同一租户，用于字典查询接口。
func (s *DictionaryManagementService) authorizeLookup(actor ManagementActor) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return fail(consts.CodeUnauthenticated)
	}
	return nil
}

// validDictionaryCode 判断字典编码长度和格式是否合法。
func validDictionaryCode(v string) bool {
	return validText(v, 1, 64) && managedDictionaryCodePattern.MatchString(v)
}

// validDictionaryStatus 判断状态是否为启用或停用。
func validDictionaryStatus(v uint) bool {
	return v == DictionaryStatusEnabled || v == DictionaryStatusDisabled
}

// validateDictionaryListQuery 校验字典列表的关键字、状态过滤和分页参数。
func validateDictionaryListQuery(keyword string, status uint, page, pageSize int) error {
	if utf8.RuneCountInString(keyword) > 128 || (status != dictionaryListStatusAll && status != dictionaryListStatusEnabled && status != dictionaryListStatusDisabled) {
		return fail(consts.CodeInvalidRequest)
	}
	if page < 0 || pageSize < 0 {
		return fail(consts.CodeInvalidRequest)
	}
	page, pageSize = normalizeDictionaryPage(page, pageSize)
	if page < 1 || pageSize < 1 || pageSize > 100 {
		return fail(consts.CodeInvalidRequest)
	}
	return nil
}

// normalizeDictionaryPage 为字典列表补齐默认页码和页大小。
func normalizeDictionaryPage(page, pageSize int) (int, int) {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	return page, pageSize
}

// normalizeDictionaryLookupCodes 规范化批量查询的类型编码列表并去重。
func normalizeDictionaryLookupCodes(codes []string) ([]string, error) {
	if len(codes) == 0 || len(codes) > maxDictionaryLookupCodes {
		return nil, fail(consts.CodeInvalidRequest)
	}
	seen := map[string]struct{}{}
	out := make([]string, 0, len(codes))
	for _, raw := range codes {
		code := strings.TrimSpace(raw)
		if !validDictionaryCode(code) {
			return nil, fail(consts.CodeInvalidRequest)
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	if len(out) == 0 {
		return nil, fail(consts.CodeInvalidRequest)
	}
	return out, nil
}

// ParseDictionaryCodes 把逗号或分号分隔的类型编码字符串解析为编码列表。
func ParseDictionaryCodes(raw string) ([]string, error) {
	parts := strings.FieldsFunc(strings.TrimSpace(raw), func(r rune) bool { return r == ',' || r == ';' })
	return normalizeDictionaryLookupCodes(parts)
}
