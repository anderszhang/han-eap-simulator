<template>
  <div class="communication-page">
    <el-card>
      <div class="comm-layout">
        <!-- Left Panel -->
        <div class="left-panel">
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

        <!-- Center Panel -->
        <CommLogs
          ref="commLogsRef"
          :connected="wsConnected"
          @clear-logs="handleClearLogs"
        />

        <!-- Right Panel -->
        <SmlEditor
          ref="smlEditorRef"
          :selected-file="selectedSmlFile"
          :connected-engine-id="activeLogEngineId"
          @save="handleSaveSml"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useEngines, type EngineItem } from '../composables/useEngines'
import { useWebSocket, type EngineInfo } from '../composables/useWebSocket'
import { smlApi } from '../api/sml'
import { engineApi } from '../api/engine'
import type { SMLNode } from '../types'
import EngineList from './communication/EngineList.vue'
import SmlTree from './communication/SmlTree.vue'
import CommLogs from './communication/CommLogs.vue'
import SmlEditor from './communication/SmlEditor.vue'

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

// 启动/停止engine
const handleToggleEngine = async (engine: EngineItem) => {
  if (engine.status === 'running') {
    // 如果正在订阅日志，先断开
    if (isEngineConnected(engine.id)) {
      disconnectEngine()
    }
    await stopEngine(engine.id)
  } else {
    await startEngine(engine.id)
  }
}

// 开启/关闭日志订阅
const handleToggleLog = (engine: EngineItem) => {
  if (isEngineConnected(engine.id)) {
    // 已经在订阅，断开连接
    disconnectEngine()
  } else {
    // 断开其他engine的日志订阅，连接到新的engine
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

onMounted(async () => {
  await loadEngines()
  await loadSmlTree()
})

onUnmounted(() => {
  disconnectEngine()
})
</script>

<style scoped>
.communication-page {
  height: 100%;
  box-sizing: border-box;
  padding: 8px;
}

.communication-page :deep(.el-card) {
  height: calc(100vh - 24px);
  min-height: 500px;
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
  width: 300px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #dcdfe6;
  background-color: #fafafa;
}

.left-panel :deep(.panel-section) {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
}
</style>