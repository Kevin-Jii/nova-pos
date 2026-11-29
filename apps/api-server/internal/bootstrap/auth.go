package bootstrap

import (
	"context"
	"os"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type AuthConfig struct {
	Issuer           string
	Audience         string
	PlatformAudience string
	Secret           string
	AccessTTL        time.Duration
	RefreshTTL       time.Duration
}

// LoadAuthConfig 读取鉴权配置。仅允许本地开发使用已提交的密钥。生产进程必须通过密钥存储提供
// NOVA_POS_AUTH_SECRET。
func LoadAuthConfig(ctx context.Context) (AuthConfig, error) {
	var config AuthConfig
	config.Issuer = strings.TrimSpace(g.Cfg().MustGet(ctx, "auth.issuer").String())
	config.Audience = strings.TrimSpace(g.Cfg().MustGet(ctx, "auth.audience").String())
	config.PlatformAudience = strings.TrimSpace(g.Cfg().MustGet(ctx, "auth.platformAudience").String())

	accessTTL, err := time.ParseDuration(g.Cfg().MustGet(ctx, "auth.accessTTL").String())
	if err != nil {
		return config, gerror.Wrap(err, "解析auth.accessTTL")
	}
	refreshTTL, err := time.ParseDuration(g.Cfg().MustGet(ctx, "auth.refreshTTL").String())
	if err != nil {
		return config, gerror.Wrap(err, "解析auth.refreshTTL")
	}
	config.AccessTTL = accessTTL
	config.RefreshTTL = refreshTTL
	config.Secret = strings.TrimSpace(os.Getenv("NOVA_POS_AUTH_SECRET"))
	if config.Secret == "" {
		environment := strings.ToLower(envDefault("NOVA_POS_ENV", "development"))
		if environment != "development" {
			return config, gerror.New("非开发环境必须设置 NOVA_POS_AUTH_SECRET")
		}
		config.Secret = g.Cfg().MustGet(ctx, "auth.developmentOnlySecret").String()
	}
	if config.Issuer == "" || config.Audience == "" || config.PlatformAudience == "" {
		return config, gerror.New("认证令牌签发者和受众不能为空")
	}
	if config.Audience == config.PlatformAudience {
		return config, gerror.New("租户令牌与平台令牌必须使用不同受众")
	}
	if len(config.Secret) < 32 {
		return config, gerror.New("认证密钥必须至少包含 32 字节")
	}
	return config, nil
}
