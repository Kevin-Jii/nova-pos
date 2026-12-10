package middleware

import (
	"context"
	"errors"
	"strings"
	"time"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/net/ghttp"
)

// Deadline 给本次请求套上 context 超时，并通过 SetCtx 向下传递到 Service 与 Repository。
//
// context.WithTimeout 只能通知支持 Context 的操作取消，不能强制终止正在运行的 Handler。
// 因此数据库查询等下游必须使用同一个 ctx；超时后若业务尚未返回错误，这里统一转为 10006。
func Deadline(limit time.Duration) ghttp.HandlerFunc {
	if limit <= 0 {
		limit = RequestDeadline
	}
	return func(r *ghttp.Request) {
		// 事件流是长连接，不套业务截止时间；断开由客户端连接本身感知。
		if strings.HasSuffix(r.URL.Path, "/events") {
			r.Middleware.Next()
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), limit)
		defer cancel()
		r.SetCtx(ctx)
		r.Middleware.Next()
		// 如果业务没有返回错误，但请求已经超时，则统一转换成请求超时错误。
		if r.GetError() == nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			r.SetError(fail(consts.CodeDeadline))
		}
	}
}
