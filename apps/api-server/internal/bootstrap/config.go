// Package bootstrap 在创建框架组件之前初始化配置。
package bootstrap

import (
	"os"
	"strings"
)

func envDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
