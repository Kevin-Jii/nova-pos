import newOrderVoiceUrl from '@/assets/new-order-voice.mp3'

export interface PendingScanOrder {
  id: string
  totalAmount: number
}

/** 扫码订单自动开单，不再接单；提醒键用订单 ID + 总额，新单和加菜（总额变化）都会触发响铃。 */
export function pendingAlertKey(order: PendingScanOrder): string {
  return `${order.id}:${order.totalAmount}`
}

/** 对比已见过的扫码单键。首次装入只记录，不响铃；之后出现的新键才提醒。 */
export function freshPendingKeys(seen: ReadonlySet<string>, orders: PendingScanOrder[], primed: boolean) {
  const keys = orders.map(pendingAlertKey)
  const fresh = keys.filter((key) => !seen.has(key))
  const nextSeen = new Set(seen)
  keys.forEach((key) => nextSeen.add(key))
  return { fresh, nextSeen, play: primed && fresh.length > 0 }
}

/** 播放两声提示音。浏览器尚未允许发声时静默失败。 */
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

let voiceAudio: HTMLAudioElement | null = null

/** 播放新订单语音播报「您有新的订单，请及时处理」。连续来单时从头重播。 */
export function playNewOrderVoice() {
  if (!voiceAudio) {
    voiceAudio = new Audio(newOrderVoiceUrl)
    voiceAudio.preload = 'auto'
  }
  voiceAudio.currentTime = 0
  void voiceAudio.play().catch(() => undefined)
}
