<template>
  <div class="communication-page">
    <el-card>
      <div class="comm-layout" ref="layoutRef">
        <!-- Left Panel -->
        <div
          class="left-panel"
          :class="{ collapsed: leftCollapsed }"
          :style="leftCollapsed ? {} : { width: leftWidth + 'px' }"
        >
          <EngineList
            :engines="engines"
            :selected-engine-id="selectedEngineId"
            :loading="loading"
            :log-active-engine-id="activeLogEngineId"
            :operating-engines="operatingEngines"
            @select-engine="handleSelectEngine"
            @toggle-engine="handleToggleEngine"
            @toggle-log="handleToggleLog"
            @refresh="refreshData"
          />

          <SmlTree
            :tree-data="smlTreeData"
            :selected-file="selectedSmlFile"
            :expanded-keys="expandedKeys"
            @node-click="handleSmlNodeClick"
            @node-dblclick="handleSmlDblClick"
            @refresh="loadSmlTree"
          />
        </div>

        <!-- Left Resizer -->
        <div class="resizer" :class="{ 'resizer-collapsed': leftCollapsed }" @mousedown.left="onResizerDown('left', $event)">
          <div class="resizer-btn" @mousedown.stop @click="leftCollapsed = !leftCollapsed">
            <el-icon :size="12"><DArrowRight v-if="leftCollapsed" /><DArrowLeft v-else /></el-icon>
          </div>
        </div>

        <!-- Center Panel -->
        <CommLogs
          ref="commLogsRef"
          :connected="wsConnected"
          @clear-logs="handleClearLogs"
        />

        <!-- Right Resizer -->
        <div class="resizer" :class="{ 'resizer-collapsed': rightCollapsed }" @mousedown.left="onResizerDown('right', $event)">
          <div class="resizer-btn" @mousedown.stop @click="rightCollapsed = !rightCollapsed">
            <el-icon :size="12"><DArrowLeft v-if="rightCollapsed" /><DArrowRight v-else /></el-icon>
          </div>
        </div>

        <!-- Right Panel -->
        <div
          class="right-panel"
          :class="{ collapsed: rightCollapsed }"
          :style="rightCollapsed ? {} : { width: rightWidth + 'px' }"
        >
          <div class="panel-title">{{ selectedSmlFile ? selectedSmlFile.name : 'SML Content' }}</div>
          <SmlEditorInner
            ref="smlEditorRef"
            :selected-file="selectedSmlFile"
            :connected-engine-id="activeLogEngineId"
            @save="handleSaveSml"
          />
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { DArrowLeft, DArrowRight } from '@element-plus/icons-vue'
import { useEngines, type EngineItem } from '../composables/useEngines'
import { useWebSocket, type EngineInfo } from '../composables/useWebSocket'
import { smlApi } from '../api/sml'
import { engineApi } from '../api/engine'
import type { SMLNode } from '../types'
import EngineList from './communication/EngineList.vue'
import SmlTree from './communication/SmlTree.vue'
import CommLogs from './communication/CommLogs.vue'
import SmlEditor from './communication/SmlEditor.vue'

const SmlEditorInner = SmlEditor

const { 
  engines, 
  selectedEngineId, 
  loading, 
  operatingEngines,
  loadEngines, 
  selectEngine,
  startEngine,
  stopEngine,
  updateEngineStatus,
  getEngine
} = useEngines()

const {
  wsConnected,
  activeLogEngineId,
  connectEngine,
  disconnectEngine,
  isEngineConnected
} = useWebSocket({
  onConnect: (engineId: number) => {
    const engine = getEngine(engineId)
    if (engine) {
      ElMessage.success(`Log stream connected to ${engine.engineName}`)
    }
  },
  onDisconnect: (engineId: number) => {
    const engine = getEngine(engineId)
    if (engine) {
      ElMessage.info(`Log stream disconnected from ${engine.engineName}`)
    }
  },
  onMessage: (_engineId: number, message: string) => {
    if (commLogsRef.value) {
      commLogsRef.value.addLogMessage(message)
    }
  },
  onError: (engineId: number) => {
    const engine = getEngine(engineId)
    if (engine) {
      ElMessage.error(`Failed to connect log stream to ${engine.engineName}`)
    }
  },
  onStatus: (engineId: number, status: string) => {
    updateEngineStatus(engineId, status)
  }
})

const smlTreeData = ref<SMLNode[]>([])
const selectedSmlFile = ref<SMLNode | null>(null)
const expandedKeys = ref<number[]>([])

const commLogsRef = ref<InstanceType<typeof CommLogs>>()
const smlEditorRef = ref<InstanceType<typeof SmlEditor>>()
const layoutRef = ref<HTMLElement>()

const leftCollapsed = ref(false)
const rightCollapsed = ref(false)
const leftWidth = ref(300)
const rightWidth = ref(420)

const MIN_WIDTH = 200
const MAX_RATIO = 0.4

let resizing: 'left' | 'right' | null = null
let startX = 0
let startWidth = 0

const onResizerDown = (side: 'left' | 'right', e: MouseEvent) => {
  const collapsed = side === 'left' ? leftCollapsed.value : rightCollapsed.value
  if (collapsed) return
  e.preventDefault()
  resizing = side
  startX = e.clientX
  startWidth = side === 'left' ? leftWidth.value : rightWidth.value
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
}

const onMouseMove = (e: MouseEvent) => {
  if (!resizing || !layoutRef.value) return
  const layoutWidth = layoutRef.value.offsetWidth
  const maxW = layoutWidth * MAX_RATIO

  if (resizing === 'left') {
    const delta = e.clientX - startX
    leftWidth.value = Math.min(maxW, Math.max(MIN_WIDTH, startWidth + delta))
  } else {
    const delta = startX - e.clientX
    rightWidth.value = Math.min(maxW, Math.max(MIN_WIDTH, startWidth + delta))
  }
}

const onMouseUp = () => {
  if (!resizing) return
  resizing = null
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
}

onMounted(async () => {
  document.addEventListener('mousemove', onMouseMove)
  document.addEventListener('mouseup', onMouseUp)
  await loadEngines()
  await loadSmlTree()
})

onUnmounted(() => {
  document.removeEventListener('mousemove', onMouseMove)
  document.removeEventListener('mouseup', onMouseUp)
  disconnectEngine()
})

const loadSmlTree = async () => {
  try {
    const response = await smlApi.getTree()
    if (response.data && response.data.data) {
      smlTreeData.value = JSON.parse(JSON.stringify(response.data.data))
    }
  } catch (error) {
    console.error('Failed to load SML tree:', error)
    ElMessage.error('Failed to load SML tree')
  }
}

const refreshData = async () => {
  await Promise.all([loadEngines(), loadSmlTree()])
}

const handleSelectEngine = (engineId: number) => {
  selectEngine(engineId)
}

const handleToggleEngine = async (engine: EngineItem) => {
  if (engine.status === 'running') {
    if (isEngineConnected(engine.id)) {
      disconnectEngine()
    }
    await stopEngine(engine.id)
  } else {
    await startEngine(engine.id)
  }
}

const handleToggleLog = (engine: EngineItem) => {
  if (isEngineConnected(engine.id)) {
    disconnectEngine()
  } else {
    disconnectEngine()
    connectEngine(engine as unknown as EngineInfo)
  }
}

const handleSmlNodeClick = (data: SMLNode) => {
  if (data.type === 'sml') {
    selectedSmlFile.value = data
  } else {
    selectedSmlFile.value = null
  }
}

const handleSmlDblClick = async (data: SMLNode) => {
  selectedSmlFile.value = data

  if (!activeLogEngineId.value) {
    ElMessage.warning('Subscribe to an engine log stream first, then double-click to send.')
    return
  }

  if (!data.content?.trim()) {
    ElMessage.warning('SML file has no content')
    return
  }

  try {
    await engineApi.sendSML(activeLogEngineId.value, data.content)
    ElMessage.success(`Sent "${data.name}" to engine`)
  } catch (error: any) {
    ElMessage.error(error?.response?.data?.error || 'Failed to send SML')
  }
}

const handleClearLogs = () => {
  if (commLogsRef.value) {
    commLogsRef.value.clearLogs()
  }
}

const handleSaveSml = async (content: string) => {
  if (!selectedSmlFile.value) return

  try {
    await smlApi.updateNode(selectedSmlFile.value.id, {
      type: 'sml',
      name: selectedSmlFile.value.name,
      parentId: selectedSmlFile.value.parentId,
      content
    })
    selectedSmlFile.value = { ...selectedSmlFile.value, content }
    updateSmlNodeContent(smlTreeData.value, selectedSmlFile.value.id, content)
    ElMessage.success('SML file saved successfully')
  } catch (error) {
    console.error('Failed to save SML file:', error)
    ElMessage.error('Failed to save SML file')
  }
}

function updateSmlNodeContent(nodes: SMLNode[], id: number, content: string) {
  for (const node of nodes) {
    if (node.id === id) {
      node.content = content
      return
    }
    if (node.children?.length) {
      updateSmlNodeContent(node.children, id, content)
    }
  }
}
</script>

<style scoped>
.communication-page {
  height: 100%;
  box-sizing: border-box;
  padding: 4px;
}

.communication-page :deep(.el-card) {
  height: calc(100vh - 60px);
  min-height: 400px;
}

.communication-page :deep(.el-card__body) {
  height: 100%;
  padding: 0;
  display: flex;
  flex-direction: column;
}

.comm-layout {
  display: flex;
  flex: 1;
  overflow: hidden;
  min-height: 0;
}

.left-panel {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background-color: #fafafa;
  overflow: hidden;
  transition: width 0.2s ease;
}

.left-panel.collapsed {
  width: 0 !important;
}

.left-panel :deep(.panel-section) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
}

.right-panel {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background-color: #fafafa;
  overflow: hidden;
  transition: width 0.2s ease;
}

.right-panel.collapsed {
  width: 0 !important;
}

.panel-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  height: 48px;
  box-sizing: border-box;
  background-color: #f5f7fa;
  border-bottom: 1px solid #dcdfe6;
  font-weight: bold;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.resizer {
  width: 6px;
  flex-shrink: 0;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: col-resize;
  z-index: 1;
}

.resizer::before {
  content: '';
  position: absolute;
  top: 0;
  bottom: 0;
  left: 2.5px;
  width: 1px;
  background-color: #dcdfe6;
}

.resizer.resizer-collapsed::before {
  background-color: transparent;
}

.resizer.resizer-collapsed {
  cursor: default;
}

.resizer-btn {
  position: relative;
  z-index: 2;
  width: 16px;
  height: 16px;
  border-radius: 8px;
  background: #dcdfe6;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 0.15s;
}

.resizer-btn:hover {
  background: #409eff;
  color: #fff;
}
</style>
