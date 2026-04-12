<template>
  <div class="center-panel">
    <div class="section-header">
      <span>SECS Communication Logs</span>
      <span class="log-status">
        <el-tag :type="connected ? 'success' : 'danger'" size="small">
          {{ connected ? 'Connected' : 'Disconnected' }}
        </el-tag>
        <el-button size="small" circle @click="clearLogs" title="Clear Logs">
          <el-icon><Delete /></el-icon>
        </el-button>
      </span>
    </div>
    <div class="log-container" ref="containerRef"></div>
  </div>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted, onUnmounted } from 'vue'
import { Delete } from '@element-plus/icons-vue'
import * as monaco from 'monaco-editor'

interface Props {
  connected: boolean
}

interface Emits {
  (e: 'clear-logs'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const containerRef = ref<HTMLElement>()
let editor: monaco.editor.IStandaloneCodeEditor | null = null

const maxLogLines = 2000
let logLines: string[] = []
let pendingLines: string[] = []
let flushTimer: number | null = null

const doFlush = () => {
  flushTimer = null
  if (!editor || pendingLines.length === 0) return

  logLines.push(...pendingLines)
  pendingLines = []

  if (logLines.length > maxLogLines) {
    logLines = logLines.slice(-maxLogLines)
  }

  editor.setValue(logLines.join('\n'))
  editor.revealLine(editor.getModel()!.getLineCount())
}

const scheduleFlush = () => {
  if (flushTimer !== null) return
  flushTimer = window.setTimeout(doFlush, 100)
}

const addLogMessage = (message: string) => {
  if (!editor) return
  pendingLines.push(message)
  scheduleFlush()
}

const clearLogs = () => {
  logLines = []
  pendingLines = []
  if (flushTimer !== null) {
    clearTimeout(flushTimer)
    flushTimer = null
  }
  if (editor) {
    editor.setValue('')
  }
  emit('clear-logs')
}

onMounted(() => {
  nextTick(() => {
    if (!containerRef.value) return

    const rect = containerRef.value.getBoundingClientRect()
    console.log('[CommLogs] container rect:', rect.width, 'x', rect.height)

    editor = monaco.editor.create(containerRef.value, {
      value: '',
      theme: 'vs',
      language: 'plaintext',
      automaticLayout: true,
      fontSize: 13,
      minimap: { enabled: false },
      scrollBeyondLastLine: false,
      wordWrap: 'on',
      readOnly: true,
      lineNumbers: 'off',
      glyphMargin: false,
      folding: false,
      lineDecorationsWidth: 0,
      lineNumbersMinChars: 0,
      renderLineHighlight: 'none',
      overviewRulerLanes: 0,
      hideCursorInOverviewRuler: true,
      overviewRulerBorder: false,
      scrollbar: { verticalScrollbarSize: 8, horizontalScrollbarSize: 8 }
    })

    console.log('[CommLogs] editor created, layout width:', editor.getLayoutInfo().width, 'height:', editor.getLayoutInfo().height)
  })
})

onUnmounted(() => {
  if (flushTimer !== null) {
    clearTimeout(flushTimer)
    flushTimer = null
  }
  if (editor) {
    editor.dispose()
    editor = null
  }
})

defineExpose({ addLogMessage, clearLogs })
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
  min-height: 0;
  overflow: hidden;
}

.log-status {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
