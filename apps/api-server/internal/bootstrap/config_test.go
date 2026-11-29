package bootstrap

import (
	"context"
	"testing"
)

// TestLoadAuthConfigRequiresProductionSecret 验证生产环境未提供认证密钥时加载失败。
func TestLoadAuthConfigRequiresProductionSecret(t *testing.T) {
	t.Setenv("NOVA_POS_ENV", "production")
	t.Setenv("NOVA_POS_AUTH_SECRET", "")
	if _, err := LoadAuthConfig(context.Background()); err == nil {
		t.Fatal("测试未通过")
	}
}

// TestLoadAuthConfigUsesEnvironmentSecret 验证会使用环境变量中的认证密钥。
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
