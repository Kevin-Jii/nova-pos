package databaseconfig

import (
	"strings"
	"testing"

	mysqlDriver "github.com/go-sql-driver/mysql"
)

func TestDSNFromEnvironment(t *testing.T) {
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_HOST", "2001:db8::1")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_USERNAME", "nova-user")
	t.Setenv("DB_PASSWORD", "p@ss:word/with?symbols")
	t.Setenv("DB_NAME", "nova-pos")

	dsn, err := DSNFromEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	config, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if config.Net != "tcp" || config.Addr != "[2001:db8::1]:3307" || config.User != "nova-user" ||
		config.Passwd != "p@ss:word/with?symbols" || config.DBName != "nova-pos" || !config.ParseTime ||
		!strings.Contains(dsn, "charset=utf8mb4") {
		t.Fatalf("unexpected database config: %#v", config)
	}
}

func TestDSNFromEnvironmentUsesDefaults(t *testing.T) {
	t.Setenv("DB_DRIVER", "")
	t.Setenv("DB_HOST", "db.example.com")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USERNAME", "user")
	t.Setenv("DB_PASSWORD", "password")
	t.Setenv("DB_NAME", "nova_pos")

	dsn, err := DSNFromEnvironment()
	if err != nil {
		t.Fatal(err)
	}
	config, err := mysqlDriver.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if config.Addr != "db.example.com:3306" {
		t.Fatalf("address = %q", config.Addr)
	}
}

func TestDSNFromEnvironmentReportsMissingVariablesWithoutValues(t *testing.T) {
	t.Setenv("DB_DRIVER", "mysql")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_USERNAME", "secret-user")
	t.Setenv("DB_PASSWORD", "secret-password")
	t.Setenv("DB_NAME", "")

	_, err := DSNFromEnvironment()
	if err == nil {
		t.Fatal("missing environment was accepted")
	}
	if got := err.Error(); got != "缺少数据库环境变量：DB_HOST、DB_NAME" {
		t.Fatalf("error = %q", got)
	}
	if strings.Contains(err.Error(), "secret-user") || strings.Contains(err.Error(), "secret-password") {
		t.Fatalf("error leaked credentials: %q", err)
	}
}

func TestDSNFromEnvironmentRejectsUnsupportedDriver(t *testing.T) {
	t.Setenv("DB_DRIVER", "postgres")
	if _, err := DSNFromEnvironment(); err == nil {
		t.Fatal("unsupported driver was accepted")
	}
}
