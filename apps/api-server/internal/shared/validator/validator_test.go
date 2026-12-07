package validator_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/shared/validator"
)

// registerForm 是贯穿多个用例的注册表单：dc 标签提供字段中文名。
type registerForm struct {
	Username string   `json:"username" v:"required|length:3,20" dc:"用户名"`
	Email    string   `json:"email" v:"required|email" dc:"邮箱"`
	Phone    string   `json:"phone" v:"required|phone" dc:"手机号"`
	Age      int      `json:"age" v:"between:18,60" dc:"年龄"`
	Tags     []string `json:"tags" v:"array-size:1,3" dc:"标签"`
}

func validForm() registerForm {
	return registerForm{
		Username: "zhangsan",
		Email:    "zhangsan@example.com",
		Phone:    "13800138000",
		Age:      30,
		Tags:     []string{"新客"},
	}
}

// mustFields 断言 err 是统一校验错误并返回其字段明细。
func mustFields(t *testing.T, err error) []validator.FieldError {
	t.Helper()
	if err == nil {
		t.Fatal("预期校验失败，实际通过")
	}
	var verr *validator.Error
	if !errors.As(err, &verr) {
		t.Fatalf("错误类型应为 *validator.Error，实际 %T：%v", err, err)
	}
	if verr.Code().Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("业务码应为 %d，实际 %d", consts.CodeInvalidRequest.Code(), verr.Code().Code())
	}
	fields := validator.Fields(err)
	if len(fields) == 0 {
		t.Fatalf("应返回字段明细，实际为空：%v", err)
	}
	return fields
}

// findField 在明细中按字段键名查找。
func findField(fields []validator.FieldError, field string) *validator.FieldError {
	for i := range fields {
		if fields[i].Field == field {
			return &fields[i]
		}
	}
	return nil
}

// 场景 1：正常参数全部通过。
func TestCheckValidStruct(t *testing.T) {
	if err := validator.Check(context.Background(), validForm()); err != nil {
		t.Fatalf("合法参数不应报错：%v", err)
	}
	if err := validator.Check(context.Background(), &registerForm{
		Username: "lisi", Email: "lisi@example.com", Phone: "13900139000", Age: 18, Tags: []string{"a", "b", "c"},
	}); err != nil {
		t.Fatalf("指针结构体合法参数不应报错：%v", err)
	}
}

// 场景 2：必填参数为空，中文提示带字段名。
func TestCheckRequired(t *testing.T) {
	form := validForm()
	form.Username = ""
	fields := mustFields(t, validator.Check(context.Background(), form))
	field := findField(fields, "username")
	if field == nil || field.Rule != "required" || field.Name != "用户名" || field.Message != "用户名不能为空" {
		t.Fatalf("必填校验明细不正确：%+v", field)
	}
}

// 场景 3：邮箱格式错误。
func TestCheckEmail(t *testing.T) {
	form := validForm()
	form.Email = "not-an-email"
	fields := mustFields(t, validator.Check(context.Background(), form))
	field := findField(fields, "email")
	if field == nil || field.Rule != "email" || field.Message != "邮箱格式不正确" {
		t.Fatalf("邮箱校验明细不正确：%+v", field)
	}
}

// 场景 4：手机号格式错误（gvalid 内置 phone 规则）。
func TestCheckPhone(t *testing.T) {
	form := validForm()
	form.Phone = "12345"
	fields := mustFields(t, validator.Check(context.Background(), form))
	field := findField(fields, "phone")
	if field == nil || field.Rule != "phone" || field.Message != "手机号格式不正确" {
		t.Fatalf("手机号校验明细不正确：%+v", field)
	}
}

// 场景 5：数值超出范围。
func TestCheckBetween(t *testing.T) {
	form := validForm()
	form.Age = 12
	fields := mustFields(t, validator.Check(context.Background(), form))
	field := findField(fields, "age")
	if field == nil || field.Rule != "between" || field.Message != "年龄超出允许范围" {
		t.Fatalf("范围校验明细不正确：%+v", field)
	}
}

// 场景 6：字符串长度不符合要求。
func TestCheckLength(t *testing.T) {
	form := validForm()
	form.Username = "ab"
	fields := mustFields(t, validator.Check(context.Background(), form))
	field := findField(fields, "username")
	if field == nil || field.Rule != "length" || field.Message != "用户名长度不符合要求" {
		t.Fatalf("长度校验明细不正确：%+v", field)
	}
}

// 场景 7：多个字段同时失败，明细齐全且拼接消息包含各字段。
func TestCheckMultipleFields(t *testing.T) {
	form := validForm()
	form.Username = ""
	form.Email = "bad"
	form.Age = 99
	err := validator.Check(context.Background(), form)
	fields := mustFields(t, err)
	if findField(fields, "username") == nil || findField(fields, "email") == nil || findField(fields, "age") == nil {
		t.Fatalf("多字段明细不齐：%+v", fields)
	}
	if !strings.Contains(err.Error(), "用户名不能为空") || !strings.Contains(err.Error(), "邮箱格式不正确") {
		t.Fatalf("拼接消息应包含各字段中文消息：%s", err.Error())
	}
}

// 场景 8：嵌套结构体递归校验（gvalid 以叶子字段名报错）。
// 注意：父结构体整体为零值且自身无任何 v 标签时，gvalid 会整体跳过校验
// （doCheckStruct 的快速返回），故父结构体保留一个带标签的字段贴近真实 Req。
type addressForm struct {
	City string `json:"city" v:"required" dc:"城市"`
	Zip  string `json:"zip" dc:"邮编"`
}

type orderForm struct {
	Address addressForm `json:"address"`
	Note    string      `json:"note" v:"length:0,10" dc:"备注"`
}

func TestCheckNestedStruct(t *testing.T) {
	fields := mustFields(t, validator.Check(context.Background(), orderForm{Address: addressForm{Zip: "310000"}}))
	field := findField(fields, "city")
	if field == nil {
		field = findField(fields, "City")
	}
	if field == nil || field.Rule != "required" || field.Message != "城市不能为空" {
		t.Fatalf("嵌套校验明细不正确：%+v", fields)
	}
}

// 场景 9：数组/切片参数校验（元素个数上限，用组件的 array-size 规则；
// gvalid 内置 length/size 按字符串字数计，不适用于元素计数）。
func TestCheckSliceSize(t *testing.T) {
	form := validForm()
	form.Tags = []string{"a", "b", "c", "d"}
	fields := mustFields(t, validator.Check(context.Background(), form))
	field := findField(fields, "tags")
	if field == nil || field.Rule != "array-size" || field.Message != "标签数量不符合要求" {
		t.Fatalf("切片校验明细不正确：%+v", field)
	}
}

// 场景 10a：自定义规则 ulid。
func TestCheckULIDRule(t *testing.T) {
	type idForm struct {
		ID string `json:"id" v:"required|ulid" dc:"订单ID"`
	}
	if err := validator.Check(context.Background(), idForm{ID: "01ARZ3NDEKTSV4RRFFQ69G5FAV"}); err != nil {
		t.Fatalf("合法 ULID 不应报错：%v", err)
	}
	fields := mustFields(t, validator.Check(context.Background(), idForm{ID: "not-a-ulid"}))
	field := findField(fields, "id")
	if field == nil || field.Rule != "ulid" || field.Message != "订单ID格式不正确" {
		t.Fatalf("ULID 校验明细不正确：%+v", field)
	}
}

// 场景 10b：自定义规则 cn-idcard（含校验码核对）。
func TestCheckCNIDCardRule(t *testing.T) {
	type idCardForm struct {
		IDCard string `json:"idCard" v:"cn-idcard" dc:"身份证号"`
	}
	if err := validator.Check(context.Background(), idCardForm{IDCard: "11010519491231002X"}); err != nil {
		t.Fatalf("合法身份证号不应报错：%v", err)
	}
	// 末位校验码错误应被拦下（形态正确但校验码不对）。
	fields := mustFields(t, validator.Check(context.Background(), idCardForm{IDCard: "110105194912310021"}))
	if field := findField(fields, "idCard"); field == nil || field.Rule != "cn-idcard" {
		t.Fatalf("身份证校验明细不正确：%+v", fields)
	}
	// 可选字段为空时放行（自定义规则不承担必填语义）。
	if err := validator.Check(context.Background(), idCardForm{}); err != nil {
		t.Fatalf("可选身份证为空应放行：%v", err)
	}
}

// 场景 10c：银行卡校验（gvalid 内置 bank-card，自带 Luhn；组件只提供中文消息）。
func TestCheckBankCardRule(t *testing.T) {
	type cardForm struct {
		Card string `json:"card" v:"bank-card" dc:"银行卡号"`
	}
	if err := validator.Check(context.Background(), cardForm{Card: "4111111111111111"}); err != nil {
		t.Fatalf("合法银行卡号不应报错：%v", err)
	}
	fields := mustFields(t, validator.Check(context.Background(), cardForm{Card: "4111111111111112"}))
	if field := findField(fields, "card"); field == nil || field.Rule != "bank-card" || field.Message != "银行卡号格式不正确" {
		t.Fatalf("银行卡校验明细不正确：%+v", fields)
	}
}

// 场景 10d：自定义规则 password-strength（等级可配）。
func TestCheckPasswordStrengthRule(t *testing.T) {
	type passwordForm struct {
		Password string `json:"password" v:"password-strength:2" dc:"密码"`
	}
	if err := validator.Check(context.Background(), passwordForm{Password: "Abcdef12"}); err != nil {
		t.Fatalf("达标密码不应报错：%v", err)
	}
	fields := mustFields(t, validator.Check(context.Background(), passwordForm{Password: "abc"}))
	if field := findField(fields, "password"); field == nil || field.Rule != "password-strength" || field.Message != "密码强度不足" {
		t.Fatalf("密码强度校验明细不正确：%+v", fields)
	}
}

// 场景 10e：自定义规则 date-after-field（跨字段日期范围）。
func TestCheckDateAfterFieldRule(t *testing.T) {
	type rangeForm struct {
		StartAt string `json:"startAt" dc:"开始时间"`
		EndAt   string `json:"endAt" v:"date-after-field:startAt" dc:"结束时间"`
	}
	if err := validator.Check(context.Background(), rangeForm{StartAt: "2026-12-01", EndAt: "2026-12-02"}); err != nil {
		t.Fatalf("合法日期范围不应报错：%v", err)
	}
	fields := mustFields(t, validator.Check(context.Background(), rangeForm{StartAt: "2026-12-02", EndAt: "2026-12-01"}))
	if field := findField(fields, "endAt"); field == nil || field.Rule != "date-after-field" || field.Message != "结束时间必须晚于对比字段" {
		t.Fatalf("日期范围校验明细不正确：%+v", fields)
	}
}

// 场景 11：标签 # 自定义消息优先于默认中文模板。
func TestCheckTagCustomMessage(t *testing.T) {
	type noteForm struct {
		Note string `json:"note" v:"required#备注必须填写" dc:"备注"`
	}
	fields := mustFields(t, validator.Check(context.Background(), noteForm{}))
	field := findField(fields, "note")
	if field == nil || field.Message != "备注必须填写" {
		t.Fatalf("标签自定义消息未生效：%+v", fields)
	}
}

// 场景 12a：动态规则校验 map 数据。
func TestCheckMapDynamicRules(t *testing.T) {
	err := validator.CheckMap(context.Background(),
		map[string]any{"age": 12},
		map[string]string{"age": "required|between:18,60"},
		validator.WithFieldNames(map[string]string{"age": "年龄"}),
	)
	fields := mustFields(t, err)
	field := findField(fields, "age")
	if field == nil || field.Message != "年龄超出允许范围" {
		t.Fatalf("动态规则校验明细不正确：%+v", fields)
	}
	if err := validator.CheckMap(context.Background(),
		map[string]any{"age": 30},
		map[string]string{"age": "required|between:18,60"},
	); err != nil {
		t.Fatalf("合法 map 数据不应报错：%v", err)
	}
}

// 场景 12b：单值校验入口。
func TestCheckValue(t *testing.T) {
	err := validator.CheckValue(context.Background(), "email", "bad", "required|email",
		validator.WithFieldNames(map[string]string{"email": "邮箱"}))
	fields := mustFields(t, err)
	if len(fields) != 1 || fields[0].Field != "email" || fields[0].Message != "邮箱格式不正确" {
		t.Fatalf("单值校验明细不正确：%+v", fields)
	}
	if err := validator.CheckValue(context.Background(), "email", "a@b.com", "required|email"); err != nil {
		t.Fatalf("合法单值不应报错：%v", err)
	}
}
