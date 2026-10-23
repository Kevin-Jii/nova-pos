// Package bootstrap initializes configuration before framework components are created.
package bootstrap

import (
	"context"
	"net/url"
	"os"
	"strings"

	"github.com/gogf/gf/contrib/config/apollo/v2"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// InitConfig uses Apollo by default. File mode must be selected explicitly for
// offline development; a failed Apollo connection never falls back to local files.
func InitConfig(ctx context.Context) error {
	switch envDefault("CONFIG_PROVIDER", "apollo") {
	case "file":
		return nil
	case "apollo":
		config, err := apolloConfigFromEnv()
		if err != nil {
			return err
		}
		adapter, err := apollo.New(ctx, config)
		if err != nil {
			// The upstream error includes the entire configuration, including Secret.
			// Do not propagate it to startup logs.
			return gerror.New("Apollo initialization failed; check connectivity, published namespace and access key")
		}
		address, err := adapter.Get(ctx, "server.address")
		if err != nil || address == nil || strings.TrimSpace(g.NewVar(address).String()) == "" {
			return gerror.New("Apollo configuration must contain server.address")
		}
		g.Cfg().SetAdapter(adapter)
		return nil
	default:
		return gerror.New("CONFIG_PROVIDER must be apollo or file")
	}
}

func apolloConfigFromEnv() (apollo.Config, error) {
	config := apollo.Config{
		AppID:             strings.TrimSpace(os.Getenv("APOLLO_APP_ID")),
		IP:                strings.TrimSpace(os.Getenv("APOLLO_META_ADDR")),
		Cluster:           envDefault("APOLLO_CLUSTER", "default"),
		NamespaceName:     envDefault("APOLLO_NAMESPACE", "application"),
		Secret:            os.Getenv("APOLLO_ACCESS_KEY"),
		SyncServerTimeout: 5, // Seconds per synchronous request, not total startup time.
		MustStart:         true,
		Watch:             true,
		IsBackupConfig:    false,
	}
	if config.AppID == "" || config.IP == "" {
		return config, gerror.New("Apollo requires APOLLO_APP_ID and APOLLO_META_ADDR")
	}
	endpoint, err := url.Parse(config.IP)
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.User != nil {
		return config, gerror.New("APOLLO_META_ADDR must be an HTTP(S) URL without user credentials")
	}
	// This application uses one properties namespace with dotted GoFrame keys.
	if strings.Contains(config.NamespaceName, ",") || strings.Contains(config.NamespaceName, "/") || strings.Contains(config.NamespaceName, "\\") {
		return config, gerror.New("APOLLO_NAMESPACE must name a single properties namespace")
	}
	if strings.Contains(config.NamespaceName, ".") && !strings.HasSuffix(config.NamespaceName, ".properties") {
		return config, gerror.New("APOLLO_NAMESPACE must use properties format")
	}
	return config, nil
}

func envDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
