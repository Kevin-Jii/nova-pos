package consts

import "github.com/gogf/gf/v2/errors/gcode"

// Stable business codes are part of the public API contract. Do not reuse a
// retired code for another meaning.
var (
	CodeInvalidRequest  = gcode.New(10001, "请求参数不正确", nil)
	CodeUnauthenticated = gcode.New(10002, "请先登录", nil)
	CodeForbidden       = gcode.New(10003, "无权执行此操作", nil)
	CodeNotFound        = gcode.New(10004, "资源不存在", nil)
	CodeConflict        = gcode.New(10005, "资源状态冲突", nil)
	CodeInternal        = gcode.New(10500, "系统暂时不可用", nil)
)
