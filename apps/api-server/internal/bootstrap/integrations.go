package bootstrap

import (
	"os"
	"strconv"
	"strings"
)

// RustFSConfig RustFS 对象存储配置（S3 兼容）。
// 结构与加载方式移植自 tower-go 的 config.RustFSConfig / loadRustFSConfig，
// 变量名保持 RUSTFS_* 不变；tower-go 的图库分片会话字段与 Nova POS 无关，未移植。
type RustFSConfig struct {
	Enabled       bool
	Endpoint      string // SDK 连接地址（可为内网 IP:9000）
	AccessKey     string
	SecretKey     string
	Bucket        string
	NotifyBucket  string // 通知图片专用 bucket
	UseSSL        bool   // SDK 是否 HTTPS 连接 Endpoint
	PublicBaseURL string // 对外访问根 URL，如 https://tower.usove.online；空则回退为 http(s)://Endpoint
}

// XpyunConfig 芯烨云打印机配置，移植自 tower-go 的 config.XpyunConfig / loadXpyunConfig。
type XpyunConfig struct {
	User    string
	UserKey string
	BaseURL string
}

// envBool 读取布尔环境变量，空白或非法时返回默认值。
func envBool(key string, fallback bool) bool {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return fallback
}

// LoadRustFSConfig 从环境变量加载 RustFS 配置（.env / .env.rustfs 已由 LoadLocalEnvironment 载入）。
func LoadRustFSConfig() RustFSConfig {
	return RustFSConfig{
		Enabled:       envBool("RUSTFS_ENABLED", false),
		Endpoint:      envDefault("RUSTFS_ENDPOINT", "localhost:9000"),
		AccessKey:     envDefault("RUSTFS_ACCESS_KEY", ""),
		SecretKey:     envDefault("RUSTFS_SECRET_KEY", ""),
		Bucket:        envDefault("RUSTFS_BUCKET", "images"),
		NotifyBucket:  envDefault("RUSTFS_NOTIFY_BUCKET", "notify"),
		UseSSL:        envBool("RUSTFS_USE_SSL", false),
		PublicBaseURL: strings.TrimRight(envDefault("RUSTFS_PUBLIC_BASE_URL", ""), "/"),
	}
}

// LoadXpyunConfig 从环境变量加载芯烨云配置；User 为空视为未配置。
func LoadXpyunConfig() XpyunConfig {
	return XpyunConfig{
		User:    envDefault("XPYUN_USER", ""),
		UserKey: envDefault("XPYUN_USER_KEY", ""),
		BaseURL: envDefault("XPYUN_BASE_URL", "https://open.xpyun.net/api/openapi"),
	}
}
