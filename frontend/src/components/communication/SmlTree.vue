<template>
  <div class="sml-section panel-section">
    <div class="section-header">
      <span>SML Files</span>
      <el-button size="small" circle @click="handleRefresh" title="Refresh">
        <el-icon><Refresh /></el-icon>
      </el-button>
    </div>
    <div class="sml-tree-container">
      <el-tree
        :key="treeKey"
        :data="treeData"
        node-key="id"
        :props="treeProps"
        :expand-on-click-node="false"
        :highlight-current="true"
        :default-expanded-keys="expandedKeys"
        @node-click="handleNodeClick"
      >
        <template #default="{ node, data }">
          <span class="tree-node" @dblclick.stop="handleDblClick(data)">
            <el-icon v-if="data.type === 'folder'"><Folder /></el-icon>
            <el-icon v-else><Document /></el-icon>
            <span class="node-label">{{ node.label }}</span>
          </span>
        </template>
      </el-tree>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Refresh, Folder, Document } from '@element-plus/icons-vue'
import type { SMLNode } from '../../types'

interface Props {
  treeData: SMLNode[]
  selectedFile: SMLNode | null
  expandedKeys?: number[]
}

interface Emits {
  (e: 'node-click', node: SMLNode): void
  (e: 'node-dblclick', node: SMLNode): void
  (e: 'refresh'): void
}

const props = withDefaults(defineProps<Props>(), {
  expandedKeys: () => []
})

const emit = defineEmits<Emits>()

const treeKey = ref(0)

const treeProps = {
  children: 'children',
  label: 'name'
}

const handleNodeClick = (data: SMLNode) => {
  emit('node-click', data)
}

const handleDblClick = (data: SMLNode) => {
  if (data.type === 'sml') {
    emit('node-dblclick', data)
  }
}

const handleRefresh = () => {
  treeKey.value++
  emit('refresh')
}
</script>

<style scoped>
.sml-section {
  display: flex;
  flex-direction: column;
  overflow: hidden;
  min-height: 0;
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

.sml-tree-container {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.tree-node {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 1;
}

.tree-node .el-icon {
  font-size: 16px;
}

.node-label {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sml-tree-container {
  scrollbar-width: thin;
  scrollbar-color: #c1c1c1 transparent;
}

.sml-tree-container::-webkit-scrollbar {
  width: 6px;
}

.sml-tree-container::-webkit-scrollbar-track {
  background: transparent;
}

.sml-tree-container::-webkit-scrollbar-thumb {
  background-color: #c1c1c1;
  border-radius: 3px;
}

.sml-tree-container::-webkit-scrollbar-thumb:hover {
  background-color: #a8a8a8;
}
</style>
