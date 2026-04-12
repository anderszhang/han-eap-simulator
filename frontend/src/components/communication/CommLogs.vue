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
import { registerSMLLanguage } from '../../utils/smlLanguage'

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
let cleared = false

const doFlush = () => {
  flushTimer = null
  if (!editor) return

  if (cleared) {
    cleared = false
    pendingLines = []
    logLines = []
  }

  if (pendingLines.length === 0) return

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
  if (editor) {
    const model = editor.getModel()
    if (model) {
      model.applyEdits([{
        range: model.getFullModelRange(),
        text: ''
      }])
    }
  }
  logLines = []
  pendingLines = []
  cleared = true
  if (flushTimer !== null) {
    clearTimeout(flushTimer)
    flushTimer = null
  }
  emit('clear-logs')
}

onMounted(() => {
  nextTick(() => {
    if (!containerRef.value) return

    registerSMLLanguage()

    editor = monaco.editor.create(containerRef.value, {
      value: '',
      theme: 'sml-light',
      language: 'sml',
      automaticLayout: true,
      fontSize: 13,
      minimap: { enabled: false },
      scrollBeyondLastLine: false,
      wordWrap: 'on',
      readOnly: true,
      lineNumbers: 'on',
      glyphMargin: false,
      folding: true,
      showFoldingControls: 'always',
      foldingStrategy: 'auto',
      foldingMaximumRegions: 5000,
      lineDecorationsWidth: 4,
      lineNumbersMinChars: 4,
      renderLineHighlight: 'none',
      overviewRulerLanes: 0,
      hideCursorInOverviewRuler: true,
      overviewRulerBorder: false,
      scrollbar: { verticalScrollbarSize: 8, horizontalScrollbarSize: 8 }
    })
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
