<template>
  <div class="equipment-management">
    <div class="page-header">
      <h2>Equipment Management</h2>
      <div class="user-info">
        <el-tag type="info">Current User: {{ currentUser.username }}</el-tag>
        <el-tag type="success">Role: {{ currentUser.roleName }}</el-tag>
      </div>
    </div>

    <el-card class="mb-4">
      <template #header>
        <div class="card-header">
          <span>Equipment List</span>
          <el-button type="primary" @click="showCreateDialog">Add Equipment</el-button>
        </div>
      </template>
      
      <div class="filter-section">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="Mode">
            <el-select v-model="searchForm.mode" placeholder="Select Mode" clearable>
              <el-option label="Active" value="active" />
              <el-option label="Passive" value="passive" />
            </el-select>
          </el-form-item>
          <el-form-item label="Equipment Name">
            <el-input v-model="searchForm.eqpName" placeholder="Search by name" clearable />
          </el-form-item>
          <el-form-item label="IP Address">
            <el-input v-model="searchForm.ip" placeholder="Search by IP" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="fetchEquipments">Search</el-button>
            <el-button @click="resetSearch">Reset</el-button>
          </el-form-item>
        </el-form>
      </div>
      
      <el-table :data="equipments" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="mode" label="Mode" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.mode === 'active' ? 'success' : 'warning'">
              {{ scope.row.mode }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="eqpName" label="Equipment Name" />
        <el-table-column prop="ip" label="IP Address" />
        <el-table-column prop="port" label="Port" width="100" />
        <el-table-column prop="deviceId" label="Device ID" width="100" />
        <el-table-column prop="username" label="Created By" width="120" />
        <el-table-column prop="createTime" label="Created Time" width="180" />
        <el-table-column label="Actions" width="200">
          <template #default="scope">
            <el-button size="small" @click="viewEquipment(scope.row)">View</el-button>
            <el-button size="small" type="primary" @click="editEquipment(scope.row)">Edit</el-button>
            <el-button size="small" type="danger" @click="deleteEquipment(scope.row)">Delete</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- Create/Edit Dialog -->
    <el-dialog :title="dialogTitle" v-model="dialogVisible" width="600px">
      <el-form :model="equipmentForm" :rules="formRules" ref="equipmentFormRef" label-width="120px">
        <el-form-item label="Mode" prop="mode">
          <el-select v-model="equipmentForm.mode" placeholder="Select Mode">
            <el-option label="Active" value="active" />
            <el-option label="Passive" value="passive" />
          </el-select>
        </el-form-item>
        <el-form-item label="Equipment Name" prop="eqpName">
          <el-input v-model="equipmentForm.eqpName" placeholder="Enter equipment name" />
        </el-form-item>
        <el-form-item label="IP Address" prop="ip">
          <el-input v-model="equipmentForm.ip" placeholder="Enter IP address" />
        </el-form-item>
        <el-form-item label="Port" prop="port">
          <el-input-number v-model="equipmentForm.port" :min="1" :max="65535" />
        </el-form-item>
        <el-form-item label="T3" prop="t3">
          <el-input-number v-model="equipmentForm.t3" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="T5" prop="t5">
          <el-input-number v-model="equipmentForm.t5" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="T6" prop="t6">
          <el-input-number v-model="equipmentForm.t6" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="T7" prop="t7">
          <el-input-number v-model="equipmentForm.t7" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="T8" prop="t8">
          <el-input-number v-model="equipmentForm.t8" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="Device ID" prop="deviceId">
          <el-input-number v-model="equipmentForm.deviceId" :min="0" :max="9999" />
        </el-form-item>
        <el-form-item label="Description">
          <el-input v-model="equipmentForm.description" type="textarea" rows="3" placeholder="Enter description" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="dialogVisible = false">Cancel</el-button>
        <el-button type="primary" @click="saveEquipment">Save</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../utils/api'
import type { 
  Equipment, 
  EquipmentRequest, 
  EquipmentQuery, 
  Pagination, 
  FormRules, 
  User 
} from '../types'

const equipments = ref<Equipment[]>([])
const loading = ref<boolean>(false)
const dialogVisible = ref<boolean>(false)
const dialogTitle = ref<string>('Create Equipment')
const equipmentFormRef = ref()

const currentUser = ref<User>({
  id: 1,
  username: '',
  roleId: 1,
  roleName: ''
})

const searchForm = ref<EquipmentQuery>({
  mode: '',
  eqpName: '',
  ip: '',
  deviceId: null
})

const pagination = ref<Pagination>({
  page: 1,
  pageSize: 10,
  total: 0
})

const equipmentForm = ref<EquipmentRequest>({
  id: undefined,
  mode: 'active',
  eqpName: '',
  ip: '',
  port: 5000,
  t3: 45,
  t5: 10,
  t6: 60,
  t7: 20,
  t8: 10,
  deviceId: 0,
  description: ''
})

const formRules: FormRules = {
  mode: [{ required: true, message: 'Please select mode', trigger: 'change' }],
  eqpName: [{ required: true, message: 'Please enter equipment name', trigger: 'blur' }],
  port: [{ required: true, message: 'Please enter port', trigger: 'blur' }]
}

const fetchEquipments = async (): Promise<void> => {
  loading.value = true
  try {
    const params = {
      page: pagination.value.page,
      pageSize: pagination.value.pageSize,
      ...searchForm.value
    }
    
    // Remove empty values from params
    Object.keys(params).forEach(key => {
      if ((params as any)[key] === '' || (params as any)[key] === null) {
        delete (params as any)[key]
      }
    })

    const response = await api.get('/api/equipments', { params })
    const result = response.data.data
    
    equipments.value = result.data || []
    pagination.value.total = result.total || 0
  } catch (error) {
    ElMessage.error('Failed to fetch equipments')
    console.error('Error fetching equipments:', error)
  } finally {
    loading.value = false
  }
}

const resetSearch = (): void => {
  searchForm.value = {
    mode: '',
    eqpName: '',
    ip: '',
    deviceId: null
  }
  pagination.value.page = 1
  fetchEquipments()
}

const handleSizeChange = (size: number): void => {
  pagination.value.pageSize = size
  pagination.value.page = 1
  fetchEquipments()
}

const handleCurrentChange = (page: number): void => {
  pagination.value.page = page
  fetchEquipments()
}

const showCreateDialog = (): void => {
  dialogTitle.value = 'Create Equipment'
  equipmentForm.value = {
    id: undefined,
    mode: 'active',
    eqpName: '',
    ip: '',
    port: 5000,
    t3: 45,
    t5: 10,
    t6: 60,
    t7: 20,
    t8: 10,
    deviceId: 0,
    description: ''
  }
  dialogVisible.value = true
}

const viewEquipment = (equipment: Equipment): void => {
  ElMessage.info(`Viewing equipment: ${equipment.eqpName}`)
}

const editEquipment = (equipment: Equipment): void => {
  dialogTitle.value = 'Edit Equipment'
  equipmentForm.value = { ...equipment }
  dialogVisible.value = true
}

const deleteEquipment = async (equipment: Equipment): Promise<void> => {
  try {
    await ElMessageBox.confirm(
      `Are you sure to delete equipment "${equipment.eqpName}"?`,
      'Warning',
      {
        confirmButtonText: 'OK',
        cancelButtonText: 'Cancel',
        type: 'warning'
      }
    )
    
    await api.delete(`/api/equipments/${equipment.id}`)
    ElMessage.success('Equipment deleted successfully')
    fetchEquipments()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('Failed to delete equipment')
      console.error('Error deleting equipment:', error)
    }
  }
}

const saveEquipment = async (): Promise<void> => {
  if (!equipmentFormRef.value) return
  
  try {
    await equipmentFormRef.value.validate()
    
    // Validate IP for active mode
    if (equipmentForm.value.mode === 'active' && !equipmentForm.value.ip) {
      ElMessage.error('IP address is required for active mode')
      return
    }
    
    if (equipmentForm.value.id) {
      await api.put(`/api/equipments/${equipmentForm.value.id}`, equipmentForm.value)
      ElMessage.success('Equipment updated successfully')
    } else {
      await api.post('/api/equipments', equipmentForm.value)
      ElMessage.success('Equipment created successfully')
    }
    
    dialogVisible.value = false
    fetchEquipments()
  } catch (error) {
    ElMessage.error('Failed to save equipment')
    console.error('Error saving equipment:', error)
  }
}

onMounted(() => {
  // Get current user info from localStorage
  const userData = localStorage.getItem('user')
  if (userData) {
    currentUser.value = JSON.parse(userData)
  }
  
  fetchEquipments()
})
</script>

<style scoped>
.equipment-management {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.user-info {
  display: flex;
  gap: 10px;
}

.mb-4 {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-section {
  margin-bottom: 20px;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 4px;
}

.search-form {
  margin: 0;
}

.pagination {
  margin-top: 20px;
  text-align: center;
}

h2 {
  margin-bottom: 20px;
  color: #303133;
}
</style>