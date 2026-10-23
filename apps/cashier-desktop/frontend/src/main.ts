import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { install } from '@twind/core'
import presetTailwind from '@twind/preset-tailwind'
import App from './App.vue'
import './style.css'

install({ presets: [presetTailwind()] })

createApp(App).use(createPinia()).mount('#app')
