<template>
  <div class="role-management">
    <h2>Role Management</h2>
    
    <el-card class="mb-4">
      <template #header>
        <div class="card-header">
          <span>Roles</span>
        </div>
      </template>
      
      <el-table :data="roles" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="Role Name" />
        <el-table-column prop="description" label="Description" />
        <el-table-column prop="createTime" label="Created Time" width="180" />
        <el-table-column label="Actions" width="120">
          <template #default="scope">
            <el-button size="small" @click="viewUsers(scope.row.id)">View Users</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-card>
      <template #header>
        <div class="card-header">
          <span>Users by Role</span>
        </div>
      </template>
      
      <el-table :data="users" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="Username" />
        <el-table-column prop="roleName" label="Role" />
        <el-table-column prop="roleId" label="Role ID" width="80" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../utils/api'
import type { Role, User } from '../types'

const roles = ref<Role[]>([])
const users = ref<User[]>([])

const fetchRoles = async (): Promise<void> => {
  try {
    const response = await api.get('/api/roles')
    roles.value = response.data.data || []
  } catch (error) {
    ElMessage.error('Failed to fetch roles')
    console.error('Error fetching roles:', error)
  }
}

const fetchUsers = async (): Promise<void> => {
  try {
    const response = await api.get('/api/users')
    users.value = response.data.data || []
  } catch (error) {
    ElMessage.error('Failed to fetch users')
    console.error('Error fetching users:', error)
  }
}

const viewUsers = async (roleId: number): Promise<void> => {
  try {
    const response = await api.get(`/api/roles/${roleId}/users`)
    users.value = response.data.data || []
    ElMessage.success(`Showing users for role ${roleId}`)
  } catch (error) {
    ElMessage.error('Failed to fetch role users')
    console.error('Error fetching role users:', error)
  }
}

onMounted(() => {
  fetchRoles()
  fetchUsers()
})
</script>

<style scoped>
.role-management {
  padding: 20px;
}

.mb-4 {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

h2 {
  margin-bottom: 20px;
  color: #303133;
}
</style>