---
title: 参数校验规范
description: 基于 gvalid 的统一参数校验组件：规范路由自动校验、手动 Check 入口、中文消息与自定义规则
---

项目参数校验统一基于 GoFrame `gvalid`，公共组件在 `internal/shared/validator`。不要引入其他校验框架，也不要在 Controller 里手写参数判断。

## 分层职责

| 层 | 职责 |
| --- | --- |
| API / DTO | 用 `v` 标签声明基础参数规则（必填、长度、范围、枚举、格式），需要中文提示时在标签 `#` 后逐条写消息 |
| 规范化路由 | 框架自动绑定并执行标签校验，Controller 不重复校验 |
| validator 组件 | 非规范路由、原始报文、服务间调用等场景的手动校验入口；统一中文消息与字段明细 |
| Service | 只做业务规则校验：数据是否存在、状态是否允许、余额/库存是否足够 |
| DAO / Repository | 只负责数据存取，不做参数校验，禁止把查库写进校验规则 |

## 校验流程

```text
请求 ──► 规范化路由绑定 Req ──► gvalid 按 v 标签自动校验
              │                        │
              │                        ├─ 通过 ──► Controller ──► Service（业务校验）──► Repository
              │                        └─ 失败 ──► 响应中间件按既有契约返回 10001 通用文案
              │
              └─ 非规范路由/原始报文 ──► validator.Check(ctx, req) ──► 失败返回 *validator.Error
                                            （业务码 10001 + 中文字段级消息，经同一响应中间件出参）
```

注意：响应中间件有既定契约——自动校验失败只返回通用文案「请求参数不正确」，不透出校验器原文（有测试锁定）。确需把字段级中文消息返回前端的接口，在 Controller 里对已绑定的 Req 调用一次 `validator.Check` 并返回其错误；同一请求不要既依赖自动校验又手动 Check。

## Req 标签写法（标准示例）

```go
type CreatePrinterReq struct {
    g.Meta `path:"/stores/{storeId}/printers" method:"post" tags:"打印机" summary:"添加打印机"`
    SN   string `json:"sn" v:"required|length:1,64|regex:^\\S+$#打印机SN不能为空|打印机SN长度须为1-64位|打印机SN不能包含空白字符"`
    Name string `json:"name" v:"required|length:1,128#打印机名称不能为空|打印机名称长度须为1-128位"`
}
```

`#` 后的消息以 `|` 分隔，与规则一一对应，空位表示该规则用默认消息。字段中文名也可写在 `dc` 标签上，供手动校验时渲染默认模板。

## 手动校验入口

```go
// 结构体（按 v 标签）
if err := validator.Check(ctx, req); err != nil {
    return nil, err // *validator.Error，业务码 10001
}

// map + 动态规则
err := validator.CheckMap(ctx, params, map[string]string{
    "age": "required|between:18,60",
}, validator.WithFieldNames(map[string]string{"age": "年龄"}))

// 单值
err := validator.CheckValue(ctx, "email", value, "required|email")
```

失败明细可编程获取（如下单页要逐字段提示时）：

```go
for _, field := range validator.Fields(err) {
    // field.Field 字段名 / field.Name 中文名 / field.Rule 规则 / field.Message 中文消息
}
```

可选项：`WithRules`（动态规则，优先于标签）、`WithFieldNames`（字段中文名覆盖）、`WithMessages`（规则消息模板覆盖）、`WithBail`（首错即停）。

## 中文消息配置

默认消息模板在组件 `messages.go`，模板占位符 `{name}` 为字段中文名、`{field}` 为字段键名。字段中文名解析顺序：`WithFieldNames` 覆盖 → 结构体 `dc` 标签 → 组件通用字段注册表 → 字段键名本身。

扩展方式：

```go
validator.RegisterMessage("in", "{name}取值不在允许范围内")   // 覆盖规则默认消息
validator.RegisterFieldName("storeId", "门店")               // 注册通用字段名（组件已内置常用字段）
```

## 自定义规则

组件已注册（包初始化时生效，标签里可直接用）：

| 规则 | 说明 |
| --- | --- |
| `ulid` | 项目主键格式（26 位 ULID，严格解析） |
| `cn-idcard` | 18 位身份证，含 GB 11643 校验码核对（框架内置 `resident-id` 只查形态） |
| `array-size:min,max` | 切片/数组/map 的元素个数范围（内置 length/size 按字符串字数计，不适用于元素计数） |
| `password-strength:N` | 密码强度等级：1=至少 6 位；2=至少 8 位且含大小写/数字/符号中两类；3=至少 10 位且含三类。无参数默认 2 |
| `date-after-field:other` | 跨字段日期校验：本字段日期必须晚于 `other` 字段（如结束时间晚于开始时间） |

业务规则注册（一处注册，全局可用）：

```go
func init() {
    validator.RegisterRule("my-rule", func(ctx context.Context, in gvalid.RuleFuncInput) error {
        // 只做格式校验；查库类业务校验禁止写在这里
    })
    validator.RegisterMessage("my-rule", "{name}格式不正确")
}
```

注意 gvalid 语义：自定义规则在值为空时也会执行。本组件的规则统一约定「空值放行」，必填与否由 `required` 单独声明，新增规则必须遵守。

## 常用内置规则速查

必填 `required`、长度 `length:min,max` / `min-length` / `max-length`、数值 `min` / `max` / `between:min,max`、枚举 `in:a,b,c`、格式 `email` / `phone` / `url` / `integer` / `float` / `boolean` / `array` / `date` / `regex:pattern`、比较 `same:field` / `different:field`、密码形态 `password` / `password2` / `password3`、身份证形态 `resident-id`、银行卡 `bank-card`（内置已含 Luhn 校验，不要重复实现）。完整列表见 gvalid 官方文档，不要重复造轮子。

## 存量迁移清单（逐步推进，不必一次改完）

| 位置 | 现状 | 迁移动作 |
| --- | --- | --- |
| `service/printer`、`service/finance` 支付、`service/order` 公开下单 | 已整改 | 参数校验归标签，服务层只留业务校验（完成） |
| `service/catalog` 的 `validator.go` | 参数与业务校验混杂的大文件 | 参数形态部分逐步改为标签/Check，业务部分保留并更名为业务校验 |
| `service/dining`、`service/order` 内部 `validate*` 函数 | 手写参数判断与标签部分重复 | 同上，按接口逐个迁移，迁移一个验证一个 |
| `service/wechatpush` | 原始报文手工解析（协议必需） | 解密后的消息结构体可接入 Check 做字段校验 |
| 各 Controller | 已保持瘦身 | 维持现状，禁止新增手写参数判断 |
