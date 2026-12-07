package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// persistedSession 是写入本地配置目录的会话快照，用于应用重启后恢复登录。
type persistedSession struct {
	BaseURL      string    `json:"baseURL"`
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	AccessExpiry time.Time `json:"accessExpiry"`
	StoreID      string    `json:"storeId"`
	TenantID     string    `json:"tenantId"`
	Kind         string    `json:"kind"`
	User         UserDTO   `json:"user"`
}

var sessionConfigDir = os.UserConfigDir

// sessionFilePath 返回本地会话文件的完整路径。
func sessionFilePath() (string, error) {
	dir, err := sessionConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nova-pos", "session.json"), nil
}

// persistSession 把当前会话写入本地文件；没有刷新令牌时删除旧文件。持久化失败不影响业务流程。
func (c *CloudClient) persistSession() {
	c.mu.RLock()
	snapshot := persistedSession{
		BaseURL:      c.baseURL,
		AccessToken:  c.accessToken,
		RefreshToken: c.refreshToken,
		AccessExpiry: c.accessExpiry,
		StoreID:      c.storeID,
		TenantID:     c.tenantID,
		Kind:         string(c.kind),
		User:         c.user,
	}
	c.mu.RUnlock()
	if snapshot.RefreshToken == "" {
		c.clearPersistedSession()
		return
	}
	path, err := sessionFilePath()
	if err != nil {
		return
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return
	}
	_ = os.Chmod(path, 0o600)
}

// clearPersistedSession 删除本地会话文件，文件不存在时不报错。
func (c *CloudClient) clearPersistedSession() {
	path, err := sessionFilePath()
	if err != nil {
		return
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
}

// RestoreSession 从本地文件恢复上次登录会话；文件不存在、损坏或服务器地址不一致时保持未登录。
func (c *CloudClient) RestoreSession() {
	path, err := sessionFilePath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var saved persistedSession
	if err := json.Unmarshal(data, &saved); err != nil {
		return
	}
	if saved.RefreshToken == "" || saved.Kind == "" {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if saved.BaseURL != "" && saved.BaseURL != c.baseURL {
		return
	}
	c.accessToken = saved.AccessToken
	c.refreshToken = saved.RefreshToken
	c.accessExpiry = saved.AccessExpiry
	c.storeID = saved.StoreID
	c.tenantID = saved.TenantID
	c.kind = sessionKind(saved.Kind)
	c.user = saved.User
}
