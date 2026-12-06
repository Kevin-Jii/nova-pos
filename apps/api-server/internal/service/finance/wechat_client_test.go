package finance

import (
	"testing"

	"api-server/internal/model"
)

// TestPayConfigFingerprint 验证配置指纹稳定且任一关键字段变化都会改变指纹。
func TestPayConfigFingerprint(t *testing.T) {
	base := model.PayConfigRecord{WxAppID: "wx1", WxMchID: "1900000001", CertSerialNo: "SERIAL1", APIV3KeyEnc: "enc-1", PrivateKeyPath: "/keys/a.pem"}
	first := payConfigFingerprint(base)
	if first == "" || payConfigFingerprint(base) != first {
		t.Fatalf("相同配置的指纹应稳定：%q", first)
	}
	changed := base
	changed.WxMchID = "1900000002"
	if payConfigFingerprint(changed) == first {
		t.Fatal("商户号变化后指纹应变化")
	}
	changed = base
	changed.APIV3KeyEnc = "enc-2"
	if payConfigFingerprint(changed) == first {
		t.Fatal("密钥密文变化后指纹应变化")
	}
	changed = base
	changed.PrivateKeyPath = "/keys/b.pem"
	if payConfigFingerprint(changed) == first {
		t.Fatal("私钥路径变化后指纹应变化")
	}
	changed = base
	changed.NotifyBaseURL = "https://other.example.com"
	if payConfigFingerprint(changed) != first {
		t.Fatal("回调域名不参与客户端构建，指纹不应变化")
	}
}
