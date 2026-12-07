package validator

import "strings"

// defaultMessages 是规则到中文消息模板的默认映射。模板中的 {name} 会替换为
// 字段中文名（见 displayName 的解析顺序），{field} 替换为字段键名。
// 业务模块可通过 RegisterMessage 覆盖或补充，或在单次调用时用 WithMessages 覆盖。
var defaultMessages = map[string]string{
	"__default__":       "{name}不合法",
	"required":          "{name}不能为空",
	"required-if":       "{name}不能为空",
	"required-unless":   "{name}不能为空",
	"required-with":     "{name}不能为空",
	"required-with-all": "{name}不能为空",
	"required-without":  "{name}不能为空",
	"email":             "{name}格式不正确",
	"phone":             "{name}格式不正确",
	"telephone":         "{name}格式不正确",
	"url":               "{name}格式不正确",
	"ip":                "{name}格式不正确",
	"ipv4":              "{name}格式不正确",
	"ipv6":              "{name}格式不正确",
	"mac":               "{name}格式不正确",
	"domain":            "{name}格式不正确",
	"json":              "{name}格式不正确",
	"regex":             "{name}格式不正确",
	"not-regex":         "{name}格式不正确",
	"postcode":          "{name}格式不正确",
	"resident-id":       "{name}格式不正确",
	"cn-idcard":         "{name}格式不正确",
	"bank-card":         "{name}格式不正确",
	"ulid":              "{name}格式不正确",
	"integer":           "{name}必须为整数",
	"float":             "{name}必须为数字",
	"boolean":           "{name}必须为布尔值",
	"array":             "{name}必须为数组",
	"array-size":        "{name}数量不符合要求",
	"min":               "{name}小于允许的最小值",
	"max":               "{name}超过允许的最大值",
	"min-length":        "{name}长度不符合要求",
	"max-length":        "{name}长度不符合要求",
	"length":            "{name}长度不符合要求",
	"between":           "{name}超出允许范围",
	"min-between":       "{name}超出允许范围",
	"max-between":       "{name}超出允许范围",
	"in":                "{name}取值不合法",
	"not-in":            "{name}取值不合法",
	"same":              "{name}与目标字段不一致",
	"different":         "{name}不能与目标字段相同",
	"eq":                "{name}取值不合法",
	"not-eq":            "{name}取值不合法",
	"gt":                "{name}超出允许范围",
	"lt":                "{name}超出允许范围",
	"gte":               "{name}超出允许范围",
	"lte":               "{name}超出允许范围",
	"date":              "{name}日期格式不正确",
	"datetime":          "{name}日期格式不正确",
	"date-format":       "{name}日期格式不正确",
	"after":             "{name}日期超出允许范围",
	"after-equal":       "{name}日期超出允许范围",
	"before":            "{name}日期超出允许范围",
	"before-equal":      "{name}日期超出允许范围",
	"date-after-field":  "{name}必须晚于对比字段",
	"password":          "{name}强度不足",
	"password2":         "{name}强度不足",
	"password3":         "{name}强度不足",
	"password-strength": "{name}强度不足",
}

// commonFieldNames 是项目通用字段的中文名注册表，供消息渲染时回退使用；
// 业务字段优先在结构体上用 dc 标签标注，或在调用时用 WithFieldNames 传入。
var commonFieldNames = map[string]string{
	"tenantId":   "租户",
	"storeId":    "门店",
	"orderId":    "订单",
	"tableId":    "桌台",
	"printerId":  "打印机",
	"sn":         "打印机SN",
	"name":       "名称",
	"code":       "编码",
	"username":   "用户名",
	"password":   "密码",
	"phone":      "手机号",
	"email":      "邮箱",
	"status":     "状态",
	"purpose":    "用途",
	"copies":     "打印份数",
	"guestCount": "用餐人数",
	"quantity":   "数量",
	"qty":        "数量",
	"price":      "价格",
	"amount":     "金额",
	"remark":     "备注",
	"note":       "备注",
}

// RegisterMessage 注册或覆盖某条规则的中文消息模板，供业务模块扩展。
// 模板可用占位符 {name}（字段中文名）与 {field}（字段键名）。
func RegisterMessage(rule, template string) {
	if rule != "" && template != "" {
		defaultMessages[rule] = template
	}
}

// RegisterFieldName 注册字段键名到中文名的映射，供消息渲染回退使用。
func RegisterFieldName(field, name string) {
	if field != "" && name != "" {
		commonFieldNames[field] = name
	}
}

// messageFor 返回指定规则的消息模板：单次调用覆盖优先，其次包级默认映射，
// 最后回退到通用模板。
func messageFor(rule string, overrides map[string]string) string {
	if overrides != nil {
		if template, ok := overrides[rule]; ok {
			return template
		}
	}
	if template, ok := defaultMessages[rule]; ok {
		return template
	}
	return defaultMessages["__default__"]
}

// renderMessage 把模板中的 {name}/{field} 占位符替换为实际字段信息。
func renderMessage(template, field, name string) string {
	replacer := strings.NewReplacer("{name}", name, "{field}", field)
	return replacer.Replace(template)
}
