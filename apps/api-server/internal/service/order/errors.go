package order

import (
	"api-server/internal/apperr"

	"github.com/gogf/gf/v2/errors/gcode"
)

// 订单模块返回给前端的错误说明。业务代码只通过 fail 抛出，不再散落文案。
func fail(code gcode.Code, text ...string) error {
	message := ""
	if len(text) > 0 {
		message = text[0]
	}
	return apperr.New("order", "订单", code, message)
}
