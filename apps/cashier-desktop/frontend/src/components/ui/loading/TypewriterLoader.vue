<!--
  From Uiverse.io by chase2k25 - https://uiverse.io/chase2k25/splendid-termite-90
  MIT License, Copyright (c) Nawsome, chase2k25 (chandu.exe)
-->
<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  /** 打字机机身与滑杆的主色，不传时使用默认绿色。 */
  color?: string
  /** 渐变深色端；不传且已指定 color 时，由主色自动加深。 */
  colorDark?: string
}>()

/** 由主色生成更深的渐变端，供未传入 colorDark 时使用。 */
function deriveDarkColor(color: string): string {
  return `color-mix(in srgb, ${color} 65%, black)`
}

/** 把可选颜色转成根节点 CSS 变量；都未传时不覆盖默认绿。 */
function typewriterColorStyle(color?: string, colorDark?: string): Record<string, string> | undefined {
  const main = color?.trim() ?? ''
  const dark = colorDark?.trim() ?? ''
  if (!main && !dark) return undefined
  const style: Record<string, string> = {}
  if (main) style['--green'] = main
  if (dark) style['--green-dark'] = dark
  else if (main) style['--green-dark'] = deriveDarkColor(main)
  return style
}

const rootStyle = computed(() => typewriterColorStyle(props.color, props.colorDark))
</script>

<template>
  <div class="np-typewriter-alt" aria-hidden="true" :style="rootStyle">
    <div class="np-slide"><i></i></div>
    <div class="np-paper"></div>
    <div class="np-keyboard"></div>
  </div>
</template>

<style scoped>
/*
  From Uiverse.io by chase2k25 - https://uiverse.io/chase2k25/splendid-termite-90
  MIT License, Copyright (c) Nawsome, chase2k25 (chandu.exe)
*/
.np-typewriter-alt {
  --green: #4caf50;
  --green-dark: #2e7d32;
  --key: #e0e0e0;
  --paper: #f5f5f5;
  --text: #b0bec5;
  --tool: #ffca28;
  --duration: 2.5s;
  position: relative;
  animation: np-bounce-alt var(--duration) ease-in-out infinite;
}

.np-typewriter-alt .np-slide {
  width: 100px;
  height: 18px;
  border-radius: 4px;
  margin-left: 10px;
  transform: translateX(10px);
  background: linear-gradient(var(--green), var(--green-dark));
  animation: np-slide-alt var(--duration) ease infinite;
}

.np-typewriter-alt .np-slide:before,
.np-typewriter-alt .np-slide:after,
.np-typewriter-alt .np-slide i:before {
  content: "";
  position: absolute;
  background: var(--tool);
}

.np-typewriter-alt .np-slide:before {
  width: 3px;
  height: 10px;
  top: 4px;
  left: 100%;
}

.np-typewriter-alt .np-slide:after {
  left: 102px;
  top: 2px;
  height: 12px;
  width: 5px;
  border-radius: 2px;
}

.np-typewriter-alt .np-slide i {
  display: block;
  position: absolute;
  right: 100%;
  width: 5px;
  height: 5px;
  top: 3px;
  background: var(--tool);
}

.np-typewriter-alt .np-slide i:before {
  right: 100%;
  top: -3px;
  width: 3px;
  border-radius: 1px;
  height: 12px;
}

.np-typewriter-alt .np-paper {
  position: absolute;
  left: 20px;
  top: -30px;
  width: 45px;
  height: 50px;
  border-radius: 6px;
  background: var(--paper);
  transform: translateY(50px);
  animation: np-paper-alt var(--duration) linear infinite;
}

.np-typewriter-alt .np-paper:before {
  content: "";
  position: absolute;
  left: 5px;
  right: 5px;
  top: 8px;
  border-radius: 1px;
  height: 3px;
  transform: scaleY(0.9);
  background: var(--text);
  box-shadow:
    0 10px 0 var(--text),
    0 20px 0 var(--text),
    0 30px 0 var(--text);
}

.np-typewriter-alt .np-keyboard {
  width: 130px;
  height: 60px;
  margin-top: -8px;
  z-index: 1;
  position: relative;
}

.np-typewriter-alt .np-keyboard:before,
.np-typewriter-alt .np-keyboard:after {
  content: "";
  position: absolute;
}

.np-typewriter-alt .np-keyboard:before {
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  border-radius: 8px;
  background: linear-gradient(135deg, var(--green), var(--green-dark));
  transform: perspective(12px) rotateX(3deg);
  transform-origin: 50% 100%;
}

.np-typewriter-alt .np-keyboard:after {
  left: 3px;
  top: 28px;
  width: 10px;
  height: 3px;
  border-radius: 1px;
  box-shadow:
    16px 0 0 var(--key),
    32px 0 0 var(--key),
    48px 0 0 var(--key),
    64px 0 0 var(--key),
    80px 0 0 var(--key),
    96px 0 0 var(--key),
    24px 8px 0 var(--key),
    40px 8px 0 var(--key),
    56px 8px 0 var(--key),
    64px 8px 0 var(--key),
    72px 8px 0 var(--key),
    88px 8px 0 var(--key);
  animation: np-keyboard-alt var(--duration) linear infinite;
}

@keyframes np-bounce-alt {
  0%,
  80%,
  100% {
    transform: translateY(0);
  }
  40% {
    transform: translateY(-6px);
  }
  60% {
    transform: translateY(3px);
  }
}

@keyframes np-slide-alt {
  0%,
  100% {
    transform: translateX(10px);
  }
  25% {
    transform: translateX(4px);
  }
  50% {
    transform: translateX(-2px);
  }
  75% {
    transform: translateX(-8px);
  }
}

@keyframes np-paper-alt {
  0%,
  100% {
    transform: translateY(50px);
  }
  25% {
    transform: translateY(40px);
  }
  50% {
    transform: translateY(25px);
  }
  75% {
    transform: translateY(10px);
  }
}

@keyframes np-keyboard-alt {
  0%,
  20%,
  40%,
  60%,
  80% {
    box-shadow:
      16px 0 0 var(--key),
      32px 0 0 var(--key),
      48px 0 0 var(--key),
      64px 0 0 var(--key),
      80px 0 0 var(--key),
      96px 0 0 var(--key),
      24px 8px 0 var(--key),
      40px 8px 0 var(--key),
      56px 8px 0 var(--key),
      64px 8px 0 var(--key),
      72px 8px 0 var(--key),
      88px 8px 0 var(--key);
  }
  10% {
    box-shadow:
      16px 2px 0 var(--key),
      32px 0 0 var(--key),
      48px 0 0 var(--key),
      64px 0 0 var(--key),
      80px 0 0 var(--key),
      96px 0 0 var(--key),
      24px 8px 0 var(--key),
      40px 8px 0 var(--key),
      56px 8px 0 var(--key),
      64px 8px 0 var(--key),
      72px 8px 0 var(--key),
      88px 8px 0 var(--key);
  }
  30% {
    box-shadow:
      16px 0 0 var(--key),
      32px 0 0 var(--key),
      48px 0 0 var(--key),
      64px 2px 0 var(--key),
      80px 0 0 var(--key),
      96px 0 0 var(--key),
      24px 8px 0 var(--key),
      40px 8px 0 var(--key),
      56px 8px 0 var(--key),
      64px 8px 0 var(--key),
      72px 8px 0 var(--key),
      88px 8px 0 var(--key);
  }
  50% {
    box-shadow:
      16px 0 0 var(--key),
      32px 0 0 var(--key),
      48px 0 0 var(--key),
      64px 0 0 var(--key),
      80px 0 0 var(--key),
      96px 0 0 var(--key),
      24px 10px 0 var(--key),
      40px 8px 0 var(--key),
      56px 8px 0 var(--key),
      64px 8px 0 var(--key),
      72px 8px 0 var(--key),
      88px 8px 0 var(--key);
  }
  70% {
    box-shadow:
      16px 0 0 var(--key),
      32px 0 0 var(--key),
      48px 0 0 var(--key),
      64px 0 0 var(--key),
      80px 2px 0 var(--key),
      96px 0 0 var(--key),
      24px 8px 0 var(--key),
      40px 8px 0 var(--key),
      56px 8px 0 var(--key),
      64px 8px 0 var(--key),
      72px 8px 0 var(--key),
      88px 8px 0 var(--key);
  }
}

@media (prefers-reduced-motion: reduce) {
  .np-typewriter-alt,
  .np-typewriter-alt .np-slide,
  .np-typewriter-alt .np-paper,
  .np-typewriter-alt .np-keyboard:after {
    animation: none;
  }

  .np-typewriter-alt {
    transform: none;
  }

  .np-typewriter-alt .np-slide {
    transform: translateX(10px);
  }

  /* 停在半程姿态，让纸张仍然露出，而不是落在起始的几乎藏起位置。 */
  .np-typewriter-alt .np-paper {
    transform: translateY(25px);
  }
}
</style>
