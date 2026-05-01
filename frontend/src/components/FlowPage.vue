<template>
  <div class="flow-page">
    <el-card>
      <div class="toolbar">
        <el-button type="primary" @click="handleAdd">
          <el-icon><Plus /></el-icon>
          Add Flow
        </el-button>
        <span class="toolbar-label">Flow</span>
      </div>

      <div class="search-bar">
        <el-form :model="searchForm" inline>
          <el-form-item label="Name">
            <el-input v-model="searchForm.name" placeholder="Flow Name" clearable style="width: 160px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              Search
            </el-button>
            <el-button @click="handleReset">
              <el-icon><Refresh /></el-icon>
              Reset
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <el-table border :data="tableData" style="width: 100%" v-loading="loading" class="data-table">
        <el-table-column type="index" label="#" width="50" />
        <el-table-column prop="name" label="Name" width="180">
          <template #default="{ row }">
            <el-link type="primary" @click="handleEdit(row)">{{ row.name }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="Description" min-width="200" show-overflow-tooltip />
        <el-table-column label="Interval" width="90">
          <template #default="{ row }">
            {{ row.stepInterval || 0 }}ms
          </template>
        </el-table-column>
        <el-table-column label="Mode" width="80">
          <template #default="{ row }">
            <el-tag :type="row.commMode === 'passive' ? 'warning' : ''" size="small">{{ row.commMode === 'passive' ? 'Passive' : 'Active' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="Steps" width="70">
          <template #default="{ row }">
            {{ row.steps?.length || 0 }}
          </template>
        </el-table-column>
        <el-table-column label="Status" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.published" type="success" size="small">Published</el-tag>
            <el-tag v-else type="info" size="small">Draft</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createTime" label="Created" width="140" />
        <el-table-column label="Actions" width="160" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="handleEdit(row)" circle title="Edit Flow">
              <el-icon><Edit /></el-icon>
            </el-button>
            <el-button size="small" @click="handleEditProps(row)" circle title="Edit Properties">
              <el-icon><SetUp /></el-icon>
            </el-button>
            <el-button size="small" @click="handleDuplicate(row)" circle title="Duplicate">
              <el-icon><CopyDocument /></el-icon>
            </el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)" circle title="Delete">
              <el-icon><Delete /></el-icon>
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadData"
          @current-change="loadData"
        />
      </div>
    </el-card>

    <!-- Simple Create Dialog -->
    <el-dialog
      v-model="dialogVisible"
      title="Add Flow"
      width="480px"
      :destroy-on-close="true"
    >
        <el-form :model="formData" label-width="100px">
        <el-form-item label="Name" required>
          <el-input v-model="formData.name" placeholder="Flow name" maxlength="100" />
        </el-form-item>
        <el-form-item label="Description">
          <el-input v-model="formData.description" placeholder="Description" />
        </el-form-item>
        <el-form-item label="Interval">
          <el-input-number v-model="formData.stepInterval" :min="0" :max="60000" :step="100" controls-position="right" />
          <span style="margin-left: 6px; color: #909399; font-size: 13px">ms (between steps)</span>
        </el-form-item>
        <el-form-item label="Comm Mode">
          <el-radio-group v-model="formData.commMode">
            <el-radio value="active">Active</el-radio>
            <el-radio value="passive">Passive</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">Cancel</el-button>
        <el-button type="primary" @click="handleCreate">Create & Edit</el-button>
      </template>
    </el-dialog>

    <!-- Edit Properties Dialog -->
    <el-dialog
      v-model="editPropsVisible"
      title="Edit Properties"
      width="480px"
      :destroy-on-close="true"
    >
        <el-form :model="editPropsData" label-width="100px">
        <el-form-item label="Name" required>
          <el-input v-model="editPropsData.name" placeholder="Flow name" maxlength="100" />
        </el-form-item>
        <el-form-item label="Description">
          <el-input v-model="editPropsData.description" placeholder="Description" />
        </el-form-item>
        <el-form-item label="Interval">
          <el-input-number v-model="editPropsData.stepInterval" :min="0" :max="60000" :step="100" controls-position="right" />
          <span style="margin-left: 6px; color: #909399; font-size: 13px">ms (between steps)</span>
        </el-form-item>
        <el-form-item label="Comm Mode">
          <el-radio-group v-model="editPropsData.commMode">
            <el-radio value="active">Active</el-radio>
            <el-radio value="passive">Passive</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="editPropsVisible = false">Cancel</el-button>
        <el-button type="primary" @click="handleSaveProps">Save</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, Edit, Delete, Search, Refresh, CopyDocument, SetUp
} from '@element-plus/icons-vue'
import { flowApi } from '../api/flow'
import type { Flow } from '../types'

const router = useRouter()
const loading = ref(false)
const dialogVisible = ref(false)
const editPropsVisible = ref(false)
const editPropsId = ref(0)
const tableData = ref<Flow[]>([])

const searchForm = reactive({ name: '' })
const pagination = reactive({ currentPage: 1, pageSize: 10, total: 0 })

const formData = reactive({
  name: '',
  description: '',
  stepInterval: 500,
  commMode: 'active' as 'active' | 'passive',
})

const editPropsData = reactive({
  name: '',
  description: '',
  stepInterval: 500,
  commMode: 'active' as 'active' | 'passive',
})

const loadData = async () => {
  loading.value = true
  try {
    const params: Record<string, unknown> = {
      page: pagination.currentPage,
      pageSize: pagination.pageSize,
      name: searchForm.name || undefined,
    }
    const resp = await flowApi.getAll(params)
    if (resp.data?.data) {
      tableData.value = resp.data.data.data || []
      pagination.total = resp.data.data.total || 0
    }
  } catch {
    ElMessage.error('Failed to load data')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => { pagination.currentPage = 1; loadData() }
const handleReset = () => {
  searchForm.name = ''
  pagination.currentPage = 1
  loadData()
}

const handleAdd = () => {
  formData.name = ''
  formData.description = ''
  formData.stepInterval = 500
  formData.commMode = 'active'
  dialogVisible.value = true
}

const handleCreate = async () => {
  if (!formData.name.trim()) {
    ElMessage.warning('Name is required')
    return
  }
  try {
    const resp = await flowApi.create({
      name: formData.name,
      description: formData.description,
      stepInterval: formData.stepInterval,
      commMode: formData.commMode,
      steps: [{ type: 'send', name: 'Send step', config: '{"sml":""}' }],
    })
    const id = resp.data?.data?.id
    dialogVisible.value = false
    if (id) {
      router.push(`/flow/${id}/edit`)
    } else {
      loadData()
    }
  } catch (e: unknown) {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Create failed'
    ElMessage.error(msg)
  }
}

const handleEdit = (row: Flow) => {
  router.push(`/flow/${row.id}/edit`)
}

const handleEditProps = (row: Flow) => {
  editPropsId.value = row.id
  editPropsData.name = row.name
  editPropsData.description = row.description || ''
  editPropsData.stepInterval = row.stepInterval || 0
  editPropsData.commMode = row.commMode || 'active'
  editPropsVisible.value = true
}

const handleSaveProps = async () => {
  if (!editPropsData.name.trim()) {
    ElMessage.warning('Name is required')
    return
  }
  try {
    const resp = await flowApi.getByID(editPropsId.value)
    const flow = resp.data?.data || resp.data
    await flowApi.update(editPropsId.value, {
      name: editPropsData.name,
      description: editPropsData.description,
      stepInterval: editPropsData.stepInterval,
      commMode: editPropsData.commMode,
      steps: (flow?.steps || []).map((s: any) => ({
        type: s.type,
        name: s.name,
        config: typeof s.config === 'string' ? s.config : JSON.stringify(s.config),
      })),
    })
    editPropsVisible.value = false
    ElMessage.success('Updated')
    loadData()
  } catch (e: unknown) {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Update failed'
    ElMessage.error(msg)
  }
}

const handleDuplicate = async (row: Flow) => {
  try {
    const resp = await flowApi.getByID(row.id)
    const flow = resp.data?.data || resp.data
    const steps = (flow?.steps || []).map((s: any) => ({
      type: s.type,
      name: s.name,
      config: typeof s.config === 'string' ? s.config : JSON.stringify(s.config),
    }))
    await flowApi.create({
      name: row.name + ' (copy)',
      description: row.description,
      stepInterval: row.stepInterval || 0,
      commMode: row.commMode || 'active',
      steps,
    })
    ElMessage.success('Duplicated')
    loadData()
  } catch {
    ElMessage.error('Duplicate failed')
  }
}

const handleDelete = (row: Flow) => {
  ElMessageBox.confirm(
    `This will permanently delete flow "${row.name}". Continue?`,
    '⚠ Confirm Delete',
    { confirmButtonText: 'Delete', cancelButtonText: 'Cancel', type: 'error', confirmButtonClass: 'el-button--danger' }
  ).then(async () => {
    await flowApi.delete(row.id)
    ElMessage.success('Deleted')
    loadData()
  }).catch(() => { /* cancelled */ })
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.flow-page {
  padding: 4px 4px 16px 4px;
  height: calc(100vh - 85px);
  min-height: 400px;
  box-sizing: border-box;
}

.flow-page :deep(.el-card) { height: 100%; }
.flow-page :deep(.el-card__body) {
  height: 100%;
  padding: 0;
  display: flex;
  flex-direction: column;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 12px;
  height: 45px;
  box-sizing: border-box;
  border-bottom: 1px solid #dcdfe6;
  background-color: #f5f7fa;
  flex-shrink: 0;
}

.toolbar-label {
  font-weight: bold;
  font-size: 14px;
  color: #303133;
}

.search-bar {
  padding: 6px 12px;
  border-bottom: 1px solid #e4e7ed;
  background-color: #fafafa;
  flex-shrink: 0;
}

.search-bar :deep(.el-form-item) { margin-bottom: 6px; }
.search-bar :deep(.el-form-item__label) { font-size: 13px; }

.data-table { flex: 1; min-height: 0; }

.pagination {
  padding: 12px;
  display: flex;
  justify-content: flex-end;
  flex-shrink: 0;
  border-top: 1px solid #ebeef5;
}

:deep(.el-table .cell) { white-space: nowrap; }
</style>
