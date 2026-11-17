// Package middleware 包含横切的 HTTP 处理逻辑。
package middleware

import (
	"net/http"
	"strings"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

const requestIDHeader = "X-Request-ID"

// Response 是云端 API 返回的稳定 JSON 包装结构。
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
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

// HandlerResponse 将框架错误和业务错误映射为稳定的 JSON 包装结构。详细内部错误仅记录在服务端，
// 绝不暴露给客户端。
func HandlerResponse(r *ghttp.Request) {
	r.Middleware.Next()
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
		err = gerror.NewCode(consts.CodeNotFound)
		r.SetError(err)
	}
	if err != nil {
		code = gerror.Code(err)
		if code == gcode.CodeValidationFailed || code == gcode.CodeInvalidParameter {
			code = consts.CodeInvalidRequest
		} else if code == gcode.CodeNil {
			code = consts.CodeInternal
		}
		message = clientVisibleMessage(err, code)
		status = httpStatus(code.Code())
		if code.Code() == consts.CodeInternal.Code() {
			g.Log().Error(r.Context(), err)
		}
		data = nil
	}

	r.Response.Status = status
	r.Response.WriteJson(Response{
		Code:      code.Code(),
		Message:   message,
		Data:      data,
		RequestID: r.Header.Get(requestIDHeader),
	})
}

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
