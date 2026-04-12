<template>
  <div class="engine-section panel-section">
    <div class="section-header">
      <span>Engines</span>
      <el-button size="small" circle @click="emit('refresh')" title="Refresh">
        <el-icon><Refresh /></el-icon>
      </el-button>
    </div>
    <div class="engine-list" v-loading="loading">
      <div
        v-for="engine in engines"
        :key="engine.id"
        class="engine-item"
        :class="{ 
          active: selectedEngineId === engine.id,
          'log-active': logActiveEngineId === engine.id 
        }"
      >
        <div class="engine-info" @click="handleEngineClick(engine.id)">
          <span
            class="status-dot"
            :class="{
              'status-running': engine.status === 'running',
              'status-starting': engine.status === 'starting',
              'status-error': engine.status === 'error'
            }"
            :title="getStatusText(engine.status)"
          />
          <span class="engine-name">{{ engine.engineName }}</span>
          <span class="engine-port">:{{ engine.port }}</span>
        </div>
        <div class="engine-actions">
          <!-- 启动/停止按钮 -->
          <el-button
            :type="engine.status === 'running' ? 'danger' : 'success'"
            size="small"
            circle
            :loading="isOperating(engine.id)"
            :disabled="engine.status === 'starting'"
            @click.stop="handleToggleEngine(engine)"
            :title="engine.status === 'running' ? 'Stop Engine' : 'Start Engine'"
          >
            <el-icon v-if="!isOperating(engine.id)">
              <VideoPause v-if="engine.status === 'running'" />
              <VideoPlay v-else />
            </el-icon>
          </el-button>
          
          <!-- 日志订阅按钮 -->
          <el-button
            :type="logActiveEngineId === engine.id ? 'warning' : 'primary'"
            size="small"
            circle
            :disabled="engine.status !== 'running'"
            @click.stop="handleToggleLog(engine)"
            :title="logActiveEngineId === engine.id ? 'Stop Log Stream' : 'Start Log Stream'"
          >
            <el-icon>
              <Monitor v-if="logActiveEngineId === engine.id" />
              <View v-else />
            </el-icon>
          </el-button>
        </div>
      </div>
      <div v-if="engines.length === 0" class="empty-state">
        <el-empty description="No engines found" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Refresh, VideoPlay, VideoPause, Monitor, View } from '@element-plus/icons-vue'

export interface EngineItem {
  id: number
  engineName: string
  ip: string
  port: number
  mode: string
  deviceId: number
  description?: string
  status?: string
}

interface Props {
  engines: EngineItem[]
  selectedEngineId: number | null
  loading?: boolean
  logActiveEngineId: number | null  // 当前订阅日志的engine
  operatingEngines: Set<number>     // 正在操作的engine
}

interface Emits {
  (e: 'select-engine', id: number): void
  (e: 'toggle-engine', engine: EngineItem): void
  (e: 'toggle-log', engine: EngineItem): void
  (e: 'refresh'): void
}

const props = withDefaults(defineProps<Props>(), {
  loading: false
})

const emit = defineEmits<Emits>()

const isOperating = (engineId: number) => {
  return props.operatingEngines.has(engineId)
}

const getStatusText = (status?: string) => {
  switch (status) {
    case 'running': return 'Running'
    case 'starting': return 'Starting'
    case 'error': return 'Error'
    default: return 'Stopped'
  }
}

const handleEngineClick = (engineId: number) => {
  emit('select-engine', engineId)
}

const handleToggleEngine = (engine: EngineItem) => {
  emit('toggle-engine', engine)
}

const handleToggleLog = (engine: EngineItem) => {
  emit('toggle-log', engine)
}
</script>

<style scoped>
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

.engine-item.log-active {
  background-color: #fff7e6;
  border: 1px solid #ffd591;
}

.engine-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
  min-width: 0;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: #c0c4cc;
  flex-shrink: 0;
}

.status-dot.status-running {
  background-color: #67c23a;
}

.status-dot.status-starting {
  background-color: #e6a23c;
  animation: pulse 1s infinite;
}

.status-dot.status-error {
  background-color: #f56c6c;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.engine-name {
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.engine-port {
  color: #666;
  font-size: 12px;
  flex-shrink: 0;
}

.engine-actions {
  display: flex;
  gap: 4px;
  flex-shrink: 0;
}

.empty-state {
  padding: 20px 0;
  text-align: center;
}

.engine-list {
  scrollbar-width: thin;
  scrollbar-color: #c1c1c1 transparent;
}

.engine-list::-webkit-scrollbar {
  width: 6px;
}

.engine-list::-webkit-scrollbar-track {
  background: transparent;
}

.engine-list::-webkit-scrollbar-thumb {
  background-color: #c1c1c1;
  border-radius: 3px;
}

.engine-list::-webkit-scrollbar-thumb:hover {
  background-color: #a8a8a8;
}
</style>
