import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import App from './App.vue'
import LoginPage from './components/LoginPage.vue'
import SuccessPage from './components/SuccessPage.vue'
import Layout from './components/Layout.vue'
import EnginePage from './components/EnginePage.vue'
import AutoReplayPage from './components/AutoReplayPage.vue'
import SMLPage from './components/SMLPage.vue'
import CommunicationPage from './components/CommunicationPage.vue'

const routes = [
  { path: '/', component: LoginPage },
  { path: '/success', component: SuccessPage },
  {
    path: '/dashboard',
    component: Layout,
    children: [
      { path: '', redirect: '/dashboard/engine' },
      { path: 'engine', component: EnginePage },
      { path: 'autoreplay', component: AutoReplayPage },
      { path: 'sml', component: SMLPage },
      { path: 'communication', component: CommunicationPage }
    ]
  },
  // Redirect old routes to dashboard
  { path: '/engine', redirect: '/dashboard/engine' },
  { path: '/autoreplay', redirect: '/dashboard/autoreplay' },
  { path: '/sml', redirect: '/dashboard/sml' },
  { path: '/communication', redirect: '/dashboard/communication' }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

const app = createApp(App)
app.use(router)
app.use(ElementPlus)

// Register all icons
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

app.mount('#app')