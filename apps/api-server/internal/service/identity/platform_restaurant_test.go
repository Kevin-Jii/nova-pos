package identity

import (
	"context"
	"fmt"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const platformRestaurantAdminID = "01J00000000000000000000004"

// sequentialIDs 测试辅助：返回依次生成固定前缀 ID 的函数。
func sequentialIDs() func() string {
	n := 0
	return func() string {
		n++
		return fmt.Sprintf("01J00000000000000000000%03d", n)
	}
}

// TestCreateTenantRequiresDefaultStoreAndGeneratesCode 验证创建租户必须带默认门店，并由系统生成餐厅编码。
func TestCreateTenantRequiresDefaultStoreAndGeneratesCode(t *testing.T) {
	repository := &fakePlatformManagementRepository{}
	service, err := NewPlatformManagementService(repository)
	if err != nil {
		t.Fatal(err)
	}
	service.newID = sequentialIDs()
	service.newRestaurantCode = func() (string, error) { return "12345678", nil }
	tenant, err := service.CreateTenant(context.Background(), platformRestaurantAdminID, CreateManagedTenantInput{
		Name: "新餐厅", RequestID: "request-create-1",
		Store: CreateManagedStoreInput{Name: "默认门店"},
	})
	if err != nil || tenant == nil || tenant.Code != "12345678" || tenant.Name != "新餐厅" || tenant.Status != 1 || tenant.ID != "01J00000000000000000000002" {
		t.Fatalf("tenant=%+v err=%v", tenant, err)
	}
	if repository.tenantWrites != 1 || repository.store == nil || repository.store.ID != "01J00000000000000000000001" || repository.store.Code != "12345678" {
		t.Fatalf("expected default store bound to restaurant code, repo=%+v store=%+v", repository, repository.store)
	}
	if repository.store.Timezone != "Asia/Shanghai" || repository.store.BusinessDayCutoff != "04:00:00" || repository.store.Status != 1 {
		t.Fatalf("store defaults=%+v", repository.store)
	}
}

// TestCreateTenantRetriesOnExistingRestaurantCode 验证餐厅编码冲突时会重试生成新的编码。
func TestCreateTenantRetriesOnExistingRestaurantCode(t *testing.T) {
	repository := &fakePlatformManagementRepository{tenant: &model.ManagedTenant{ID: "existing", Code: "12345678"}}
	service, _ := NewPlatformManagementService(repository)
	service.newID = sequentialIDs()
	codes := []string{"12345678", "87654321"}
	service.newRestaurantCode = func() (string, error) {
		code := codes[0]
		codes = codes[1:]
		return code, nil
	}
	tenant, err := service.CreateTenant(context.Background(), platformRestaurantAdminID, CreateManagedTenantInput{
		Name: "另一家餐厅", RequestID: "request-create-2",
		Store: CreateManagedStoreInput{Name: "默认门店"},
	})
	if err != nil || tenant.Code != "87654321" || repository.store == nil || repository.store.Code != "87654321" {
		t.Fatalf("tenant=%+v store=%+v err=%v", tenant, repository.store, err)
	}
}

// TestCreateTenantRejectsInvalidInput 验证创建租户在名称或请求 ID 非法时会被拒绝。
func TestCreateTenantRejectsInvalidInput(t *testing.T) {
	repository := &fakePlatformManagementRepository{}
	service, _ := NewPlatformManagementService(repository)
	service.newID = sequentialIDs()
	service.newRestaurantCode = func() (string, error) { return "12345678", nil }
	if _, err := service.CreateTenant(context.Background(), "bad-admin", CreateManagedTenantInput{Name: "餐厅", RequestID: "request-1", Store: CreateManagedStoreInput{Name: "默认门店"}}); gerror.Code(err).Code() != consts.CodeUnauthenticated.Code() {
		t.Fatalf("invalid actor must fail: %v", err)
	}
	cases := []CreateManagedTenantInput{
		{Name: "", RequestID: "request-1", Store: CreateManagedStoreInput{Name: "默认门店"}},
		{Name: "餐厅", RequestID: "", Store: CreateManagedStoreInput{Name: "默认门店"}},
		{Name: "餐厅", RequestID: "request-1", Store: CreateManagedStoreInput{Name: ""}},
		{Name: "餐厅", RequestID: "request-1", Store: CreateManagedStoreInput{Name: "默认门店", BusinessDayCutoff: "25:00"}},
	}
	for _, in := range cases {
		if _, err := service.CreateTenant(context.Background(), platformRestaurantAdminID, in); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
			t.Fatalf("invalid input must fail: in=%+v err=%v", in, err)
		}
	}
	if repository.tenantWrites != 0 {
		t.Fatal("invalid creates must not write")
	}
}

// TestRestaurantManagementAllowsDisabledTenant 验证已停用租户仍可被查询和继续管理其门店。
func TestRestaurantManagementAllowsDisabledTenant(t *testing.T) {
	repository := &fakePlatformManagementRepository{
		tenant: &model.ManagedTenant{ID: platformTestTenantID, Code: "demo", Name: "演示餐厅", Status: 2},
		stores: []model.ManagedStore{{ID: "01J00000000000000000000002", Code: "main", Name: "默认门店", Status: 2}},
	}
	service, _ := NewPlatformManagementService(repository)
	service.newID = sequentialIDs()
	if _, err := service.ListUsers(context.Background(), platformTestTenantID, ListManagedUsersInput{}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("user management must still reject disabled tenant: %v", err)
	}
	stores, err := service.ListRestaurantStores(context.Background(), platformTestTenantID)
	if err != nil || len(stores) != 1 || repository.listStoreCalls != 1 {
		t.Fatalf("disabled tenant stores=%v err=%v calls=%d", stores, err, repository.listStoreCalls)
	}
	store, err := service.CreateStore(context.Background(), platformRestaurantAdminID, platformTestTenantID, CreateManagedStoreInput{
		Name: "分店", BusinessDayCutoff: "04:00", RequestID: "request-store-1",
	})
	if err != nil || store == nil || store.Code != "demo" || store.BusinessDayCutoff != "04:00:00" || store.Status != 1 {
		t.Fatalf("create store on disabled tenant failed: store=%+v err=%v", store, err)
	}
	updated, err := service.UpdateTenant(context.Background(), platformRestaurantAdminID, platformTestTenantID, UpdateManagedTenantInput{Name: "已停用餐厅", RequestID: "request-update-1"})
	if err != nil || updated.Name != "已停用餐厅" || updated.Code != "demo" {
		t.Fatalf("update disabled tenant failed: %+v err=%v", updated, err)
	}
	enabled, err := service.SetTenantStatus(context.Background(), platformRestaurantAdminID, platformTestTenantID, 1, "request-status-1")
	if err != nil || enabled.Status != 1 {
		t.Fatalf("enable tenant failed: %+v err=%v", enabled, err)
	}
}

// TestCreateStoreBindsCodeToRestaurant 验证创建门店会把门店编码绑定到所属餐厅。
func TestCreateStoreBindsCodeToRestaurant(t *testing.T) {
	repository := &fakePlatformManagementRepository{
		tenant: &model.ManagedTenant{ID: platformTestTenantID, Code: "12345678", Name: "新餐厅", Status: 1},
		stores: []model.ManagedStore{{ID: "01J00000000000000000000002", Code: "12345678", Name: "默认门店", Status: 1}},
	}
	service, _ := NewPlatformManagementService(repository)
	service.newID = sequentialIDs()
	store, err := service.CreateStore(context.Background(), platformRestaurantAdminID, platformTestTenantID, CreateManagedStoreInput{
		Name: "分店", RequestID: "request-store-5",
	})
	if err != nil || store.Code != "1234567801" || store.Name != "分店" || store.Timezone != "Asia/Shanghai" {
		t.Fatalf("bound store code failed: %+v err=%v", store, err)
	}
}

// TestUpdateStoreAndSetStoreStatus 验证更新门店信息和启用、停用门店状态。
func TestUpdateStoreAndSetStoreStatus(t *testing.T) {
	storeID := "01J00000000000000000000002"
	repository := &fakePlatformManagementRepository{
		tenant: &model.ManagedTenant{ID: platformTestTenantID, Status: 1},
		stores: []model.ManagedStore{{ID: storeID, Code: "main", Name: "默认门店", Timezone: "Asia/Shanghai", BusinessDayCutoff: "04:00:00", Status: 1}},
	}
	service, _ := NewPlatformManagementService(repository)
	store, err := service.UpdateStore(context.Background(), platformRestaurantAdminID, platformTestTenantID, storeID, CreateManagedStoreInput{
		Name: "旗舰店", BusinessDayCutoff: "05:30", RequestID: "request-store-2",
	})
	if err != nil || store.Name != "旗舰店" || store.Code != "main" || store.Timezone != "Asia/Shanghai" || store.BusinessDayCutoff != "05:30:00" {
		t.Fatalf("update store failed: %+v err=%v", store, err)
	}
	disabled, err := service.SetStoreStatus(context.Background(), platformRestaurantAdminID, platformTestTenantID, storeID, 2, "request-store-3")
	if err != nil || disabled.Status != 2 {
		t.Fatalf("disable store failed: %+v err=%v", disabled, err)
	}
	if _, err = service.SetStoreStatus(context.Background(), platformRestaurantAdminID, platformTestTenantID, storeID, 3, "request-store-4"); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("invalid status must fail: %v", err)
	}
}
