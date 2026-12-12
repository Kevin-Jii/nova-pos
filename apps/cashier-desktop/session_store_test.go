package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRestoreSessionAdoptsSavedBaseURLAndStore(t *testing.T) {
	dir := t.TempDir()
	original := sessionConfigDir
	sessionConfigDir = func() (string, error) { return dir, nil }
	defer func() { sessionConfigDir = original }()

	saved := persistedSession{
		BaseURL:      "https://tower.usove.online",
		AccessToken:  "access-1",
		RefreshToken: "refresh-1",
		AccessExpiry: time.Now().Add(time.Hour),
		StoreID:      "store-1",
		TenantID:     "tenant-1",
		Kind:         string(sessionKindTenant),
	}
	data, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "nova-pos", "session.json")
	if err := atomicWriteFile(path, data); err != nil {
		t.Fatal(err)
	}
	_ = os.Chmod(path, 0o600)

	client := NewCloudClient() // 默认本机地址，与保存的服务器地址不同
	client.RestoreSession()
	if client.baseURL != "https://tower.usove.online" {
		t.Fatalf("baseURL = %q, want saved server URL", client.baseURL)
	}
	session := client.GetSession()
	if !session.Authenticated || session.StoreID != "store-1" {
		t.Fatalf("session = %+v, want authenticated with store-1", session)
	}
}
