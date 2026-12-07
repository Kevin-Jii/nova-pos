package dining

import (
	"context"
	"encoding/base64"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// fakeMiniCode 是小程序码生成器的测试替身，记录收到的 scene 与版本。
type fakeMiniCode struct {
	scene   string
	version string
}

// GetUnlimitedQRCodeVersion 测试替身：返回固定图片字节。
func (f *fakeMiniCode) GetUnlimitedQRCodeVersion(_ context.Context, scene, version string) ([]byte, string, error) {
	f.scene = scene
	f.version = version
	return []byte("jpeg-bytes"), "image/jpeg", nil
}

// TestGetTableMiniCode 验证桌台小程序码生成：scene 为桌台 qr_token、图片 base64 返回；
// 未注入生成器时报内部错误；桌台不存在时报未找到。
func TestGetTableMiniCode(t *testing.T) {
	s, _, repo := newTestService(t)
	ctx := context.Background()
	if _, err := s.GetTableMiniCode(ctx, actor(), "store-1", "table-1", ""); gerror.Code(err).Code() != consts.CodeInternal.Code() {
		t.Fatalf("未配置生成器应返回内部错误，实际：%v", err)
	}
	repo.tables = []model.DiningTable{{ID: "table-1", TenantID: "tenant-1", StoreID: "store-1", QrToken: "0123456789abcdef0123456789abcdef"}}
	provider := &fakeMiniCode{}
	s.SetMiniCodeProvider(provider)
	code, err := s.GetTableMiniCode(ctx, actor(), "store-1", "table-1", "trial")
	if err != nil {
		t.Fatal(err)
	}
	if provider.scene != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("scene 应为桌台 qr_token，实际：%q", provider.scene)
	}
	if provider.version != "trial" {
		t.Fatalf("版本应透传给生成器，实际：%q", provider.version)
	}
	if code.ContentType != "image/jpeg" || code.ImageBase64 != base64.StdEncoding.EncodeToString([]byte("jpeg-bytes")) {
		t.Fatalf("小程序码返回不正确：%+v", code)
	}
	if _, err := s.GetTableMiniCode(ctx, actor(), "store-1", "missing", ""); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("桌台不存在应返回未找到，实际：%v", err)
	}
}
