package main

import (
	"encoding/base64"
	"testing"
)

// TestDecodePNGDataURLRejectsOtherImages 验证只能解码 PNG 的 data URL，其他图片格式会被拒绝。
func TestDecodePNGDataURLRejectsOtherImages(t *testing.T) {
	payload := base64.StdEncoding.EncodeToString([]byte("png-bytes"))
	got, err := decodePNGDataURL("data:image/png;base64," + payload)
	if err != nil || string(got) != "png-bytes" {
		t.Fatalf("测试未通过：参数1=%q，参数2=%v", got, err)
	}
	if _, err = decodePNGDataURL("data:image/jpeg;base64," + payload); err == nil {
		t.Fatal("非 PNG 图片应被拒绝")
	}
}

// TestSanitizeQRFilenameKeepsPNGSuffix 验证桌码文件名会替换非法字符并保留或补上 .png 后缀。
func TestSanitizeQRFilenameKeepsPNGSuffix(t *testing.T) {
	if got := sanitizeQRFilename("大厅/1:桌码"); got != "大厅-1-桌码.png" {
		t.Fatalf("测试未通过：参数1=%s", got)
	}
	if got := sanitizeQRFilename("包厢1-桌码.png"); got != "包厢1-桌码.png" {
		t.Fatalf("测试未通过：参数1=%s", got)
	}
}
