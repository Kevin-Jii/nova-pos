package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// LoginPreferencesDTO is the locally saved login form state.
type LoginPreferencesDTO struct {
	Remember bool   `json:"remember"`
	BaseURL  string `json:"baseURL"`
	Username string `json:"username"`
	Password string `json:"password"`
}

var loginPreferencesConfigDir = os.UserConfigDir

// loginPreferencesFile 返回登录偏好设置 JSON 文件的完整路径。
func loginPreferencesFile() (string, error) {
	dir, err := loginPreferencesConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nova-pos", "login-preferences.json"), nil
}

// LoadLoginPreferences 从本地配置目录读取已保存的登录偏好，文件不存在时返回空设置。
func (a *App) LoadLoginPreferences() (LoginPreferencesDTO, error) {
	path, err := loginPreferencesFile()
	if err != nil {
		return LoginPreferencesDTO{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return LoginPreferencesDTO{}, nil
	}
	if err != nil {
		return LoginPreferencesDTO{}, err
	}
	var prefs LoginPreferencesDTO
	if err := json.Unmarshal(data, &prefs); err != nil {
		return LoginPreferencesDTO{}, err
	}
	if !prefs.Remember {
		return LoginPreferencesDTO{}, nil
	}
	return prefs, nil
}

// SaveLoginPreferences 把登录偏好写入本地配置目录；取消记住时删除已保存的文件。
func (a *App) SaveLoginPreferences(in LoginPreferencesDTO) error {
	path, err := loginPreferencesFile()
	if err != nil {
		return err
	}
	if !in.Remember {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	payload := LoginPreferencesDTO{
		Remember: true,
		BaseURL:  strings.TrimSpace(in.BaseURL),
		Username: strings.TrimSpace(in.Username),
		Password: in.Password,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}
