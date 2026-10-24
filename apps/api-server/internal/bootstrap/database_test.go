package bootstrap

import (
	"testing"

	"github.com/gogf/gf/v2/database/gdb"
)

func TestInitDatabaseConfigFromEnvironment(t *testing.T) {
	original := gdb.GetConfig(gdb.DefaultGroupName)
	t.Cleanup(func() { gdb.SetConfigGroup(gdb.DefaultGroupName, original) })
	t.Setenv("NOVA_POS_DATABASE_DSN", "user:pass@tcp(127.0.0.1:3306)/nova_pos?parseTime=true")
	if err := InitDatabaseConfig(); err != nil {
		t.Fatal(err)
	}
	config := gdb.GetConfig(gdb.DefaultGroupName)
	if len(config) != 1 || config[0].Type != "mysql" || config[0].Host != "127.0.0.1" ||
		config[0].Port != "3306" || config[0].User != "user" || config[0].Name != "nova_pos" ||
		config[0].Extra != "parseTime=true" {
		t.Fatalf("unexpected database config: %#v", config)
	}
}

func TestInitDatabaseConfigRejectsGoFramePrefix(t *testing.T) {
	t.Setenv("NOVA_POS_DATABASE_DSN", "mysql:user:pass@tcp(127.0.0.1:3306)/nova_pos")
	if err := InitDatabaseConfig(); err == nil {
		t.Fatal("prefixed DSN was accepted")
	}
}
