package middleware

import (
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// accessRecord 是一条请求访问日志，用于按 Request ID 串联排查。
type accessRecord struct {
	RequestID string
	Method    string
	Path      string
	Status    int
	Code      int
	Duration  time.Duration
}

// AccessLog 在内层中间件（含统一响应）完成后再写一条结构化访问日志。
// 必须挂在 RequestContext 之内、HandlerResponse 之外，才能同时拿到 Request ID 与最终状态码。
// 日志中的查询参数会脱敏，不记录密码、令牌、Authorization 或支付相关字段。
func AccessLog(r *ghttp.Request) {
	started := time.Now()
	r.Middleware.Next()

	record := accessRecord{
		RequestID: r.Header.Get(requestIDHeader),
		Method:    r.Method,
		Path:      requestPath(r),
		Status:    r.Response.Status,
		Duration:  time.Since(started),
	}
	if err := r.GetError(); err != nil {
		record.Code = explain(err, normalizeCode(err)).Code
	}

	g.Log().Infof(
		r.Context(),
		"http access requestId=%s method=%s path=%s status=%d code=%d duration=%s",
		record.RequestID,
		record.Method,
		record.Path,
		record.Status,
		record.Code,
		record.Duration,
	)
}

// requestPath 返回路径及已脱敏的查询串，供访问日志使用。
func requestPath(r *ghttp.Request) string {
	path := r.URL.Path
	if path == "" {
		path = "/"
	}
	if raw := strings.TrimSpace(r.URL.RawQuery); raw != "" {
		return path + "?" + redactQuery(raw)
	}
	return path
}

// redactQuery 将查询串中的敏感字段值替换为 ***，保留其余参数。
func redactQuery(raw string) string {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return "***"
	}
	for key := range values {
		if sensitiveKey(key) {
			for i := range values[key] {
				values[key][i] = "***"
			}
		}
	}
	return values.Encode()
}

// sensitiveKey 判断查询参数或请求头名称是否属于密码、令牌、授权或支付类敏感字段。
func sensitiveKey(key string) bool {
	name := strings.ToLower(strings.TrimSpace(key))
	name = strings.ReplaceAll(name, "-", "_")
	switch name {
	case "password", "passwd", "pwd", "secret", "token", "access_token", "refresh_token", "id_token",
		"authorization", "auth", "api_key", "apikey", "card", "card_number", "cardnumber", "cvv", "cvc",
		"pan", "payment", "payment_token", "paymenttoken", "payment_id":
		return true
	}
	for _, part := range []string{"password", "passwd", "token", "secret", "authorization", "card_number", "cardnumber", "cvv", "cvc", "payment"} {
		if strings.Contains(name, part) {
			return true
		}
	}
	return false
}
