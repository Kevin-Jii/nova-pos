package finance

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
)

// HandleWechatPayNotify 处理某租户的微信支付结果通知（原始 HTTP 请求）。
// 流程：按路径租户定位配置 → SDK 验签并解密 → 商户号/AppID 与配置双校验 →
// 金额等值与防重复入账在结算事务内完成。返回 error 表示需要给微信回 FAIL 让其重试；
// 金额不符、超额等确定性异常会写审计并返回 nil（回 SUCCESS 停止无意义的重试）。
func (s *Service) HandleWechatPayNotify(ctx context.Context, tenantID string, request *http.Request) error {
	tenantID = strings.TrimSpace(tenantID)
	if !validID(tenantID) {
		return fail(consts.CodeInvalidRequest, "tenantId 无效")
	}
	configs, err := s.payConfigs()
	if err != nil {
		return err
	}
	record, err := configs.GetPayConfig(ctx, tenantID)
	if err != nil {
		return preserveCode(err, "读取支付配置")
	}
	if record == nil {
		return fail(consts.CodeNotFound, "租户未配置微信支付")
	}
	if s.secretBox == nil {
		return fail(consts.CodeInternal, "未配置支付密钥加密主密钥（NOVA_PAY_SECRET_KEY），无法处理支付通知")
	}
	apiV3Key, err := s.secretBox.Decrypt(record.APIV3KeyEnc)
	if err != nil {
		return preserveCode(err, "解密 APIv3 密钥")
	}
	handler, err := s.wechatNotifyHandler(ctx, *record, apiV3Key)
	if err != nil {
		return err
	}
	transaction := &payments.Transaction{}
	notifyReq, err := handler.ParseNotifyRequest(ctx, request, transaction)
	if err != nil {
		return preserveCode(err, "微信支付通知验签或解密失败")
	}
	if derefString(transaction.Mchid) != record.WxMchID || derefString(transaction.Appid) != record.WxAppID {
		return fail(consts.CodeInvalidRequest, "支付通知商户号或 AppID 与配置不一致")
	}
	if derefString(transaction.TradeState) != "SUCCESS" {
		// 支付结果通知只在支付成功时发送；其余状态不入账，直接确认避免无意义重试。
		return nil
	}
	repo, err := s.wechatPayments()
	if err != nil {
		return err
	}
	digest, err := json.Marshal(transaction)
	if err != nil {
		return preserveCode(err, "编码支付通知报文")
	}
	paidAt := s.now().UTC()
	if raw := derefString(transaction.SuccessTime); raw != "" {
		if parsed, perr := time.Parse(time.RFC3339, raw); perr == nil {
			paidAt = parsed
		}
	}
	var total int64
	if transaction.Amount != nil && transaction.Amount.Total != nil {
		total = *transaction.Amount.Total
	}
	payerOpenID := ""
	if transaction.Payer != nil {
		payerOpenID = derefString(transaction.Payer.Openid)
	}
	notifyID := ""
	if notifyReq != nil {
		notifyID = notifyReq.ID
	}
	outcome, err := repo.SettleWechatPayment(ctx, model.WechatSettleCommand{
		TenantID:            tenantID,
		OutTradeNo:          derefString(transaction.OutTradeNo),
		WechatTransactionID: derefString(transaction.TransactionId),
		PayerOpenID:         payerOpenID,
		Amount:              total,
		PaidAt:              paidAt,
		NotifyID:            notifyID,
		Digest:              string(digest),
		TransactionRecordID: s.newID(),
	})
	if err != nil {
		return preserveCode(err, "结算微信支付通知")
	}
	if outcome == model.WechatSettleSettled && s.printNotifier != nil {
		s.printNotifier.NotifyWechatOrderPaid(ctx, tenantID, derefString(transaction.OutTradeNo))
	}
	if outcome == model.WechatSettleAttemptNotFound {
		// 找不到支付尝试多半是配置或环境错位，让微信重试并等待人工排查。
		return fail(consts.CodeNotFound, "支付通知对应的支付尝试不存在")
	}
	return nil
}
