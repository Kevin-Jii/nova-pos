package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"api-server/internal/apperr"
	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Response 是云端 API 返回的稳定 JSON 包装结构。
// 成功与失败使用同一套字段；失败时附带模块、原因和分析，成功时这三个字段为空并由 omitempty 省略，这是既有对外契约。
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Analysis  string      `json:"analysis,omitempty"`
	Module    string      `json:"module,omitempty"`
	Reason    string      `json:"reason,omitempty"`
	Data      interface{} `json:"data"`
	RequestID string      `json:"requestId"`
}

// HandlerResponse 统一捕获错误与 Panic，并包装 JSON 信封。
// 已有原始响应体且没有错误时保持透传，供文件下载、流式接口使用，不强行包成 JSON。
// 一旦发生错误，会先清空响应缓冲，避免部分写入泄露或覆盖错误信封。
// Panic 只在这里处理，不再单独拆分 Recovery，以免重复处理。
func HandlerResponse(r *ghttp.Request) {
	r.Middleware.Next()

	err := r.GetError()

	// 1. 处理 Panic：框架的 Middleware.Next 会先接住 panic，并把原文写进响应缓冲。
	if err != nil && gerror.Code(err).Code() == gcode.CodeInternalPanic.Code() {
		g.Log().Errorf(r.Context(), "请求 %s 发生 Panic：%+v", r.Header.Get(requestIDHeader), err)
		r.Response.ClearBuffer()
		err = fail(consts.CodeInternal)
		r.SetError(err)
	}

	// 2. 没有错误且已经有原始响应，则允许透传（文件下载、SSE 等）。
	if err == nil && r.Response.BufferLength() > 0 {
		return
	}

	// 有错误时必须先清掉之前的响应缓冲，避免错误信封被业务数据覆盖。
	if err != nil {
		r.Response.ClearBuffer()
	}

	data := r.GetHandlerResponse()

	// 3. 处理路由不存在。
	if err == nil && (r.Router == nil || r.Response.Status == http.StatusNotFound) {
		err = fail(consts.CodeNotFound)
		r.SetError(err)
	}

	// 4. 统一处理错误响应。
	if err != nil {
		writeFailureResponse(r, err)
		return
	}

	// 5. 统一处理成功响应。
	r.Response.Status = http.StatusOK
	r.Response.WriteJson(Response{
		Code:      gcode.CodeOK.Code(),
		Message:   "成功",
		Data:      data,
		RequestID: r.Header.Get(requestIDHeader),
	})
}

// normalizeCode 将框架错误和超时统一为稳定业务码，供响应包装与访问日志共用。
func normalizeCode(err error) gcode.Code {
	if errors.Is(err, context.DeadlineExceeded) {
		return consts.CodeDeadline
	}
	code := gerror.Code(err)
	switch code.Code() {
	case gcode.CodeValidationFailed.Code(), gcode.CodeInvalidParameter.Code():
		return consts.CodeInvalidRequest
	case gcode.CodeNil.Code():
		return consts.CodeInternal
	}
	return code
}

// writeFailureResponse 将错误归一化后写入与成功响应相同结构的 JSON 信封，Data 为 null。
func writeFailureResponse(r *ghttp.Request, err error) {
	failure := explain(err, normalizeCode(err))
	status := httpStatus(failure.Code)

	if failure.Code == consts.CodeInternal.Code() {
		g.Log().Errorf(r.Context(), "请求 %s 发生内部错误：%+v", r.Header.Get(requestIDHeader), err)
	}

	r.Response.Status = status
	r.Response.WriteJson(Response{
		Code:      failure.Code,
		Message:   failure.Message,
		Analysis:  failure.Analysis,
		Module:    failure.Module,
		Reason:    failure.Reason,
		Data:      nil,
		RequestID: r.Header.Get(requestIDHeader),
	})
}

// explain 把错误转成 Failure。超时优先级最高，避免被包装的业务 Failure 覆盖；
// 已有业务说明则保留模块、原因和分析；否则按接口模块生成，文案受 clientVisibleMessage 约束。
func explain(err error, code gcode.Code) apperr.Failure {
	// 超时优先级最高，避免被包装的业务错误覆盖。
	if errors.Is(err, context.DeadlineExceeded) {
		return apperr.Describe("common", "接口", consts.CodeDeadline, consts.CodeDeadline.Message())
	}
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
	case consts.CodeUnauthenticated.Code(), consts.CodeInvalidCredentials.Code(), consts.CodeSessionExpired.Code():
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
	message := strings.TrimSpace(err.Error())
	if message == "" {
		return fallback
	}
	return message
}
