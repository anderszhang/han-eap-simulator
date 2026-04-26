<template>
  <el-container class="main-layout">
    <el-aside :width="isCollapsed ? '64px' : '200px'" class="sidebar">
      <div class="logo">
        <h2 v-if="!isCollapsed">EAP Simulator</h2>
        <h2 v-else>EAP</h2>
      </div>
       <el-menu
         :default-active="$route.path"
         :collapse="isCollapsed"
         router
         class="sidebar-menu"
         background-color="#304156"
         text-color="#bfcbd9"
         active-text-color="#409EFF"
       >
           <el-menu-item index="/engine">
             <el-icon><Monitor /></el-icon>
             <span>Engine</span>
           </el-menu-item>
             <el-menu-item index="/checklist">
               <el-icon><List /></el-icon>
               <span>Checklist</span>
             </el-menu-item>
            <el-menu-item index="/sml">
             <el-icon><Document /></el-icon>
             <span>SML</span>
           </el-menu-item>
           <el-menu-item index="/flow">
             <el-icon><Guide /></el-icon>
             <span>Flow</span>
           </el-menu-item>
          <el-menu-item index="/autoreply">
            <el-icon><ChatDotRound /></el-icon>
            <span>AutoReply</span>
          </el-menu-item>
           <el-menu-item index="/communication">
             <el-icon><Position /></el-icon>
             <span>Manual SECS</span>
           </el-menu-item>
           <el-menu-item index="/auto-secs">
              <el-icon><MagicStick /></el-icon>
             <span>Auto SECS</span>
           </el-menu-item>
             <el-menu-item index="/vendors">
               <el-icon><OfficeBuilding /></el-icon>
               <span>Vendor & Model</span>
             </el-menu-item>
            <el-menu-item index="/roles">
            <el-icon><User /></el-icon>
            <span>Role Management</span>
          </el-menu-item>
        </el-menu>
     </el-aside>
    
    <el-container>
      <el-header class="header">
        <div class="header-left">
          <el-icon class="collapse-btn" @click="isCollapsed = !isCollapsed">
            <Fold v-if="!isCollapsed" />
            <Expand v-else />
          </el-icon>
          <h3>{{ getPageTitle() }}</h3>
        </div>
        <div class="header-right">
          <el-dropdown @command="handleCommand">
            <span class="el-dropdown-link">
              {{ user.username }}
              <el-icon class="el-icon--right"><arrow-down /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="logout">Logout</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'


const router = useRouter()
const route = useRoute()
const user = ref({ username: '', roleId: 1, roleName: 'admin' })
const isCollapsed = ref(false)

 const getPageTitle = () => {
   const path = route.path
    const titles: Record<string, string> = {
      '/roles': 'Role Management - User and Role Administration',
      '/engine': 'Engine Configuration',
      '/autoreply': 'AutoReply - Auto Response Configuration',
      '/sml': 'SML - SECS Message Editor',
       '/communication': 'Manual SECS - Manual Communication',
        '/flow': 'Flow - Message Flow Automation',
        '/auto-secs': 'Auto SECS - Automated Flow Execution',
        '/vendors': 'Vendor & Model - Equipment Vendor Management',
        '/checklist': 'Checklist - VID/RPTID/CEID Management'
     }
   return titles[path] || 'EAP Simulator'
 }

const handleCommand = (command: string): void => {
  if (command === 'logout') {
    localStorage.removeItem('user')
    router.push('/')
  }
}

onMounted(() => {
  const userData = localStorage.getItem('user')
  if (userData) {
    user.value = JSON.parse(userData)
  }
})
</script>

<style scoped>
.main-layout {
  height: 100vh;
}

.sidebar {
  background-color: #304156;
  transition: width 0.3s;
  overflow: hidden;
}

.logo {
  padding: 20px;
  text-align: center;
  border-bottom: 1px solid #434a50;
  white-space: nowrap;
  overflow: hidden;
}

.logo h2 {
  color: #409EFF;
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.sidebar-menu {
  border-right: none;
  transition: width 0.3s;
}

.sidebar-menu:not(.el-menu--collapse) {
  width: 200px;
}

.header {
  background-color: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-left h3 {
  margin: 0;
  color: #303133;
  font-weight: 500;
}

.collapse-btn {
  font-size: 20px;
  cursor: pointer;
  color: #606266;
  transition: color 0.2s;
}

.collapse-btn:hover {
  color: #409EFF;
}

.header-right {
  display: flex;
  align-items: center;
}

.el-dropdown-link {
  cursor: pointer;
  color: #606266;
  display: flex;
  align-items: center;
}

.main-content {
  background-color: #f5f5f5;
  padding: 8px;
  overflow: hidden;
}
</style>