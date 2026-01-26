<template>
  <div class="communication-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>Communication Process</span>
          <div class="header-actions">
            <el-button size="small" @click="refreshData">
              <el-icon><Refresh /></el-icon>
              Refresh
            </el-button>
            <el-button size="small" @click="clearLogs">
              <el-icon><Delete /></el-icon>
              Clear Logs
            </el-button>
          </div>
        </div>
      </template>

      <div class="comm-layout">
        <!-- Left Panel -->
        <div class="left-panel">
          <!-- Engine List -->
          <div class="panel-section engine-section">
            <div class="section-header">
              <span>Engines</span>
            </div>
            <div class="engine-list">
              <div
                v-for="engine in engines"
                :key="engine.id"
                class="engine-item"
                :class="{ active: selectedEngineId === engine.id }"
                @click="selectEngine(engine.id)"
              >
                <div class="engine-info">
                  <span class="engine-name">{{ engine.engineName }}</span>
                  <span class="engine-port">({{ engine.port }})</span>
                </div>
                <div class="engine-actions">
                  <el-button
                    :type="isEngineConnected(engine.id) ? 'danger' : 'success'"
                    size="small"
                    circle
                    @click.stop="toggleEngineConnection(engine)"
                    :icon="isEngineConnected(engine.id) ? VideoPause : VideoPlay"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- SML Tree -->
          <div class="panel-section sml-section">
            <div class="section-header">
              <span>SML Files</span>
              <el-button size="small" @click="refreshSmlTree">
                <el-icon><Refresh /></el-icon>
              </el-button>
            </div>
            <div class="sml-tree-container">
              <el-tree
                :key="treeKey"
                :data="smlTreeData"
                node-key="id"
                :props="treeProps"
                :expand-on-click-node="false"
                :highlight-current="true"
                :default-expanded-keys="expandedKeys"
                @node-click="handleSmlNodeClick"
              >
                <template #default="{ node, data }">
                  <span class="tree-node">
                    <el-icon v-if="data.type === 'folder'"><Folder /></el-icon>
                    <el-icon v-else><Document /></el-icon>
                    <span class="node-label">{{ node.label }}</span>
                  </span>
                </template>
              </el-tree>
            </div>
          </div>
        </div>

        <!-- Center Panel - WebSocket Logs -->
        <div class="center-panel">
          <div class="section-header">
            <span>SECS Communication Logs</span>
            <span class="log-status">
              <el-tag :type="wsConnected ? 'success' : 'danger'" size="small">
                {{ wsConnected ? 'Connected' : 'Disconnected' }}
              </el-tag>
            </span>
          </div>
          <div class="log-container">
            <div ref="logContainer" class="log-editor-container"></div>
          </div>
        </div>

        <!-- Right Panel - SML Editor -->
        <div class="right-panel">
          <div class="section-header">
            <span>SML Content Editor</span>
            <div class="editor-actions" v-if="selectedSmlFile">
              <el-button size="small" @click="saveSmlFile">
                <el-icon><DocumentAdd /></el-icon>
                Save
              </el-button>
            </div>
          </div>
          <div class="editor-container">
            <div v-if="!selectedSmlFile" class="editor-placeholder">
              <el-empty description="Select an SML file to edit" />
            </div>
            <div v-else ref="smlEditorContainer" class="sml-editor-container"></div>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Delete, VideoPlay, VideoPause, Folder, Document, DocumentAdd } from '@element-plus/icons-vue'
import * as monaco from 'monaco-editor'
import loader from '@monaco-editor/loader'
 import { engineApi } from '../api/engine'
import { smlApi } from '../api/sml'
import type { SMLNode } from '../types'

interface Engine {
  id: number
  engineName: string
  ip: string
  port: number
  mode: string
  deviceId: number
  description?: string
}

// Reactive data
const engines = ref<Engine[]>([])
const selectedEngineId = ref<number | null>(null)
const connectedEngines = ref<Set<number>>(new Set())
const smlTreeData = ref<SMLNode[]>([])
const selectedSmlFile = ref<SMLNode | null>(null)
const expandedKeys = ref<number[]>([])
const treeKey = ref(0)
const wsConnected = ref(false)
const websockets = ref<Map<number, WebSocket>>(new Map())

// Editor references
const logContainer = ref<HTMLElement>()
const smlEditorContainer = ref<HTMLElement>()
let logEditor: monaco.editor.IStandaloneCodeEditor | null = null
let smlEditor: monaco.editor.IStandaloneCodeEditor | null = null

// Tree props
const treeProps = {
  children: 'children',
  label: 'name'
}

// Load engines
const loadEngines = async () => {
  try {
    const response = await engineApi.getEngines({ pageSize: 1000 })
    if (response.data && response.data.data) {
      engines.value = response.data.data
    }
  } catch (error) {
    console.error('Failed to load engines:', error)
    ElMessage.error('Failed to load engine data')
  }
}

// Load SML tree
const loadSmlTree = async () => {
  try {
    const response = await smlApi.getTree()
    if (response.data && response.data.data) {
      smlTreeData.value = JSON.parse(JSON.stringify(response.data.data))
      treeKey.value++
    }
  } catch (error) {
    console.error('Failed to load SML tree:', error)
    ElMessage.error('Failed to load SML tree')
  }
}

// Refresh data
const refreshData = async () => {
  await Promise.all([loadEngines(), loadSmlTree()])
}

const refreshSmlTree = loadSmlTree

// Engine selection
const selectEngine = (engineId: number) => {
  selectedEngineId.value = engineId
}

// Check if engine is connected
const isEngineConnected = (engineId: number) => {
  return connectedEngines.value.has(engineId)
}

// Toggle engine connection
const toggleEngineConnection = async (engine: Engine) => {
  if (isEngineConnected(engine.id)) {
    disconnectEngine(engine.id)
  } else {
    connectEngine(engine)
  }
}

// Connect to engine
const connectEngine = (engine: Engine) => {
  try {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/api/ws/engine/${engine.id}`
    const ws = new WebSocket(wsUrl)

    ws.onopen = () => {
      connectedEngines.value.add(engine.id)
      websockets.value.set(engine.id, ws)
    addLogMessage(`Connected to engine: ${engine.engineName} (${engine.ip}:${engine.port})`)
    ElMessage.success(`Connected to ${engine.engineName}`)
      updateConnectionStatus()
    }

    ws.onmessage = (event) => {
      const message = event.data
      addLogMessage(message)
    }

    ws.onclose = () => {
      connectedEngines.value.delete(engine.id)
      websockets.value.delete(engine.id)
    addLogMessage(`Disconnected from engine: ${engine.engineName}`)
    ElMessage.warning(`Disconnected from ${engine.engineName}`)
      updateConnectionStatus()
    }

    ws.onerror = (error) => {
      console.error('WebSocket error:', error)
    addLogMessage(`Error connecting to engine: ${engine.engineName}`)
    ElMessage.error(`Failed to connect to ${engine.engineName}`)
    }
  } catch (error) {
    console.error('Failed to connect to engine:', error)
    ElMessage.error('Failed to connect to engine')
  }
}

// Disconnect from engine
const disconnectEngine = (engineId: number) => {
  const ws = websockets.value.get(engineId)
  if (ws) {
    ws.close()
  }
}

// Update connection status
const updateConnectionStatus = () => {
  wsConnected.value = connectedEngines.value.size > 0
}

// Handle SML node click
const handleSmlNodeClick = (data: SMLNode) => {
  if (data.type === 'sml') {
    selectedSmlFile.value = data
    loadSmlContent(data.content || '')
  } else {
    selectedSmlFile.value = null
  }
}

// Load SML content in editor
const loadSmlContent = async (content: string) => {
  await nextTick()
  if (smlEditor && smlEditorContainer.value) {
    smlEditor.setValue(content)
  } else if (smlEditorContainer.value) {
    initSmlEditor(content)
  }
}

// Save SML file
const saveSmlFile = async () => {
  if (!selectedSmlFile.value || !smlEditor) return

  try {
    const content = smlEditor.getValue()
    await smlApi.updateNode(selectedSmlFile.value.id, {
      type: 'sml',
      name: selectedSmlFile.value.name,
      parentId: selectedSmlFile.value.parentId,
      content
    })
    ElMessage.success('SML file saved successfully')
  } catch (error) {
    console.error('Failed to save SML file:', error)
    ElMessage.error('Failed to save SML file')
  }
}

// Add log message
const addLogMessage = (message: string) => {
  if (logEditor) {
    const currentContent = logEditor.getValue()
    const timestamp = new Date().toISOString()
    const newMessage = `[${timestamp}] ${message}\n`
    logEditor.setValue(currentContent + newMessage)
    
    // Auto-scroll to bottom
    const model = logEditor.getModel()
    if (model) {
      const lineCount = model.getLineCount()
      logEditor.revealLine(lineCount)
    }
  }
}

// Clear logs
const clearLogs = () => {
  if (logEditor) {
    logEditor.setValue('')
  }
}

// Initialize log editor
const initLogEditor = async () => {
  if (!logContainer.value) return

  const monaco = await loader.init()
  logEditor = monaco.editor.create(logContainer.value, {
    value: '',
    theme: 'vs-dark',
    language: 'plaintext',
    automaticLayout: true,
    fontSize: 14,
    minimap: { enabled: false },
    scrollBeyondLastLine: false,
    wordWrap: 'on',
    readOnly: true
  })
}

// Initialize SML editor
const initSmlEditor = async (content: string = '') => {
  if (!smlEditorContainer.value) return

  const monaco = await loader.init()
  smlEditor = monaco.editor.create(smlEditorContainer.value, {
    value: content,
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
}

// Initialize editors
const initializeEditors = async () => {
  await nextTick()
  await Promise.all([initLogEditor(), initSmlEditor()])
}

// Clean up
const cleanup = () => {
  // Close all WebSocket connections
  websockets.value.forEach(ws => ws.close())
  websockets.value.clear()
  connectedEngines.value.clear()

  // Dispose editors
  if (logEditor) {
    logEditor.dispose()
    logEditor = null
  }
  if (smlEditor) {
    smlEditor.dispose()
    smlEditor = null
  }
}

// Lifecycle
onMounted(async () => {
  await loadEngines()
  await loadSmlTree()
  await initializeEditors()
})

onUnmounted(() => {
  cleanup()
})

// Watch for selected SML file changes
watch(selectedSmlFile, (newFile) => {
  if (newFile && newFile.content) {
    loadSmlContent(newFile.content)
  }
})
</script>

<style scoped>
.communication-page {
  padding: 20px;
  height: calc(100vh - 140px);
  min-height: 700px;
}

.communication-page :deep(.el-card__body) {
  height: 100%;
  padding: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.comm-layout {
  display: flex;
  height: 100%;
  overflow: hidden;
}

/* Left Panel */
.left-panel {
  width: 300px;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #dcdfe6;
  background-color: #fafafa;
}

.panel-section {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
}

.engine-section {
  border-bottom: 1px solid #dcdfe6;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  background-color: #f5f7fa;
  font-weight: bold;
  border-bottom: 1px solid #dcdfe6;
}

.engine-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.engine-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.engine-item:hover {
  background-color: #f0f0f0;
}

.engine-item.active {
  background-color: #e6f7ff;
  border: 1px solid #91d5ff;
}

.engine-info {
  display: flex;
  align-items: center;
  gap: 6px;
}

.engine-name {
  font-weight: 500;
}

.engine-port {
  color: #666;
  font-size: 12px;
}

.engine-actions {
  display: flex;
  gap: 4px;
}

/* SML Tree Section */
.sml-tree-container {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.tree-node {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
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

/* Center Panel - Log Display */
.center-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #dcdfe6;
}

.log-container {
  flex: 1;
  overflow: hidden;
}

.log-editor-container {
  height: 100%;
  width: 100%;
}

.log-status {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* Right Panel - SML Editor */
.right-panel {
  width: 400px;
  display: flex;
  flex-direction: column;
}

.editor-container {
  flex: 1;
  overflow: hidden;
}

.editor-placeholder {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.sml-editor-container {
  height: 100%;
  width: 100%;
}

.editor-actions {
  display: flex;
  gap: 4px;
}

/* Custom scrollbar styles */
.engine-list,
.sml-tree-container {
  scrollbar-width: thin;
  scrollbar-color: #c1c1c1 transparent;
}

.engine-list::-webkit-scrollbar,
.sml-tree-container::-webkit-scrollbar {
  width: 6px;
}

.engine-list::-webkit-scrollbar-track,
.sml-tree-container::-webkit-scrollbar-track {
  background: transparent;
}

.engine-list::-webkit-scrollbar-thumb,
.sml-tree-container::-webkit-scrollbar-thumb {
  background-color: #c1c1c1;
  border-radius: 3px;
}

.engine-list::-webkit-scrollbar-thumb:hover,
.sml-tree-container::-webkit-scrollbar-thumb:hover {
  background-color: #a8a8a8;
}
</style>