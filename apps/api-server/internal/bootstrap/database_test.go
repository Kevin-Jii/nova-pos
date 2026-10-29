package bootstrap

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
)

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
		t.Fatalf("unexpected database config: %#v", config)
	}
}

func TestInitDatabaseConfigRequiresEnvironment(t *testing.T) {
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_USERNAME", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	if err := InitDatabaseConfig(); err == nil {
		t.Fatal("missing database environment was accepted")
	}
}

func TestCheckDatabaseConnectionReportsSuccess(t *testing.T) {
	var output bytes.Buffer
	if err := checkDatabaseConnection(&output, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), "远程数据库连接成功\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

func TestCheckDatabaseConnectionReportsSanitizedFailure(t *testing.T) {
	const secret = "remote-user:super-secret-password@tcp(db.example.com:3306)"
	var output bytes.Buffer
	err := checkDatabaseConnection(&output, func() error {
		return errors.New("dial " + secret + ": connection refused")
	})
	if err == nil {
		t.Fatal("failed ping was accepted")
	}
	if got, want := err.Error(), "远程数据库连接失败：dial [数据库连接信息已隐藏]: connection refused"; got != want {
		t.Fatalf("error = %q, want %q", got, want)
	}
	if strings.Contains(err.Error(), secret) || strings.Contains(err.Error(), "super-secret-password") {
		t.Fatalf("error leaked database credentials: %q", err)
	}
	if output.Len() != 0 {
		t.Fatalf("failure wrote success output: %q", output.String())
	}
}

func TestCheckDatabaseConnectionReportsFailureReason(t *testing.T) {
	var output bytes.Buffer
	err := checkDatabaseConnection(&output, func() error {
		return errors.New("i/o timeout")
	})
	if err == nil || !strings.Contains(err.Error(), "i/o timeout") {
		t.Fatalf("failure reason was not reported: %v", err)
	}
}

func TestCheckDatabaseConnectionHidesConfiguredPassword(t *testing.T) {
	t.Setenv("DB_PASSWORD", "configured-secret")
	var output bytes.Buffer
	err := checkDatabaseConnection(&output, func() error {
		return errors.New("authentication failed for configured-secret")
	})
	if err == nil || strings.Contains(err.Error(), "configured-secret") {
		t.Fatalf("error leaked configured password: %v", err)
	}
	if !strings.Contains(err.Error(), "[数据库密码已隐藏]") {
		t.Fatalf("error did not report redaction: %v", err)
	}
}
