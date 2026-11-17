import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { install } from '@twind/core'
import presetTailwind from '@twind/preset-tailwind'
import App from './App.vue'
import './style.css'

install({ presets: [presetTailwind()] })

async function boot() {
  if (import.meta.env.DEV && new URLSearchParams(location.search).has('floorPreview')) {
    const { installFloorPreview } = await import('./dev/floorPreview')
    installFloorPreview()
  }
  createApp(App).use(createPinia()).mount('#app')
}

void boot()
