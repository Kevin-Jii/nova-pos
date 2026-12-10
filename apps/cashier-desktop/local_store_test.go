package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicWriteAndPendingRoundTrip(t *testing.T) {
	dir := t.TempDir()
	original := sessionConfigDir
	sessionConfigDir = func() (string, error) { return dir, nil }
	defer func() { sessionConfigDir = original }()

	path := filepath.Join(dir, "nova-pos", "probe.json")
	if err := atomicWriteFile(path, []byte(`{"ok":true}`)); err != nil {
		t.Fatalf("atomicWriteFile: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != `{"ok":true}` {
		t.Fatalf("read back = %q, err=%v", data, err)
	}
	// 覆盖写不留临时文件。
	if err := atomicWriteFile(path, []byte(`{"ok":false}`)); err != nil {
		t.Fatalf("atomicWriteFile overwrite: %v", err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			t.Fatalf("残留临时文件 %s", entry.Name())
		}
	}

	client := NewCloudClient()
	client.pendingTableSale = &pendingTableSale{fingerprint: "fp-1", orderKey: "key-1"}
	client.pendingCashPayment = &pendingMutation{fingerprint: "fp-2", key: "key-2"}
	client.persistPending()

	restored := NewCloudClient()
	restored.RestorePending()
	if restored.pendingTableSale == nil || restored.pendingTableSale.orderKey != "key-1" {
		t.Fatalf("pendingTableSale 未恢复：%+v", restored.pendingTableSale)
	}
	if restored.pendingCashPayment == nil || restored.pendingCashPayment.key != "key-2" {
		t.Fatalf("pendingCashPayment 未恢复：%+v", restored.pendingCashPayment)
	}
	if !restored.HasUnconfirmedPending() {
		t.Fatal("HasUnconfirmedPending 应为 true")
	}

	// 快照串店不回退。
	client.persistSnapshot("cashier-data.json", "store-1", map[string]string{"menu": "m1"})
	var cached map[string]string
	if !client.loadSnapshot("cashier-data.json", "store-1", &cached) || cached["menu"] != "m1" {
		t.Fatalf("同店快照未读回：%v", cached)
	}
	if client.loadSnapshot("cashier-data.json", "store-2", &cached) {
		t.Fatal("串店快照不应读回")
	}
}
