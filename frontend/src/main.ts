import { createApp } from 'vue'
import { createRouter, createWebHashHistory } from 'vue-router'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import './styles/variables.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import App from './App.vue'
import LoginPage from './components/LoginPage.vue'
import SuccessPage from './components/SuccessPage.vue'
import Layout from './components/Layout.vue'
import EnginePage from './components/EnginePage.vue'
import AutoReplyPage from './components/AutoReplyPage.vue'
import SMLPage from './components/SMLPage.vue'
import CommunicationPage from './components/CommunicationPage.vue'
import FlowPage from './components/FlowPage.vue'
import FlowEditorPage from './components/FlowEditorPage.vue'
import AutoSecsPage from './components/AutoSecsPage.vue'
import RoleManagement from './components/RoleManagement.vue'
import ChecklistPage from './components/ChecklistPage.vue'
import ChecklistDetailPage from './components/ChecklistDetailPage.vue'
import VendorModelPage from './components/VendorModelPage.vue'

const routes = [
  { path: '/', component: LoginPage },
  { path: '/success', component: SuccessPage },
  {
    path: '/',
    component: Layout,
    children: [
      { path: 'roles', component: RoleManagement },
      { path: 'engine', component: EnginePage },
      { path: 'autoreply', component: AutoReplyPage },
      { path: 'sml', component: SMLPage },
      { path: 'communication', component: CommunicationPage },
      { path: 'flow', component: FlowPage },
      { path: 'flow/:id/edit', component: FlowEditorPage },
      { path: 'auto-secs', component: AutoSecsPage },
      { path: 'checklist', component: ChecklistPage },
      { path: 'checklist/:id/edit', component: ChecklistDetailPage },
      { path: 'vendors', component: VendorModelPage }
    ]
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach((to, _from, next) => {
  const isLoggedIn = !!localStorage.getItem('token')

  if (to.path === '/' && isLoggedIn) {
    next('/engine')
    return
  }

  if (to.path === '/roles') {
    const userData = localStorage.getItem('user')
    if (userData) {
      const user = JSON.parse(userData)
      if (user.roleId !== 1) {
        next('/engine')
        return
      }
    }
  }
  next()
})

const app = createApp(App)
app.use(router)
app.use(ElementPlus)

// Register all icons
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

app.mount('#app')