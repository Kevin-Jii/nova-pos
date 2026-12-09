export interface PendingScanOrder {
  id: string
  pendingBatchNo?: number
}

/** 同一订单的不同加菜批次使用不同提醒键，接单后同批次不再重复响铃。 */
export function pendingAlertKey(order: PendingScanOrder): string {
  return `${order.id}:${order.pendingBatchNo ?? 0}`
}

/** 对比已见过的待接单键。首次装入只记录，不响铃；之后出现的新键才提醒。 */
export function freshPendingKeys(seen: ReadonlySet<string>, orders: PendingScanOrder[], primed: boolean) {
  const keys = orders.map(pendingAlertKey)
  const fresh = keys.filter((key) => !seen.has(key))
  const nextSeen = new Set(seen)
  keys.forEach((key) => nextSeen.add(key))
  return { fresh, nextSeen, play: primed && fresh.length > 0 }
}

/** 播放两声提示音。浏览器尚未允许发声时静默失败，横幅仍然保留。 */
export function playScanChime() {
  const audioWindow = window as Window & { webkitAudioContext?: typeof AudioContext }
  const Context = window.AudioContext || audioWindow.webkitAudioContext
  if (!Context) return
  const context = new Context()
  const tone = (frequency: number, start: number) => {
    const oscillator = context.createOscillator()
    const gain = context.createGain()
    oscillator.type = 'sine'
    oscillator.frequency.value = frequency
    gain.gain.setValueAtTime(0.0001, context.currentTime + start)
    gain.gain.exponentialRampToValueAtTime(0.08, context.currentTime + start + 0.02)
    gain.gain.exponentialRampToValueAtTime(0.0001, context.currentTime + start + 0.18)
    oscillator.connect(gain)
    gain.connect(context.destination)
    oscillator.start(context.currentTime + start)
    oscillator.stop(context.currentTime + start + 0.2)
  }
  void context.resume().then(() => {
    tone(880, 0)
    tone(1174, 0.22)
  }).catch(() => undefined)
}
