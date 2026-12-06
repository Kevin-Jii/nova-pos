<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Calculator, Check, Delete, Eraser } from '@lucide/vue'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'

/**
 * 金额数字键盘输入框：点击（或聚焦）输入框时在下方弹出大按键数字键盘，专为平板触控设计。
 *
 * - v-model 绑定的是「元」字符串，和普通 Input 一样使用，例如 "36.50"。
 * - 物理键盘仍可直接输入；键盘面板只做触控补充，不拦截打字。
 * - quickAmounts 是快捷面额（元），点一下直接把实收设为该面额；exactAmount 大于 0 时多一个「整额」键。
 * - 所有按键都是 type="button"，放进 form 里也不会误触发提交。
 * - 项目关闭了 Tailwind preflight，原生 button 会带系统边框且按下时跳动，所以按键样式
 *   全部显式声明：固定 1px 边框只变颜色、不用 scale 动画、焦点圈用 box-shadow 不占布局。
 */
const props = withDefaults(defineProps<{
  modelValue: string
  id?: string
  placeholder?: string
  disabled?: boolean
  prefix?: string
  quickAmounts?: number[]
  exactAmount?: number
  maxDecimals?: number
  maxIntegerDigits?: number
  inputClass?: string
  /** 键盘弹出方向：输入框靠近屏幕底部时用 top 向上弹。 */
  placement?: 'top' | 'bottom'
}>(), {
  placeholder: '0.00',
  prefix: '¥',
  quickAmounts: () => [],
  exactAmount: 0,
  maxDecimals: 2,
  maxIntegerDigits: 9,
  placement: 'bottom',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  confirm: [value: string]
}>()

const rootRef = ref<HTMLElement | null>(null)
const open = ref(false)

const value = computed({
  get: () => props.modelValue ?? '',
  set: (next: string) => emit('update:modelValue', next),
})

const digits = ['1', '2', '3', '4', '5', '6', '7', '8', '9']

/**
 * 按键基础样式（自定义设计，不套现成按钮组件）：无边框、填充色块、大圆角。
 * 项目关闭了 preflight，原生 button 会带系统边框，所以显式去掉外观；
 * 按压反馈只变背景色，不用缩放和边框，避免任何跳动。
 */
const keyBase = 'flex h-14 select-none appearance-none items-center justify-center rounded-ds-lg border-0 text-xl font-semibold tabular-nums outline-none transition-colors duration-100 focus-visible:ring-2 focus-visible:ring-primary/40'
/** 数字键：浅灰填充，悬停染品牌色，按下直接实心品牌蓝闪一下，给足触控反馈。 */
const digitKeyClass = cn(keyBase, 'bg-surface-secondary text-fg shadow-[inset_0_-2px_0_rgba(15,23,42,0.06)] hover:bg-primary-subtle hover:text-primary active:bg-primary active:text-white active:shadow-none')
/** 功能键（清空/退格）：透明底图标键，不和数字键抢视觉重量，语义色只在悬停/按下时出现。 */
const clearKeyClass = cn(keyBase, 'bg-transparent text-fg-muted hover:bg-danger-subtle hover:text-danger active:bg-danger-subtle active:text-danger')
const backspaceKeyClass = cn(keyBase, 'bg-transparent text-fg-muted hover:bg-warning-subtle hover:text-warning active:bg-warning-subtle active:text-warning')
/** 快捷面额键：胶囊形品牌色浅底。 */
const quickKeyClass = 'h-10 select-none appearance-none rounded-full border-0 bg-primary-subtle px-4 text-sm font-bold tabular-nums text-primary outline-none transition-colors duration-100 hover:bg-primary hover:text-white active:bg-primary-active focus-visible:ring-2 focus-visible:ring-primary/40'

/** 点击组件外部时收起键盘。 */
function onDocumentPointerDown(event: PointerEvent) {
  if (!open.value) return
  if (rootRef.value && event.target instanceof Node && !rootRef.value.contains(event.target)) open.value = false
}
onMounted(() => document.addEventListener('pointerdown', onDocumentPointerDown))
onBeforeUnmount(() => document.removeEventListener('pointerdown', onDocumentPointerDown))

/** 按整数位/小数位上限截断，保证键盘产出的金额永远合法。 */
function clampAmount(next: string): string {
  const [integerRaw = '', ...rest] = next.split('.')
  const hasDot = next.includes('.')
  let integer = integerRaw.replace(/^0+(?=\d)/, '')
  if (integer.length > props.maxIntegerDigits) integer = integer.slice(0, props.maxIntegerDigits)
  if (!hasDot) return integer
  const decimals = rest.join('').slice(0, props.maxDecimals)
  return `${integer || '0'}.${decimals}`
}

/** 输入一位数字。已有小数点时受小数位限制，整数部分受整数位限制。 */
function pressDigit(digit: string) {
  const current = value.value
  const dotIndex = current.indexOf('.')
  if (dotIndex >= 0) {
    if (current.length - dotIndex - 1 >= props.maxDecimals) return
    value.value = current + digit
    return
  }
  if (current === '0') {
    value.value = digit
    return
  }
  if (current.replace('.', '').length >= props.maxIntegerDigits) return
  value.value = clampAmount(current + digit)
}

/** 输入「00」：整数部分直接补两位，小数部分按剩余小数位补齐。 */
function pressDoubleZero() {
  const current = value.value
  if (!current || current === '0') return
  const dotIndex = current.indexOf('.')
  if (dotIndex >= 0) {
    const room = props.maxDecimals - (current.length - dotIndex - 1)
    if (room > 0) value.value = current + '0'.repeat(Math.min(2, room))
    return
  }
  value.value = clampAmount(`${current}00`)
}

/** 输入小数点：已存在或不允许小数时忽略，空值时补成「0.」。 */
function pressDot() {
  if (props.maxDecimals === 0 || value.value.includes('.')) return
  value.value = value.value ? `${value.value}.` : '0.'
}

/** 退格删除最后一位。 */
function pressBackspace() {
  value.value = value.value.slice(0, -1)
}

/** 清空当前金额。 */
function pressClear() {
  value.value = ''
}

/** 快捷面额/整额：直接把金额设为给定数值（元）。 */
function pressAmount(amount: number) {
  value.value = clampAmount(amount.toFixed(props.maxDecimals).replace(/\.?0+$/, ''))
}

/** 点「确认」：回传当前金额并收起键盘。 */
function pressConfirm() {
  emit('confirm', value.value)
  open.value = false
}

/** Esc 收起键盘。 */
function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') open.value = false
}
</script>

<template>
  <div ref="rootRef" class="relative [-webkit-tap-highlight-color:transparent]" @keydown="onKeydown">
    <span v-if="prefix" class="pointer-events-none absolute left-3 top-1/2 z-10 -translate-y-1/2 text-fg-muted">{{ prefix }}</span>
    <Input
      :id="id"
      v-model="value"
      :placeholder="placeholder"
      :disabled="disabled"
      inputmode="decimal"
      autocomplete="off"
      :class="cn(prefix && 'pl-8', 'pr-10', inputClass)"
      @focus="open = true"
      @click="open = true"
    />
    <button
      type="button"
      class="absolute right-2 top-1/2 grid h-7 w-7 -translate-y-1/2 appearance-none place-items-center rounded-ds-sm border-0 bg-transparent text-fg-muted outline-none transition-colors hover:bg-surface-secondary hover:text-primary"
      title="数字键盘"
      aria-label="打开数字键盘"
      :disabled="disabled"
      @click="open = !open"
    >
      <Calculator :size="16" />
    </button>

    <div
      v-if="open && !disabled"
      class="absolute right-0 z-50 w-[336px] max-w-[86vw] rounded-ds-xl border border-border bg-surface p-3.5 shadow-dropdown"
      :class="placement === 'top' ? 'bottom-full mb-2' : 'top-full mt-2'"
      role="group"
      aria-label="金额数字键盘"
    >
      <div v-if="exactAmount > 0 || quickAmounts.length" class="mb-2.5 flex flex-wrap gap-2">
        <button
          v-if="exactAmount > 0"
          type="button"
          class="h-10 flex-1 select-none appearance-none rounded-full border-0 bg-primary px-4 text-sm font-bold tabular-nums text-white outline-none transition-colors duration-100 hover:bg-primary-hover active:bg-primary-active focus-visible:ring-2 focus-visible:ring-primary/40"
          @click="pressAmount(exactAmount)"
        >整额 ¥{{ exactAmount.toFixed(2) }}</button>
        <button
          v-for="amount in quickAmounts"
          :key="amount"
          type="button"
          :class="quickKeyClass"
          @click="pressAmount(amount)"
        >¥{{ amount }}</button>
      </div>
      <div class="grid grid-cols-4 gap-2.5">
        <button v-for="digit in digits.slice(0, 3)" :key="digit" type="button" :class="digitKeyClass" @click="pressDigit(digit)">{{ digit }}</button>
        <button type="button" :class="clearKeyClass" aria-label="清空" @click="pressClear"><Eraser :size="21" /></button>
        <button v-for="digit in digits.slice(3, 6)" :key="digit" type="button" :class="digitKeyClass" @click="pressDigit(digit)">{{ digit }}</button>
        <button type="button" :class="backspaceKeyClass" aria-label="退格" @click="pressBackspace"><Delete :size="21" /></button>
        <button v-for="digit in digits.slice(6, 9)" :key="digit" type="button" :class="digitKeyClass" @click="pressDigit(digit)">{{ digit }}</button>
        <button
          type="button"
          class="row-span-2 flex select-none appearance-none flex-col items-center justify-center gap-1 rounded-ds-lg border-0 bg-primary text-base font-bold text-white shadow-[inset_0_-2px_0_rgba(15,23,42,0.15)] outline-none transition-colors duration-100 hover:bg-primary-hover active:bg-primary-active focus-visible:ring-2 focus-visible:ring-primary/40"
          @click="pressConfirm"
        ><Check :size="20" />确认</button>
        <button type="button" :class="digitKeyClass" :disabled="maxDecimals === 0" @click="pressDot">.</button>
        <button type="button" :class="digitKeyClass" @click="pressDigit('0')">0</button>
        <button type="button" :class="digitKeyClass" @click="pressDoubleZero">00</button>
      </div>
    </div>
  </div>
</template>
