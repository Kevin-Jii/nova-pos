import { createApp } from 'vue'
import { createPinia } from 'pinia'
import '@fontsource/inter/400.css'
import '@fontsource/inter/500.css'
import '@fontsource/inter/600.css'
import '@fontsource/inter/700.css'
import './design-system/fonts.css'
import './design-system/tokens/colors.css'
import './design-system/tokens/typography.css'
import './design-system/tokens/spacing.css'
import './design-system/tokens/radius.css'
import { installThemes } from './design-system/themes'
import './design-system/index.css'
import App from './App.vue'
import './style.css'
import { registerMessage } from './design-system/components/Message'
import { registerLoadingDirective } from './directives/loading'
import { registerPermissionDirectives } from './directives/permission'

installThemes()

/** 启动 Vue 应用并挂载收银台界面。 */
async function boot() {
  if (import.meta.env.DEV && new URLSearchParams(location.search).has('floorPreview')) {
    const { installFloorPreview } = await import('./dev/floorPreview')
    installFloorPreview()
  }
  const app = createApp(App)
  app.use(createPinia())
  registerPermissionDirectives(app)
  registerLoadingDirective(app)
  registerMessage(app)
  app.mount('#app')
}

void boot()
