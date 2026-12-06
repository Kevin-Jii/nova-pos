package store

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeAuthorization struct {
	value identity.Authorization
}

// GetAuthorization 测试用授权：返回预设的授权结果。
func (f *fakeAuthorization) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	return f.value, nil
}

type fakeRepository struct {
	store   *model.StoreSettings
	updated *model.StoreSettings
	status  uint
}

// GetStore 测试仓储：返回内存中门店设置的副本，没有则返回空。
func (r *fakeRepository) GetStore(context.Context, string, string) (*model.StoreSettings, error) {
	if r.store == nil {
		return nil, nil
	}
	copy := *r.store
	return &copy, nil
}

// UpdateStore 测试仓储：按输入更新内存中的门店设置并保存副本。
func (r *fakeRepository) UpdateStore(_ context.Context, _, _, _ string, in model.StoreSettings, _ string) (*model.StoreSettings, error) {
	if r.store == nil {
		return nil, nil
	}
	r.store.Name = in.Name
	r.store.Timezone = in.Timezone
	r.store.BusinessDayCutoff = in.BusinessDayCutoff
	r.store.BusinessHoursStart = in.BusinessHoursStart
	r.store.BusinessHoursEnd = in.BusinessHoursEnd
	r.store.ServiceChargeRateBasisPoints = in.ServiceChargeRateBasisPoints
	r.store.PackagingFeeAmount = in.PackagingFeeAmount
	r.store.RoundingMode = in.RoundingMode
	r.store.RefundApprovalRequired = in.RefundApprovalRequired
	copy := *r.store
	r.updated = &copy
	return &copy, nil
}

// SetStoreStatus 测试仓储：更新内存中的门店启用状态。
func (r *fakeRepository) SetStoreStatus(_ context.Context, _, _, _ string, status uint, _ string) (*model.StoreSettings, error) {
	if r.store == nil {
		return nil, nil
	}
	r.store.Status = status
	r.status = status
	copy := *r.store
	return &copy, nil
}

// TestStoreSettingsRequiresSelectedStoreAndPermissions 验证查询、更新和停用门店设置需要已选门店与相应权限，并拒绝跨门店访问。
func TestStoreSettingsRequiresSelectedStoreAndPermissions(t *testing.T) {
	repo := &fakeRepository{store: &model.StoreSettings{ID: "store-1", TenantID: "tenant-1", Code: "17339669", Name: "默认门店", Timezone: "Asia/Shanghai", BusinessDayCutoff: "04:00:00", BusinessHoursStart: "10:00:00", BusinessHoursEnd: "22:00:00", Status: 1}}
	auth := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: []string{PermissionStoreRead, PermissionStoreUpdate, PermissionStoreDisable}}}
	service, err := NewService(repo, auth)
	if err != nil {
		t.Fatal(err)
	}
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	got, err := service.GetStoreSettings(context.Background(), actor, "store-1")
	if err != nil || got.Code != "17339669" || got.Name != "默认门店" {
		t.Fatalf("查询失败：%+v %v", got, err)
	}
	updated, err := service.UpdateStoreSettings(context.Background(), actor, "store-1", UpdateStoreSettingsInput{
		Name: "旗舰店", Timezone: "Asia/Shanghai", BusinessDayCutoff: "05:30", BusinessHoursStart: "09:00", BusinessHoursEnd: "23:00",
		ServiceChargeRateBasisPoints: 1000, PackagingFeeAmount: 200, RoundingMode: model.StoreRoundingModeRoundDownToYuan, RefundApprovalRequired: false, RequestID: "req-update-1",
	})
	if err != nil || updated.Name != "旗舰店" || updated.BusinessDayCutoff != "05:30:00" || updated.BusinessHoursStart != "09:00:00" || updated.ServiceChargeRateBasisPoints != 1000 || updated.PackagingFeeAmount != 200 || updated.RoundingMode != model.StoreRoundingModeRoundDownToYuan || updated.RefundApprovalRequired {
		t.Fatalf("更新失败：%+v %v", updated, err)
	}
	disabled, err := service.SetStoreStatus(context.Background(), actor, "store-1", model.StoreDisabled, "req-status-1")
	if err != nil || disabled.Status != model.StoreDisabled {
		t.Fatalf("停用失败：%+v %v", disabled, err)
	}
	if _, err = service.GetStoreSettings(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1"}, "store-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("未选门店应拒绝：%v", err)
	}
	if _, err = service.GetStoreSettings(context.Background(), actor, "store-2"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("跨门店应拒绝：%v", err)
	}
	auth.value.Permissions = []string{PermissionStoreRead}
	if _, err = service.UpdateStoreSettings(context.Background(), actor, "store-1", UpdateStoreSettingsInput{Name: "X", Timezone: "Asia/Shanghai", BusinessDayCutoff: "04:00", BusinessHoursStart: "10:00", BusinessHoursEnd: "22:00", RequestID: "req-forbidden"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺权限应拒绝：%v", err)
	}
	if _, err = service.UpdateStoreSettings(context.Background(), actor, "store-1", UpdateStoreSettingsInput{Name: "X", Timezone: "Not/AZone", BusinessDayCutoff: "04:00", BusinessHoursStart: "10:00", BusinessHoursEnd: "22:00", RequestID: "req-tz"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺权限时不应先校验时区：%v", err)
	}
	auth.value.Permissions = []string{PermissionStoreUpdate}
	if _, err = service.UpdateStoreSettings(context.Background(), actor, "store-1", UpdateStoreSettingsInput{Name: "X", Timezone: "Not/AZone", BusinessDayCutoff: "04:00", BusinessHoursStart: "10:00", BusinessHoursEnd: "22:00", RequestID: "req-tz"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("无效时区应拒绝：%v", err)
	}
}

// TestNormalizeClockAcceptsOvernightHours 验证营业时间允许跨夜，并把 HH:MM 规范化为 HH:MM:SS。
func TestNormalizeClockAcceptsOvernightHours(t *testing.T) {
	start, err := normalizeClock("18:00", defaultBusinessHoursOpen)
	if err != nil || start != "18:00:00" {
		t.Fatalf("开始时间：%s %v", start, err)
	}
	end, err := normalizeClock("02:00", defaultBusinessHoursClose)
	if err != nil || end != "02:00:00" {
		t.Fatalf("跨夜结束时间：%s %v", end, err)
	}
}
