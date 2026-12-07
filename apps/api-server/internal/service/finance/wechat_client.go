package finance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"api-server/internal/model"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/core/auth/verifiers"
	"github.com/wechatpay-apiv3/wechatpay-go/core/downloader"
	"github.com/wechatpay-apiv3/wechatpay-go/core/notify"
	"github.com/wechatpay-apiv3/wechatpay-go/core/option"
	"github.com/wechatpay-apiv3/wechatpay-go/utils"
)

// wechatClientEntry 是按租户缓存的微信支付客户端及其配置指纹。
type wechatClientEntry struct {
	fingerprint string
	client      *core.Client
}

// payConfigFingerprint 计算支付配置指纹：商户号、证书序列号、APIv3 密钥密文或
// 私钥路径任一变化都会触发客户端重建，避免改了配置仍用旧客户端。
func payConfigFingerprint(record model.PayConfigRecord) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		record.WxAppID, record.WxMchID, record.CertSerialNo, record.APIV3KeyEnc, record.PrivateKeyPath,
		record.WxPayPublicKeyID, record.WxPayPublicKeyPath,
	}, "\x00")))
	return hex.EncodeToString(sum[:])
}

// wechatClient 返回租户已启用配置的微信支付 API 客户端。
func (s *Service) wechatClient(ctx context.Context, tenantID string) (*core.Client, model.PayConfigRecord, error) {
	record, apiV3Key, err := s.loadEnabledPayConfig(ctx, tenantID)
	if err != nil {
		return nil, model.PayConfigRecord{}, err
	}
	client, err := s.clientForRecord(ctx, record, apiV3Key)
	if err != nil {
		return nil, model.PayConfigRecord{}, err
	}
	return client, record, nil
}

// clientForRecord 按支付配置构建（或复用缓存的）微信支付 API 客户端（官方 SDK，
// 自动验签、平台证书自动下载与轮换）。客户端按租户缓存，配置变更后自动重建。
// 商户私钥只从配置的本地文件路径加载，内容不入库、不进日志。
func (s *Service) clientForRecord(ctx context.Context, record model.PayConfigRecord, apiV3Key string) (*core.Client, error) {
	fingerprint := payConfigFingerprint(record)
	s.wechatMu.Lock()
	defer s.wechatMu.Unlock()
	if s.wechatClients == nil {
		s.wechatClients = make(map[string]wechatClientEntry)
	}
	if entry, ok := s.wechatClients[record.TenantID]; ok && entry.fingerprint == fingerprint {
		return entry.client, nil
	}
	privateKey, err := utils.LoadPrivateKeyWithPath(record.PrivateKeyPath)
	if err != nil {
		return nil, preserveCode(err, "加载商户私钥文件")
	}
	var client *core.Client
	if usePublicKeyMode(record) {
		publicKey, err := utils.LoadPublicKeyWithPath(record.WxPayPublicKeyPath)
		if err != nil {
			return nil, preserveCode(err, "加载微信支付公钥文件")
		}
		client, err = core.NewClient(ctx, option.WithWechatPayPublicKeyAuthCipher(record.WxMchID, record.CertSerialNo, privateKey, record.WxPayPublicKeyID, publicKey))
	} else {
		client, err = core.NewClient(ctx, option.WithWechatPayAutoAuthCipher(record.WxMchID, record.CertSerialNo, privateKey, apiV3Key))
	}
	if err != nil {
		return nil, preserveCode(err, "初始化微信支付客户端")
	}
	s.wechatClients[record.TenantID] = wechatClientEntry{fingerprint: fingerprint, client: client}
	return client, nil
}

// usePublicKeyMode 判断租户是否配置了微信支付公钥验签（公钥ID与公钥文件
// 路径成对填写，保存时已校验成对性）。新商户在商户平台没有可下载的平台
// 证书，只能用公钥模式；两者都未配置时走平台证书自动下载模式。
func usePublicKeyMode(record model.PayConfigRecord) bool {
	return record.WxPayPublicKeyID != "" && record.WxPayPublicKeyPath != ""
}

// wechatNotifyHandler 构建指定租户配置的支付通知处理器（验签 + 解密）。
// 公钥模式直接用配置的公钥验签；平台证书模式先确保客户端已构建（自动验签
// 模式在建客户端时把平台证书下载器注册到 SDK 单例，通知验签用的证书访问器
// 依赖该注册）。
func (s *Service) wechatNotifyHandler(ctx context.Context, record model.PayConfigRecord, apiV3Key string) (*notify.Handler, error) {
	if usePublicKeyMode(record) {
		publicKey, err := utils.LoadPublicKeyWithPath(record.WxPayPublicKeyPath)
		if err != nil {
			return nil, preserveCode(err, "加载微信支付公钥文件")
		}
		handler, err := notify.NewRSANotifyHandler(apiV3Key, verifiers.NewSHA256WithRSAPubkeyVerifier(record.WxPayPublicKeyID, *publicKey))
		if err != nil {
			return nil, preserveCode(err, "初始化微信通知处理器")
		}
		return handler, nil
	}
	if _, err := s.clientForRecord(ctx, record, apiV3Key); err != nil {
		return nil, err
	}
	visitor := downloader.MgrInstance().GetCertificateVisitor(record.WxMchID)
	handler, err := notify.NewRSANotifyHandler(apiV3Key, verifiers.NewSHA256WithRSAVerifier(visitor))
	if err != nil {
		return nil, preserveCode(err, "初始化微信通知处理器")
	}
	return handler, nil
}
