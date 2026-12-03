package apperr

import (
	"testing"

	"api-server/internal/consts"

	"github.com/gogf/gf/v2/errors/gerror"
)

// TestDescribeKeepsSpecificMessageAndModuleAnalysis 验证 Describe 在使用自定义文案时保留具体消息，并生成带模块前缀的分析说明。
func TestDescribeKeepsSpecificMessageAndModuleAnalysis(t *testing.T) {
	failure := Describe("order", "订单", consts.CodeInvalidRequest, "请先添加商品")
	if failure.Code != consts.CodeInvalidRequest.Code() || failure.Module != "order" || failure.Reason != "order.invalid_request" || failure.Message != "请先添加商品" {
		t.Fatalf("说明=%+v", failure)
	}
	if failure.Analysis != "订单没有接受这次请求：请先添加商品" {
		t.Fatalf("分析=%q", failure.Analysis)
	}
}

// TestFromIgnoresWrappedErrorWhoseCodeChanged 验证 From 在错误码被改写后不再返回内层业务说明，码相同时仍可取出。
func TestFromIgnoresWrappedErrorWhoseCodeChanged(t *testing.T) {
	business := New("order", "订单", consts.CodeNotFound, "未找到订单")
	wrapped := gerror.WrapCode(consts.CodeInternal, business, "查询订单")
	if _, ok := From(wrapped); ok {
		t.Fatal("内部包装不得带回内层业务说明")
	}
	same := gerror.WrapCode(gerror.Code(business), business, "查询订单")
	failure, ok := From(same)
	if !ok || failure.Message != "未找到订单" || failure.Module != "order" {
		t.Fatalf("ok=%v 说明=%+v", ok, failure)
	}
}

// TestDescribeAuthCodesUsePreciseReasons 验证登录失败与会话过期使用独立原因和分析，不再误写成「需要先登录」。
func TestDescribeAuthCodesUsePreciseReasons(t *testing.T) {
	invalid := Describe("identity", "账号", consts.CodeInvalidCredentials, "")
	if invalid.Code != 10007 || invalid.Reason != "identity.invalid_credentials" || invalid.Message != "用户名或密码错误" || invalid.Analysis != "用户名或密码不正确。" {
		t.Fatalf("登录失败说明=%+v", invalid)
	}
	expired := Describe("identity", "账号", consts.CodeSessionExpired, "")
	if expired.Code != 10008 || expired.Reason != "identity.session_expired" || expired.Message != "登录已过期，请重新登录" || expired.Analysis != "登录已过期或已失效，请重新登录后再操作账号。" {
		t.Fatalf("会话过期说明=%+v", expired)
	}
	unauthenticated := Describe("identity", "账号", consts.CodeUnauthenticated, "")
	if unauthenticated.Code != 10002 || unauthenticated.Reason != "identity.unauthenticated" || unauthenticated.Analysis != "需要先登录后再操作账号。" {
		t.Fatalf("未登录说明=%+v", unauthenticated)
	}
}
