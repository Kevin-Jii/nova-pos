package finance

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"api-server/internal/model"

	"github.com/wechatpay-apiv3/wechatpay-go/core"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments"
	"github.com/wechatpay-apiv3/wechatpay-go/services/payments/jsapi"
	"github.com/wechatpay-apiv3/wechatpay-go/services/refunddomestic"
)

// 本文件是微信支付 APIv3 的语义网关：finance 包内所有 SDK 请求构造、响应
// 解引用与原文提取都收敛在这里，服务层（下单/查单/回调/退款）只处理语义类型，
// 不再直接出现 SDK 类型。SDK 升级或支付通道扩展时，改动面限定在本文件与
// wechat_client.go（客户端工厂）。

// wechatPaymentSnapshot 是微信支付交易的语义快照（查单与支付通知共用）：
// 只保留结算入账与校验需要的字段。RawDigest 是 SDK 响应结构的 JSON 原文，
// 用作结算 Digest（与此前直接 Marshal SDK 结构的口径一致）。
type wechatPaymentSnapshot struct {
	OutTradeNo    string
	TransactionID string
	MchID         string
	AppID         string
	TradeState    string
	PayerOpenID   string
	TotalAmount   int64
	SuccessTime   string
	NotifyID      string
	RawDigest     string
}

// snapshotFromTransaction 把 SDK 交易结构转换为语义快照。
func snapshotFromTransaction(transaction *payments.Transaction) (*wechatPaymentSnapshot, error) {
	digest, err := json.Marshal(transaction)
	if err != nil {
		return nil, preserveCode(err, "编码微信交易报文")
	}
	snapshot := &wechatPaymentSnapshot{
		OutTradeNo:    derefString(transaction.OutTradeNo),
		TransactionID: derefString(transaction.TransactionId),
		MchID:         derefString(transaction.Mchid),
		AppID:         derefString(transaction.Appid),
		TradeState:    derefString(transaction.TradeState),
		SuccessTime:   derefString(transaction.SuccessTime),
		RawDigest:     string(digest),
	}
	if transaction.Amount != nil && transaction.Amount.Total != nil {
		snapshot.TotalAmount = *transaction.Amount.Total
	}
	if transaction.Payer != nil {
		snapshot.PayerOpenID = derefString(transaction.Payer.Openid)
	}
	return snapshot, nil
}

// wechatPrepayJSAPI 调微信 JSAPI 预下单，返回调起支付参数与 prepay_id。
func (s *Service) wechatPrepayJSAPI(ctx context.Context, tenantID, openID string, prepared model.PreparedWechatPayment) (model.WechatJsapiPaymentResult, string, error) {
	client, record, err := s.wechatClient(ctx, tenantID)
	if err != nil {
		return model.WechatJsapiPaymentResult{}, "", err
	}
	notifyURL := record.NotifyBaseURL + s.apiBasePath + "/pay/wechat/notify/" + tenantID
	expire := s.now().Add(30 * time.Minute)
	svc := jsapi.JsapiApiService{Client: client}
	resp, _, err := svc.PrepayWithRequestPayment(ctx, jsapi.PrepayRequest{
		Appid:       core.String(record.WxAppID),
		Mchid:       core.String(record.WxMchID),
		Description: core.String("Nova POS 订单支付"),
		OutTradeNo:  core.String(prepared.OutTradeNo),
		TimeExpire:  &expire,
		NotifyUrl:   core.String(notifyURL),
		Amount:      &jsapi.Amount{Total: core.Int64(prepared.Amount), Currency: core.String("CNY")},
		Payer:       &jsapi.Payer{Openid: core.String(openID)},
	})
	if err != nil {
		return model.WechatJsapiPaymentResult{}, "", preserveCode(err, "微信预下单失败")
	}
	return model.WechatJsapiPaymentResult{
		AppID:     derefString(resp.Appid),
		TimeStamp: derefString(resp.TimeStamp),
		NonceStr:  derefString(resp.NonceStr),
		Package:   derefString(resp.Package),
		SignType:  derefString(resp.SignType),
		PaySign:   derefString(resp.PaySign),
	}, derefString(resp.PrepayId), nil
}

// wechatQueryOrder 按商户订单号向微信查单，返回语义快照。
func (s *Service) wechatQueryOrder(ctx context.Context, tenantID, outTradeNo string) (*wechatPaymentSnapshot, error) {
	client, record, err := s.wechatClient(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	svc := jsapi.JsapiApiService{Client: client}
	transaction, _, err := svc.QueryOrderByOutTradeNo(ctx, jsapi.QueryOrderByOutTradeNoRequest{
		OutTradeNo: core.String(outTradeNo),
		Mchid:      core.String(record.WxMchID),
	})
	if err != nil {
		return nil, preserveCode(err, "微信查单失败")
	}
	return snapshotFromTransaction(transaction)
}

// wechatCloseOrder 调微信关单（关闭未支付订单）。
func (s *Service) wechatCloseOrder(ctx context.Context, tenantID, outTradeNo string) error {
	client, record, err := s.wechatClient(ctx, tenantID)
	if err != nil {
		return err
	}
	svc := jsapi.JsapiApiService{Client: client}
	if _, err := svc.CloseOrder(ctx, jsapi.CloseOrderRequest{
		OutTradeNo: core.String(outTradeNo),
		Mchid:      core.String(record.WxMchID),
	}); err != nil {
		return preserveCode(err, "微信关单失败")
	}
	return nil
}

// wechatParsePaymentNotify 验签并解密支付结果通知，返回语义快照（含通知 ID）。
func (s *Service) wechatParsePaymentNotify(ctx context.Context, record model.PayConfigRecord, apiV3Key string, request *http.Request) (*wechatPaymentSnapshot, error) {
	handler, err := s.wechatNotifyHandler(ctx, record, apiV3Key)
	if err != nil {
		return nil, err
	}
	transaction := &payments.Transaction{}
	notifyReq, err := handler.ParseNotifyRequest(ctx, request, transaction)
	if err != nil {
		return nil, preserveCode(err, "微信支付通知验签或解密失败")
	}
	snapshot, err := snapshotFromTransaction(transaction)
	if err != nil {
		return nil, err
	}
	if notifyReq != nil {
		snapshot.NotifyID = notifyReq.ID
	}
	return snapshot, nil
}

// parseWechatNotify 验签并解密微信通知到调用方提供的目标结构（退款通知用：
// 其资源结构与 SDK 应答结构不同，由调用方按微信文档自定义）。
func (s *Service) parseWechatNotify(ctx context.Context, record model.PayConfigRecord, apiV3Key string, request *http.Request, target any) error {
	handler, err := s.wechatNotifyHandler(ctx, record, apiV3Key)
	if err != nil {
		return err
	}
	if _, err := handler.ParseNotifyRequest(ctx, request, target); err != nil {
		return preserveCode(err, "微信通知验签或解密失败")
	}
	return nil
}

// wechatCreateRefund 调微信退款申请接口，返回微信退款单号与本地渠道状态。
func (s *Service) wechatCreateRefund(ctx context.Context, tenantID string, prepared model.WechatRefundPrepared) (string, string, error) {
	client, record, err := s.wechatClient(ctx, tenantID)
	if err != nil {
		return "", "", err
	}
	notifyURL := record.NotifyBaseURL + s.apiBasePath + "/pay/wechat/refund-notify/" + tenantID
	svc := refunddomestic.RefundsApiService{Client: client}
	request := refunddomestic.CreateRequest{
		OutRefundNo: core.String(prepared.OutRefundNo),
		Reason:      core.String(truncateText(prepared.Refund.Reason, 80)),
		NotifyUrl:   core.String(notifyURL),
		Amount: &refunddomestic.AmountReq{
			Refund:   core.Int64(prepared.RefundAmount),
			Total:    core.Int64(prepared.TotalAmount),
			Currency: core.String("CNY"),
		},
	}
	if prepared.ExternalTransactionID != "" {
		request.TransactionId = core.String(prepared.ExternalTransactionID)
	} else {
		request.OutTradeNo = core.String(prepared.OutTradeNo)
	}
	resp, _, err := svc.Create(ctx, request)
	if err != nil {
		return "", "", preserveCode(err, "微信退款申请失败")
	}
	return derefString(resp.RefundId), mapWechatRefundStatus(derefRefundStatus(resp.Status)), nil
}

// wechatQueryRefund 按商户退款单号向微信查退款，返回微信退款单号与本地渠道状态。
func (s *Service) wechatQueryRefund(ctx context.Context, tenantID, outRefundNo string) (string, string, error) {
	client, _, err := s.wechatClient(ctx, tenantID)
	if err != nil {
		return "", "", err
	}
	svc := refunddomestic.RefundsApiService{Client: client}
	resp, _, err := svc.QueryByOutRefundNo(ctx, refunddomestic.QueryByOutRefundNoRequest{OutRefundNo: core.String(outRefundNo)})
	if err != nil {
		return "", "", preserveCode(err, "微信退款查单失败")
	}
	return derefString(resp.RefundId), mapWechatRefundStatus(derefRefundStatus(resp.Status)), nil
}

// derefRefundStatus 解引用 SDK 的退款状态枚举（*refunddomestic.Status，非 *string）。
func derefRefundStatus(status *refunddomestic.Status) string {
	if status == nil {
		return ""
	}
	return string(*status)
}
