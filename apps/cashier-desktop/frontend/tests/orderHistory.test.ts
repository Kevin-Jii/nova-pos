import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import { buildOrderHistoryRange, orderEventLabel, orderSourceLabel, orderStatusLabel } from '../src/lib/orderHistory.ts'

const shanghai = { timezone: 'Asia/Shanghai', cutoff: '04:00:00' }

describe('营业日筛选', () => {
  it('切换点之前属于前一个营业日，切换点本身属于新的一天', () => {
    const before = new Date('2026-12-04T03:59:59+08:00')
    const atCutoff = new Date('2026-12-04T04:00:00+08:00')
    assert.equal(buildOrderHistoryRange({ preset: 'today', now: before, calendar: shanghai }).businessDay, '2026-12-03')
    assert.equal(buildOrderHistoryRange({ preset: 'today', now: atCutoff, calendar: shanghai }).businessDay, '2026-12-04')
    assert.equal(buildOrderHistoryRange({ preset: 'today', now: atCutoff, calendar: { timezone: 'Asia/Shanghai', cutoff: '05:30' } }).businessDay, '2026-12-03')
  })

  it('本周按营业日所在的周一到周日换算成下单时间', () => {
    const thursday = new Date('2026-12-03T12:00:00+08:00')
    const week = buildOrderHistoryRange({ preset: 'week', now: thursday, calendar: shanghai })
    assert.equal(week.businessDay, undefined)
    assert.equal(week.createdFrom, '2026-11-29T20:00:00.000Z')
    assert.equal(week.createdTo, '2026-12-06T19:59:59.999Z')
    assert.equal(week.label, '营业日 2026-11-30 至 2026-12-06')

    const stillSunday = new Date('2026-12-07T02:00:00+08:00')
    const previous = buildOrderHistoryRange({ preset: 'week', now: stillSunday, calendar: shanghai })
    assert.equal(previous.createdFrom, '2026-11-29T20:00:00.000Z')
    assert.equal(previous.createdTo, '2026-12-06T19:59:59.999Z')
    assert.equal(previous.label, '营业日 2026-11-30 至 2026-12-06')

    const nextWeek = new Date('2026-12-07T05:00:00+08:00')
    const following = buildOrderHistoryRange({ preset: 'week', now: nextWeek, calendar: shanghai })
    assert.equal(following.createdFrom, '2026-12-06T20:00:00.000Z')
    assert.equal(following.createdTo, '2026-12-13T19:59:59.999Z')
    assert.equal(following.label, '营业日 2026-12-07 至 2026-12-13')
  })

  it('自定义单日走营业日，多日走时间区间，颠倒的日期不发请求', () => {
    const one = buildOrderHistoryRange({ preset: 'custom', from: '2026-12-03', to: '2026-12-03', calendar: shanghai })
    assert.equal(one.businessDay, '2026-12-03')
    assert.equal(one.createdFrom, undefined)
    const span = buildOrderHistoryRange({ preset: 'custom', from: '2026-12-01', to: '2026-12-03', calendar: { cutoff: '04:00:00' } })
    assert.equal(span.createdFrom, '2026-11-30T20:00:00.000Z')
    assert.equal(span.createdTo, '2026-12-03T19:59:59.999Z')
    const missing = buildOrderHistoryRange({ preset: 'custom', from: '2026-12-01', calendar: shanghai })
    assert.equal(missing.pending, true)
    const reversed = buildOrderHistoryRange({ preset: 'custom', from: '2026-12-04', to: '2026-12-01', calendar: shanghai })
    assert.equal(reversed.error, '开始日期不能晚于结束日期')
  })

  it('状态、来源和事件使用中文标签', () => {
    assert.equal(orderStatusLabel('preparing'), '制作中')
    assert.equal(orderSourceLabel('qr_order'), '扫码点餐')
    assert.equal(orderEventLabel('order.item_returned'), '退菜')
  })
})
