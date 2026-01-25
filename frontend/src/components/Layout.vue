<template>
  <el-container class="main-layout">
    <el-aside width="200px" class="sidebar">
      <div class="logo">
        <h2>EAP Simulator</h2>
      </div>
      <el-menu
        :default-active="$route.path"
        router
        class="sidebar-menu"
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
      >
        <el-menu-item index="/equipment">
          <el-icon><Monitor /></el-icon>
          <span>Equipment</span>
        </el-menu-item>
        <el-menu-item index="/roles">
          <el-icon><User /></el-icon>
          <span>Role Management</span>
        </el-menu-item>
        <el-menu-item index="/engine">
          <el-icon><Setting /></el-icon>
          <span>Engine</span>
        </el-menu-item>
        <el-menu-item index="/autoreplay">
          <el-icon><Refresh /></el-icon>
          <span>AutoReplay</span>
        </el-menu-item>
        <el-menu-item index="/sml">
          <el-icon><Document /></el-icon>
          <span>SML</span>
        </el-menu-item>
        <el-menu-item index="/communication">
          <el-icon><Connection /></el-icon>
          <span>Communication</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    
    <el-container>
      <el-header class="header">
        <div class="header-left">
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

const getPageTitle = () => {
  const path = route.path
  const titles: Record<string, string> = {
    '/equipment': 'Equipment Management - Role-based Data Access',
    '/roles': 'Role Management - User and Role Administration',
    '/engine': 'Engine - Equipment Configuration',
    '/autoreplay': 'AutoReplay - Auto Response Configuration',
    '/sml': 'SML - SECS Message Editor',
    '/communication': 'Communication - Communication Process Display'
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
}

.logo {
  padding: 20px;
  text-align: center;
  border-bottom: 1px solid #434a50;
}

.logo h2 {
  color: #409EFF;
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.sidebar-menu {
  border-right: none;
}

.header {
  background-color: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
}

.header-left h3 {
  margin: 0;
  color: #303133;
  font-weight: 500;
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
  padding: 20px;
}
</style>