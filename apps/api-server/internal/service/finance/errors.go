package finance

import (
	"api-server/internal/apperr"

	"github.com/gogf/gf/v2/errors/gcode"
)

// fail 构造资金模块的业务错误，可选自定义文案。
func fail(code gcode.Code, text ...string) error {
	message := ""
	if len(text) > 0 {
		message = text[0]
	}
	return apperr.New("finance", "收银", code, message)
}
