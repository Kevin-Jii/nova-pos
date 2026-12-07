package consts

import "github.com/gogf/gf/v2/errors/gcode"

// 稳定的业务码属于公共 API 契约。不得将已停用的业务码复用于其他含义。
var (
	CodeInvalidRequest     = gcode.New(10001, "请求参数不正确", nil)
	CodeUnauthenticated    = gcode.New(10002, "请先登录", nil)
	CodeForbidden          = gcode.New(10003, "无权执行此操作", nil)
	CodeNotFound           = gcode.New(10004, "资源不存在", nil)
	CodeConflict           = gcode.New(10005, "资源状态冲突", nil)
	CodeDeadline           = gcode.New(10006, "请求超时", nil)
	CodeInvalidCredentials = gcode.New(10007, "用户名或密码错误", nil)
	CodeSessionExpired     = gcode.New(10008, "登录已过期，请重新登录", nil)
	CodeTooManyRequests    = gcode.New(10009, "请求过于频繁，请稍后再试", nil)
	CodeInternal           = gcode.New(10500, "系统暂时不可用", nil)
)
