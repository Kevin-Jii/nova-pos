package bootstrap

import (
	"context"
	"testing"
)

func TestLoadAuthConfigRequiresProductionSecret(t *testing.T) {
	t.Setenv("NOVA_POS_ENV", "production")
	t.Setenv("NOVA_POS_AUTH_SECRET", "")
	if _, err := LoadAuthConfig(context.Background()); err == nil {
		t.Fatal("测试未通过")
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
		t.Fatal("测试未通过")
	}
}
