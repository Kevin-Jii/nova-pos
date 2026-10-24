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
	Issuer     string
	Audience   string
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

// LoadAuthConfig permits a checked-in secret only for local development. A
// production process must provide NOVA_POS_AUTH_SECRET through its secret store.
func LoadAuthConfig(ctx context.Context) (AuthConfig, error) {
	var config AuthConfig
	config.Issuer = strings.TrimSpace(g.Cfg().MustGet(ctx, "auth.issuer").String())
	config.Audience = strings.TrimSpace(g.Cfg().MustGet(ctx, "auth.audience").String())

	accessTTL, err := time.ParseDuration(g.Cfg().MustGet(ctx, "auth.accessTTL").String())
	if err != nil {
		return config, gerror.Wrap(err, "parse auth.accessTTL")
	}
	refreshTTL, err := time.ParseDuration(g.Cfg().MustGet(ctx, "auth.refreshTTL").String())
	if err != nil {
		return config, gerror.Wrap(err, "parse auth.refreshTTL")
	}
	config.AccessTTL = accessTTL
	config.RefreshTTL = refreshTTL
	config.Secret = strings.TrimSpace(os.Getenv("NOVA_POS_AUTH_SECRET"))
	if config.Secret == "" {
		environment := strings.ToLower(envDefault("NOVA_POS_ENV", "development"))
		if environment != "development" {
			return config, gerror.New("NOVA_POS_AUTH_SECRET is required outside development")
		}
		config.Secret = g.Cfg().MustGet(ctx, "auth.developmentOnlySecret").String()
	}
	if config.Issuer == "" || config.Audience == "" {
		return config, gerror.New("auth issuer and audience are required")
	}
	if len(config.Secret) < 32 {
		return config, gerror.New("auth secret must contain at least 32 bytes")
	}
	return config, nil
}
