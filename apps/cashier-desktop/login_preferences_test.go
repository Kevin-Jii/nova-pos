package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoginPreferencesRoundTrip 验证登录偏好可以保存后再完整读取回来。
func TestLoginPreferencesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	loginPreferencesConfigDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { loginPreferencesConfigDir = os.UserConfigDir })

	app := NewApp()
	saved := LoginPreferencesDTO{
		Remember: true,
		BaseURL:  " http://127.0.0.1:8000 ",
		Username: " cashier01 ",
		Password: "secret",
	}
	if err := app.SaveLoginPreferences(saved); err != nil {
		t.Fatalf("SaveLoginPreferences() error = %v", err)
	}

	path := filepath.Join(dir, "nova-pos", "login-preferences.json")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("saved file: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("saved file mode = %o, want 0600", info.Mode().Perm())
	}

	got, err := app.LoadLoginPreferences()
	if err != nil {
		t.Fatalf("LoadLoginPreferences() error = %v", err)
	}
	if !got.Remember || got.BaseURL != "http://127.0.0.1:8000" || got.Username != "cashier01" || got.Password != "secret" {
		t.Fatalf("LoadLoginPreferences() = %+v", LoginPreferencesDTO{Remember: got.Remember, BaseURL: got.BaseURL, Username: got.Username, Password: "[redacted]"})
	}
}

// TestLoadLoginPreferencesMissingFile 验证偏好文件不存在时加载返回空设置且不报错。
func TestLoadLoginPreferencesMissingFile(t *testing.T) {
	dir := t.TempDir()
	loginPreferencesConfigDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { loginPreferencesConfigDir = os.UserConfigDir })

	got, err := NewApp().LoadLoginPreferences()
	if err != nil {
		t.Fatalf("LoadLoginPreferences() error = %v", err)
	}
	if got != (LoginPreferencesDTO{}) {
		t.Fatalf("LoadLoginPreferences() = %+v, want empty", got)
	}
}

// TestSaveLoginPreferencesClearsFileWhenUnchecked 验证取消记住登录时会删除已保存的偏好文件。
func TestSaveLoginPreferencesClearsFileWhenUnchecked(t *testing.T) {
	dir := t.TempDir()
	loginPreferencesConfigDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { loginPreferencesConfigDir = os.UserConfigDir })

	app := NewApp()
	if err := app.SaveLoginPreferences(LoginPreferencesDTO{Remember: true, Username: "cashier01", Password: "secret"}); err != nil {
		t.Fatalf("SaveLoginPreferences() error = %v", err)
	}
	if err := app.SaveLoginPreferences(LoginPreferencesDTO{Remember: false, Username: "cashier01", Password: "secret"}); err != nil {
		t.Fatalf("clear SaveLoginPreferences() error = %v", err)
	}

	path := filepath.Join(dir, "nova-pos", "login-preferences.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("preferences file still present after uncheck, err=%v", err)
	}
	got, err := app.LoadLoginPreferences()
	if err != nil {
		t.Fatalf("LoadLoginPreferences() error = %v", err)
	}
	if got != (LoginPreferencesDTO{}) {
		t.Fatalf("LoadLoginPreferences() after clear = %+v, want empty", got)
	}
}
