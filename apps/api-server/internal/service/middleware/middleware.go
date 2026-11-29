// Package middleware 包含横切的 HTTP 处理逻辑。
package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"api-server/internal/apperr"
	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

// RequestDeadline 是单次 HTTP 请求的业务上限。桌面客户端的超时更长，这样服务端先失败，客户端还能看到可重试的错误码。
const RequestDeadline = 15 * time.Second

const requestIDHeader = "X-Request-ID"

// Response 是云端 API 返回的稳定 JSON 包装结构。失败时附带模块、原因和分析，成功时这三个字段为空。
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Analysis  string      `json:"analysis,omitempty"`
	Module    string      `json:"module,omitempty"`
	Reason    string      `json:"reason,omitempty"`
	Data      interface{} `json:"data"`
	RequestID string      `json:"requestId"`
}

// RequestContext 确保每个请求都有可追踪的标识符。
func RequestContext(r *ghttp.Request) {
	requestID := r.Header.Get(requestIDHeader)
	if requestID == "" || len(requestID) > 64 {
		requestID = guid.S()
	}
	r.Header.Set(requestIDHeader, requestID)
	r.Response.Header().Set(requestIDHeader, requestID)
	r.Middleware.Next()
}

// Deadline 给本次请求套上超时。数据库调用使用同一个 context，超时后由 HandlerResponse 返回 10006。
func Deadline(limit time.Duration) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), limit)
		defer cancel()
		r.SetCtx(ctx)
		r.Middleware.Next()
		if r.GetError() == nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
			r.SetError(fail(consts.CodeDeadline))
		}
	}
}

// HandlerResponse 将框架错误和业务错误映射为稳定的 JSON 包装结构。详细内部错误仅记录在服务端，
// 绝不暴露给客户端。
func HandlerResponse(r *ghttp.Request) {
	r.Middleware.Next()
	// 框架的 Middleware.Next 会先接住 panic，把原文写进响应缓冲。这里清掉原文，改回 10500。
	if panicError := r.GetError(); panicError != nil && gerror.Code(panicError).Code() == gcode.CodeInternalPanic.Code() {
		g.Log().Errorf(r.Context(), "请求 %s 发生 panic：%+v", r.Header.Get(requestIDHeader), panicError)
		r.Response.ClearBuffer()
		r.SetError(fail(consts.CodeInternal))
	}
	if r.Response.BufferLength() > 0 {
		return
	}

	var (
		err                = r.GetError()
		data               = r.GetHandlerResponse()
		code    gcode.Code = gcode.CodeOK
		message            = "成功"
		status             = http.StatusOK
	)
	if err == nil && (r.Router == nil || r.Response.Status == http.StatusNotFound) {
		err = fail(consts.CodeNotFound)
		r.SetError(err)
	}
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			code = consts.CodeDeadline
		} else {
			code = gerror.Code(err)
			if code == gcode.CodeValidationFailed || code == gcode.CodeInvalidParameter {
				code = consts.CodeInvalidRequest
			} else if code == gcode.CodeNil {
				code = consts.CodeInternal
			}
		}
		failure := explain(err, code)
		message = failure.Message
		status = httpStatus(failure.Code)
		if failure.Code == consts.CodeInternal.Code() {
			g.Log().Error(r.Context(), err)
		}
		data = nil
		r.Response.Status = status
		r.Response.WriteJson(Response{
			Code:      failure.Code,
			Message:   message,
			Analysis:  failure.Analysis,
			Module:    failure.Module,
			Reason:    failure.Reason,
			Data:      data,
			RequestID: r.Header.Get(requestIDHeader),
		})
		return
	}

	r.Response.Status = status
	r.Response.WriteJson(Response{
		Code:      code.Code(),
		Message:   message,
		Data:      data,
		RequestID: r.Header.Get(requestIDHeader),
	})
}

// explain 把错误转成 Failure；已有业务说明则直接返回，否则按接口模块生成。
func explain(err error, code gcode.Code) apperr.Failure {
	if failure, ok := apperr.From(err); ok {
		return failure
	}
	return apperr.Describe("common", "接口", code, clientVisibleMessage(err, code))
}

// httpStatus 将业务错误码映射为对应的 HTTP 状态码，未知码视为 500。
func httpStatus(code int) int {
	switch code {
	case consts.CodeInvalidRequest.Code():
		return http.StatusBadRequest
	case consts.CodeUnauthenticated.Code():
		return http.StatusUnauthorized
	case consts.CodeForbidden.Code():
		return http.StatusForbidden
	case consts.CodeNotFound.Code():
		return http.StatusNotFound
	case consts.CodeConflict.Code():
		return http.StatusConflict
	case consts.CodeDeadline.Code():
		return http.StatusGatewayTimeout
	default:
		if code == gcode.CodeOK.Code() {
			return http.StatusOK
		}
		return http.StatusInternalServerError
	}
}

// clientVisibleMessage 优先返回 NewCode 时附带的业务说明（例如「目标租户未启用」），
// 包装后的内部错误仍只暴露错误码默认文案，避免把仓储细节返回给客户端。
func clientVisibleMessage(err error, code gcode.Code) string {
	fallback := code.Message()
	if err == nil || gerror.Code(err) != code || gerror.Unwrap(err) != nil {
		return fallback
	}
	text := strings.TrimSpace(err.Error())
	if text == "" {
		return fallback
	}
	return text
}
