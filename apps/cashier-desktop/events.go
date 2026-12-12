package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// 门店事件订阅：与云端保持一条 SSE 长连接，服务端在扫码下单/加菜/收款/桌台变更时
// 主动推送，替代前端轮询。断线自动重连（退避），重连成功通知前端全量刷新楼面。

// SetStoreEventHandler 设置事件回调（App 装配时注入，转发为 Wails 事件给前端）。
func (c *CloudClient) SetStoreEventHandler(handler func(eventType string)) {
	c.mu.Lock()
	c.onStoreEvent = handler
	c.mu.Unlock()
}

// StartEventSubscription 启动订阅循环，应用生命周期内只启动一次。
func (c *CloudClient) StartEventSubscription(ctx context.Context) {
	c.eventsOnce.Do(func() {
		go c.eventLoop(ctx)
	})
}

func (c *CloudClient) emitStoreEvent(eventType string) {
	c.mu.RLock()
	handler := c.onStoreEvent
	c.mu.RUnlock()
	if handler != nil {
		handler(eventType)
	}
}

func (c *CloudClient) eventLoop(ctx context.Context) {
	backoff := time.Second
	expiredNotifiedToken := ""
	for {
		if ctx.Err() != nil {
			return
		}
		c.mu.RLock()
		baseURL, token, storeID := c.baseURL, c.accessToken, c.storeID
		c.mu.RUnlock()
		if baseURL == "" || token == "" || storeID == "" {
			// 未登录或未选店：等会话就绪再连。
			if !sleepContext(ctx, 2*time.Second) {
				return
			}
			continue
		}
		connected, status, err := c.streamStoreEvents(ctx, baseURL, token, storeID)
		if connected {
			backoff = time.Second
			expiredNotifiedToken = ""
		}
		if status == http.StatusUnauthorized {
			// 订阅连接不走 request()，401 时自己刷新一次再重连；
			// 刷新也失败说明 token 已过期，通知前端弹窗跳登录（同一 token 只通知一次）。
			if c.refreshAccessToken(ctx, token) {
				backoff = time.Second
				continue
			}
			if expiredNotifiedToken != token {
				expiredNotifiedToken = token
				c.emitStoreEvent("session_expired")
			}
		}
		_ = err
		if !sleepContext(ctx, backoff) {
			return
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

// streamStoreEvents 建立一次 SSE 连接并逐条转发事件，连接结束返回是否曾经连通与 HTTP 状态码。
func (c *CloudClient) streamStoreEvents(ctx context.Context, baseURL, token, storeID string) (bool, int, error) {
	url := strings.TrimSuffix(baseURL, "/") + apiBasePath + "/stores/" + storeID + "/events"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "text/event-stream")
	client := &http.Client{} // 长连接不设总超时，靠心跳与断开感知
	resp, err := client.Do(req)
	if err != nil {
		return false, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, resp.StatusCode, nil
	}
	c.emitStoreEvent("connected")
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 64*1024)
	eventType := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "event:") {
			eventType = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			if eventType == "app_release" {
				// 新版本发布广播：查最新版本并弹更新提示，不刷楼面。
				go c.checkAndEmitUpdate(ctx)
			} else if eventType != "system_hello" {
				c.emitStoreEvent(eventType)
			}
			continue
		}
		if eventType == "system_hello" && strings.HasPrefix(line, "data:") {
			c.handleSystemHello(strings.TrimSpace(strings.TrimPrefix(line, "data:")))
			eventType = ""
		}
	}
	return true, http.StatusOK, scanner.Err()
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}


// handleSystemHello 处理服务版本握手：bootId 变化说明服务已重启，
// 通知前端全局弹窗「系统有更新，请重新登录」；桌面有新版时通知更新。
func (c *CloudClient) handleSystemHello(payload string) {
	var info SystemVersionDTO
	if err := json.Unmarshal([]byte(payload), &info); err != nil {
		return
	}
	c.mu.Lock()
	previous := c.lastBootID
	c.lastBootID = info.BootID
	c.mu.Unlock()
	if previous != "" && info.BootID != "" && previous != info.BootID {
		c.emitStoreEvent("system_restarted")
	}
	if compareVersions(info.DesktopLatestVersion, AppVersion) > 0 && info.DesktopDownloadURL != "" {
		update := UpdateCheckDTO{
			CurrentVersion: AppVersion,
			LatestVersion:  info.DesktopLatestVersion,
			HasUpdate:      true,
			DownloadURL:    info.DesktopDownloadURL,
			ReleaseNotes:   info.DesktopReleaseNotes,
			ServerVersion:  info.ServerVersion,
		}
		if encoded, err := json.Marshal(update); err == nil {
			c.emitStoreEvent("update_available:" + string(encoded))
		}
	}
}

// checkAndEmitUpdate 查询最新版本，有更新时通知前端弹更新弹窗。
func (c *CloudClient) checkAndEmitUpdate(ctx context.Context) {
	update, err := c.CheckForUpdate(ctx)
	if err != nil || !update.HasUpdate {
		return
	}
	if encoded, err := json.Marshal(update); err == nil {
		c.emitStoreEvent("update_available:" + string(encoded))
	}
}
