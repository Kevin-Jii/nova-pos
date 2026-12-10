package main

import (
	"bufio"
	"context"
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
		connected, err := c.streamStoreEvents(ctx, baseURL, token, storeID)
		if connected {
			backoff = time.Second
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

// streamStoreEvents 建立一次 SSE 连接并逐条转发事件，连接结束返回是否曾经连通。
func (c *CloudClient) streamStoreEvents(ctx context.Context, baseURL, token, storeID string) (bool, error) {
	url := strings.TrimSuffix(baseURL, "/") + apiBasePath + "/stores/" + storeID + "/events"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "text/event-stream")
	client := &http.Client{} // 长连接不设总超时，靠心跳与断开感知
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, nil
	}
	c.emitStoreEvent("connected")
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 64*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "event:") {
			c.emitStoreEvent(strings.TrimSpace(strings.TrimPrefix(line, "event:")))
		}
	}
	return true, scanner.Err()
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

