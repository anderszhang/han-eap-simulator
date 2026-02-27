<template>
  <div class="right-panel">
    <div class="section-header">
      <span>SML Content Editor</span>
      <div class="editor-actions" v-if="selectedFile">
        <el-button size="small" @click="handleSave">
          <el-icon><DocumentAdd /></el-icon>
          Save
        </el-button>
      </div>
    </div>
    <div class="editor-container">
      <div v-if="!selectedFile" class="editor-placeholder">
        <el-empty description="Select an SML file to edit" />
      </div>
      <div v-else ref="containerRef" class="sml-editor-container"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, type Ref } from 'vue'
import { DocumentAdd } from '@element-plus/icons-vue'
import { useMonacoEditor } from '../../composables/useMonacoEditor'
import type { SMLNode } from '../../types'

interface Props {
  selectedFile: SMLNode | null
}

interface Emits {
  (e: 'save', content: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const containerRef = ref<HTMLElement>() as Ref<HTMLElement>

const { initSmlEditor, loadSmlContent, getSmlContent } = useMonacoEditor()

if (props.selectedFile?.content) {
  initSmlEditor({
    container: containerRef,
    initialContent: props.selectedFile.content
  })
} else {
  initSmlEditor({ container: containerRef })
}

watch(() => props.selectedFile?.content, (newContent) => {
  if (newContent !== undefined) {
    loadSmlContent(newContent)
  }
})

const handleSave = () => {
  const content = getSmlContent()
  if (content !== null) {
    emit('save', content)
  }
}

defineExpose({
  loadContent: loadSmlContent
})
</script>

<style scoped>
.right-panel {
  width: 400px;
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
</style>
