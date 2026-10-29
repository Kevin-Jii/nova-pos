package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadLocalEnvironmentOverridesProcessEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("DB_HOST=local-db.example.com\nDB_PASSWORD='local-secret!value'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DB_HOST", "deployment-db.example.com")
	t.Setenv("DB_PASSWORD", "deployment-secret")

	if err := loadLocalEnvironment(path); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("DB_HOST"); got != "local-db.example.com" {
		t.Fatalf("DB_HOST = %q", got)
	}
	if got := os.Getenv("DB_PASSWORD"); got != "local-secret!value" {
		t.Fatalf("DB_PASSWORD was not loaded from local file")
	}
}

func TestLoadLocalEnvironmentAllowsMissingFile(t *testing.T) {
	if err := loadLocalEnvironment(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Fatal(err)
	}
}

func TestLoadLocalEnvironmentRejectsInvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("INVALID='unterminated\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := loadLocalEnvironment(path); err == nil {
		t.Fatal("invalid .env was accepted")
	}
}
