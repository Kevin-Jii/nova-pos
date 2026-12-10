package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// 本机持久化基础层（验收点 20 第 1 批「重启不丢」）：
// 所有落盘走原子写（临时文件 + fsync + rename + 目录 fsync），断电不产生半截文件；
// pending 幂等槽与营业快照（菜单/楼面）落盘，重启后恢复，断网可进收银台看现场。

// localDataDir 返回本机数据目录，与会话文件同处。
func localDataDir() (string, error) {
	dir, err := sessionConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "nova-pos"), nil
}

// atomicWriteFile 原子写文件：先写同目录临时文件并 fsync，再 rename 覆盖，最后 fsync 目录。
func atomicWriteFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	if dir, err := os.Open(filepath.Dir(path)); err == nil {
		_ = dir.Sync()
		dir.Close()
	}
	return nil
}

// writeLocalJSON 把值原子写入本机数据目录的指定文件；失败静默（不阻断业务）。
func writeLocalJSON(name string, value any) {
	dir, err := localDataDir()
	if err != nil {
		return
	}
	data, err := json.Marshal(value)
	if err != nil {
		return
	}
	_ = atomicWriteFile(filepath.Join(dir, name), data)
}

// readLocalJSON 读取本机 JSON 文件到 dest，文件不存在或损坏返回 false。
func readLocalJSON(name string, dest any) bool {
	dir, err := localDataDir()
	if err != nil {
		return false
	}
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return false
	}
	return json.Unmarshal(data, dest) == nil
}

// snapshotEnvelope 是营业快照的落盘外壳，带门店与保存时间，防串店与过期误用。
type snapshotEnvelope struct {
	StoreID string          `json:"storeId"`
	SavedAt time.Time       `json:"savedAt"`
	Data    json.RawMessage `json:"data"`
}

// persistSnapshot 保存某门店的营业快照（菜单/楼面等）。
func (c *CloudClient) persistSnapshot(name, storeID string, value any) {
	data, err := json.Marshal(value)
	if err != nil {
		return
	}
	writeLocalJSON(name, snapshotEnvelope{StoreID: storeID, SavedAt: time.Now(), Data: data})
}

// loadSnapshot 读取同门店快照到 dest；无快照、串店或损坏返回 false。
func (c *CloudClient) loadSnapshot(name, storeID string, dest any) bool {
	var envelope snapshotEnvelope
	if !readLocalJSON(name, &envelope) || envelope.StoreID != storeID {
		return false
	}
	return json.Unmarshal(envelope.Data, dest) == nil
}

// isNetworkError 判断是否为网络层失败（断网/超时/连接重置），区别于服务端明确业务拒绝。
func isNetworkError(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *APIError
	return !errors.As(err, &apiErr)
}

// setOnline 更新联网状态，状态翻转时通知前端（离线标识、微信入口禁用）。
func (c *CloudClient) setOnline(online bool) {
	c.mu.Lock()
	changed := c.online != online
	c.online = online
	c.mu.Unlock()
	if changed {
		if online {
			c.emitStoreEvent("online")
		} else {
			c.emitStoreEvent("offline")
		}
	}
}

// IsOnline 返回当前联网状态（前端启动时查询初值）。
func (c *CloudClient) IsOnline() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.online
}

// persistedPending 是全部 pending 幂等槽的落盘形态。重启恢复后，
// 未确认交易重试复用原幂等键，服务端去重，不产生重复订单/流水。
type persistedPending struct {
	Checkout      *persistedCheckout  `json:"checkout,omitempty"`
	TableSale     *persistedTableSale `json:"tableSale,omitempty"`
	Hold          *persistedHold      `json:"hold,omitempty"`
	RecallPay     *persistedRecallPay `json:"recallPay,omitempty"`
	Add           *persistedMutation  `json:"add,omitempty"`
	Return        *persistedMutation  `json:"return,omitempty"`
	RefundRequest *persistedMutation  `json:"refundRequest,omitempty"`
	RefundDecide  *persistedMutation  `json:"refundDecide,omitempty"`
	RefundDone    *persistedMutation  `json:"refundDone,omitempty"`
	QuickOrder    *persistedMutation  `json:"quickOrder,omitempty"`
	CashPayment   *persistedMutation  `json:"cashPayment,omitempty"`
}

type persistedCheckout struct {
	Fingerprint           string   `json:"fingerprint"`
	OrderKey              string   `json:"orderKey"`
	PaymentKey            string   `json:"paymentKey"`
	Order                 OrderDTO `json:"order"`
	ConfirmationAttempted bool     `json:"confirmationAttempted"`
	Confirmed             bool     `json:"confirmed"`
}

type persistedTableSale struct {
	Fingerprint string `json:"fingerprint"`
	OrderKey    string `json:"orderKey"`
}

type persistedHold struct {
	Fingerprint string       `json:"fingerprint"`
	OrderKey    string       `json:"orderKey"`
	Order       HeldOrderDTO `json:"order"`
	Created     bool         `json:"created"`
}

type persistedRecallPay struct {
	OrderID               string `json:"orderId"`
	PaymentKey            string `json:"paymentKey"`
	ConfirmationAttempted bool   `json:"confirmationAttempted"`
	Confirmed             bool   `json:"confirmed"`
}

type persistedMutation struct {
	Fingerprint string `json:"fingerprint"`
	Key         string `json:"key"`
}

func mutationSnapshot(m *pendingMutation) *persistedMutation {
	if m == nil {
		return nil
	}
	return &persistedMutation{Fingerprint: m.fingerprint, Key: m.key}
}

func mutationRestore(m *persistedMutation) *pendingMutation {
	if m == nil {
		return nil
	}
	return &pendingMutation{fingerprint: m.Fingerprint, key: m.Key}
}

// persistPending 把全部 pending 槽快照落盘。调用方持有 mu 或 checkoutMu，
// 槽位只在这两把锁内变更，故这里不再取锁，避免死锁。
func (c *CloudClient) persistPending() {
	snapshot := persistedPending{
		Add:           mutationSnapshot(c.pendingAdd),
		Return:        mutationSnapshot(c.pendingReturn),
		RefundRequest: mutationSnapshot(c.pendingRefundRequest),
		RefundDecide:  mutationSnapshot(c.pendingRefundDecision),
		RefundDone:    mutationSnapshot(c.pendingRefundComplete),
		QuickOrder:    mutationSnapshot(c.pendingQuickOrder),
		CashPayment:   mutationSnapshot(c.pendingCashPayment),
	}
	if p := c.pendingCheckout; p != nil {
		snapshot.Checkout = &persistedCheckout{
			Fingerprint: p.fingerprint, OrderKey: p.orderKey, PaymentKey: p.paymentKey,
			Order: p.order, ConfirmationAttempted: p.confirmationAttempted, Confirmed: p.confirmed,
		}
	}
	if p := c.pendingTableSale; p != nil {
		snapshot.TableSale = &persistedTableSale{Fingerprint: p.fingerprint, OrderKey: p.orderKey}
	}
	if p := c.pendingHold; p != nil {
		snapshot.Hold = &persistedHold{
			Fingerprint: p.fingerprint, OrderKey: p.orderKey, Order: p.order, Created: p.created,
		}
	}
	if p := c.pendingRecallPay; p != nil {
		snapshot.RecallPay = &persistedRecallPay{
			OrderID: p.orderID, PaymentKey: p.paymentKey,
			ConfirmationAttempted: p.confirmationAttempted, Confirmed: p.confirmed,
		}
	}
	writeLocalJSON("pending.json", snapshot)
}

// RestorePending 从磁盘恢复 pending 槽（应用启动、会话恢复后调用）。
func (c *CloudClient) RestorePending() {
	var snapshot persistedPending
	if !readLocalJSON("pending.json", &snapshot) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := snapshot.Checkout; p != nil {
		c.pendingCheckout = &pendingCheckout{
			fingerprint: p.Fingerprint, orderKey: p.OrderKey, paymentKey: p.PaymentKey,
			order: p.Order, confirmationAttempted: p.ConfirmationAttempted, confirmed: p.Confirmed,
		}
	}
	if p := snapshot.TableSale; p != nil {
		c.pendingTableSale = &pendingTableSale{fingerprint: p.Fingerprint, orderKey: p.OrderKey}
	}
	if p := snapshot.Hold; p != nil {
		c.pendingHold = &pendingHold{
			fingerprint: p.Fingerprint, orderKey: p.OrderKey, order: p.Order, created: p.Created,
		}
	}
	if p := snapshot.RecallPay; p != nil {
		c.pendingRecallPay = &pendingRecallPay{
			orderID: p.OrderID, paymentKey: p.PaymentKey,
			confirmationAttempted: p.ConfirmationAttempted, confirmed: p.Confirmed,
		}
	}
	c.pendingAdd = mutationRestore(snapshot.Add)
	c.pendingReturn = mutationRestore(snapshot.Return)
	c.pendingRefundRequest = mutationRestore(snapshot.RefundRequest)
	c.pendingRefundDecision = mutationRestore(snapshot.RefundDecide)
	c.pendingRefundComplete = mutationRestore(snapshot.RefundDone)
	c.pendingQuickOrder = mutationRestore(snapshot.QuickOrder)
	c.pendingCashPayment = mutationRestore(snapshot.CashPayment)
}

// HasUnconfirmedPending 报告是否存在重启前未确认的交易，供前端提示收银员重试同一笔。
func (c *CloudClient) HasUnconfirmedPending() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.pendingCheckout != nil || c.pendingTableSale != nil || c.pendingHold != nil ||
		c.pendingRecallPay != nil || c.pendingAdd != nil || c.pendingReturn != nil ||
		c.pendingRefundRequest != nil || c.pendingRefundDecision != nil ||
		c.pendingRefundComplete != nil || c.pendingQuickOrder != nil || c.pendingCashPayment != nil
}
