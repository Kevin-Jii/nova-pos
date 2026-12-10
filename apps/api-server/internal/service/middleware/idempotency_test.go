package middleware

import "testing"

func TestIdempotencyScopeBindsCallerAndRequest(t *testing.T) {
	base := idempotencyScope("Bearer a", "POST", "/nova/pos/v1/stores/s1/orders", "key-1")
	if base != idempotencyScope("Bearer a", "POST", "/nova/pos/v1/stores/s1/orders", "key-1") {
		t.Fatal("相同作用域应产生相同哈希")
	}
	if base == idempotencyScope("Bearer b", "POST", "/nova/pos/v1/stores/s1/orders", "key-1") {
		t.Fatal("不同调用方不应共享幂等作用域")
	}
	if base == idempotencyScope("Bearer a", "POST", "/nova/pos/v1/stores/s1/orders", "key-2") {
		t.Fatal("不同幂等键不应共享作用域")
	}
	if idempotencyRequestHash([]byte(`{"a":1}`)) == idempotencyRequestHash([]byte(`{"a":2}`)) {
		t.Fatal("不同请求体哈希应不同")
	}
}
