import assert from 'node:assert/strict'
import test from 'node:test'
import { freshPendingKeys, pendingAlertKey } from './scanOrderAlert.ts'
import { scanProgressLabel } from './orderHistory.ts'

test('首次见到待接单不响铃，新批次才响铃', () => {
  const first = freshPendingKeys(new Set(), [{ id: 'a', pendingBatchNo: 1 }], false)
  assert.equal(first.play, false)
  assert.deepEqual(first.fresh, ['a:1'])
  const again = freshPendingKeys(first.nextSeen, [{ id: 'a', pendingBatchNo: 1 }], true)
  assert.equal(again.play, false)
  const added = freshPendingKeys(again.nextSeen, [{ id: 'a', pendingBatchNo: 2 }, { id: 'b', pendingBatchNo: 1 }], true)
  assert.equal(added.play, true)
  assert.deepEqual(added.fresh, ['a:2', 'b:1'])
  assert.equal(pendingAlertKey({ id: 'a' }), 'a:0')
})

test('扫码进度覆盖等待接单、已接单、制作中和已上菜', () => {
  assert.equal(scanProgressLabel('confirmed', 'pending', 'qr_order'), '等待接单')
  assert.equal(scanProgressLabel('confirmed', 'accepted', 'qr_order'), '已接单')
  assert.equal(scanProgressLabel('preparing', 'accepted', 'qr_order'), '制作中')
  assert.equal(scanProgressLabel('ready', 'accepted', 'qr_order'), '已上菜')
  assert.equal(scanProgressLabel('ready', 'none', 'pos'), '')
  assert.equal(scanProgressLabel('canceled', 'rejected', 'qr_order'), '已拒单')
})
