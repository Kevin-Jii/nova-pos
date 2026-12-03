package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

// validRequestID 校验客户端传入的请求 ID：非空、不超过 64 字节，且只允许字母、数字、`.`、`_`、`-`。
func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > maxRequestIDLength {
		return false
	}
	for _, c := range id {
		if !((c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

// RequestContext 为每个请求确定追踪标识，并写入请求头与响应头。
// 仅接受格式合法的客户端 ID；格式校验只能过滤异常字符，不能防止伪造。
// 生产环境更推荐由可信网关生成，或始终由服务端生成。当前策略仍是：合法则沿用，否则调用 guid.S() 生成。
func RequestContext(r *ghttp.Request) {
	requestID := strings.TrimSpace(r.Header.Get(requestIDHeader))
	if !validRequestID(requestID) {
		requestID = guid.S()
	}
	r.Header.Set(requestIDHeader, requestID)
	r.Response.Header().Set(requestIDHeader, requestID)
	r.Middleware.Next()
}
