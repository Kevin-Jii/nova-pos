package finance

import (
	"context"

	"api-server/api/finance/v1"
	financeService "api-server/internal/service/finance"
)

// GetWechatPayConfig 校验已选门店后查询当前租户的微信支付配置，密钥不回显。
func (c *ControllerV1) GetWechatPayConfig(ctx context.Context, req *v1.GetWechatPayConfigReq) (*v1.GetWechatPayConfigRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.GetPayConfig(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	response := v1.GetWechatPayConfigRes(*value)
	return &response, nil
}

// SaveWechatPayConfig 校验已选门店后保存当前租户的微信支付配置，APIv3 密钥只写不读。
func (c *ControllerV1) SaveWechatPayConfig(ctx context.Context, req *v1.SaveWechatPayConfigReq) (*v1.SaveWechatPayConfigRes, error) {
	actor, err := selectedActor(ctx)
	if err != nil {
		return nil, err
	}
	value, err := c.service.SavePayConfig(ctx, actor, req.StoreID, financeService.SavePayConfigInput{
		Mode:               req.Mode,
		WxAppID:            req.WxAppID,
		WxMchID:            req.WxMchID,
		WxSubMchID:         req.WxSubMchID,
		CertSerialNo:       req.CertSerialNo,
		APIV3Key:           req.APIV3Key,
		APIV2Key:           req.APIV2Key,
		PrivateKeyPath:     req.PrivateKeyPath,
		WxPayPublicKeyID:   req.WxPayPublicKeyID,
		WxPayPublicKeyPath: req.WxPayPublicKeyPath,
		NotifyBaseURL:      req.NotifyBaseURL,
		Status:             req.Status,
		RequestID:          requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.SaveWechatPayConfigRes(*value)
	return &response, nil
}
