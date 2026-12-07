// Package validator 是项目统一的参数校验组件，基于 GoFrame gvalid 构建。
//
// 分工约定（与项目现有架构一致）：
//   - API/DTO 层：用 v 标签声明基础参数规则，规范化路由自动完成绑定与校验；
//   - 本组件：为非规范路由、原始报文、服务间调用等需要手动校验的场景提供统一
//     入口 Check/CheckMap/CheckValue，并把校验失败收敛成项目统一错误
//     （业务码 consts.CodeInvalidRequest + 中文字段级消息），经既有响应中间件出参；
//   - Service 层：只做业务规则校验（存在性、状态、余额、库存等），不重复参数校验。
//
// 注意：规范化路由自动校验失败时，响应中间件按既有契约只返回通用文案
// （middleware 的测试明确禁止把校验器原文返回客户端），本组件不改变该行为。
// 确需把字段级中文消息返回前端的接口，应在控制器里对已绑定的 Req 调用一次
// Check 并返回其错误——同一请求不要既依赖自动校验又手动 Check，避免重复校验。
package validator

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/util/gvalid"
)

// FieldError 是单个字段的校验失败明细，可直接 JSON 序列化给前端使用。
type FieldError struct {
	Field   string `json:"field"`   // 字段键名（结构体别名/json 名）
	Name    string `json:"name"`    // 字段中文名
	Rule    string `json:"rule"`    // 失败的规则名
	Message string `json:"message"` // 中文错误消息
}

// Error 是统一校验错误：携带全部字段明细，同时实现 gcode 接口，
// 业务码固定为 consts.CodeInvalidRequest，可被既有响应中间件直接出参
// （message 为各字段中文消息以「；」拼接，不含校验器内部原文与堆栈）。
type Error struct {
	fields []FieldError
}

// Error 返回拼接后的中文错误消息。
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	messages := make([]string, 0, len(e.fields))
	for _, field := range e.fields {
		messages = append(messages, field.Message)
	}
	return strings.Join(messages, "；")
}

// Code 返回统一业务码（请求参数不正确）。
func (e *Error) Code() gcode.Code { return consts.CodeInvalidRequest }

// Fields 返回全部字段级校验明细（副本）。
func (e *Error) Fields() []FieldError {
	if e == nil {
		return nil
	}
	out := make([]FieldError, len(e.fields))
	copy(out, e.fields)
	return out
}

// Fields 从任意错误中提取校验明细；不是校验错误时返回 nil。
func Fields(err error) []FieldError {
	var verr *Error
	if errors.As(err, &verr) {
		return verr.Fields()
	}
	return nil
}

// options 是单次校验的可选项。
type options struct {
	rules     map[string]string // 动态规则（字段→规则串），优先于结构体标签
	fieldName map[string]string // 字段键名→中文名覆盖
	messages  map[string]string // 规则→消息模板覆盖
	bail      bool              // 首个字段失败即停止
}

// Option 是 Check/CheckMap/CheckValue 的可选项。
type Option func(*options)

// WithRules 附加动态规则（字段→规则串，如 "required|length:1,26"）。
// 用于 map 数据校验，或在结构体标签之外临时追加规则；与标签重复时以动态规则为准。
func WithRules(rules map[string]string) Option {
	return func(o *options) { o.rules = rules }
}

// WithFieldNames 覆盖字段中文名映射（键为字段别名/json 名）。
func WithFieldNames(names map[string]string) Option {
	return func(o *options) { o.fieldName = names }
}

// WithMessages 覆盖规则消息模板（规则名→模板），仅对本次调用生效。
func WithMessages(messages map[string]string) Option {
	return func(o *options) { o.messages = messages }
}

// WithBail 首个字段校验失败即停止，不再继续收集其余字段。
func WithBail() Option {
	return func(o *options) { o.bail = true }
}

// Check 校验结构体（按其 v 标签）或 map（需配合 WithRules 提供规则）。
// 校验通过返回 nil；失败返回 *Error（业务码 CodeInvalidRequest）。
func Check(ctx context.Context, data any, opts ...Option) error {
	o := collectOptions(opts)
	v := gvalid.New().Data(data)
	if len(o.rules) > 0 {
		v = v.Rules(o.rules)
	}
	if o.bail {
		v = v.Bail()
	}
	if verr := v.Run(ctx); verr != nil {
		return convert(verr, data, o)
	}
	return nil
}

// CheckMap 按动态规则校验 map 数据（动态规则场景的便捷入口）。
func CheckMap(ctx context.Context, data map[string]any, rules map[string]string, opts ...Option) error {
	opts = append([]Option{WithRules(rules)}, opts...)
	return Check(ctx, data, opts...)
}

// CheckValue 校验单个值：field 为字段键名（用于错误明细），rule 为规则串。
func CheckValue(ctx context.Context, field string, value any, rule string, opts ...Option) error {
	o := collectOptions(opts)
	v := gvalid.New().Data(value).Rules(rule)
	if o.bail {
		v = v.Bail()
	}
	if verr := v.Run(ctx); verr != nil {
		return convertValue(verr, field, rule, o)
	}
	return nil
}

// collectOptions 汇总可选项。
func collectOptions(opts []Option) *options {
	o := &options{}
	for _, opt := range opts {
		opt(o)
	}
	return o
}

// convert 把 gvalid 的校验结果转换成统一 *Error：保持 gvalid 的字段顺序，
// 逐字段逐规则生成中文消息。结构体字段在 v 标签里写了 # 自定义消息的，
// 沿用标签消息（gvalid 已把标签消息放进结果），其余按消息模板渲染。
func convert(verr gvalid.Error, data any, o *options) *Error {
	metas := structFieldMetas(data)
	out := &Error{}
	for _, item := range verr.Items() {
		for field, ruleErrors := range item {
			meta := metas[field]
			if meta.goName == field && meta.alias != "" && meta.alias != field {
				// gvalid 以 Go 字段名报错时，对外统一改用 json 别名。
				field = meta.alias
			}
			name := displayName(field, meta, o)
			ruleString := meta.tagRule
			if ruleString == "" && o.rules != nil {
				ruleString = o.rules[field]
			}
			// 同一字段的规则按声明顺序输出，保证结果稳定。
			for _, rule := range orderedRules(ruleString, ruleErrors) {
				var message string
				if meta.tagMessage[rule] != "" {
					// 标签里写了 # 自定义消息：gvalid 结果中的文本即该消息，直接沿用。
					message = ruleErrors[rule].Error()
				} else {
					message = renderMessage(messageFor(rule, o.messages), field, name)
				}
				out.fields = append(out.fields, FieldError{Field: field, Name: name, Rule: rule, Message: message})
			}
		}
	}
	if len(out.fields) == 0 {
		// 兜底：结果结构异常时至少给出通用文案，不把内部原文透出。
		out.fields = append(out.fields, FieldError{Field: "", Name: "参数", Rule: "__default__", Message: renderMessage(messageFor("__default__", o.messages), "", "参数")})
	}
	return out
}

// convertValue 把单值校验结果转换成统一 *Error（字段名由调用方给出）。
func convertValue(verr gvalid.Error, field, rule string, o *options) *Error {
	name := displayName(field, fieldMeta{}, o)
	out := &Error{}
	for _, item := range verr.Items() {
		for _, ruleErrors := range item {
			for _, failedRule := range orderedRules(rule, ruleErrors) {
				message := renderMessage(messageFor(failedRule, o.messages), field, name)
				out.fields = append(out.fields, FieldError{Field: field, Name: name, Rule: failedRule, Message: message})
			}
		}
	}
	if len(out.fields) == 0 {
		out.fields = append(out.fields, FieldError{Field: field, Name: name, Rule: "__default__", Message: renderMessage(messageFor("__default__", o.messages), field, name)})
	}
	return out
}

// displayName 解析字段中文名：调用方覆盖 → 结构体 dc 标签 → 通用注册表 → 字段键名本身。
func displayName(field string, meta fieldMeta, o *options) string {
	if o != nil && o.fieldName != nil {
		if name, ok := o.fieldName[field]; ok && name != "" {
			return name
		}
	}
	if meta.dc != "" {
		return meta.dc
	}
	if name, ok := commonFieldNames[field]; ok {
		return name
	}
	if field == "" {
		return "参数"
	}
	return field
}

// fieldMeta 是结构体字段与校验相关的标签信息。
type fieldMeta struct {
	goName     string            // Go 字段名
	alias      string            // 对外字段名（json 名优先，其次 v 标签别名，最后 Go 字段名）
	dc         string            // dc 标签（字段中文名来源之一）
	tagRule    string            // v 标签中的规则串（不含 # 消息部分）
	tagMessage map[string]string // v 标签中 # 后的逐规则自定义消息
}

// structFieldMetas 反射结构体字段，按 json 别名、Go 字段名、v 标签别名三种键
// 建立标签信息索引；非结构体（含 map）返回空表。嵌套结构体字段一并展开
// （gvalid 对嵌套字段以叶子字段名报错）。
func structFieldMetas(data any) map[string]fieldMeta {
	metas := make(map[string]fieldMeta)
	value := reflect.ValueOf(data)
	for value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return metas
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return metas
	}
	collectFieldMetas(value.Type(), metas)
	return metas
}

// collectFieldMetas 递归收集结构体（含嵌套结构体与内嵌字段）的字段标签信息。
func collectFieldMetas(t reflect.Type, metas map[string]fieldMeta) {
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue // 未导出字段不参与校验
		}
		tag := field.Tag.Get("v")
		if tag == "" {
			tag = field.Tag.Get("valid")
		}
		meta := fieldMeta{goName: field.Name, alias: field.Name, dc: field.Tag.Get("dc")}
		if tag != "" {
			_, rule, msg := gvalid.ParseTagValue(tag)
			meta.tagRule = rule
			if msg != "" {
				meta.tagMessage = alignTagMessages(rule, msg)
			}
			// v 标签自带别名（name@rule...）时以别名为键。
			if alias, _, _ := gvalid.ParseTagValue(tag); alias != "" {
				metas[alias] = meta
			}
		}
		jsonName := strings.Split(field.Tag.Get("json"), ",")[0]
		if jsonName != "" && jsonName != "-" {
			meta.alias = jsonName
			metas[jsonName] = meta
		}
		metas[field.Name] = meta
		if meta.alias != field.Name {
			metas[meta.alias] = meta
		}
		fieldType := field.Type
		for fieldType.Kind() == reflect.Ptr {
			fieldType = fieldType.Elem()
		}
		if fieldType.Kind() == reflect.Struct {
			collectFieldMetas(fieldType, metas)
		}
	}
}

// alignTagMessages 按 gvalid 的对齐规则把标签 # 后的消息串逐条对到规则名上：
// 消息以 | 分隔并与规则一一对应，空位表示该规则用默认消息。
func alignTagMessages(rule, msg string) map[string]string {
	ruleArray := strings.Split(rule, "|")
	msgArray := strings.Split(msg, "|")
	out := make(map[string]string)
	for k, ruleItem := range ruleArray {
		if k >= len(msgArray) || strings.TrimSpace(msgArray[k]) == "" {
			continue
		}
		ruleName := strings.TrimSpace(strings.Split(ruleItem, ":")[0])
		out[ruleName] = strings.TrimSpace(msgArray[k])
	}
	return out
}

// orderedRules 按规则串声明顺序排列失败规则，未在规则串中的追加在后。
func orderedRules(ruleString string, ruleErrors map[string]error) []string {
	seen := make(map[string]bool)
	ordered := make([]string, 0, len(ruleErrors))
	for _, ruleItem := range strings.Split(ruleString, "|") {
		ruleName := strings.TrimSpace(strings.Split(ruleItem, ":")[0])
		if ruleName == "" || seen[ruleName] {
			continue
		}
		if _, ok := ruleErrors[ruleName]; ok {
			seen[ruleName] = true
			ordered = append(ordered, ruleName)
		}
	}
	for ruleName := range ruleErrors {
		if !seen[ruleName] {
			ordered = append(ordered, ruleName)
		}
	}
	return ordered
}
