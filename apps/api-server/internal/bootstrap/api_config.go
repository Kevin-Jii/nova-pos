package bootstrap

import (
	"os"
	"strconv"
	"strings"
)

// APIConfig 是 HTTP 服务的基础配置，全部走 .env（LoadLocalEnvironment 已载入）：
//
//	NOVA_SERVER_PORT  监听端口，默认 12048
//	NOVA_API_PREFIX   公共路径前缀，默认 /nova/pos
//	NOVA_API_VERSION  接口版本段，默认 v1；将来出 v2 时新增一组路由分组即可并存
//
// 完整接口根路径 = Prefix + "/" + Version（默认 /nova/pos/v1）。各 Req 只写相对
// 路径（如 /stores/{storeId}/dining/tables），由 cmd.go 的路由分组统一拼接，
// 避免每个接口硬编码整段前缀。
type APIConfig struct {
	Port    int
	Prefix  string
	Version string
}

// BasePath 返回接口根路径，如 /nova/pos/v1。
func (c APIConfig) BasePath() string {
	return c.Prefix + "/" + c.Version
}

// LoadAPIConfig 从环境变量加载 API 基础配置，缺省或非法值回退到默认值。
func LoadAPIConfig() APIConfig {
	port := 12048
	if raw := strings.TrimSpace(os.Getenv("NOVA_SERVER_PORT")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 && parsed <= 65535 {
			port = parsed
		}
	}
	prefix := strings.TrimSpace(os.Getenv("NOVA_API_PREFIX"))
	if prefix == "" {
		prefix = "/nova/pos"
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	prefix = strings.TrimRight(prefix, "/")
	version := strings.TrimSpace(os.Getenv("NOVA_API_VERSION"))
	if version == "" {
		version = "v1"
	}
	version = strings.Trim(version, "/")
	return APIConfig{Port: port, Prefix: prefix, Version: version}
}
