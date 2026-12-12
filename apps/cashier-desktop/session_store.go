package main

import (
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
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
	// 原子写：断电不产生半截会话文件，重启后仍能恢复登录。
	_ = atomicWriteFile(path, data)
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

// RestoreSession 从本地文件恢复上次登录会话（含服务器地址与已选门店）；文件不存在或损坏时保持未登录。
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
	// 恢复保存的服务器地址：此前只比对不恢复，用非默认地址（如服务器域名）
	// 登录后重启会因地址不一致整段丢弃会话，表现为每次都要重新登录选门店。
	if saved.BaseURL != "" {
		u, err := url.Parse(strings.TrimSpace(saved.BaseURL))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return
		}
		host := u.Hostname()
		ip := net.ParseIP(host)
		isLoopback := strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
		if u.Scheme == "http" && !isLoopback {
			return
		}
		c.mu.Lock()
		c.baseURL = strings.TrimRight(u.String(), "/")
		c.mu.Unlock()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.accessToken = saved.AccessToken
	c.refreshToken = saved.RefreshToken
	c.accessExpiry = saved.AccessExpiry
	c.storeID = saved.StoreID
	c.tenantID = saved.TenantID
	c.kind = sessionKind(saved.Kind)
	c.user = saved.User
}
