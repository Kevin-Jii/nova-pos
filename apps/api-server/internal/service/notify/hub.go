// Package notify 是进程内事件中心：业务变更时发布事件，收银台通过 SSE 长连接订阅，
// 替代前端轮询。单实例部署下进程内分发足够；多实例时再换 Redis 等跨进程通道，
// 发布/订阅接口保持不变。
package notify

import "sync"

// 事件类型。收银台收到任意事件都刷新楼面，scan_order 额外响铃。
var (
	// EventScanOrder 顾客扫码新单或加菜。
	EventScanOrder = "scan_order"
	// EventFloorChanged 桌台/订单/收款状态变化，楼面需要刷新。
	EventFloorChanged = "floor_changed"
	// EventAppRelease 桌面端发布了新版本，桥接查最新版本后弹更新提示。
	EventAppRelease = "app_release"
)

// Event 是一次业务变更通知。StoreID 为空时广播给该租户全部订阅者
// （微信回调等只有租户上下文的发布点）。
type Event struct {
	Type     string `json:"type"`
	TenantID string `json:"-"`
	StoreID  string `json:"storeId,omitempty"`
	OrderID  string `json:"orderId,omitempty"`
}

type subscriber struct {
	tenantID string
	storeID  string
	ch       chan Event
}

// Hub 是事件分发中心。发布不阻塞：订阅者消费太慢时丢弃事件，
// 收银台重连时会全量刷新楼面，不依赖事件不丢。
type Hub struct {
	mu   sync.RWMutex
	subs map[*subscriber]struct{}
}

// NewHub 构造事件中心。
func NewHub() *Hub {
	return &Hub{subs: make(map[*subscriber]struct{})}
}

// Subscribe 订阅某租户某门店的事件，返回事件通道与退订函数。
func (h *Hub) Subscribe(tenantID, storeID string) (<-chan Event, func()) {
	sub := &subscriber{tenantID: tenantID, storeID: storeID, ch: make(chan Event, 16)}
	h.mu.Lock()
	h.subs[sub] = struct{}{}
	h.mu.Unlock()
	return sub.ch, func() {
		h.mu.Lock()
		delete(h.subs, sub)
		h.mu.Unlock()
	}
}

// Publish 向匹配的订阅者分发事件，不阻塞发布方。
func (h *Hub) Publish(event Event) {
	if h == nil || event.TenantID == "" {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for sub := range h.subs {
		if sub.tenantID != event.TenantID {
			continue
		}
		if event.StoreID != "" && sub.storeID != event.StoreID {
			continue
		}
		select {
		case sub.ch <- event:
		default:
		}
	}
}

// PublishAll 向全部订阅者广播事件（版本发布等全局通知），不阻塞发布方。
func (h *Hub) PublishAll(event Event) {
	if h == nil {
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for sub := range h.subs {
		select {
		case sub.ch <- event:
		default:
		}
	}
}
