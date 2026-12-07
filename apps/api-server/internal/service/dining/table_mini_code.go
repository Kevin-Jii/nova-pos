package dining

import (
	"context"
	"encoding/base64"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// MiniCodeProvider 是小程序码生成能力（微信服务端接口 getwxacodeunlimit），
// 由 wechatmini 客户端实现、启动时注入；未注入时桌台小程序码不可用。
type MiniCodeProvider interface {
	// GetUnlimitedQRCodeVersion 以 scene 按指定版本生成不限量小程序码图片
	//（版本为空表示用服务端配置的默认版本），返回字节与内容类型。
	GetUnlimitedQRCodeVersion(context.Context, string, string) ([]byte, string, error)
}

// SetMiniCodeProvider 注入小程序码生成器（平台小程序凭据未配置时不调用）。
func (s *Service) SetMiniCodeProvider(provider MiniCodeProvider) {
	s.miniCode = provider
}

// GetTableMiniCode 校验读权限后生成桌台小程序码：scene 直接使用桌台的 qr_token
// （32 位十六进制，正好落在微信 scene 的 32 字符上限内，全局唯一），
// 顾客扫码打开小程序启动页后凭 token 向服务端解析桌台。
// envVersion 指定小程序码版本（release / trial / develop），为空时用服务端配置的默认版本；
// 开发期在桌台列表里单独生成体验版桌码联调用，不影响正式版桌码。
func (s *Service) GetTableMiniCode(ctx context.Context, actor Actor, storeID, tableID, envVersion string) (*model.TableMiniCode, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if s.miniCode == nil {
		return nil, fail(consts.CodeInternal, "小程序码服务未配置（缺少 NOVA_WX_MINI_APPID / NOVA_WX_MINI_SECRET）")
	}
	token, err := s.repository.GetTableQRToken(ctx, actor.TenantID, storeID, tableID)
	if err != nil {
		return nil, preserveCode(err, "读取桌台桌码")
	}
	image, contentType, err := s.miniCode.GetUnlimitedQRCodeVersion(ctx, token, envVersion)
	if err != nil {
		return nil, preserveCode(err, "生成桌台小程序码")
	}
	if contentType == "" {
		contentType = "image/jpeg"
	}
	return &model.TableMiniCode{ContentType: contentType, ImageBase64: base64.StdEncoding.EncodeToString(image)}, nil
}
