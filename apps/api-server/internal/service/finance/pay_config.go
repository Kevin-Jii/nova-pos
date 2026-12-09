package finance

import (
	"context"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// PayConfigRepository 是租户支付配置的可选仓储能力，由 MySQL 仓储实现；
// 未实现该接口的仓储（如历史测试替身）会让支付配置接口返回未启用错误。
type PayConfigRepository interface {
	// GetPayConfig 按租户读取支付配置记录，不存在时返回 nil。
	GetPayConfig(context.Context, string) (*model.PayConfigRecord, error)
	// SavePayConfig 在事务内新增或更新支付配置并写审计，返回落库后的记录。
	SavePayConfig(context.Context, string, string, string, string, model.PayConfigRecord) (*model.PayConfigRecord, error)
}

// payConfigs 返回支付配置仓储，未启用时返回内部错误。
func (s *Service) payConfigs() (PayConfigRepository, error) {
	repo, ok := s.repository.(PayConfigRepository)
	if !ok || repo == nil {
		return nil, fail(consts.CodeInternal, "支付配置仓储未启用")
	}
	return repo, nil
}

// SavePayConfigInput 是保存租户微信支付配置的入参。
// APIV3Key 只写不读：为空表示保留已保存的密钥，非空时加密后覆盖。
type SavePayConfigInput struct {
	Mode         string
	WxAppID      string
	WxMchID      string
	WxSubMchID   string
	CertSerialNo string
	APIV3Key     string
	// APIV2Key 只写不读（付款码支付签名用），语义同 APIV3Key：为空保留、非空覆盖。
	APIV2Key           string
	PrivateKeyPath     string
	WxPayPublicKeyID   string
	WxPayPublicKeyPath string
	NotifyBaseURL      string
	Status             string
	RequestID          string
}

// GetPayConfig 校验支付配置管理权限后返回当前租户的微信支付配置视图；
// 尚未配置时返回一份未配置的默认视图（直连 + 停用）。
func (s *Service) GetPayConfig(ctx context.Context, actor Actor, storeID string) (*model.TenantPayConfig, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionPayConfigManage); err != nil {
		return nil, err
	}
	repo, err := s.payConfigs()
	if err != nil {
		return nil, err
	}
	record, err := repo.GetPayConfig(ctx, actor.TenantID)
	if err != nil {
		return nil, preserveCode(err, "读取支付配置")
	}
	if record == nil {
		view := model.TenantPayConfig{TenantID: actor.TenantID, Mode: model.PayConfigModeDirect, Status: model.PayConfigStatusDisabled}
		return &view, nil
	}
	view := record.View()
	return &view, nil
}

// SavePayConfig 校验权限与配置完整性后保存租户微信支付配置。
// 启用前必须补齐 appid、商户号、证书序列号、私钥路径、HTTPS 回调域名与 APIv3 密钥；
// 平台管理员写入在仓储层按资金模块既有边界拒绝（平台资金写入尚未启用）。
func (s *Service) SavePayConfig(ctx context.Context, actor Actor, storeID string, input SavePayConfigInput) (*model.TenantPayConfig, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionPayConfigManage); err != nil {
		return nil, err
	}
	repo, err := s.payConfigs()
	if err != nil {
		return nil, err
	}
	record := model.PayConfigRecord{
		TenantID:           actor.TenantID,
		Mode:               strings.TrimSpace(input.Mode),
		WxAppID:            strings.TrimSpace(input.WxAppID),
		WxMchID:            strings.TrimSpace(input.WxMchID),
		WxSubMchID:         strings.TrimSpace(input.WxSubMchID),
		CertSerialNo:       strings.TrimSpace(input.CertSerialNo),
		PrivateKeyPath:     strings.TrimSpace(input.PrivateKeyPath),
		WxPayPublicKeyID:   strings.TrimSpace(input.WxPayPublicKeyID),
		WxPayPublicKeyPath: strings.TrimSpace(input.WxPayPublicKeyPath),
		NotifyBaseURL:      strings.TrimRight(strings.TrimSpace(input.NotifyBaseURL), "/"),
		Status:             strings.TrimSpace(input.Status),
	}
	// mode/status 的取值合法性由接口层 SaveWechatPayConfigReq 的 v 标签校验，
	// 服务层只做默认值归一化与启用前完整性等业务校验。
	if record.Mode == "" {
		record.Mode = model.PayConfigModeDirect
	}
	// 微信支付公钥验签的公钥ID与公钥文件路径必须成对填写：只填其一时客户端
	// 无法确定验签模式，按参数错误拒绝（业务校验，不在接口层标签内）。
	if (record.WxPayPublicKeyID == "") != (record.WxPayPublicKeyPath == "") {
		return nil, fail(consts.CodeInvalidRequest, "微信支付公钥ID与公钥文件路径需同时填写")
	}
	existing, err := repo.GetPayConfig(ctx, actor.TenantID)
	if err != nil {
		return nil, preserveCode(err, "读取支付配置")
	}
	if existing != nil {
		record.ID = existing.ID
		record.APIV3KeyEnc = existing.APIV3KeyEnc
		record.APIV2KeyEnc = existing.APIV2KeyEnc
		record.CreatedAt = existing.CreatedAt
	}
	if key := strings.TrimSpace(input.APIV3Key); key != "" {
		if s.secretBox == nil {
			return nil, fail(consts.CodeInternal, "未配置支付密钥加密主密钥（NOVA_PAY_SECRET_KEY），无法保存 APIv3 密钥")
		}
		enc, err := s.secretBox.Encrypt(key)
		if err != nil {
			return nil, preserveCode(err, "加密 APIv3 密钥")
		}
		record.APIV3KeyEnc = enc
	}
	if key := strings.TrimSpace(input.APIV2Key); key != "" {
		if s.secretBox == nil {
			return nil, fail(consts.CodeInternal, "未配置支付密钥加密主密钥（NOVA_PAY_SECRET_KEY），无法保存 APIv2 密钥")
		}
		enc, err := s.secretBox.Encrypt(key)
		if err != nil {
			return nil, preserveCode(err, "加密 APIv2 密钥")
		}
		record.APIV2KeyEnc = enc
	}
	if record.Status == model.PayConfigStatusEnabled {
		if missing := missingPayConfigFields(record); len(missing) > 0 {
			return nil, fail(consts.CodeInvalidRequest, "启用微信支付前需补齐："+strings.Join(missing, "、"))
		}
		if !strings.HasPrefix(record.NotifyBaseURL, "https://") {
			return nil, fail(consts.CodeInvalidRequest, "支付回调域名必须使用 HTTPS")
		}
	}
	if record.ID == "" {
		record.ID = s.newID()
	}
	saved, err := repo.SavePayConfig(ctx, storeID, actor.UserID, actor.PlatformAdminID, input.RequestID, record)
	if err != nil {
		return nil, preserveCode(err, "保存支付配置")
	}
	view := saved.View()
	return &view, nil
}

// missingPayConfigFields 列出启用支付前尚缺失的必填项名称。
func missingPayConfigFields(record model.PayConfigRecord) []string {
	missing := make([]string, 0, 6)
	if record.WxAppID == "" {
		missing = append(missing, "小程序 AppID")
	}
	if record.WxMchID == "" {
		missing = append(missing, "微信支付商户号")
	}
	if record.CertSerialNo == "" {
		missing = append(missing, "商户证书序列号")
	}
	if record.APIV3KeyEnc == "" {
		missing = append(missing, "APIv3 密钥")
	}
	if record.PrivateKeyPath == "" {
		missing = append(missing, "商户私钥文件路径")
	}
	if record.NotifyBaseURL == "" {
		missing = append(missing, "支付回调域名")
	}
	return missing
}

// loadEnabledPayConfig 供后续下单与回调步骤读取已启用的支付配置并解密 APIv3 密钥，
// 返回记录与明文密钥；配置缺失或未启用时返回参数错误。
func (s *Service) loadEnabledPayConfig(ctx context.Context, tenantID string) (model.PayConfigRecord, string, error) {
	repo, err := s.payConfigs()
	if err != nil {
		return model.PayConfigRecord{}, "", err
	}
	record, err := repo.GetPayConfig(ctx, tenantID)
	if err != nil {
		return model.PayConfigRecord{}, "", preserveCode(err, "读取支付配置")
	}
	if record == nil || record.Status != model.PayConfigStatusEnabled {
		return model.PayConfigRecord{}, "", fail(consts.CodeInvalidRequest, "租户尚未启用微信支付")
	}
	if s.secretBox == nil {
		return model.PayConfigRecord{}, "", fail(consts.CodeInternal, "未配置支付密钥加密主密钥（NOVA_PAY_SECRET_KEY），无法读取 APIv3 密钥")
	}
	key, err := s.secretBox.Decrypt(record.APIV3KeyEnc)
	if err != nil {
		return model.PayConfigRecord{}, "", preserveCode(err, "解密 APIv3 密钥")
	}
	return *record, key, nil
}

// loadMicropayConfig 读取已启用的支付配置并解密 APIv2 密钥（付款码支付走微信
// v2 接口签名，与 APIv3 密钥是两套）。未配置 APIv2 密钥时给出可操作的提示：
// 需先在商户平台「API 安全」设置 APIv2 密钥，再到支付配置页填入同一个值。
func (s *Service) loadMicropayConfig(ctx context.Context, tenantID string) (model.PayConfigRecord, string, error) {
	repo, err := s.payConfigs()
	if err != nil {
		return model.PayConfigRecord{}, "", err
	}
	record, err := repo.GetPayConfig(ctx, tenantID)
	if err != nil {
		return model.PayConfigRecord{}, "", preserveCode(err, "读取支付配置")
	}
	if record == nil || record.Status != model.PayConfigStatusEnabled {
		return model.PayConfigRecord{}, "", fail(consts.CodeInvalidRequest, "租户尚未启用微信支付")
	}
	if record.APIV2KeyEnc == "" {
		return model.PayConfigRecord{}, "", fail(consts.CodeInvalidRequest, "尚未配置 APIv2 密钥：付款码支付需要先在微信商户平台设置 APIv2 密钥，再到支付配置页填入")
	}
	if s.secretBox == nil {
		return model.PayConfigRecord{}, "", fail(consts.CodeInternal, "未配置支付密钥加密主密钥（NOVA_PAY_SECRET_KEY），无法读取 APIv2 密钥")
	}
	key, err := s.secretBox.Decrypt(record.APIV2KeyEnc)
	if err != nil {
		return model.PayConfigRecord{}, "", preserveCode(err, "解密 APIv2 密钥")
	}
	return *record, key, nil
}
