<template>
  <div class="right-panel">
    <div class="section-header">
      <span>{{ selectedFile ? selectedFile.name : 'SML Content' }}</span>
    </div>
    <div class="editor-body">
      <div class="toolbar" v-if="selectedFile">
        <el-tooltip content="Send" placement="left">
          <el-button size="small" circle type="primary" @click="handleSend" :loading="sending" :disabled="!canSend">
            <el-icon><Promotion /></el-icon>
          </el-button>
        </el-tooltip>
        <el-tooltip content="Save" placement="left">
          <el-button size="small" circle @click="handleSave">
            <el-icon><DocumentAdd /></el-icon>
          </el-button>
        </el-tooltip>
      </div>
      <div class="editor-container">
        <div v-show="!selectedFile" class="editor-placeholder">
          <el-empty description="Select an SML file to view content" />
        </div>
        <div v-show="selectedFile" ref="containerRef" class="sml-editor-container"></div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, nextTick, computed, onUnmounted, type Ref } from 'vue'
import { DocumentAdd, Promotion } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import * as monaco from 'monaco-editor'
import { engineApi } from '../../api/engine'
import { registerSMLLanguage } from '../../utils/smlLanguage'
import type { SMLNode } from '../../types'

interface Props {
  selectedFile: SMLNode | null
  connectedEngineId: number | null
}

interface Emits {
  (e: 'save', content: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const containerRef = ref<HTMLElement>() as Ref<HTMLElement>
const sending = ref(false)
const canSend = computed(() => props.connectedEngineId !== null && !sending.value)

let editor: monaco.editor.IStandaloneCodeEditor | null = null

const ensureEditor = async () => {
  if (editor) return
  await nextTick()
  if (!containerRef.value) return
  registerSMLLanguage()
  editor = monaco.editor.create(containerRef.value, {
    value: '',
    theme: 'sml-light',
    language: 'sml',
    automaticLayout: true,
    fontSize: 14,
    minimap: { enabled: false },
    scrollBeyondLastLine: false,
    wordWrap: 'on'
  })
}

watch(() => props.selectedFile, async (newFile) => {
  if (!newFile) return
  await ensureEditor()
  if (editor && newFile.content) {
    editor.setValue(newFile.content)
  }
})

onUnmounted(() => {
  if (editor) {
    editor.dispose()
    editor = null
  }
})

const handleSend = async () => {
  if (!props.connectedEngineId) {
    ElMessage.warning('No engine connected. Subscribe to an engine log first.')
    return
  }
  const content = editor?.getValue()
  if (!content?.trim()) {
    ElMessage.warning('No SML content to send')
    return
  }

  sending.value = true
  try {
    await engineApi.sendSML(props.connectedEngineId, content)
    ElMessage.success('SML message sent')
  } catch (error: any) {
    ElMessage.error(error?.response?.data?.error || 'Failed to send SML')
  } finally {
    sending.value = false
  }
}

const handleSave = () => {
  const content = editor?.getValue()
  if (content != null) {
    emit('save', content)
  }
}
</script>

<style scoped>
.right-panel {
  width: 420px;
  flex-shrink: 0;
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

.editor-body {
  flex: 1;
  display: flex;
  overflow: hidden;
}

.toolbar {
  width: 44px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 10px 0;
  border-right: 1px solid #e4e7ed;
  background-color: #fafafa;
}

.toolbar :deep(.el-button.is-circle) {
  width: 32px;
  height: 32px;
  margin-left: 0;
}

.editor-container {
  flex: 1;
  overflow: hidden;
  min-width: 0;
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
</style>
