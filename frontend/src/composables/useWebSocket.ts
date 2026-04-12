import { ref, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'

export interface EngineConnectionCallbacks {
  onMessage?: (engineId: number, message: string) => void
  onStatus?: (engineId: number, status: string) => void  // 状态变更回调
  onConnect?: (engineId: number) => void
  onDisconnect?: (engineId: number) => void
  onError?: (engineId: number, error: Event) => void
}

export interface EngineInfo {
  id: number
  engineName: string
  ip: string
  port: number
}

// WebSocket消息格式（与后端一致）
interface WSMessage {
  type: string       // "log" or "status"
  engineId: number
  timestamp: string
  direction: string  // "send" or "receive"
  content: string
}

export function useWebSocket(callbacks?: EngineConnectionCallbacks) {
  const wsConnected = ref(false)
  const activeLogEngineId = ref<number | null>(null)  // 当前订阅日志的engine
  const websocket = ref<WebSocket | null>(null)

  // 连接到指定engine的WebSocket日志流
  const connectEngine = (engine: EngineInfo) => {
    // 如果已经有连接，先断开
    if (websocket.value) {
      disconnectEngine()
    }

    try {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const host = import.meta.env.DEV ? 'localhost:8080' : window.location.host
      const wsUrl = `${protocol}//${host}/api/ws/engine/${engine.id}`
      const ws = new WebSocket(wsUrl)

      ws.onopen = () => {
        activeLogEngineId.value = engine.id
        websocket.value = ws
        wsConnected.value = true
        callbacks?.onConnect?.(engine.id)
      }

      ws.onmessage = (event) => {
        try {
          const data: WSMessage = JSON.parse(event.data)
          if (data.type === 'log') {
            // 格式化日志消息显示，包含时间戳
            const dirLabel = data.direction === 'send' ? 'Send' : 'Receive'
            const formattedMessage = `${data.timestamp}   ${dirLabel}   ${data.content}`
            callbacks?.onMessage?.(engine.id, formattedMessage)
          } else if (data.type === 'status') {
            // 状态变更
            callbacks?.onStatus?.(engine.id, data.content)
            callbacks?.onMessage?.(engine.id, `${data.timestamp}   STATUS   ${data.content}`)
          }
        } catch {
          // 如果不是JSON，直接显示原始消息
          callbacks?.onMessage?.(engine.id, event.data)
        }
      }
      ws.onclose = () => {
        activeLogEngineId.value = null
        websocket.value = null
        wsConnected.value = false
        callbacks?.onDisconnect?.(engine.id)
      }

      ws.onerror = (error) => {
        console.error('WebSocket error:', error)
        callbacks?.onError?.(engine.id, error)
      }
    } catch (error) {
      console.error('Failed to connect to engine:', error)
      ElMessage.error(`Failed to connect to ${engine.engineName}`)
    }
  }

  // 断开WebSocket连接
  const disconnectEngine = () => {
    if (websocket.value) {
      websocket.value.close()
      websocket.value = null
    }
    activeLogEngineId.value = null
    wsConnected.value = false
  }

  // 检查指定engine是否正在订阅日志
  const isEngineConnected = (engineId: number) => {
    return activeLogEngineId.value === engineId
  }

  // 获取当前订阅日志的engine ID
  const getActiveLogEngineId = () => {
    return activeLogEngineId.value
  }

  onUnmounted(() => {
    disconnectEngine()
  })

  return {
    wsConnected,
    activeLogEngineId,
    websocket,
    connectEngine,
    disconnectEngine,
    isEngineConnected,
    getActiveLogEngineId
  }
}
