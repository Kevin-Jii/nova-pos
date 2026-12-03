// Package apperr 把返回给前端的错误收成稳定的错误码、模块、原因和分析。
// 数字错误码仍使用 consts 里的公共契约，各模块只补充自己的说明。
package apperr

import (
	"strings"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

// Failure 是前端收到的错误说明。Message 是短提示，Analysis 说明这个模块为什么拒绝。
type Failure struct {
	Code     int    `json:"code"`
	Module   string `json:"module"`
	Reason   string `json:"reason"`
	Message  string `json:"message"`
	Analysis string `json:"analysis"`
}

// businessError 保持原始错误码对象不变，这样既有的码比较仍然成立，同时带上模块分析。
type businessError struct {
	error
	failure Failure
}

// Code 返回该业务错误携带的 GoFrame 错误码。
func (e businessError) Code() gcode.Code {
	return gerror.Code(e.error)
}

// New 生成带模块分析的业务错误。text 为空时使用错误码的默认文案。
func New(module, label string, code gcode.Code, text string) error {
	failure := Describe(module, label, code, text)
	return businessError{error: gerror.NewCode(code, failure.Message), failure: failure}
}

// Describe 根据模块和错误码生成前端可见的说明。具体文案与错误码默认文案相同时，分析不再重复一遍。
func Describe(module, label string, code gcode.Code, text string) Failure {
	message := strings.TrimSpace(text)
	if message == "" {
		message = code.Message()
	}
	if module == "" {
		module = "common"
	}
	if label == "" {
		label = "接口"
	}
	return Failure{
		Code:     code.Code(),
		Module:   module,
		Reason:   reason(module, code),
		Message:  message,
		Analysis: analysis(label, code, message),
	}
}

// From 读取错误上携带的模块说明。包装后的内部错误如果换了错误码，不把内层说明返回给前端。
func From(err error) (Failure, bool) {
	failure, ok := find(err)
	if !ok || gerror.Code(err).Code() != failure.Code {
		return Failure{}, false
	}
	return failure, true
}

// find 沿错误链查找 businessError，找到则返回其 Failure。
func find(err error) (Failure, bool) {
	for err != nil {
		if business, ok := err.(businessError); ok {
			return business.failure, true
		}
		err = gerror.Unwrap(err)
	}
	return Failure{}, false
}

// reason 将模块名与错误码组合成 module.name 形式的机器可读原因。
func reason(module string, code gcode.Code) string {
	name := "internal"
	switch code.Code() {
	case consts.CodeInvalidRequest.Code():
		name = "invalid_request"
	case consts.CodeUnauthenticated.Code():
		name = "unauthenticated"
	case consts.CodeInvalidCredentials.Code():
		name = "invalid_credentials"
	case consts.CodeSessionExpired.Code():
		name = "session_expired"
	case consts.CodeForbidden.Code():
		name = "forbidden"
	case consts.CodeNotFound.Code():
		name = "not_found"
	case consts.CodeConflict.Code():
		name = "conflict"
	case consts.CodeDeadline.Code():
		name = "deadline"
	}
	return module + "." + name
}

// analysis 根据错误码和文案生成给前端看的模块分析说明；若文案已是默认提示则不再重复拼接。
func analysis(label string, code gcode.Code, message string) string {
	switch code.Code() {
	case consts.CodeInvalidRequest.Code():
		if message == consts.CodeInvalidRequest.Message() {
			return label + "没有接受这次请求，请检查填写内容。"
		}
		return label + "没有接受这次请求：" + message
	case consts.CodeUnauthenticated.Code():
		return "需要先登录后再操作" + label + "。"
	case consts.CodeInvalidCredentials.Code():
		return "用户名或密码不正确。"
	case consts.CodeSessionExpired.Code():
		return "登录已过期或已失效，请重新登录后再操作" + label + "。"
	case consts.CodeForbidden.Code():
		if message == consts.CodeForbidden.Message() {
			return "当前账号无权操作" + label + "。"
		}
		return "当前账号无权操作" + label + "：" + message
	case consts.CodeNotFound.Code():
		if message == consts.CodeNotFound.Message() {
			return label + "中没有找到对应数据。"
		}
		return label + "中没有找到对应数据：" + message
	case consts.CodeConflict.Code():
		if message == consts.CodeConflict.Message() {
			return label + "当前状态不允许继续。"
		}
		return label + "当前状态不允许继续：" + message
	case consts.CodeDeadline.Code():
		return label + "处理超时。请用同一次操作重试，不要重新发起一笔新的收款。"
	default:
		return label + "暂时不能完成这次操作，请稍后重试。"
	}
}
