// Package middleware 包含横切的 HTTP 处理逻辑，不承担业务判断。
//
// 生产环境全局中间件通过 Global 注册。GoFrame 的 Server.Use 按注册顺序执行，
// 先注册的位于最外层，因此形成：
//
//	RequestContext → AccessLog → Idempotency → HandlerResponse → Deadline → Controller
//
// Request ID 最先生成，访问日志在统一响应写入之后记录最终状态，Deadline 只包裹实际业务处理。
package middleware

import (
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
)

// RequestDeadline 是单次 HTTP 请求的业务上限。桌面客户端的超时更长，这样服务端先失败，客户端还能看到可重试的错误码。
const RequestDeadline = 15 * time.Second

const (
	requestIDHeader    = "X-Request-ID"
	maxRequestIDLength = 64
)

// Global 返回生产环境的全局中间件链。调用方应按原样传给 Server.Use，不要打乱顺序。
func Global() []ghttp.HandlerFunc {
	return []ghttp.HandlerFunc{
		RequestContext,
		AccessLog,
		Idempotency,
		HandlerResponse,
		Deadline(RequestDeadline),
	}
}
