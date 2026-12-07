package validator

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gvalid"
	"github.com/oklog/ulid/v2"
)

// 本文件注册项目级自定义校验规则（包初始化时注册到 gvalid 全局规则表，
// 规范化路由的自动校验与本组件的手动校验都可直接在 v 标签中使用）。
//
// 重要语义：gvalid 把所有自定义规则视为「必填类」规则——值为空也会执行。
// 因此本包的规则函数统一约定：值为空时直接放行（返回 nil），字段必填与否
// 由 required 规则单独声明，避免可选字段被自定义规则误伤。
//
// 业务模块如需更多规则，用 RegisterRule 注册（规则名不要与 gvalid 内置规则
// 重名），并用 RegisterMessage 补中文消息模板；规则函数只做格式校验，
// 不得在其中查库或调用外部服务（那是 Service 层的业务校验）。

// RegisterRule 注册一条自定义校验规则到全局规则表（透传 gvalid.RegisterRule）。
func RegisterRule(name string, f gvalid.RuleFunc) {
	gvalid.RegisterRule(name, f)
}

// init 注册项目内置的自定义规则。
func init() {
	gvalid.RegisterRuleByMap(map[string]gvalid.RuleFunc{
		"ulid":              ruleULID,
		"cn-idcard":         ruleCNIDCard,
		"password-strength": rulePasswordStrength,
		"date-after-field":  ruleDateAfterField,
		"array-size":        ruleArraySize,
	})
}

// ruleParam 取规则参数（冒号后的部分），如 "password-strength:2" 返回 "2"。
func ruleParam(rule string) string {
	if index := strings.Index(rule, ":"); index >= 0 {
		return strings.TrimSpace(rule[index+1:])
	}
	return ""
}

// failWith 返回规则失败错误：优先使用调用方为该规则配置的消息
// （标签 # 消息或 Messages 覆盖，gvalid 已放入 in.Message），否则用默认文案。
func failWith(in gvalid.RuleFuncInput, defaultText string) error {
	if strings.TrimSpace(in.Message) != "" {
		return errors.New(in.Message)
	}
	return errors.New(defaultText)
}

// rawString 取待校验值的字符串形式。
func rawString(in gvalid.RuleFuncInput) string {
	if in.Value == nil {
		return ""
	}
	return strings.TrimSpace(gconv.String(in.Value.Val()))
}

// ruleULID 校验项目主键格式：26 位 ULID（时间序、Crockford Base32）。
// 用法：v:"ulid"，通常与 required 搭配。
func ruleULID(_ context.Context, in gvalid.RuleFuncInput) error {
	value := rawString(in)
	if value == "" {
		return nil
	}
	if _, err := ulid.ParseStrict(value); err != nil {
		return failWith(in, "ID 格式不正确")
	}
	return nil
}

// ruleCNIDCard 校验中国大陆 18 位身份证号（含 GB 11643 校验码）。
// 框架内置 resident-id 只做形态校验，本规则额外核对末位校验码。
// 用法：v:"cn-idcard"。
func ruleCNIDCard(_ context.Context, in gvalid.RuleFuncInput) error {
	value := rawString(in)
	if value == "" {
		return nil
	}
	if !validCNIDCard(value) {
		return failWith(in, "身份证号格式不正确")
	}
	return nil
}

// validCNIDCard 按 GB 11643 计算并核对 18 位身份证校验码。
func validCNIDCard(value string) bool {
	if len(value) != 18 {
		return false
	}
	weights := [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	const checkCodes = "10X98765432"
	sum := 0
	for i := 0; i < 17; i++ {
		digit := value[i]
		if digit < '0' || digit > '9' {
			return false
		}
		sum += int(digit-'0') * weights[i]
	}
	return checkCodes[sum%11] == value[17]
}

// rulePasswordStrength 按等级校验密码强度，等级由规则参数给出（项目可配）：
//   - 1：长度至少 6 位；
//   - 2：长度至少 8 位，且至少包含大写字母、小写字母、数字、符号中的两类；
//   - 3：长度至少 10 位，且至少包含上述四类中的三类。
//
// 用法：v:"password-strength:2"。无参数时按等级 2 执行。
func rulePasswordStrength(_ context.Context, in gvalid.RuleFuncInput) error {
	value := rawString(in)
	if value == "" {
		return nil
	}
	level := gconv.Int(ruleParam(in.Rule))
	if level <= 0 {
		level = 2
	}
	if !passwordStrengthOK(value, level) {
		return failWith(in, "密码强度不足")
	}
	return nil
}

// passwordStrengthOK 按等级判断密码是否达标（等级越高要求越严，未知等级按 2 处理）。
func passwordStrengthOK(value string, level int) bool {
	var hasLower, hasUpper, hasDigit, hasSymbol bool
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			hasLower = true
		case r >= 'A' && r <= 'Z':
			hasUpper = true
		case r >= '0' && r <= '9':
			hasDigit = true
		default:
			hasSymbol = true
		}
	}
	classes := 0
	for _, has := range []bool{hasLower, hasUpper, hasDigit, hasSymbol} {
		if has {
			classes++
		}
	}
	switch level {
	case 1:
		return len(value) >= 6
	case 3:
		return len(value) >= 10 && classes >= 3
	default:
		return len(value) >= 8 && classes >= 2
	}
}

// ruleDateAfterField 校验当前字段日期必须晚于同请求中的另一个日期字段
// （跨字段校验，如结束时间晚于开始时间）。参数为对比字段的键名。
// 对比字段缺失或为空时放行（由其自身规则负责），当前值无法解析为日期时失败。
// 用法：v:"date-after-field:startAt"。
func ruleDateAfterField(_ context.Context, in gvalid.RuleFuncInput) error {
	value := rawString(in)
	if value == "" {
		return nil
	}
	otherField := ruleParam(in.Rule)
	if otherField == "" || in.Data == nil {
		return nil
	}
	data := gconv.Map(in.Data.Val())
	otherRaw, ok := lookupField(data, otherField)
	if !ok || strings.TrimSpace(gconv.String(otherRaw)) == "" {
		return nil
	}
	current, err := parseDateTime(value)
	if err != nil {
		return failWith(in, "日期格式不正确")
	}
	other, err := parseDateTime(gconv.String(otherRaw))
	if err != nil {
		return nil // 对比字段自身的格式问题由其规则报错，这里不重复拦截
	}
	if !current.After(other) {
		return failWith(in, "必须晚于对比字段")
	}
	return nil
}

// lookupField 在数据 map 中按键名查找字段（先精确匹配，再不区分大小写匹配）。
func lookupField(data map[string]any, key string) (any, bool) {
	if value, ok := data[key]; ok {
		return value, true
	}
	for k, value := range data {
		if strings.EqualFold(k, key) {
			return value, true
		}
	}
	return nil, false
}

// dateLayouts 是跨字段日期规则支持的日期/时间格式。
var dateLayouts = []string{
	"2006-01-02 15:04:05",
	time.RFC3339,
	"2006-01-02",
}

// parseDateTime 按支持的格式解析日期时间字符串。
func parseDateTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	var lastErr error
	for _, layout := range dateLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		} else {
			lastErr = err
		}
	}
	return time.Time{}, lastErr
}

// ruleArraySize 校验切片/数组/map 的元素个数范围，参数为 "min,max"
// （max 可省略表示不设上限）。gvalid 内置的 length/size 系列规则按值的
// 字符串字数计算，不适用于元素计数，故由本组件补齐。
// nil 切片/map 视为未提供而放行；非 nil 的空集合按 0 个元素参与校验。
// 用法：v:"array-size:1,3"。
func ruleArraySize(_ context.Context, in gvalid.RuleFuncInput) error {
	if in.Value == nil {
		return nil
	}
	value := reflect.ValueOf(in.Value.Val())
	if !value.IsValid() {
		return nil
	}
	switch value.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		if value.Kind() != reflect.Array && value.IsNil() {
			return nil
		}
	default:
		return failWith(in, "必须为数组")
	}
	min, max := 0, -1
	parts := strings.Split(ruleParam(in.Rule), ",")
	if len(parts) > 0 {
		min, _ = strconv.Atoi(strings.TrimSpace(parts[0]))
	}
	if len(parts) > 1 && strings.TrimSpace(parts[1]) != "" {
		max, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
	}
	count := value.Len()
	if count < min || (max >= 0 && count > max) {
		return failWith(in, "数量不符合要求")
	}
	return nil
}
