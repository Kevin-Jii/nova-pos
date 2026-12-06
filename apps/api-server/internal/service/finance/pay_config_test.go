package finance

import (
	"context"
	"strings"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
)

// fakePayConfigRepository 在 fakeRepository 之上补齐支付配置仓储能力，用内存记录模拟落库。
type fakePayConfigRepository struct {
	*fakeRepository
	record *model.PayConfigRecord
}

// GetPayConfig 测试仓储：按租户返回内存中的支付配置副本。
func (r *fakePayConfigRepository) GetPayConfig(_ context.Context, tenantID string) (*model.PayConfigRecord, error) {
	if r.record == nil || r.record.TenantID != tenantID {
		return nil, nil
	}
	copy := *r.record
	return &copy, nil
}

// SavePayConfig 测试仓储：把记录存入内存并返回副本。
func (r *fakePayConfigRepository) SavePayConfig(_ context.Context, _, _, _, _ string, record model.PayConfigRecord) (*model.PayConfigRecord, error) {
	copy := record
	r.record = &copy
	out := copy
	return &out, nil
}

// newPayConfigService 构造带支付配置权限与测试加密器的资金服务。
func newPayConfigService(t *testing.T, repo *fakePayConfigRepository, permissions ...string) *Service {
	t.Helper()
	auth := &fakeAuthorization{value: identity.Authorization{Stores: []model.StoreScope{{StoreID: "store-1"}}, Permissions: permissions}}
	service, err := NewService(repo, auth)
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return "pay-config-1" }
	box, err := NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	service.SetSecretBox(box)
	return service
}

var payConfigActor = Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}

func fullPayConfigInput() SavePayConfigInput {
	return SavePayConfigInput{
		Mode:           model.PayConfigModeDirect,
		WxAppID:        "wx1234567890abcdef",
		WxMchID:        "1900000001",
		CertSerialNo:   "5F5B3B3B3B3B3B3B3B3B3B3B3B3B3B3B3B3B3B3B",
		APIV3Key:       "0123456789abcdef0123456789abcdef",
		PrivateKeyPath: "/etc/nova/certs/tenant-1/apiclient_key.pem",
		NotifyBaseURL:  "https://pay.example.com",
		Status:         model.PayConfigStatusEnabled,
		RequestID:      "req-pay-config-1",
	}
}

// TestPayConfigSaveEncryptsAndKeepsKey 验证 APIv3 密钥加密落库、视图不回显、
// 再次保存时空密钥保留原密文，且内部读取能解密回原文。
func TestPayConfigSaveEncryptsAndKeepsKey(t *testing.T) {
	repo := &fakePayConfigRepository{fakeRepository: &fakeRepository{}}
	service := newPayConfigService(t, repo, PermissionPayConfigManage)
	ctx := context.Background()

	view, err := service.SavePayConfig(ctx, payConfigActor, "store-1", fullPayConfigInput())
	if err != nil {
		t.Fatal(err)
	}
	if !view.Configured || !view.APIV3KeySet || view.Status != model.PayConfigStatusEnabled {
		t.Fatalf("保存后的视图不正确：%+v", view)
	}
	if repo.record == nil || repo.record.APIV3KeyEnc == "" || strings.Contains(repo.record.APIV3KeyEnc, "0123456789abcdef") {
		t.Fatalf("APIv3 密钥未加密落库：%+v", repo.record)
	}
	firstEnc := repo.record.APIV3KeyEnc

	second := fullPayConfigInput()
	second.APIV3Key = ""
	second.NotifyBaseURL = "https://pay2.example.com/"
	view, err = service.SavePayConfig(ctx, payConfigActor, "store-1", second)
	if err != nil {
		t.Fatal(err)
	}
	if repo.record.APIV3KeyEnc != firstEnc {
		t.Fatal("空密钥保存时应保留原密文")
	}
	if view.NotifyBaseURL != "https://pay2.example.com" {
		t.Fatalf("回调域名尾部斜杠应被去掉：%q", view.NotifyBaseURL)
	}

	record, key, err := service.loadEnabledPayConfig(ctx, "tenant-1")
	if err != nil {
		t.Fatal(err)
	}
	if record.ID != "pay-config-1" || key != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("解密结果不正确：record=%+v key=%q", record, key)
	}
}

// TestPayConfigEnableRequiresCompleteFields 验证启用前必填项与 HTTPS 回调校验，
// 以及未配置时查询返回未配置视图。
func TestPayConfigEnableRequiresCompleteFields(t *testing.T) {
	repo := &fakePayConfigRepository{fakeRepository: &fakeRepository{}}
	service := newPayConfigService(t, repo, PermissionPayConfigManage)
	ctx := context.Background()

	view, err := service.GetPayConfig(ctx, payConfigActor, "store-1")
	if err != nil {
		t.Fatal(err)
	}
	if view.Configured || view.Status != model.PayConfigStatusDisabled {
		t.Fatalf("未配置时应返回未配置视图：%+v", view)
	}

	incomplete := fullPayConfigInput()
	incomplete.WxMchID = ""
	if _, err := service.SavePayConfig(ctx, payConfigActor, "store-1", incomplete); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("缺商户号启用应报错，实际：%v", err)
	}

	plainHTTP := fullPayConfigInput()
	plainHTTP.NotifyBaseURL = "http://pay.example.com"
	if _, err := service.SavePayConfig(ctx, payConfigActor, "store-1", plainHTTP); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("HTTP 回调域名应报错，实际：%v", err)
	}

	draft := fullPayConfigInput()
	draft.WxMchID = ""
	draft.APIV3Key = ""
	draft.Status = model.PayConfigStatusDisabled
	if _, err := service.SavePayConfig(ctx, payConfigActor, "store-1", draft); err != nil {
		t.Fatalf("停用状态的草稿配置应可保存：%v", err)
	}
}

// TestPayConfigRequiresManagePermission 验证没有支付配置权限时读写都被拒绝。
func TestPayConfigRequiresManagePermission(t *testing.T) {
	repo := &fakePayConfigRepository{fakeRepository: &fakeRepository{}}
	service := newPayConfigService(t, repo, PermissionShiftRead)
	ctx := context.Background()
	if _, err := service.GetPayConfig(ctx, payConfigActor, "store-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("无权限查询应被拒绝，实际：%v", err)
	}
	if _, err := service.SavePayConfig(ctx, payConfigActor, "store-1", fullPayConfigInput()); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("无权限保存应被拒绝，实际：%v", err)
	}
}

// TestSecretBoxRoundTrip 验证加密往返与主密钥长度校验。
func TestSecretBoxRoundTrip(t *testing.T) {
	if _, err := NewSecretBox(make([]byte, 16)); err == nil {
		t.Fatal("16 字节主密钥应被拒绝")
	}
	box, err := NewSecretBox(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	enc, err := box.Encrypt("api-v3-key")
	if err != nil {
		t.Fatal(err)
	}
	if enc == "" || strings.Contains(enc, "api-v3-key") {
		t.Fatalf("密文异常：%q", enc)
	}
	plain, err := box.Decrypt(enc)
	if err != nil || plain != "api-v3-key" {
		t.Fatalf("解密结果不正确：%q, %v", plain, err)
	}
	other, err := NewSecretBox([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.Decrypt(enc); err == nil {
		t.Fatal("用另一把主密钥解密应失败")
	}
}
