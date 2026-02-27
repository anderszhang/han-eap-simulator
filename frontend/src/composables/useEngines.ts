import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { engineApi } from '../api/engine'

export interface EngineItem {
  id: number
  engineName: string
  ip: string
  port: number
  mode: string
  deviceId: number
  description?: string
  status?: string  // running, stopped, starting, error
}

export function useEngines() {
  const engines = ref<EngineItem[]>([])
  const selectedEngineId = ref<number | null>(null)
  const loading = ref(false)
  const operatingEngines = ref<Set<number>>(new Set())  // 正在启动/停止的engine

  const loadEngines = async () => {
    loading.value = true
    try {
      const response = await engineApi.getEngines({ pageSize: 1000 })
      if (response.data && response.data.data) {
        engines.value = response.data.data
      }
    } catch (error) {
      console.error('Failed to load engines:', error)
      ElMessage.error('Failed to load engine data')
    } finally {
      loading.value = false
    }
  }

  const selectEngine = (engineId: number) => {
    selectedEngineId.value = engineId
  }

  // 启动engine
  const startEngine = async (engineId: number) => {
    if (operatingEngines.value.has(engineId)) return

    operatingEngines.value.add(engineId)
    try {
      await engineApi.startEngine(engineId)
      // 更新engine状态
      const engine = engines.value.find(e => e.id === engineId)
      if (engine) {
        engine.status = 'starting'
      }
      ElMessage.success('Engine starting...')
    } catch (error: any) {
      console.error('Failed to start engine:', error)
      ElMessage.error(error.response?.data?.error || 'Failed to start engine')
    } finally {
      operatingEngines.value.delete(engineId)
    }
  }

  // 停止engine
  const stopEngine = async (engineId: number) => {
    if (operatingEngines.value.has(engineId)) return

    operatingEngines.value.add(engineId)
    try {
      await engineApi.stopEngine(engineId)
      // 更新engine状态
      const engine = engines.value.find(e => e.id === engineId)
      if (engine) {
        engine.status = 'stopped'
      }
      ElMessage.success('Engine stopped')
    } catch (error: any) {
      console.error('Failed to stop engine:', error)
      ElMessage.error(error.response?.data?.error || 'Failed to stop engine')
    } finally {
      operatingEngines.value.delete(engineId)
    }
  }

  // 检查engine是否正在运行
  const isEngineRunning = (engineId: number) => {
    const engine = engines.value.find(e => e.id === engineId)
    return engine?.status === 'running'
  }

  // 检查engine是否正在操作中
  const isEngineOperating = (engineId: number) => {
    return operatingEngines.value.has(engineId)
  }

  // 更新engine状态（从WebSocket接收）
  const updateEngineStatus = (engineId: number, status: string) => {
    const engine = engines.value.find(e => e.id === engineId)
    if (engine) {
      engine.status = status
    }
  }

  // 获取engine信息
  const getEngine = (engineId: number) => {
    return engines.value.find(e => e.id === engineId)
  }

  return {
    engines,
    selectedEngineId,
    loading,
    operatingEngines,
    loadEngines,
    selectEngine,
    startEngine,
    stopEngine,
    isEngineRunning,
    isEngineOperating,
    updateEngineStatus,
    getEngine
  }
}
