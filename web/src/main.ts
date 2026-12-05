import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import App from './App.vue'
import permissionDirective from './directives/permission'
import { initTheme } from './lib/theme'

import 'vue-sonner/style.css'
import './styles/index.css'
import 'default-passive-events'

// 尽早应用主题，避免首屏闪烁
initTheme()

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(permissionDirective)

app.mount('#app')
