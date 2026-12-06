package identity

import (
	"context"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const platformTestTenantID = "01J00000000000000000000001"

type fakePlatformManagementRepository struct {
	tenant           *model.ManagedTenant
	listTenantCalls  int
	listUserTenantID string
	listUserCalls    int
	getUserTenantID  string
	writeTenantID    string
	writeAdminID     string
	passwordHash     string
	createCalls      int
	store            *model.ManagedStore
	stores           []model.ManagedStore
	getStoreTenantID string
	tenantWrites     int
	storeWrites      int
	listStoreCalls   int
}

// ListManagedTenants 测试仓储：返回内存中的租户分页。
func (f *fakePlatformManagementRepository) ListManagedTenants(context.Context, ListManagedTenantsInput) (model.ManagedTenantPage, error) {
	f.listTenantCalls++
	return model.ManagedTenantPage{Items: []model.ManagedTenant{*f.tenant}, Page: 1, PageSize: 20, Total: 1}, nil
}

// GetManagedTenant 测试仓储：按 ID 从内存中查询租户。
func (f *fakePlatformManagementRepository) GetManagedTenant(_ context.Context, tenantID string) (*model.ManagedTenant, error) {
	if f.tenant != nil && f.tenant.ID == tenantID {
		copy := *f.tenant
		return &copy, nil
	}
	return nil, nil
}

// ListManagedUsers 测试仓储：返回内存中的用户分页。
func (f *fakePlatformManagementRepository) ListManagedUsers(_ context.Context, tenantID string, in ListManagedUsersInput) (model.ManagedUserPage, error) {
	f.listUserTenantID = tenantID
	f.listUserCalls++
	return model.ManagedUserPage{Items: []model.ManagedUser{}, Page: in.Page, PageSize: in.PageSize}, nil
}

// GetManagedUser 测试仓储：按 ID 从内存中查询用户。
func (f *fakePlatformManagementRepository) GetManagedUser(_ context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	f.getUserTenantID = tenantID
	return &model.ManagedUser{ID: userID, Username: "cashier", Roles: []model.ManagedRole{}, Stores: []model.ManagedStore{}}, nil
}

// ListManagedRoles 测试仓储：返回内存中可供分配的角色。
func (*fakePlatformManagementRepository) ListManagedRoles(context.Context, string) ([]model.ManagedRole, error) {
	return []model.ManagedRole{}, nil
}

// ListManagedStores 测试仓储：返回内存中可供分配的门店。
func (*fakePlatformManagementRepository) ListManagedStores(context.Context, string) ([]model.ManagedStore, error) {
	return []model.ManagedStore{}, nil
}

// GetManagedStore 测试仓储：按租户和门店 ID 从内存中查询门店。
func (f *fakePlatformManagementRepository) GetManagedStore(_ context.Context, tenantID, storeID string) (*model.ManagedStore, error) {
	f.getStoreTenantID = tenantID
	if f.store != nil && f.store.ID == storeID {
		copy := *f.store
		return &copy, nil
	}
	return nil, nil
}

// CreatePlatformManagedUser 测试仓储：由平台身份把用户保存到内存。
func (f *fakePlatformManagementRepository) CreatePlatformManagedUser(_ context.Context, tenantID, adminID string, user model.ManagedUser, hash string, _, _ []string, _ string) (*model.ManagedUser, error) {
	f.writeTenantID, f.writeAdminID, f.passwordHash = tenantID, adminID, hash
	f.createCalls++
	return &user, nil
}

// UpdatePlatformManagedUser 测试仓储：由平台身份更新内存中的用户。
func (_ *fakePlatformManagementRepository) UpdatePlatformManagedUser(_ context.Context, _, _, userID, displayName, phone, _, _ string) (*model.ManagedUser, error) {
	return &model.ManagedUser{ID: userID, DisplayName: displayName, Phone: phone}, nil
}

// SetPlatformManagedUserStatus 测试仓储：由平台身份更新内存中用户的状态。
func (_ *fakePlatformManagementRepository) SetPlatformManagedUserStatus(_ context.Context, _, _, userID string, status uint, _ string) (*model.ManagedUser, error) {
	return &model.ManagedUser{ID: userID, Status: status}, nil
}

// ResetPlatformManagedUserPassword 测试仓储：由平台身份记录重置密码请求。
func (*fakePlatformManagementRepository) ResetPlatformManagedUserPassword(context.Context, string, string, string, string, string) error {
	return nil
}

// ReplacePlatformManagedUserRoles 测试仓储：由平台身份替换内存中用户的角色。
func (_ *fakePlatformManagementRepository) ReplacePlatformManagedUserRoles(_ context.Context, _, _, userID string, _ []string, _ string) (*model.ManagedUser, error) {
	return &model.ManagedUser{ID: userID}, nil
}

// ReplacePlatformManagedUserStores 测试仓储：由平台身份替换内存中用户的门店。
func (_ *fakePlatformManagementRepository) ReplacePlatformManagedUserStores(_ context.Context, _, _, userID string, _ []string, _ string) (*model.ManagedUser, error) {
	return &model.ManagedUser{ID: userID}, nil
}

// TenantCodeExists 测试仓储：判断内存中是否已存在指定餐厅编码。
func (f *fakePlatformManagementRepository) TenantCodeExists(_ context.Context, code string) (bool, error) {
	return f.tenant != nil && f.tenant.Code == code, nil
}

// CreatePlatformTenant 测试仓储：把平台租户保存到内存。
func (f *fakePlatformManagementRepository) CreatePlatformTenant(_ context.Context, _, _ string, tenant model.ManagedTenant, _, _, _ string, store *model.ManagedStore) (*model.ManagedTenant, error) {
	copy := tenant
	f.tenant = &copy
	if store != nil {
		item := *store
		f.store = &item
		f.stores = append(f.stores, item)
	}
	f.tenantWrites++
	return &copy, nil
}

// UpdatePlatformTenant 测试仓储：更新内存中的平台租户。
func (f *fakePlatformManagementRepository) UpdatePlatformTenant(_ context.Context, _, tenantID, name, _ string) (*model.ManagedTenant, error) {
	if f.tenant == nil || f.tenant.ID != tenantID {
		return nil, nil
	}
	f.tenant.Name = name
	f.tenantWrites++
	copy := *f.tenant
	return &copy, nil
}

// SetPlatformTenantStatus 测试仓储：更新内存中租户的启用状态。
func (f *fakePlatformManagementRepository) SetPlatformTenantStatus(_ context.Context, _, tenantID string, status uint, _ string) (*model.ManagedTenant, error) {
	if f.tenant == nil || f.tenant.ID != tenantID {
		return nil, nil
	}
	f.tenant.Status = status
	f.tenantWrites++
	copy := *f.tenant
	return &copy, nil
}

// ListPlatformStores 测试仓储：列出内存中指定租户的门店。
func (f *fakePlatformManagementRepository) ListPlatformStores(_ context.Context, _ string) ([]model.ManagedStore, error) {
	f.listStoreCalls++
	if f.stores == nil {
		return []model.ManagedStore{}, nil
	}
	return append([]model.ManagedStore(nil), f.stores...), nil
}

// CreatePlatformStore 测试仓储：把平台门店保存到内存。
func (f *fakePlatformManagementRepository) CreatePlatformStore(_ context.Context, _, tenantID, _ string, store model.ManagedStore) (*model.ManagedStore, error) {
	f.writeTenantID = tenantID
	f.storeWrites++
	item := store
	f.store = &item
	f.stores = append(f.stores, item)
	return &item, nil
}

// UpdatePlatformStore 测试仓储：更新内存中的平台门店。
func (f *fakePlatformManagementRepository) UpdatePlatformStore(_ context.Context, _, tenantID, storeID string, store model.ManagedStore, _ string) (*model.ManagedStore, error) {
	f.writeTenantID = tenantID
	f.storeWrites++
	for i, item := range f.stores {
		if item.ID == storeID {
			store.Status = item.Status
			f.stores[i] = store
			copy := store
			f.store = &copy
			return &copy, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeNotFound)
}

// SetPlatformStoreStatus 测试仓储：更新内存中门店的启用状态。
func (f *fakePlatformManagementRepository) SetPlatformStoreStatus(_ context.Context, _, tenantID, storeID string, status uint, _ string) (*model.ManagedStore, error) {
	f.writeTenantID = tenantID
	f.storeWrites++
	for i, item := range f.stores {
		if item.ID == storeID {
			f.stores[i].Status = status
			copy := f.stores[i]
			f.store = &copy
			return &copy, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeNotFound)
}

// TestPlatformManagementRequiresEnabledTargetTenant 验证平台管理写操作要求目标租户已启用。
func TestPlatformManagementRequiresEnabledTargetTenant(t *testing.T) {
	repository := &fakePlatformManagementRepository{tenant: &model.ManagedTenant{ID: platformTestTenantID, Code: "acme", Name: "Acme", Status: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}}
	service, err := NewPlatformManagementService(repository)
	if err != nil {
		t.Fatal(err)
	}
	page, err := service.ListUsers(context.Background(), platformTestTenantID, ListManagedUsersInput{})
	if err != nil || page.Page != 1 || repository.listUserTenantID != platformTestTenantID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v，参数3=%s", page, err, repository.listUserTenantID)
	}
	repository.tenant.Status = 2
	if _, err = service.ListUsers(context.Background(), platformTestTenantID, ListManagedUsersInput{}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("停用租户必须拒绝访问：%v", err)
	}
	if repository.listUserCalls != 1 {
		t.Fatal("停用租户不得查询员工仓储")
	}
}

// TestResolveActiveStoreIsScopedToTrustedTenant 验证解析启用门店时只会落在受信任的目标租户内。
func TestResolveActiveStoreIsScopedToTrustedTenant(t *testing.T) {
	storeID := "01J00000000000000000000002"
	repository := &fakePlatformManagementRepository{
		tenant: &model.ManagedTenant{ID: platformTestTenantID, Status: 1},
		store:  &model.ManagedStore{ID: storeID, Status: 1},
	}
	service, _ := NewPlatformManagementService(repository)
	store, err := service.ResolveActiveStore(context.Background(), platformTestTenantID, storeID)
	if err != nil || store.ID != storeID || repository.getStoreTenantID != platformTestTenantID {
		t.Fatalf("可信门店解析失败：store=%+v err=%v tenant=%s", store, err, repository.getStoreTenantID)
	}
	if _, err = service.ResolveActiveStore(context.Background(), platformTestTenantID, "01J00000000000000000000003"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("其他租户或不存在门店必须失败：%v", err)
	}
	repository.store.Status = 2
	if _, err = service.ResolveActiveStore(context.Background(), platformTestTenantID, storeID); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("停用门店必须失败：%v", err)
	}
}

// TestPlatformManagementWritesUsePlatformActorAndTrustedTenant 验证平台写入会使用平台操作者，并绑定受信任的目标租户。
func TestPlatformManagementWritesUsePlatformActorAndTrustedTenant(t *testing.T) {
	repository := &fakePlatformManagementRepository{tenant: &model.ManagedTenant{ID: platformTestTenantID, Status: 1}}
	service, _ := NewPlatformManagementService(repository)
	service.newID = func() string { return "01J00000000000000000000003" }
	adminID := "01J00000000000000000000004"
	user, err := service.CreateUser(context.Background(), adminID, platformTestTenantID, CreateManagedUserInput{Username: "cashier", DisplayName: "收银员", Password: "correct-horse-battery", RequestID: "request-1"})
	if err != nil || user.ID == "" || repository.writeTenantID != platformTestTenantID || repository.writeAdminID != adminID || repository.createCalls != 1 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v，参数3=%#v", user, err, repository)
	}
	if !VerifyPassword(repository.passwordHash, "correct-horse-battery") {
		t.Fatal("平台员工密码必须使用系统 bcrypt 规则哈希")
	}
	repository.tenant.Status = 2
	if _, err = service.CreateUser(context.Background(), adminID, platformTestTenantID, CreateManagedUserInput{Username: "other", DisplayName: "停用租户", Password: "correct-horse-battery", RequestID: "request-2"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("停用租户写入必须失败：%v", err)
	}
	if repository.createCalls != 1 {
		t.Fatal("停用租户不得触发写仓储")
	}
}

// TestPlatformManagementTenantIsolationAndInputValidation 验证平台管理具有租户隔离，并且会拒绝非法入参。
func TestPlatformManagementTenantIsolationAndInputValidation(t *testing.T) {
	repository := &fakePlatformManagementRepository{tenant: &model.ManagedTenant{ID: platformTestTenantID, Status: 1}}
	service, _ := NewPlatformManagementService(repository)
	if _, err := service.GetUser(context.Background(), platformTestTenantID, "01J00000000000000000000002"); err != nil {
		t.Fatal(err)
	}
	if repository.getUserTenantID != platformTestTenantID {
		t.Fatalf("测试未通过：参数1=%s", repository.getUserTenantID)
	}
	if _, err := service.GetUser(context.Background(), "bad-tenant", "01J00000000000000000000002"); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("无效租户 ID 必须失败：%v", err)
	}
	if _, err := service.ListTenants(context.Background(), ListManagedTenantsInput{PageSize: 101}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("无效分页必须失败：%v", err)
	}
}
