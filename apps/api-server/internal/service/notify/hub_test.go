package notify

import "testing"

func TestHubPublishMatchesTenantAndStore(t *testing.T) {
	hub := NewHub()
	chA, cancelA := hub.Subscribe("tenant-1", "store-1")
	defer cancelA()
	chB, cancelB := hub.Subscribe("tenant-1", "store-2")
	defer cancelB()
	chC, cancelC := hub.Subscribe("tenant-2", "store-1")
	defer cancelC()

	hub.Publish(Event{Type: EventScanOrder, TenantID: "tenant-1", StoreID: "store-1", OrderID: "order-1"})
	if got := <-chA; got.Type != EventScanOrder || got.OrderID != "order-1" {
		t.Fatalf("store-1 订阅者收到 %+v", got)
	}
	select {
	case got := <-chB:
		t.Fatalf("store-2 不应收到 store-1 事件：%+v", got)
	default:
	}
	select {
	case got := <-chC:
		t.Fatalf("tenant-2 不应收到 tenant-1 事件：%+v", got)
	default:
	}

	// StoreID 为空时广播给该租户全部订阅者。
	hub.Publish(Event{Type: EventFloorChanged, TenantID: "tenant-1"})
	if got := <-chA; got.Type != EventFloorChanged {
		t.Fatalf("广播 store-1 收到 %+v", got)
	}
	if got := <-chB; got.Type != EventFloorChanged {
		t.Fatalf("广播 store-2 收到 %+v", got)
	}
}
