<template>
  <div class="center-panel">
    <div class="section-header">
      <span>SECS Communication Logs</span>
      <span class="log-status">
        <el-tag :type="connected ? 'success' : 'danger'" size="small">
          {{ connected ? 'Connected' : 'Disconnected' }}
        </el-tag>
      </span>
    </div>
    <div class="log-container">
      <textarea 
        ref="logArea"
        class="log-textarea"
        readonly
        :value="logContent"
      ></textarea>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick } from 'vue'

interface Props {
  connected: boolean
}

interface Emits {
  (e: 'clear-logs'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const logContent = ref('')
const logArea = ref<HTMLTextAreaElement | null>(null)
const maxLogLines = 2000

const addLogMessage = (message: string) => {
  const timestamp = new Date().toISOString()
  const newLine = `[${timestamp}] ${message}\n`
  
  logContent.value += newLine
  
  // 限制行数
  const lines = logContent.value.split('\n')
  if (lines.length > maxLogLines) {
    logContent.value = lines.slice(-maxLogLines).join('\n')
  }
  
  // 滚动到底部
  nextTick(() => {
    if (logArea.value) {
      logArea.value.scrollTop = logArea.value.scrollHeight
    }
  })
}

const clearLogs = () => {
  logContent.value = ''
  emit('clear-logs')
}

defineExpose({
  addLogMessage,
  clearLogs
})
</script>

<style scoped>
.center-panel {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #dcdfe6;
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

.log-container {
  flex: 1;
  overflow: hidden;
  display: flex;
}

.log-textarea {
  flex: 1;
  width: 100%;
  height: 100%;
  border: none;
  outline: none;
  resize: none;
  padding: 10px;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.5;
  background-color: #1e1e1e;
  color: #d4d4d4;
  white-space: pre-wrap;
  word-wrap: break-word;
}

.log-textarea:focus {
  outline: none;
}

.log-status {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
