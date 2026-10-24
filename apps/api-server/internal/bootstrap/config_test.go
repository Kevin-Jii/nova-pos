package bootstrap

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
)

func TestLoadAuthConfigRequiresProductionSecret(t *testing.T) {
	t.Setenv("NOVA_POS_ENV", "production")
	t.Setenv("NOVA_POS_AUTH_SECRET", "")
	if _, err := LoadAuthConfig(context.Background()); err == nil {
		t.Fatal("production accepted development-only auth secret")
	}
}

func TestLoadAuthConfigUsesEnvironmentSecret(t *testing.T) {
	t.Setenv("NOVA_POS_ENV", "production")
	t.Setenv("NOVA_POS_AUTH_SECRET", "production-secret-with-at-least-32-bytes")
	config, err := LoadAuthConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if config.Secret != "production-secret-with-at-least-32-bytes" {
		t.Fatal("environment auth secret was not used")
	}
}

func TestInitConfigRejectsMissingApolloSettings(t *testing.T) {
	t.Setenv("CONFIG_PROVIDER", "apollo")
	t.Setenv("APOLLO_APP_ID", "")
	t.Setenv("APOLLO_META_ADDR", "")
	if err := InitConfig(context.Background()); err == nil {
		t.Fatal("missing Apollo settings must fail startup")
	}
}

func TestInitConfigFileMode(t *testing.T) {
	t.Setenv("CONFIG_PROVIDER", "file")
	original := g.Cfg().GetAdapter()
	if err := InitConfig(context.Background()); err != nil {
		t.Fatal(err)
	}
	if g.Cfg().GetAdapter() != original {
		t.Fatal("file mode replaced the existing file adapter")
	}
}

func TestInitConfigLoadsRemoteConfiguration(t *testing.T) {
	var endpoint string
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/services/config":
			_ = json.NewEncoder(w).Encode([]map[string]string{{"appName": "apollo-configservice", "instanceId": "test", "homepageUrl": endpoint}})
		case "/configfiles/json/nova-pos-api/default/application":
			_ = json.NewEncoder(w).Encode(map[string]string{"server.address": ":19080", "logger.level": "warning"})
		case "/notifications/v2":
			// Keep the SDK's long poll idle until the mock server is closed.
			<-r.Context().Done()
		default:
			http.NotFound(w, r)
		}
	}))
	endpoint = mock.URL
	defer mock.Close()
	defer mock.CloseClientConnections()
	t.Setenv("CONFIG_PROVIDER", "apollo")
	t.Setenv("APOLLO_APP_ID", "nova-pos-api")
	t.Setenv("APOLLO_META_ADDR", endpoint)
	t.Setenv("APOLLO_CLUSTER", "default")
	t.Setenv("APOLLO_NAMESPACE", "application")
	t.Setenv("APOLLO_ACCESS_KEY", "")
	original := g.Cfg().GetAdapter()
	t.Cleanup(func() { g.Cfg().SetAdapter(original) })
	ctx := context.Background()
	if err := InitConfig(ctx); err != nil {
		t.Fatal(err)
	}
	if got := g.Cfg().MustGet(ctx, "server.address").String(); got != ":19080" {
		t.Fatalf("remote server.address = %q", got)
	}
	if got := g.Cfg().MustGet(ctx, "logger.level").String(); got != "warning" {
		t.Fatalf("remote logger.level = %q", got)
	}
}
