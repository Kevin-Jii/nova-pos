// Package databaseconfig 负责从环境变量构建数据库连接配置。
package databaseconfig

import (
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
)

const defaultMySQLPort = "3306"

// DSNFromEnvironment 从拆分的 DB_* 环境变量生成 MySQL DSN。
// 使用驱动提供的格式化方法，避免密码中的特殊字符破坏连接字符串。
func DSNFromEnvironment() (string, error) {
	driver := strings.ToLower(strings.TrimSpace(os.Getenv("DB_DRIVER")))
	if driver == "" {
		driver = "mysql"
	}
	if driver != "mysql" {
		return "", fmt.Errorf("不支持的数据库驱动 %q，目前仅支持 mysql", driver)
	}

	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	port := strings.TrimSpace(os.Getenv("DB_PORT"))
	username := strings.TrimSpace(os.Getenv("DB_USERNAME"))
	password := os.Getenv("DB_PASSWORD")
	name := strings.TrimSpace(os.Getenv("DB_NAME"))
	if port == "" {
		port = defaultMySQLPort
	}

	missing := make([]string, 0, 4)
	for _, variable := range []struct {
		key   string
		value string
	}{
		{key: "DB_HOST", value: host},
		{key: "DB_USERNAME", value: username},
		{key: "DB_PASSWORD", value: password},
		{key: "DB_NAME", value: name},
	} {
		if variable.value == "" {
			missing = append(missing, variable.key)
		}
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("缺少数据库环境变量：%s", strings.Join(missing, "、"))
	}

	config := mysqlDriver.NewConfig()
	config.Net = "tcp"
	config.Addr = net.JoinHostPort(host, port)
	config.User = username
	config.Passwd = password
	config.DBName = name
	config.ParseTime = true
	config.Loc = time.Local
	config.Params = map[string]string{"charset": "utf8mb4"}
	return config.FormatDSN(), nil
}
