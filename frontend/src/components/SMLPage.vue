<template>
  <div class="sml-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>SML - SECS Message Editor</span>
        </div>
      </template>

      <div class="sml-layout">
        <div class="left-panel">
          <div class="panel-header">
            <span>File Explorer</span>
            <el-button size="small" @click="loadTree">
              <el-icon><Refresh /></el-icon>
            </el-button>
          </div>

          <el-tree
            :key="treeKey"
            :data="treeData"
            node-key="id"
            :props="treeProps"
            :expand-on-click-node="false"
            :highlight-current="true"
            :default-expanded-keys="expandedKeys"
            @node-click="handleNodeClick"
          >
             <template #default="{ node, data }">
               <span class="tree-node">
                 <el-icon v-if="data.type === 'folder'"><Folder /></el-icon>
                 <el-icon v-else><Document /></el-icon>
                 <span class="node-label">{{ node.label }}</span>
                 <span class="node-actions">
                   <el-button
                     type="primary"
                     size="small"
                     link
                     @click.stop="handleCopy(data)"
                     title="Copy"
                   >
                     <el-icon><CopyDocument /></el-icon>
                   </el-button>
                   <el-button
                     type="danger"
                     size="small"
                     link
                     @click.stop="handleDelete(data)"
                     title="Delete"
                   >
                     <el-icon><Delete /></el-icon>
                   </el-button>
                 </span>
               </span>
             </template>
          </el-tree>
        </div>

        <div class="right-panel">
          <div class="form-panel">
            <el-form :model="formData" :rules="formRules" ref="formRef" inline>
              <el-form-item label="Type" prop="type">
                <el-select v-model="formData.type" placeholder="Select Type" @change="handleTypeChange" style="width: 240px">
                  <el-option label="Folder" value="folder" />
                  <el-option label="SML" value="sml" />
                </el-select>
              </el-form-item>

               <el-form-item label="Parent" prop="parentId">
                 <el-tree-select
                   v-model="formData.parentId"
                   :data="flatTreeData"
                   node-key="id"
                   :props="treeSelectProps"
                   clearable
                   placeholder="Select Parent (Optional)"
                   style="width: 240px"
                 />
               </el-form-item>

              <el-form-item label="Name" prop="name">
                <el-input
                  v-model="formData.name"
                  placeholder="Enter Name (Max 30 chars)"
                  maxlength="30"
                  show-word-limit
                  clearable
                />
              </el-form-item>

              <el-form-item>
                <el-button type="primary" @click="handleSubmit">
                  {{ isEditMode ? 'Edit' : 'Add' }}
                </el-button>
                <el-button v-if="isEditMode" @click="handleCancel">Cancel</el-button>
              </el-form-item>
            </el-form>
          </div>

          <div class="editor-panel" v-show="formData.type === 'sml'">
            <div class="editor-header">SML Content Editor</div>
            <div ref="editorContainer" style="height: 100%; width: 100%;"></div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

 <script setup lang="ts">
 import { ref, reactive, onMounted, computed, onUnmounted, watch } from 'vue'
 import { ElMessage, ElMessageBox } from 'element-plus'
 import { Refresh, Folder, Document, CopyDocument, Delete } from '@element-plus/icons-vue'
 import * as monaco from 'monaco-editor'
 import loader from '@monaco-editor/loader'
 import { smlApi } from '../api/sml'
 import type { SMLNode, SMLNodeRequest } from '../types'

let editor: monaco.editor.IStandaloneCodeEditor | null = null
const editorContainer = ref<HTMLElement>()
const formRef = ref()
const treeData = ref<SMLNode[]>([])
const selectedNode = ref<SMLNode | null>(null)
const isEditMode = ref(false)
const treeKey = ref(0)
const expandedKeys = ref<number[]>([])

const formData = reactive<SMLNodeRequest>({
  type: 'folder',
  name: '',
  parentId: undefined,
  content: ''
})

const treeProps = {
  children: 'children',
  label: 'name'
}

 const treeSelectProps = {
  children: 'children',
  label: 'name'
}

const formRules = {
  type: [
    { required: true, message: 'Please select type', trigger: 'change' }
  ],
  name: [
    { required: true, message: 'Please enter name', trigger: 'blur' },
    { min: 1, max: 30, message: 'Name length should be 1 to 30 characters', trigger: 'blur' }
  ],
  content: [
    {
      required: true,
      validator: (_rule: any, value: string, callback: any) => {
        if (formData.type === 'sml' && !value) {
          callback(new Error('SML content is required for SML type'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

const flatTreeData = computed(() => {
  const flatten = (nodes: SMLNode[]): SMLNode[] => {
    let result: SMLNode[] = []
    for (const node of nodes) {
      if (node.type === 'folder') {
        result.push({ ...node, children: [] })
        if (node.children && node.children.length > 0) {
          result = result.concat(flatten(node.children))
        }
      }
    }
    return result
  }
  return flatten(treeData.value)
})

 const loadTree = async () => {
  try {
    const response = await smlApi.getTree()
    if (response.data && response.data.data) {
      treeData.value = JSON.parse(JSON.stringify(response.data.data))
      treeKey.value++
    }
  } catch (error) {
    console.error('Failed to load SML tree:', error)
    ElMessage.error('Failed to load SML tree')
  }
}

const handleNodeClick = (data: SMLNode) => {
  selectedNode.value = data
  isEditMode.value = true

  formData.type = data.type
  formData.name = data.name
  formData.parentId = data.parentId
  formData.content = data.content || ''
}

 const handleTypeChange = () => {
  if (formData.type === 'folder') {
    formData.content = ''
  }
}

const handleCopy = async (node: SMLNode) => {
  try {
    await ElMessageBox.confirm(
      `Are you sure you want to copy "${node.name}"?`,
      'Confirm Copy',
      {
        confirmButtonText: 'Copy',
        cancelButtonText: 'Cancel',
        type: 'info'
      }
    )

    await smlApi.createNode({
      type: node.type,
      name: `${node.name} (Copy)`,
      parentId: node.parentId,
      content: node.content
    })

    ElMessage.success('Copy successful')
    await loadTree()

    if (node.parentId && !expandedKeys.value.includes(node.parentId)) {
      expandedKeys.value = [...expandedKeys.value, node.parentId]
    }
  } catch (error: any) {
    if (error !== 'cancel') {
      if (error.response?.data?.error) {
        ElMessage.error(error.response.data.error)
      } else {
        ElMessage.error('Copy failed')
      }
    }
  }
}

const handleDelete = async (node: SMLNode) => {
  try {
    const childCount = await smlApi.countChildren(node.id)

    if (childCount && childCount > 0) {
      ElMessage.warning('Cannot delete folder with children. Please delete children first.')
      return
    }

    await ElMessageBox.confirm(
      `Are you sure you want to delete "${node.name}"?`,
      'Confirm Delete',
      {
        confirmButtonText: 'Delete',
        cancelButtonText: 'Cancel',
        type: 'warning'
      }
    )

    await smlApi.deleteNode(node.id)

    if (selectedNode.value && selectedNode.value.id === node.id) {
      resetForm()
    }

    ElMessage.success('Delete successful')
    await loadTree()
  } catch (error: any) {
    if (error !== 'cancel') {
      if (error.response?.data?.error) {
        ElMessage.error(error.response.data.error)
      } else {
        ElMessage.error('Delete failed')
      }
    }
  }
}

const handleSubmit = async () => {
  try {
    await formRef.value.validate()

    if (isEditMode.value && selectedNode.value) {
      await smlApi.updateNode(selectedNode.value.id, formData)
      ElMessage.success('Update successful')
    } else {
      await smlApi.createNode(formData)
      ElMessage.success('Add successful')
    }

    resetForm()
    await loadTree()

    // Expand the parent node if we added a child
    if (formData.parentId && !expandedKeys.value.includes(formData.parentId)) {
      expandedKeys.value = [...expandedKeys.value, formData.parentId]
    }
  } catch (error: any) {
    if (error.response?.data?.error) {
      ElMessage.error(error.response.data.error)
    } else if (error.message) {
      ElMessage.error(error.message)
    }
  }
}

const handleCancel = () => {
  resetForm()
}

const initEditor = async () => {
  const monaco = await loader.init()

  editor = monaco.editor.create(editorContainer.value!, {
    value: formData.content,
    theme: 'vs-dark',
    language: 'xml',
    automaticLayout: true,
    fontSize: 14,
    minimap: { enabled: false },
    scrollBeyondLastLine: false,
    wordWrap: 'on',
    formatOnPaste: true,
    formatOnType: true
  })

  if (editor) {
    editor.onDidChangeModelContent(() => {
      formData.content = editor!.getValue()
    })
  }
}

const updateEditorContent = () => {
  if (editor) {
    const currentValue = editor.getValue()
    if (currentValue !== formData.content) {
      editor.setValue(formData.content || '')
    }
  }
}

 const resetForm = () => {
  isEditMode.value = false
  selectedNode.value = null
  formData.type = 'folder'
  formData.name = ''
  formData.parentId = undefined
  formData.content = ''

  if (formRef.value) {
    formRef.value.clearValidate()
  }
}

onMounted(() => {
  loadTree()
  initEditor()
})

onUnmounted(() => {
  if (editor) {
    editor.dispose()
  }
})

watch(() => formData.type, (newType) => {
  if (newType === 'sml' && !editor && editorContainer.value) {
    setTimeout(() => {
      initEditor()
    }, 100)
  }
})

watch(() => formData.content, () => {
  if (editor) {
    updateEditorContent()
  }
})
</script>

<style scoped>
.sml-page {
  padding: 20px;
  height: calc(100vh - 140px);
  min-height: 700px;
}

.sml-page :deep(.el-card__body) {
  height: 100%;
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.sml-layout {
  display: flex;
  height: 100%;
  overflow: hidden;
}

.left-panel {
  width: 300px;
  min-height: 500px;
  border-right: 1px solid #dcdfe6;
  display: flex;
  flex-direction: column;
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  border-bottom: 1px solid #dcdfe6;
  background-color: #f5f7fa;
  font-weight: bold;
}

.left-panel :deep(.el-tree) {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.tree-node {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
  justify-content: space-between;
  padding-right: 8px;
}

.tree-node .el-icon {
  font-size: 16px;
}

.node-label {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-actions {
  display: none;
  gap: 4px;
}

.tree-node:hover .node-actions {
  display: flex;
}

.node-actions .el-button {
  padding: 4px;
}

.right-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 500px;
}

.form-panel {
  padding: 20px;
  border-bottom: 1px solid #dcdfe6;
  background-color: #fafafa;
}

.form-panel :deep(.el-form-item) {
  margin-right: 20px;
  margin-bottom: 16px;
}

.editor-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 450px;
}

.editor-header {
  padding: 8px 12px;
  background-color: #1e1e1e;
  color: #ffffff;
  font-size: 12px;
  font-weight: bold;
  border-bottom: 1px solid #3e3e42;
}
</style>
