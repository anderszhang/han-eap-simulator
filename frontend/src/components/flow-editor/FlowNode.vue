<template>
  <div class="flow-node" :class="['node-' + type, { selected }]">
    <Handle type="target" :position="Position.Top" />
    <div class="node-header">
      <div class="node-dot" :style="{ backgroundColor: colors[type] }"></div>
      <span class="node-type">{{ type.toUpperCase() }}</span>
      <span class="node-name">{{ getNodeLabel() }}</span>
    </div>
    <div class="node-body">
      <template v-if="type === 'send'">
        <span v-if="data.config?.sml" class="node-preview">{{ previewText(data.config.sml) }}</span>
        <span v-if="!data.config?.smlName && !data.config?.sml" class="node-empty">Click to set SML</span>
      </template>
      <template v-if="type === 'receive'">
        <span>Match: <b>{{ data.config?.matchSxFy || '?' }}</b></span>
        <span>Timeout: {{ data.config?.timeout || 30 }}s</span>
        <template v-if="data.config?.rules?.length">
          <div v-for="(rule, i) in data.config.rules" :key="i" class="node-rule">
            <span v-if="rule.variable">{{ rule.variable }} {{ rule.operator === 'contains' ? 'Contains' : 'Equals' }} "{{ rule.value || '?' }}" → #{{ rule.targetStepIdx }}</span>
            <span v-else>{{ rule.operator === 'contains' ? 'Contains' : 'Equals' }} "{{ rule.value || '?' }}" → #{{ rule.targetStepIdx }}</span>
          </div>
          <span class="node-branch">Default → #{{ data.config?.defaultStepIdx ?? 'next' }}</span>
        </template>
        <template v-if="data.config?.flowVariables?.length">
          <span class="node-vars">{{ data.config.flowVariables.filter((v: Record<string,string>) => v.name).map((v: Record<string,string>) => '{' + v.name + '}').join(' ') }}</span>
        </template>
      </template>
      <template v-if="type === 'delay'">
        <span class="node-delay">{{ data.config?.milliseconds || 0 }}ms</span>
      </template>
    </div>
    <Handle type="source" :position="Position.Bottom" />
  </div>
</template>

<script setup lang="ts">
import { Handle, Position } from '@vue-flow/core'

const props = defineProps<{
  data: {
    stepType: string
    name: string
    config: Record<string, any>
    label: string
  }
  selected?: boolean
  type: string
}>()

const colors: Record<string, string> = {
  send: '#67c23a',
  receive: '#e6a23c',
  delay: '#909399',
}

function previewText(sml: string): string {
  if (!sml) return ''
  const first = sml.split('\n')[0]
  return first.length > 30 ? first.slice(0, 30) + '...' : first
}

function getNodeLabel(): string {
  if (props.type === 'send' && props.data?.config?.smlName) {
    return props.data.config.smlName
  }
  return props.data.name || props.type
}
</script>

<style scoped>
.flow-node {
  min-width: 180px;
  max-width: 240px;
  background: #fff;
  border-radius: 8px;
  border: 2px solid #e4e7ed;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
  font-size: 12px;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.flow-node.selected {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2), 0 2px 8px rgba(0, 0, 0, 0.1);
}

.flow-node:hover {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.12);
}

.node-header {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px 4px;
}

.node-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.node-type {
  font-weight: 700;
  font-size: 11px;
  text-transform: uppercase;
  color: #606266;
  letter-spacing: 0.5px;
}

.node-name {
  font-size: 12px;
  color: #303133;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.node-body {
  padding: 4px 10px 8px;
  color: #606266;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.node-body b {
  color: #303133;
}

.node-preview {
  color: #67c23a;
  font-family: 'Courier New', monospace;
  font-size: 11px;
}

.node-empty {
  color: #c0c4cc;
  font-style: italic;
}

.node-delay {
  font-size: 16px;
  font-weight: 700;
  color: #909399;
}

.node-branch {
  font-size: 11px;
  color: #909399;
}

.node-rule {
  font-size: 11px;
  color: #409eff;
}

.node-vars {
  font-size: 11px;
  color: #67c23a;
  font-family: 'Courier New', monospace;
}
</style>
