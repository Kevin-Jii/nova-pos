package identity

import (
	"context"
	"strings"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	dictTypeID1 = "01JDICTA000000000000000001"
	dictTypeID2 = "01JDICTA000000000000000002"
	dictItemID1 = "01JDICTB000000000000000001"
	dictItemID2 = "01JDICTB000000000000000002"
)

type dictionaryRepositoryStub struct {
	types         map[string]model.ManagedDictionaryType
	items         map[string]model.ManagedDictionaryItem
	createTypes   int
	createItems   int
	updateTypes   int
	updateItems   int
	statusTypes   int
	statusItems   int
	deleteTypes   int
	deleteItems   int
	lastRequestID string
}

// newDictionaryRepositoryStub 测试辅助：构造数据字典管理的内存仓储桩。
func newDictionaryRepositoryStub(types []model.ManagedDictionaryType, items []model.ManagedDictionaryItem) *dictionaryRepositoryStub {
	repo := &dictionaryRepositoryStub{types: map[string]model.ManagedDictionaryType{}, items: map[string]model.ManagedDictionaryItem{}}
	for _, item := range types {
		repo.types[item.ID] = item
	}
	for _, item := range items {
		repo.items[item.ID] = item
	}
	repo.refreshCounts()
	return repo
}

// refreshCounts 测试辅助：按当前字典项刷新各类型的条目数量。
func (s *dictionaryRepositoryStub) refreshCounts() {
	for id, typ := range s.types {
		n := 0
		for _, item := range s.items {
			if item.TypeID == id {
				n++
			}
		}
		typ.ItemCount = n
		s.types[id] = typ
	}
}

// ListDictionaryTypes 测试仓储：按关键字和状态分页返回内存中的字典类型。
func (s *dictionaryRepositoryStub) ListDictionaryTypes(_ context.Context, _ string, in ListManagedDictionaryTypesInput) (model.ManagedDictionaryTypePage, error) {
	s.refreshCounts()
	all := make([]model.ManagedDictionaryType, 0, len(s.types))
	for _, item := range s.types {
		if in.Keyword != "" && !strings.Contains(item.Code, in.Keyword) && !strings.Contains(item.Name, in.Keyword) {
			continue
		}
		if stored, ok := dictionaryStoredStatus(in.Status); ok && item.Status != stored {
			continue
		}
		all = append(all, item)
	}
	return paginateDictionaryTypes(all, in.Page, in.PageSize), nil
}

// GetDictionaryType 测试仓储：按 ID 从内存中查询字典类型。
func (s *dictionaryRepositoryStub) GetDictionaryType(_ context.Context, _, typeID string) (*model.ManagedDictionaryType, error) {
	item, ok := s.types[typeID]
	if !ok {
		return nil, nil
	}
	copy := item
	return &copy, nil
}

// GetDictionaryTypeByCode 测试仓储：按编码从内存中查询字典类型。
func (s *dictionaryRepositoryStub) GetDictionaryTypeByCode(_ context.Context, _, code string) (*model.ManagedDictionaryType, error) {
	for _, item := range s.types {
		if item.Code == code {
			copy := item
			return &copy, nil
		}
	}
	return nil, nil
}

// CreateDictionaryType 测试仓储：把字典类型保存到内存。
func (s *dictionaryRepositoryStub) CreateDictionaryType(_ context.Context, _ ManagementActor, value model.ManagedDictionaryType, requestID string) (*model.ManagedDictionaryType, error) {
	s.createTypes++
	s.lastRequestID = requestID
	value.CreatedAt = time.Unix(1, 0).UTC()
	value.UpdatedAt = value.CreatedAt
	s.types[value.ID] = value
	s.refreshCounts()
	copy := s.types[value.ID]
	return &copy, nil
}

// UpdateDictionaryType 测试仓储：更新内存中的字典类型。
func (s *dictionaryRepositoryStub) UpdateDictionaryType(_ context.Context, _ ManagementActor, typeID string, value model.ManagedDictionaryType, requestID string) (*model.ManagedDictionaryType, error) {
	s.updateTypes++
	s.lastRequestID = requestID
	current, ok := s.types[typeID]
	if !ok {
		return nil, nil
	}
	current.Name, current.SortOrder, current.Remark = value.Name, value.SortOrder, value.Remark
	s.types[typeID] = current
	copy := current
	return &copy, nil
}

// SetDictionaryTypeStatus 测试仓储：更新内存中字典类型的启用状态。
func (s *dictionaryRepositoryStub) SetDictionaryTypeStatus(_ context.Context, _ ManagementActor, typeID string, status uint, requestID string) (*model.ManagedDictionaryType, error) {
	s.statusTypes++
	s.lastRequestID = requestID
	current, ok := s.types[typeID]
	if !ok {
		return nil, nil
	}
	current.Status = status
	s.types[typeID] = current
	copy := current
	return &copy, nil
}

// DeleteDictionaryType 测试仓储：从内存中删除指定字典类型。
func (s *dictionaryRepositoryStub) DeleteDictionaryType(_ context.Context, _ ManagementActor, typeID, requestID string) error {
	s.deleteTypes++
	s.lastRequestID = requestID
	delete(s.types, typeID)
	return nil
}

// CountDictionaryItems 测试仓储：统计内存中指定类型下的字典项数量。
func (s *dictionaryRepositoryStub) CountDictionaryItems(_ context.Context, _, typeID string) (int, error) {
	n := 0
	for _, item := range s.items {
		if item.TypeID == typeID {
			n++
		}
	}
	return n, nil
}

// ListDictionaryItems 测试仓储：按关键字和状态分页返回指定类型下的字典项。
func (s *dictionaryRepositoryStub) ListDictionaryItems(_ context.Context, _ string, in ListManagedDictionaryItemsInput) (model.ManagedDictionaryItemPage, error) {
	all := make([]model.ManagedDictionaryItem, 0)
	for _, item := range s.items {
		if item.TypeID != in.TypeID {
			continue
		}
		if in.Keyword != "" && !strings.Contains(item.Code, in.Keyword) && !strings.Contains(item.Name, in.Keyword) && !strings.Contains(item.Value, in.Keyword) {
			continue
		}
		if stored, ok := dictionaryStoredStatus(in.Status); ok && item.Status != stored {
			continue
		}
		all = append(all, item)
	}
	return paginateDictionaryItems(all, in.Page, in.PageSize), nil
}

// ListEnabledDictionaryItems 测试仓储：返回指定类型下全部启用的字典项。
func (s *dictionaryRepositoryStub) ListEnabledDictionaryItems(_ context.Context, _, typeID string) ([]model.ManagedDictionaryItem, error) {
	out := make([]model.ManagedDictionaryItem, 0)
	for _, item := range s.items {
		if item.TypeID == typeID && item.Status == DictionaryStatusEnabled {
			out = append(out, item)
		}
	}
	return out, nil
}

// GetDictionaryItem 测试仓储：按 ID 从内存中查询字典项。
func (s *dictionaryRepositoryStub) GetDictionaryItem(_ context.Context, _, itemID string) (*model.ManagedDictionaryItem, error) {
	item, ok := s.items[itemID]
	if !ok {
		return nil, nil
	}
	copy := item
	return &copy, nil
}

// GetDictionaryItemByCode 测试仓储：按类型和编码从内存中查询字典项。
func (s *dictionaryRepositoryStub) GetDictionaryItemByCode(_ context.Context, _, typeID, code string) (*model.ManagedDictionaryItem, error) {
	for _, item := range s.items {
		if item.TypeID == typeID && item.Code == code {
			copy := item
			return &copy, nil
		}
	}
	return nil, nil
}

// CreateDictionaryItem 测试仓储：把字典项保存到内存。
func (s *dictionaryRepositoryStub) CreateDictionaryItem(_ context.Context, _ ManagementActor, value model.ManagedDictionaryItem, requestID string) (*model.ManagedDictionaryItem, error) {
	s.createItems++
	s.lastRequestID = requestID
	value.CreatedAt = time.Unix(1, 0).UTC()
	value.UpdatedAt = value.CreatedAt
	s.items[value.ID] = value
	s.refreshCounts()
	copy := value
	return &copy, nil
}

// UpdateDictionaryItem 测试仓储：更新内存中的字典项。
func (s *dictionaryRepositoryStub) UpdateDictionaryItem(_ context.Context, _ ManagementActor, itemID string, value model.ManagedDictionaryItem, requestID string) (*model.ManagedDictionaryItem, error) {
	s.updateItems++
	s.lastRequestID = requestID
	current, ok := s.items[itemID]
	if !ok {
		return nil, nil
	}
	current.Name, current.Value, current.SortOrder, current.Remark = value.Name, value.Value, value.SortOrder, value.Remark
	s.items[itemID] = current
	copy := current
	return &copy, nil
}

// SetDictionaryItemStatus 测试仓储：更新内存中字典项的启用状态。
func (s *dictionaryRepositoryStub) SetDictionaryItemStatus(_ context.Context, _ ManagementActor, itemID string, status uint, requestID string) (*model.ManagedDictionaryItem, error) {
	s.statusItems++
	s.lastRequestID = requestID
	current, ok := s.items[itemID]
	if !ok {
		return nil, nil
	}
	current.Status = status
	s.items[itemID] = current
	copy := current
	return &copy, nil
}

// DeleteDictionaryItem 测试仓储：从内存中删除指定字典项。
func (s *dictionaryRepositoryStub) DeleteDictionaryItem(_ context.Context, _ ManagementActor, itemID, requestID string) error {
	s.deleteItems++
	s.lastRequestID = requestID
	delete(s.items, itemID)
	s.refreshCounts()
	return nil
}

type dictionaryAuthStub struct {
	auth Authorization
	err  error
}

// GetAuthorization 测试用授权：返回预设的授权结果。
func (s dictionaryAuthStub) GetAuthorization(context.Context, string, string) (Authorization, error) {
	return s.auth, s.err
}

// dictionaryService 测试辅助：构造带权限的数据字典管理服务。
func dictionaryService(t *testing.T, repo DictionaryManagementRepository, perms ...string) *DictionaryManagementService {
	t.Helper()
	service, err := NewDictionaryManagementService(repo, dictionaryAuthStub{auth: Authorization{DataScope: DataScopeTenant, Permissions: perms}})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// dictionaryActor 测试辅助：构造租户管理操作者。
func dictionaryActor() ManagementActor {
	return ManagementActor{TenantID: "01JTENANT00000000000000001", UserID: "01JUSER0000000000000000001"}
}

// TestNewDictionaryManagementServiceRequiresDependencies 验证构造字典服务时仓储和授权不能为空。
func TestNewDictionaryManagementServiceRequiresDependencies(t *testing.T) {
	if _, err := NewDictionaryManagementService(nil, dictionaryAuthStub{}); err == nil {
		t.Fatal("仓储为空时应失败")
	}
	if _, err := NewDictionaryManagementService(newDictionaryRepositoryStub(nil, nil), nil); err == nil {
		t.Fatal("授权为空时应失败")
	}
}

// TestDictionaryManagementRequiresTenantScopeAndPermissions 验证管理接口需要租户数据范围和对应权限。
func TestDictionaryManagementRequiresTenantScopeAndPermissions(t *testing.T) {
	repo := newDictionaryRepositoryStub(nil, nil)
	actor := dictionaryActor()
	scoped, err := NewDictionaryManagementService(repo, dictionaryAuthStub{auth: Authorization{DataScope: DataScopeAssignedStores, Permissions: []string{PermissionDictionaryRead, PermissionDictionaryCreate}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = scoped.ListDictionaryTypes(context.Background(), actor, ListManagedDictionaryTypesInput{}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("门店范围不应读取字典：%v", err)
	}
	service := dictionaryService(t, repo, PermissionDictionaryRead)
	if _, err = service.CreateDictionaryType(context.Background(), actor, CreateManagedDictionaryTypeInput{Code: "pay_method", Name: "支付方式", RequestID: "request-1"}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("缺少创建权限应被拒绝：%v", err)
	}
}

// TestDictionaryTypeCRUDAndUniqueCode 验证字典类型的创建、更新、分页、状态变更和编码唯一约束。
func TestDictionaryTypeCRUDAndUniqueCode(t *testing.T) {
	repo := newDictionaryRepositoryStub(nil, nil)
	service := dictionaryService(t, repo, PermissionDictionaryRead, PermissionDictionaryCreate, PermissionDictionaryUpdate, PermissionDictionaryDisable)
	actor := dictionaryActor()

	created, err := service.CreateDictionaryType(context.Background(), actor, CreateManagedDictionaryTypeInput{Code: "pay_method", Name: "支付方式", SortOrder: 10, Remark: "收银", RequestID: "req-create"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Code != "pay_method" || created.Status != DictionaryStatusEnabled || repo.createTypes != 1 || repo.lastRequestID != "req-create" {
		t.Fatalf("创建结果不符合预期：%+v calls=%d request=%s", created, repo.createTypes, repo.lastRequestID)
	}
	if _, err = service.CreateDictionaryType(context.Background(), actor, CreateManagedDictionaryTypeInput{Code: "pay_method", Name: "重复", RequestID: "req-dup"}); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "编码已存在") {
		t.Fatalf("重复编码应被拒绝：%v", err)
	}
	if _, err = service.CreateDictionaryType(context.Background(), actor, CreateManagedDictionaryTypeInput{Code: "bad code", Name: "非法", RequestID: "req-bad"}); gerror.Code(err) != consts.CodeInvalidRequest {
		t.Fatalf("非法编码应被拒绝：%v", err)
	}

	updated, err := service.UpdateDictionaryType(context.Background(), actor, created.ID, UpdateManagedDictionaryTypeInput{Name: "结算方式", SortOrder: 2, Remark: "更新", RequestID: "req-update"})
	if err != nil || updated.Name != "结算方式" || updated.Code != "pay_method" || repo.updateTypes != 1 {
		t.Fatalf("更新失败：%v %+v", err, updated)
	}

	page, err := service.ListDictionaryTypes(context.Background(), actor, ListManagedDictionaryTypesInput{Keyword: "结算", Page: 1, PageSize: 10})
	if err != nil || page.Total != 1 || len(page.Items) != 1 || page.Items[0].Name != "结算方式" {
		t.Fatalf("分页查询失败：%v %+v", err, page)
	}

	disabled, err := service.SetDictionaryTypeStatus(context.Background(), actor, created.ID, DictionaryStatusDisabled, "req-status")
	if err != nil || disabled.Status != DictionaryStatusDisabled {
		t.Fatalf("停用失败：%v %+v", err, disabled)
	}
	got, err := service.GetDictionaryType(context.Background(), actor, created.ID)
	if err != nil || got.Status != DictionaryStatusDisabled {
		t.Fatalf("详情不符合预期：%v %+v", err, got)
	}
}

// TestDictionaryTypeDeleteRequiresNoItems 验证仍有字典项时不能删除字典类型，清空后可以删除。
func TestDictionaryTypeDeleteRequiresNoItems(t *testing.T) {
	repo := newDictionaryRepositoryStub(
		[]model.ManagedDictionaryType{{ID: dictTypeID1, Code: "pay_method", Name: "支付方式", Status: DictionaryStatusEnabled}},
		[]model.ManagedDictionaryItem{{ID: dictItemID1, TypeID: dictTypeID1, Code: "cash", Name: "现金", Status: DictionaryStatusEnabled}},
	)
	service := dictionaryService(t, repo, PermissionDictionaryRead, PermissionDictionaryUpdate)
	actor := dictionaryActor()
	if err := service.DeleteDictionaryType(context.Background(), actor, dictTypeID1, "req-del"); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "仍有字典项") {
		t.Fatalf("有字典项时应拒绝删除：%v", err)
	}
	if err := service.DeleteDictionaryItem(context.Background(), actor, dictItemID1, "req-item-del"); err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteDictionaryType(context.Background(), actor, dictTypeID1, "req-del-2"); err != nil || repo.deleteTypes != 1 {
		t.Fatalf("清空后应能删除：%v calls=%d", err, repo.deleteTypes)
	}
}

// TestDictionaryItemCRUDUniqueCodeAndDisabledType 验证字典项 CRUD、编码唯一，以及停用类型上的写入限制。
func TestDictionaryItemCRUDUniqueCodeAndDisabledType(t *testing.T) {
	repo := newDictionaryRepositoryStub(
		[]model.ManagedDictionaryType{{ID: dictTypeID1, Code: "pay_method", Name: "支付方式", Status: DictionaryStatusEnabled}},
		nil,
	)
	service := dictionaryService(t, repo, PermissionDictionaryRead, PermissionDictionaryCreate, PermissionDictionaryUpdate, PermissionDictionaryDisable)
	actor := dictionaryActor()

	created, err := service.CreateDictionaryItem(context.Background(), actor, CreateManagedDictionaryItemInput{TypeID: dictTypeID1, Code: "cash", Name: "现金", RequestID: "req-item"})
	if err != nil || created.Value != "cash" || created.Status != DictionaryStatusEnabled {
		t.Fatalf("创建字典项失败：%v %+v", err, created)
	}
	if _, err = service.CreateDictionaryItem(context.Background(), actor, CreateManagedDictionaryItemInput{TypeID: dictTypeID1, Code: "cash", Name: "重复", RequestID: "req-dup"}); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "编码已存在") {
		t.Fatalf("重复项编码应被拒绝：%v", err)
	}

	updated, err := service.UpdateDictionaryItem(context.Background(), actor, created.ID, UpdateManagedDictionaryItemInput{Name: "现金支付", Value: "CASH", Remark: "常用", RequestID: "req-item-up"})
	if err != nil || updated.Name != "现金支付" || updated.Value != "CASH" || updated.Code != "cash" {
		t.Fatalf("更新字典项失败：%v %+v", err, updated)
	}

	page, err := service.ListDictionaryItems(context.Background(), actor, ListManagedDictionaryItemsInput{TypeID: dictTypeID1, Keyword: "现金", Page: 1, PageSize: 20})
	if err != nil || page.Total != 1 || page.Items[0].Name != "现金支付" {
		t.Fatalf("分页查询字典项失败：%v %+v", err, page)
	}

	if _, err = service.SetDictionaryTypeStatus(context.Background(), actor, dictTypeID1, DictionaryStatusDisabled, "req-type-off"); err != nil {
		t.Fatal(err)
	}
	if _, err = service.CreateDictionaryItem(context.Background(), actor, CreateManagedDictionaryItemInput{TypeID: dictTypeID1, Code: "card", Name: "银行卡", RequestID: "req-off"}); gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("停用类型下不应新增项：%v", err)
	}
	if _, err = service.UpdateDictionaryItem(context.Background(), actor, created.ID, UpdateManagedDictionaryItemInput{Name: "现金", RequestID: "req-off-up"}); gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("停用类型下不应编辑项：%v", err)
	}
	if _, err = service.SetDictionaryItemStatus(context.Background(), actor, created.ID, DictionaryStatusEnabled, "req-item-on"); gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("停用类型下不应启用项：%v", err)
	}
}

// TestDictionaryItemStatusAndPaginationFilters 验证字典项状态变更和列表状态过滤。
func TestDictionaryItemStatusAndPaginationFilters(t *testing.T) {
	repo := newDictionaryRepositoryStub(
		[]model.ManagedDictionaryType{{ID: dictTypeID1, Code: "pay_method", Name: "支付方式", Status: DictionaryStatusEnabled}},
		[]model.ManagedDictionaryItem{
			{ID: dictItemID1, TypeID: dictTypeID1, Code: "cash", Name: "现金", Status: DictionaryStatusEnabled},
			{ID: dictItemID2, TypeID: dictTypeID1, Code: "card", Name: "银行卡", Status: DictionaryStatusDisabled},
		},
	)
	service := dictionaryService(t, repo, PermissionDictionaryRead, PermissionDictionaryDisable)
	actor := dictionaryActor()
	disabled, err := service.SetDictionaryItemStatus(context.Background(), actor, dictItemID1, DictionaryStatusDisabled, "req-off")
	if err != nil || disabled.Status != DictionaryStatusDisabled {
		t.Fatalf("停用字典项失败：%v %+v", err, disabled)
	}
	enabledPage, err := service.ListDictionaryItems(context.Background(), actor, ListManagedDictionaryItemsInput{TypeID: dictTypeID1, Status: dictionaryListStatusEnabled, Page: 1, PageSize: 10})
	if err != nil || enabledPage.Total != 0 {
		t.Fatalf("启用过滤不符合预期：%v %+v", err, enabledPage)
	}
	disabledPage, err := service.ListDictionaryItems(context.Background(), actor, ListManagedDictionaryItemsInput{TypeID: dictTypeID1, Status: dictionaryListStatusDisabled, Page: 1, PageSize: 10})
	if err != nil || disabledPage.Total != 2 {
		t.Fatalf("停用过滤不符合预期：%v %+v", err, disabledPage)
	}
}

// TestDictionaryLookupSingleAndBatch 验证单个与批量字典查询只返回启用类型和启用项。
func TestDictionaryLookupSingleAndBatch(t *testing.T) {
	repo := newDictionaryRepositoryStub(
		[]model.ManagedDictionaryType{
			{ID: dictTypeID1, Code: "pay_method", Name: "支付方式", Status: DictionaryStatusEnabled},
			{ID: dictTypeID2, Code: "order_status", Name: "订单状态", Status: DictionaryStatusDisabled},
		},
		[]model.ManagedDictionaryItem{
			{ID: dictItemID1, TypeID: dictTypeID1, Code: "cash", Name: "现金", Value: "cash", Status: DictionaryStatusEnabled},
			{ID: dictItemID2, TypeID: dictTypeID1, Code: "voucher", Name: "券", Value: "voucher", Status: DictionaryStatusDisabled},
		},
	)
	service := dictionaryService(t, repo)
	actor := dictionaryActor()

	single, err := service.GetDictionary(context.Background(), actor, "pay_method")
	if err != nil || single.Type.Code != "pay_method" || len(single.Items) != 1 || single.Items[0].Code != "cash" {
		t.Fatalf("单个查询失败：%v %+v", err, single)
	}
	if _, err = service.GetDictionary(context.Background(), actor, "order_status"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("停用字典应返回未找到：%v", err)
	}
	if _, err = service.GetDictionary(context.Background(), actor, "missing"); gerror.Code(err) != consts.CodeNotFound {
		t.Fatalf("缺失字典应返回未找到：%v", err)
	}

	batch, err := service.QueryDictionaries(context.Background(), actor, []string{"pay_method", "order_status", "pay_method"})
	if err != nil || len(batch.Items) != 1 || len(batch.Items["pay_method"].Items) != 1 || batch.Items["pay_method"].Items[0].Code != "cash" {
		t.Fatalf("批量查询失败：%v %+v", err, batch)
	}
	if _, ok := batch.Items["order_status"]; ok {
		t.Fatal("停用字典不应出现在批量结果中")
	}
	if _, err = service.QueryDictionaries(context.Background(), actor, nil); gerror.Code(err) != consts.CodeInvalidRequest {
		t.Fatalf("空编码列表应被拒绝：%v", err)
	}

	cashier, err := NewDictionaryManagementService(repo, dictionaryAuthStub{auth: Authorization{DataScope: DataScopeAssignedStores}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = cashier.GetDictionary(context.Background(), actor, "pay_method"); err != nil {
		t.Fatalf("收银员应能查询字典：%v", err)
	}
}

// TestParseDictionaryCodes 验证逗号分隔编码的解析与非法值拒绝。
func TestParseDictionaryCodes(t *testing.T) {
	codes, err := ParseDictionaryCodes("pay_method, order_status;pay_method")
	if err != nil || len(codes) != 2 || codes[0] != "pay_method" || codes[1] != "order_status" {
		t.Fatalf("解析失败：%v %v", err, codes)
	}
	if _, err = ParseDictionaryCodes("bad code"); gerror.Code(err) != consts.CodeInvalidRequest {
		t.Fatalf("非法编码应被拒绝：%v", err)
	}
}

// paginateDictionaryTypes 测试辅助：对字典类型切片做分页。
func paginateDictionaryTypes(items []model.ManagedDictionaryType, page, pageSize int) model.ManagedDictionaryTypePage {
	page, pageSize = normalizeDictionaryPage(page, pageSize)
	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return model.ManagedDictionaryTypePage{Items: items[start:end], Page: page, PageSize: pageSize, Total: total}
}

// paginateDictionaryItems 测试辅助：对字典项切片做分页。
func paginateDictionaryItems(items []model.ManagedDictionaryItem, page, pageSize int) model.ManagedDictionaryItemPage {
	page, pageSize = normalizeDictionaryPage(page, pageSize)
	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return model.ManagedDictionaryItemPage{Items: items[start:end], Page: page, PageSize: pageSize, Total: total}
}
