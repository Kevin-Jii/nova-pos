// Package bootstrap 在创建框架组件之前初始化配置。
package bootstrap

import (
	"os"
	"strings"
)

// envDefault 读取环境变量，空白时返回给定的默认值。
func envDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
