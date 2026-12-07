package bootstrap

import (
	"encoding/base64"
	"fmt"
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

// LoadPaySecretKey 读取支付配置加密主密钥（环境变量 NOVA_PAY_SECRET_KEY，
// base64 编码的 32 字节）。未设置时返回 nil, nil：支付配置仍可保存非密钥字段，
// 但保存或读取租户 APIv3 密钥会被拒绝。格式错误时返回错误以阻止带病启动。
func LoadPaySecretKey() ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("NOVA_PAY_SECRET_KEY"))
	if raw == "" {
		return nil, nil
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, fmt.Errorf("NOVA_PAY_SECRET_KEY 不是合法的 base64：%w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("NOVA_PAY_SECRET_KEY 必须为 32 字节，当前 %d 字节", len(key))
	}
	return key, nil
}

// WechatMiniConfig 是平台小程序的服务端接口配置（平台级单例小程序，全体租户共用）。
type WechatMiniConfig struct {
	AppID      string
	Secret     string
	EnvVersion string // release / trial / develop，默认 release
	LaunchPage string // 扫码打开页，默认 pages/launch/index
}

// Configured 判断小程序凭据是否齐全；未配置时桌码小程序码生成不可用（其余功能不受影响）。
func (c WechatMiniConfig) Configured() bool {
	return strings.TrimSpace(c.AppID) != "" && strings.TrimSpace(c.Secret) != ""
}

// LoadWechatMiniConfig 从环境变量加载平台小程序配置
// （NOVA_WX_MINI_APPID / NOVA_WX_MINI_SECRET / NOVA_WX_MINI_ENV_VERSION / NOVA_WX_MINI_LAUNCH_PAGE）。
func LoadWechatMiniConfig() WechatMiniConfig {
	return WechatMiniConfig{
		AppID:      envDefault("NOVA_WX_MINI_APPID", ""),
		Secret:     envDefault("NOVA_WX_MINI_SECRET", ""),
		EnvVersion: envDefault("NOVA_WX_MINI_ENV_VERSION", "release"),
		LaunchPage: envDefault("NOVA_WX_MINI_LAUNCH_PAGE", "pages/launch/index"),
	}
}

// WechatPushConfig 是消息推送配置：小程序与公众号各一份（Token/EncodingAESKey 与各自
// 微信后台「消息推送配置」填写的一致）。小程序 AppID 复用 NOVA_WX_MINI_APPID。
type WechatPushConfig struct {
	MiniProgram     WechatPushApp
	OfficialAccount WechatPushApp
}

// WechatPushApp 是单个应用的推送凭据。
type WechatPushApp struct {
	AppID          string
	Token          string
	EncodingAESKey string
}

// Configured 判断该应用的推送配置是否齐全。
func (c WechatPushApp) Configured() bool {
	return strings.TrimSpace(c.AppID) != "" && strings.TrimSpace(c.Token) != "" && strings.TrimSpace(c.EncodingAESKey) != ""
}

// LoadWechatPushConfig 从环境变量加载消息推送配置
// （NOVA_WX_MINI_PUSH_TOKEN / NOVA_WX_MINI_PUSH_AES_KEY / NOVA_WX_OA_APPID / NOVA_WX_OA_PUSH_TOKEN / NOVA_WX_OA_PUSH_AES_KEY）。
func LoadWechatPushConfig() WechatPushConfig {
	return WechatPushConfig{
		MiniProgram: WechatPushApp{
			AppID:          envDefault("NOVA_WX_MINI_APPID", ""),
			Token:          envDefault("NOVA_WX_MINI_PUSH_TOKEN", ""),
			EncodingAESKey: envDefault("NOVA_WX_MINI_PUSH_AES_KEY", ""),
		},
		OfficialAccount: WechatPushApp{
			AppID:          envDefault("NOVA_WX_OA_APPID", ""),
			Token:          envDefault("NOVA_WX_OA_PUSH_TOKEN", ""),
			EncodingAESKey: envDefault("NOVA_WX_OA_PUSH_AES_KEY", ""),
		},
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
