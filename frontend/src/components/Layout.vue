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
            <el-menu-item v-if="user.roleId === 1" index="/roles">
            <el-icon><User /></el-icon>
            <span>Role Management</span>
          </el-menu-item>
        </el-menu>
        <div class="sidebar-version" v-if="!isCollapsed">v{{ appVersion }}</div>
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
                <el-dropdown-item command="changePassword">Change Password</el-dropdown-item>
                <el-dropdown-item divided command="logout">Logout</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>

    <el-dialog v-model="showPwdDialog" title="Change Password" width="400px">
      <el-form :model="pwdForm" :rules="pwdRules" ref="pwdFormRef" label-width="120px">
        <el-form-item label="Old Password" prop="oldPassword">
          <el-input v-model="pwdForm.oldPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="New Password" prop="newPassword">
          <el-input v-model="pwdForm.newPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="Confirm" prop="confirmPassword">
          <el-input v-model="pwdForm.confirmPassword" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showPwdDialog = false">Cancel</el-button>
        <el-button type="primary" @click="handleChangePassword">Confirm</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { userApi } from '../api/user'

const router = useRouter()
const route = useRoute()
const user = ref({ username: '', roleId: 1, roleName: 'admin' })
const isCollapsed = ref(false)
const appVersion = __APP_VERSION__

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

const showPwdDialog = ref(false)
const pwdForm = ref({ oldPassword: '', newPassword: '', confirmPassword: '' })
const pwdFormRef = ref()
const pwdRules = {
  oldPassword: [{ required: true, message: 'Required', trigger: 'blur' }],
  newPassword: [{ required: true, message: 'Required', trigger: 'blur' }],
  confirmPassword: [
    { required: true, message: 'Required', trigger: 'blur' },
    {
      validator: (_rule: any, value: string, callback: any) => {
        if (value !== pwdForm.value.newPassword) {
          callback(new Error('Passwords do not match'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

const handleCommand = (command: string): void => {
  if (command === 'logout') {
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    router.push('/')
  } else if (command === 'changePassword') {
    showPwdDialog.value = true
    pwdForm.value = { oldPassword: '', newPassword: '', confirmPassword: '' }
  }
}

const handleChangePassword = async () => {
  try {
    await pwdFormRef.value.validate()
    await userApi.changePassword({
      oldPassword: pwdForm.value.oldPassword,
      newPassword: pwdForm.value.newPassword,
    })
    ElMessage.success('Password changed')
    showPwdDialog.value = false
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error || 'Failed')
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
  position: relative;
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

.sidebar-version {
  position: absolute;
  bottom: 8px;
  left: 0;
  right: 0;
  text-align: center;
  color: #909399;
  font-size: 11px;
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
