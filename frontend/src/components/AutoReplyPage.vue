<template>
  <div class="autoreply-page">
    <el-card>
      <div class="card-header-actions">
        <el-button type="primary" @click="handleAdd">
          <el-icon><Plus /></el-icon>
          Add AutoReply
        </el-button>
      </div>

      <el-form :model="searchForm" inline class="search-form">
        <el-form-item label="SxFy">
          <el-input v-model="searchForm.sxFy" placeholder="e.g. S6F11" clearable />
        </el-form-item>
        <el-form-item label="Engine">
          <el-select v-model="searchForm.engineId" placeholder="All Engines" clearable style="width: 200px">
            <el-option v-for="e in engines" :key="e.id" :label="e.engineName" :value="e.id" />
          </el-select>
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

      <el-table :data="tableData" border style="width: 100%" v-loading="loading">
        <el-table-column type="index" label="#" width="60" />
        <el-table-column prop="sxFy" label="SxFy" width="100" />
        <el-table-column prop="engineName" label="Engine" width="140">
          <template #default="{ row }">
            {{ row.engineName || 'Any' }}
          </template>
        </el-table-column>
        <el-table-column prop="reply" label="Reply Content" show-overflow-tooltip />
        <el-table-column label="Actions" width="140" fixed="right">
          <template #default="{ row }">
            <el-tooltip content="Copy">
              <el-button size="small" @click="handleCopy(row)" circle>
                <el-icon><CopyDocument /></el-icon>
              </el-button>
            </el-tooltip>
            <el-tooltip content="Edit">
              <el-button size="small" type="primary" @click="handleEdit(row)" circle>
                <el-icon><Edit /></el-icon>
              </el-button>
            </el-tooltip>
            <el-tooltip content="Delete">
              <el-button size="small" type="danger" @click="handleDelete(row)" circle>
                <el-icon><Delete /></el-icon>
              </el-button>
            </el-tooltip>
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

    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? 'Edit AutoReply' : 'Add AutoReply'"
      width="680px"
      @close="handleDialogClose"
    >
      <el-form ref="formRef" :model="formData" :rules="formRules" label-width="130px">
        <el-form-item label="SxFy" prop="sxFy">
          <el-input v-model="formData.sxFy" placeholder="e.g. S6F11" />
        </el-form-item>

        <el-form-item label="Match">
          <el-input v-model="formData.match" placeholder="index1, index2.... = Value, 多个条件用;分割" />
        </el-form-item>

        <el-form-item label="Engine">
          <el-select v-model="formData.engineId" placeholder="All Engines" clearable style="width: 100%">
            <el-option v-for="e in engines" :key="e.id" :label="e.engineName" :value="e.id" />
          </el-select>
        </el-form-item>

        <el-form-item label="Variables">
          <el-input v-model="formData.variables" placeholder="Variables = index1, index2, 多个条件用;分割" />
        </el-form-item>

        <el-form-item label="SML">
          <el-tree-select
            v-model="formData.smlId"
            :data="smlTreeOptions"
            :props="{ label: 'name', value: 'id', children: 'children' }"
            placeholder="Select SML file"
            check-strictly
            filterable
            clearable
            style="width: 100%"
            @change="handleSmlSelect"
          />
        </el-form-item>

        <el-form-item label="SML Template">
          <el-input
            v-model="smlTemplateContent"
            type="textarea"
            :rows="4"
            readonly
            placeholder="SML content will appear here when selected"
          />
        </el-form-item>

        <el-form-item label="Reply" prop="reply">
          <el-input
            v-model="formData.reply"
            type="textarea"
            :rows="5"
            placeholder="Reply SML with {VariableName} placeholders"
          />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="dialogVisible = false">Cancel</el-button>
        <el-button type="primary" @click="handleSubmit">Save</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Edit, Delete, Search, Refresh, CopyDocument } from '@element-plus/icons-vue'
import { autoReplyApi } from '../api/autoReply'
import { engineApi } from '../api/engine'
import { smlApi } from '../api/sml'
import type { AutoReply, SMLNode } from '../types'

const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const formRef = ref()
const tableData = ref<AutoReply[]>([])
const engines = ref<any[]>([])
const smlTree = ref<SMLNode[]>([])
const smlTemplateContent = ref('')

const searchForm = reactive({ sxFy: '', engineId: null as number | null })
const formData = reactive({
  id: null as number | null,
  sxFy: '',
  match: '',
  engineId: null as number | null,
  variables: '',
  smlId: null as number | null,
  reply: ''
})
const pagination = reactive({ currentPage: 1, pageSize: 10, total: 0 })

const formRules = {
  sxFy: [{ required: true, message: 'SxFy is required', trigger: 'blur' }]
}

const smlTreeOptions = computed(() => {
  const filter = (nodes: SMLNode[]): any[] => {
    return nodes
      .filter(n => n.type === 'folder' || n.type === 'sml')
      .map(n => ({
        id: n.id,
        name: n.name,
        children: n.children ? filter(n.children) : undefined,
        disabled: n.type === 'folder'
      }))
      .filter(n => n.disabled || (n.children && n.children.length > 0) || !n.children)
  }
  return filter(smlTree.value)
})

const loadData = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.currentPage,
      pageSize: pagination.pageSize,
      sxFy: searchForm.sxFy || undefined,
      engineId: searchForm.engineId ?? undefined
    }
    const resp = await autoReplyApi.getAll(params)
    if (resp.data?.data) {
      tableData.value = resp.data.data.data || []
      pagination.total = resp.data.data.total || 0
    }
  } catch (e: any) {
    ElMessage.error('Failed to load data')
  } finally {
    loading.value = false
  }
}

const loadEngines = async () => {
  try {
    const resp = await engineApi.getEngines({ page: 1, pageSize: 100 })
    engines.value = resp.data?.data || []
  } catch {}
}

const loadSmlTree = async () => {
  try {
    const resp = await smlApi.getTree()
    smlTree.value = resp.data?.data || []
  } catch {}
}

const handleSearch = () => { pagination.currentPage = 1; loadData() }
const handleReset = () => {
  searchForm.sxFy = ''
  searchForm.engineId = null
  pagination.currentPage = 1
  loadData()
}

const handleCopy = (row: AutoReply) => {
  const text = row.reply || ''
  navigator.clipboard.writeText(text).then(() => ElMessage.success('Copied')).catch(() => ElMessage.error('Copy failed'))
}

const handleAdd = () => {
  isEdit.value = false
  formData.id = null
  formData.sxFy = ''
  formData.match = ''
  formData.engineId = null
  formData.variables = ''
  formData.smlId = null
  formData.reply = ''
  smlTemplateContent.value = ''
  dialogVisible.value = true
}

const handleEdit = (row: AutoReply) => {
  isEdit.value = true
  formData.id = row.id
  formData.sxFy = row.sxFy
  formData.match = row.match
  formData.engineId = row.engineId
  formData.variables = row.variables
  formData.smlId = row.smlId
  formData.reply = row.reply
  if (row.smlId) {
    autoReplyApi.getSmlContent(row.smlId).then(resp => {
      smlTemplateContent.value = resp.data?.data?.content || ''
    }).catch(() => { smlTemplateContent.value = '' })
  } else {
    smlTemplateContent.value = ''
  }
  dialogVisible.value = true
}

const handleDelete = (row: AutoReply) => {
  ElMessageBox.confirm(`Delete AutoReply "${row.sxFy}"?`, 'Confirm', {
    confirmButtonText: 'Delete', cancelButtonText: 'Cancel', type: 'warning'
  }).then(async () => {
    await autoReplyApi.delete(row.id)
    ElMessage.success('Deleted')
    loadData()
  }).catch(() => {})
}

const handleSmlSelect = async (smlId: number | null) => {
  if (!smlId) { smlTemplateContent.value = ''; return }
  try {
    const resp = await autoReplyApi.getSmlContent(smlId)
    smlTemplateContent.value = resp.data?.data?.content || ''
  } catch { smlTemplateContent.value = '' }
}

const handleSubmit = async () => {
  try {
    await formRef.value.validate()
    const data = {
      sxFy: formData.sxFy,
      match: formData.match,
      engineId: formData.engineId,
      variables: formData.variables,
      smlId: formData.smlId,
      reply: formData.reply
    }
    if (isEdit.value && formData.id) {
      await autoReplyApi.update(formData.id, data)
      ElMessage.success('Updated')
    } else {
      await autoReplyApi.create(data)
      ElMessage.success('Created')
    }
    dialogVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || 'Operation failed')
  }
}

const handleDialogClose = () => {
  formRef.value?.resetFields()
  smlTemplateContent.value = ''
}

onMounted(() => {
  loadData()
  loadEngines()
  loadSmlTree()
})
</script>

<style scoped>
.autoreply-page { padding: 4px 4px 16px 4px; height: calc(100vh - 85px); min-height: 400px; box-sizing: border-box; }
.card-header-actions { display: flex; justify-content: flex-end; margin-bottom: 16px; }
.search-form { margin-bottom: 20px; padding: 20px; background-color: #f5f5f5; border-radius: 4px; }
.pagination { margin-top: 20px; text-align: right; }
</style>
