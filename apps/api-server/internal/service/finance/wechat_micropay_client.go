package finance

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// wechatMicropayChannel 是付款码支付在支付三表中的通道标识：与 JSAPI
// （wechat_jsapi）分开记账，退款按交易通道原路退回。
const wechatMicropayChannel = "wechat_micropay"

const (
	wechatV2MicropayURL   = "https://api.mch.weixin.qq.com/pay/micropay"
	wechatV2OrderQueryURL = "https://api.mch.weixin.qq.com/pay/orderquery"
)

// wechatV2Client 是微信支付 v2 接口的极简客户端，只覆盖付款码支付与查单。
// 付款码支付没有 APIv3 接口：请求为 XML、签名用 APIv2 密钥做 HMAC-SHA256，
// 与 APIv3 的证书签名是两套体系，因此独立成一个小客户端，不复用 SDK。
type wechatV2Client struct {
	appID    string
	mchID    string
	subMchID string
	apiKey   string
	http     *http.Client
}

// newWechatV2Client 按租户支付配置构建 v2 客户端（无状态，不缓存）。
func newWechatV2Client(record model.PayConfigRecord, apiV2Key string) *wechatV2Client {
	return &wechatV2Client{
		appID:    record.WxAppID,
		mchID:    record.WxMchID,
		subMchID: record.WxSubMchID,
		apiKey:   apiV2Key,
		http:     &http.Client{Timeout: 20 * time.Second},
	}
}

// micropay 提交付款码收款：同步返回受理结果——result_code=SUCCESS 即已扣款，
// err_code=USERPAYING 表示顾客还需在手机上输入密码确认，靠查单感知最终结果。
func (c *wechatV2Client) micropay(ctx context.Context, outTradeNo string, amount int64, authCode string) (map[string]string, error) {
	params := c.baseParams()
	params["body"] = "Nova POS 收款"
	params["out_trade_no"] = outTradeNo
	params["total_fee"] = int64String(amount)
	// 终端 IP 为必填风控字段：收款请求由云端服务端发起，填服务端回环地址。
	params["spbill_create_ip"] = "127.0.0.1"
	params["auth_code"] = authCode
	return c.post(ctx, wechatV2MicropayURL, params)
}

// orderQuery 按商户订单号查单，返回 trade_state 等状态字段。
func (c *wechatV2Client) orderQuery(ctx context.Context, outTradeNo string) (map[string]string, error) {
	params := c.baseParams()
	params["out_trade_no"] = outTradeNo
	return c.post(ctx, wechatV2OrderQueryURL, params)
}

// baseParams 组装两个接口共用的商户参数；服务商模式附带特约商户号。
func (c *wechatV2Client) baseParams() map[string]string {
	params := map[string]string{
		"appid":     c.appID,
		"mch_id":    c.mchID,
		"nonce_str": randomNonce(),
	}
	if c.subMchID != "" {
		params["sub_mch_id"] = c.subMchID
	}
	return params
}

// post 签名并发送 XML 请求，解析响应并验签；return_code 非 SUCCESS 视为
// 通信/协议错误（业务失败在 result_code/err_code 中，由调用方判断）。
func (c *wechatV2Client) post(ctx context.Context, url string, params map[string]string) (map[string]string, error) {
	params["sign_type"] = "HMAC-SHA256"
	params["sign"] = c.sign(params)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(buildWechatV2XML(params)))
	if err != nil {
		return nil, gerror.WrapCode(consts.CodeInternal, err, "构建微信支付请求")
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, preserveCode(err, "调用微信支付接口失败")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, preserveCode(err, "读取微信支付响应失败")
	}
	result, err := parseWechatV2XML(raw)
	if err != nil {
		return nil, err
	}
	if result["return_code"] != "SUCCESS" {
		message := result["return_msg"]
		if message == "" {
			message = "微信支付接口返回失败"
		}
		return nil, fail(consts.CodeConflict, message)
	}
	if sign := result["sign"]; sign != "" && !hmac.Equal([]byte(sign), []byte(c.sign(result))) {
		return nil, fail(consts.CodeConflict, "微信支付响应验签失败")
	}
	return result, nil
}

// sign 计算 v2 签名：参数按 key 字典序拼接（排除 sign 与空值），
// 末尾接 &key=APIv2密钥，HMAC-SHA256 后大写十六进制。
func (c *wechatV2Client) sign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key, value := range params {
		if key == "sign" || value == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, key := range keys {
		builder.WriteString(key)
		builder.WriteByte('=')
		builder.WriteString(params[key])
		builder.WriteByte('&')
	}
	builder.WriteString("key=")
	builder.WriteString(c.apiKey)
	mac := hmac.New(sha256.New, []byte(c.apiKey))
	mac.Write([]byte(builder.String()))
	return strings.ToUpper(hex.EncodeToString(mac.Sum(nil)))
}

// buildWechatV2XML 把参数序列化为微信 v2 的 XML 报文（值统一走 CDATA）。
func buildWechatV2XML(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	builder.WriteString("<xml>")
	for _, key := range keys {
		builder.WriteString("<")
		builder.WriteString(key)
		builder.WriteString("><![CDATA[")
		builder.WriteString(params[key])
		builder.WriteString("]]></")
		builder.WriteString(key)
		builder.WriteString(">")
	}
	builder.WriteString("</xml>")
	return builder.String()
}

// parseWechatV2XML 把微信 v2 的 XML 响应解析为扁平字段表（只取一层子元素）。
func parseWechatV2XML(raw []byte) (map[string]string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(raw))
	result := make(map[string]string)
	var current string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, gerror.WrapCode(consts.CodeInternal, err, "解析微信支付响应")
		}
		switch node := token.(type) {
		case xml.StartElement:
			if node.Name.Local != "xml" {
				current = node.Name.Local
			}
		case xml.CharData:
			if current != "" {
				result[current] += string(node)
			}
		case xml.EndElement:
			if node.Name.Local == current {
				current = ""
			}
		}
	}
	if len(result) == 0 {
		return nil, fail(consts.CodeConflict, "微信支付响应为空")
	}
	return result, nil
}

// randomNonce 生成 32 位十六进制随机串（nonce_str）。
func randomNonce() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return int64String(time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}

// int64String 把金额（分）格式化为十进制字符串。
func int64String(value int64) string {
	return strconv.FormatInt(value, 10)
}
