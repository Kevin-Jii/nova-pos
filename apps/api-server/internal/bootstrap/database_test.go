package bootstrap

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
)

// TestInitDatabaseConfigFromEnvironment 验证 InitDatabaseConfig 会按环境变量配置默认数据库连接，并带上 charset 与 parseTime。
func TestInitDatabaseConfigFromEnvironment(t *testing.T) {
	original := gdb.GetConfig(gdb.DefaultGroupName)
	t.Cleanup(func() { gdb.SetConfigGroup(gdb.DefaultGroupName, original) })
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_HOST", "db.example.com")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_USERNAME", "user")
	t.Setenv("DB_PASSWORD", "pass")
	t.Setenv("DB_NAME", "nova_pos")
	if err := InitDatabaseConfig(); err != nil {
		t.Fatal(err)
	}
	config := gdb.GetConfig(gdb.DefaultGroupName)
	if len(config) != 1 || config[0].Type != "mysql" || config[0].Host != "db.example.com" ||
		config[0].Port != "3307" || config[0].User != "user" || config[0].Name != "nova_pos" ||
		!strings.Contains(config[0].Extra, "parseTime=true") || !strings.Contains(config[0].Extra, "charset=utf8mb4") {
		t.Fatalf("测试未通过：参数1=%#v", config)
	}
}

// TestInitDatabaseConfigRequiresEnvironment 验证缺少必要数据库环境变量时初始化失败。
func TestInitDatabaseConfigRequiresEnvironment(t *testing.T) {
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_USERNAME", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	if err := InitDatabaseConfig(); err == nil {
		t.Fatal("测试未通过")
	}
}

// TestCheckDatabaseConnectionReportsSuccess 验证连接探测成功时写入成功提示且无错误。
func TestCheckDatabaseConnectionReportsSuccess(t *testing.T) {
	var output bytes.Buffer
	if err := checkDatabaseConnection(&output, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "远程数据库连接成功\n"; got != want {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", got, want)
	}
}

// TestCheckDatabaseConnectionReportsSanitizedFailure 验证失败信息会隐藏错误中的完整 DSN，且不会写入成功输出。
func TestCheckDatabaseConnectionReportsSanitizedFailure(t *testing.T) {
	const secret = "remote-user:super-secret-password@tcp(db.example.com:3306)"
	var output bytes.Buffer
	err := checkDatabaseConnection(&output, func() error {
		return errors.New("dial " + secret + ": connection refused")
	})
	if err == nil {
		t.Fatal("测试未通过")
	}
	if got, want := err.Error(), "远程数据库连接失败：dial [数据库连接信息已隐藏]: connection refused"; got != want {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", got, want)
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "super-secret-password") {
		t.Fatalf("测试未通过：参数1=%q", err)
	}
	if output.Len() != 0 {
		t.Fatalf("测试未通过：参数1=%q", output.String())
	}
}

// TestCheckDatabaseConnectionReportsFailureReason 验证失败信息会保留非敏感的失败原因。
func TestCheckDatabaseConnectionReportsFailureReason(t *testing.T) {
	var output bytes.Buffer
	err := checkDatabaseConnection(&output, func() error {
		return errors.New("i/o timeout")
	})
	if err == nil || !strings.Contains(err.Error(), "i/o timeout") {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestCheckDatabaseConnectionHidesConfiguredPassword 验证失败信息会替换已配置的数据库密码。
func TestCheckDatabaseConnectionHidesConfiguredPassword(t *testing.T) {
	t.Setenv("DB_PASSWORD", "configured-secret")
	var output bytes.Buffer
	err := checkDatabaseConnection(&output, func() error {
		return errors.New("authentication failed for configured-secret")
	})
	if err == nil || strings.Contains(err.Error(), "configured-secret") {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if !strings.Contains(err.Error(), "[数据库密码已隐藏]") {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}
