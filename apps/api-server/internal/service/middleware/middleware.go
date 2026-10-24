// Package middleware contains cross-cutting HTTP concerns.
package middleware

import (
	"net/http"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/guid"
)

const requestIDHeader = "X-Request-ID"

// Response is the stable JSON envelope returned by cloud APIs.
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	RequestID string      `json:"requestId"`
}

// RequestContext ensures every request has a traceable identifier.
func RequestContext(r *ghttp.Request) {
	requestID := r.Header.Get(requestIDHeader)
	if requestID == "" || len(requestID) > 64 {
		requestID = guid.S()
	}
	r.Header.Set(requestIDHeader, requestID)
	r.Response.Header().Set(requestIDHeader, requestID)
	r.Middleware.Next()
}

// HandlerResponse maps framework and business errors to a stable JSON envelope.
// Detailed internal errors are logged server-side and are never exposed to clients.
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
		message = code.Message()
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
