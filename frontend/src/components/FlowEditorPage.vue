<template>
  <div class="flow-editor">
    <!-- Top Bar -->
    <div class="editor-topbar">
      <div class="topbar-left">
        <el-button text @click="goBack">
          <el-icon><ArrowLeft /></el-icon>
          Back
        </el-button>
        <el-divider direction="vertical" />
        <span class="flow-name">{{ flowName || 'New Flow' }}</span>
      </div>
      <div class="topbar-center">
        <el-form inline class="topbar-form">
          <el-form-item label="Interval">
            <el-input-number v-model="stepInterval" :min="0" :max="60000" :step="100" controls-position="right" size="small" style="width: 120px" />
            <span class="interval-unit">ms</span>
          </el-form-item>
        </el-form>
      </div>
      <div class="topbar-right">
        <el-select
          v-model="runEngineId"
          placeholder="Select Engine"
          size="small"
          style="width: 160px"
        >
          <el-option v-for="e in engines" :key="e.id" :label="e.engineName" :value="e.id" />
        </el-select>
        <el-button type="success" @click="handleRun" :disabled="!runEngineId" size="small">
          <el-icon><VideoPlay /></el-icon>
          Run
        </el-button>
        <el-button
          v-if="isPublished && !isDirty"
          type="success"
          size="small"
          disabled
        >
          <el-icon><CircleCheck /></el-icon>
          Published
        </el-button>
        <el-button
          v-else
          type="warning"
          size="small"
          :disabled="!flowId || isDirty"
          :loading="publishing"
          @click="handlePublish"
        >
          <el-icon><Upload /></el-icon>
          Publish
        </el-button>
        <el-button type="primary" @click="handleSave" :loading="saving">
          <el-icon><Check /></el-icon>
          Save
        </el-button>
      </div>
    </div>

    <!-- Three Panel Layout -->
    <div class="editor-body">
      <!-- Left Panel: Components -->
      <div class="panel-left">
        <div class="panel-title">Components</div>
        <div class="component-list">
          <div
            v-for="comp in stepTypes"
            :key="comp.type"
            class="component-item"
            :class="'comp-' + comp.type"
            draggable="true"
            @dragstart="(e: DragEvent) => onDragStart(e, comp.type)"
          >
            <div class="comp-icon" :style="{ backgroundColor: comp.color }">
              <el-icon :size="16"><component :is="comp.icon" /></el-icon>
            </div>
            <div class="comp-info">
              <span class="comp-name">{{ comp.label }}</span>
              <span class="comp-desc">{{ comp.desc }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Center Panel: Canvas -->
      <div class="panel-center" @drop="onDrop" @dragover="onDragOver" @dragleave="onDragLeave" @contextmenu.prevent :class="{ 'drag-over': isDragOver }">
        <VueFlow
          ref="vueFlowRef"
          v-model:nodes="nodes"
          v-model:edges="edges"
          :default-viewport="{ x: 50, y: 50, zoom: 0.9 }"
          :snap-to-grid="true"
          :snap-grid="[20, 20]"
          :selection-key-code="interactionMode === 'select'"
          :pan-on-drag="interactionMode === 'pan'"
          :pan-on-scroll="true"
          :zoom-on-scroll="false"
          fit-view-on-init
          @node-click="onNodeClick"
          @pane-click="onPaneClick"
          @connect="onConnect"
          @node-drag-stop="onNodeDragStop"
        >
          <template #node-send="props">
            <FlowNode :data="props.data" :selected="props.selected" type="send" />
          </template>
          <template #node-receive="props">
            <FlowNode :data="props.data" :selected="props.selected" type="receive" />
          </template>
          <template #node-delay="props">
            <FlowNode :data="props.data" :selected="props.selected" type="delay" />
          </template>

          <Background :gap="20" />
          <Controls position="bottom-left">
            <template #default>
              <button
                class="vue-flow__controls-button"
                :title="interactionMode === 'select' ? 'Switch to Pan' : 'Switch to Select'"
                @click="interactionMode = interactionMode === 'select' ? 'pan' : 'select'"
              >
                <svg v-if="interactionMode === 'select'" xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M3 3l7.07 16.97 2.51-7.39 7.39-2.51L3 3z" />
                  <path d="M13 13l6 6" />
                </svg>
                <svg v-else xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M5 9l-3 3 3 3" />
                  <path d="M9 5l3-3 3 3" />
                  <path d="M15 19l-3 3-3-3" />
                  <path d="M19 9l3 3-3 3" />
                  <line x1="2" y1="12" x2="22" y2="12" />
                  <line x1="12" y1="2" x2="12" y2="22" />
                </svg>
              </button>
            </template>
          </Controls>
          <MiniMap position="bottom-right" />
        </VueFlow>
        <div v-if="nodes.length === 0" class="empty-canvas">
          <el-icon :size="48" color="#c0c4cc"><Connection /></el-icon>
          <p>Drag components from the left panel to start building your flow</p>
        </div>
      </div>

      <!-- Right Panel: Properties -->
      <div class="panel-right">
        <div class="panel-title">Properties</div>
        <div v-if="selectedNode" class="props-content">
          <el-form label-width="80px" size="small">
            <el-form-item label="Type">
              <el-tag :type="getStepTagType(selectedNode.data.stepType)" size="small">
                {{ selectedNode.data.stepType.toUpperCase() }}
              </el-tag>
            </el-form-item>
            <el-form-item v-if="selectedNode.data.stepType !== 'send'" label="Name">
              <el-input v-model="selectedNode.data.name" placeholder="Step name" />
            </el-form-item>

            <!-- Send -->
            <template v-if="selectedNode.data.stepType === 'send'">
              <el-form-item label="Name">
                <el-input
                  v-if="smlSource === 'custom'"
                  v-model="selectedNode.data.name"
                  placeholder="Required"
                />
                <el-input
                  v-else
                  :model-value="selectedNode.data.name"
                  disabled
                />
              </el-form-item>
              <el-form-item label="SML Source">
                <el-radio-group v-model="smlSource" @change="onSmlSourceChange">
                  <el-radio value="saved">Saved</el-radio>
                  <el-radio value="custom">Custom</el-radio>
                </el-radio-group>
              </el-form-item>
              <el-form-item v-if="smlSource === 'saved'" label="Select SML">
                <el-tree-select
                  v-model="selectedSmlId"
                  :data="smlTreeOptions"
                  :props="{ label: 'label', children: 'children', value: 'value', disabled: 'disabled', isLeaf: 'isLeaf' }"
                  placeholder="Select SML..."
                  default-expand-all
                  filterable
                  :render-after-expand="false"
                  style="width: 100%"
                  @change="onSmlSelected"
                />
              </el-form-item>
              <el-form-item label="SML">
                <el-input
                  v-model="selectedNode.data.config.sml"
                  type="textarea"
                  :rows="8"
                  placeholder="S6F11 W&#10;<U4 10001>&#10;."
                />
              </el-form-item>
            </template>

            <!-- Receive -->
            <template v-if="selectedNode.data.stepType === 'receive'">
              <el-form-item label="Match SxFy">
                <el-input v-model="selectedNode.data.config.matchSxFy" placeholder="e.g. S6F12" />
              </el-form-item>
              <el-form-item label="Timeout(s)">
                <el-input-number v-model="selectedNode.data.config.timeout" :min="1" :max="600" controls-position="right" style="width: 100%" />
              </el-form-item>

              <el-tabs v-model="varTab" class="receive-tabs">
                <el-tab-pane label="Node Var" name="node">
                  <div v-for="(v, idx) in selectedNode.data.config.nodeVariables" :key="'nv'+idx" class="rule-item compact">
                    <div class="rule-row">
                      <el-input v-model="v.name" placeholder="Name" size="small" style="width: 80px" />
                      <el-input v-model="v.indexPath" placeholder="0,0" size="small" style="flex: 1" />
                      <el-button type="danger" :icon="Delete" circle size="small" @click="removeNodeVariable(idx as number)" />
                    </div>
                  </div>
                  <el-button type="primary" link size="small" @click="addNodeVariable" class="add-btn">
                    <el-icon><Plus /></el-icon> Add
                  </el-button>
                </el-tab-pane>
                <el-tab-pane label="Flow Var" name="flow">
                  <div v-for="(v, idx) in selectedNode.data.config.flowVariables" :key="'fv'+idx" class="rule-item compact">
                    <div class="rule-row">
                      <el-input v-model="v.name" placeholder="Name" size="small" style="width: 80px" />
                      <el-input v-model="v.indexPath" placeholder="0,0" size="small" style="flex: 1" />
                      <el-button type="danger" :icon="Delete" circle size="small" @click="removeFlowVariable(idx as number)" />
                    </div>
                    <div v-if="v.name" class="var-ref">{'{{' + v.name + '}}'}</div>
                  </div>
                  <el-button type="primary" link size="small" @click="addFlowVariable" class="add-btn">
                    <el-icon><Plus /></el-icon> Add
                  </el-button>
                </el-tab-pane>
              </el-tabs>

              <el-divider content-position="left">Match Rules</el-divider>
              <div v-for="(rule, idx) in selectedNode.data.config.rules" :key="idx" class="rule-item">
                <div class="rule-row">
                  <el-select v-model="rule.variable" style="flex: 1" size="small" clearable placeholder="Variable">
                    <el-option-group label="Node">
                      <el-option v-for="nv in selectedNode.data.config.nodeVariables" :key="'n'+nv.name" :label="nv.name || '?'" :value="nv.name" />
                    </el-option-group>
                    <el-option-group label="Flow">
                      <el-option v-for="fv in selectedNode.data.config.flowVariables" :key="'f'+fv.name" :label="fv.name || '?'" :value="fv.name" />
                    </el-option-group>
                  </el-select>
                  <el-button type="danger" :icon="Delete" circle size="small" @click="removeRule(idx as number)" />
                </div>
                <div class="rule-row">
                  <el-select v-model="rule.operator" style="width: 100px" size="small">
                    <el-option label="Contains" value="contains" />
                    <el-option label="Equals" value="equals" />
                  </el-select>
                  <el-input v-model="rule.value" placeholder="Value" size="small" style="flex: 1" />
                </div>
                <el-form-item label="Target →" class="rule-target">
                  <el-select v-model="rule.targetStepIdx" style="width: 100%" size="small">
                    <el-option v-for="(n, ni) in sortedNodes" :key="n.id" :label="`${ni}: ${n.data?.name || n.data?.stepType || 'Step'}`" :value="ni" />
                  </el-select>
                </el-form-item>
              </div>
              <el-button type="primary" link size="small" @click="addRule" class="add-btn">
                <el-icon><Plus /></el-icon> Add Rule
              </el-button>
              <el-form-item v-if="selectedNode.data.config.rules?.length" label="Default →">
                <el-select v-model="selectedNode.data.config.defaultStepIdx" style="width: 100%" size="small" clearable placeholder="Next step">
                  <el-option v-for="(n, ni) in sortedNodes" :key="n.id" :label="`${ni}: ${n.data?.name || n.data?.stepType || 'Step'}`" :value="ni" />
                </el-select>
              </el-form-item>
            </template>

            <!-- Delay -->
            <template v-if="selectedNode.data.stepType === 'delay'">
              <el-form-item label="Delay(ms)">
                <el-input-number v-model="selectedNode.data.config.milliseconds" :min="100" :max="60000" :step="100" controls-position="right" style="width: 100%" />
              </el-form-item>
            </template>

            <el-divider />
            <el-form-item>
              <el-button type="danger" size="small" @click="deleteSelectedNode">
                <el-icon><Delete /></el-icon>
                Delete Node
              </el-button>
            </el-form-item>
          </el-form>
        </div>
        <div v-else class="props-empty">
          <el-icon :size="32" color="#dcdfe6"><InfoFilled /></el-icon>
          <p>Select a node to edit properties</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft, Check, Delete, Promotion, Message, Clock,
  Connection, InfoFilled, Plus, VideoPlay, Upload, CircleCheck
} from '@element-plus/icons-vue'
import { VueFlow, useVueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import type { Node, Edge, Connection as VFConnection, GraphNode } from '@vue-flow/core'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'
import '@vue-flow/minimap/dist/style.css'
import { flowApi } from '../api/flow'
import { engineApi } from '../api/engine'
import { smlApi } from '../api/sml'
import type { FlowStepConfig } from '../types'
import FlowNode from './flow-editor/FlowNode.vue'

const router = useRouter()
const route = useRoute()

// ===== VueFlow =====
const { addNodes, addEdges, project, removeNodes } = useVueFlow()
const vueFlowRef = ref()

const nodes = ref<Node<{ stepType: string; name: string; config: Record<string, any>; label: string }>[]>([])
const edges = ref<Edge[]>([])

// ===== State =====
const flowId = ref<number | null>(null)
const flowName = ref('')
const flowDescription = ref('')
const stepInterval = ref(500)
const saving = ref(false)
const publishing = ref(false)
const isDirty = ref(false)
const isPublished = ref(false)
const isLoadingFlow = ref(false)
const isDragOver = ref(false)
const varTab = ref('node')
const interactionMode = ref<'select' | 'pan'>('select')
const runEngineId = ref<number | null>(null)
const engines = ref<any[]>([])

// ===== SML Selector =====
const smlSource = ref<'saved' | 'custom'>('saved')
const selectedSmlId = ref<number | null>(null)
const smlTreeData = ref<any[]>([])

interface SmlTreeOption {
  value: number
  label: string
  disabled?: boolean
  isLeaf?: boolean
  children?: SmlTreeOption[]
}

const smlTreeOptions = computed<SmlTreeOption[]>(() => buildSmlTree(smlTreeData.value, true))

function buildSmlTree(items: any[], isRoot: boolean = false): SmlTreeOption[] {
  if (!items) return []
  return items
    .filter(item => !isRoot || item.type === 'folder' || item.type === 'sml')
    .map(item => {
      const isFolder = item.type === 'folder'
      const opt: SmlTreeOption = {
        value: item.id,
        label: (isFolder ? '📁 ' : '📄 ') + item.name,
        disabled: isFolder,
        isLeaf: !isFolder,
      }
      if (item.children?.length) {
        const children = buildSmlTree(item.children, false)
        if (children.length) opt.children = children
      }
      return opt
    })
}

// ===== Step Types =====
const stepTypes = [
  { type: 'send', label: 'Send', desc: 'Send SML message', color: '#67c23a', icon: Promotion },
  { type: 'receive', label: 'Receive', desc: 'Wait for message', color: '#e6a23c', icon: Message },
  { type: 'delay', label: 'Delay', desc: 'Wait time', color: '#909399', icon: Clock },
]

// ===== Selected Node =====
const selectedNode = computed<GraphNode | null>(() => {
  return (nodes.value as GraphNode[]).find(n => n.selected) || null
})

const sortedNodes = computed(() => {
  return [...nodes.value].sort((a, b) => a.position.y - b.position.y)
})

function syncRuleEdges() {
  const sorted = sortedNodes.value
  const nodeIdxToId = (idx: number) => sorted[idx]?.id

  edges.value = edges.value.filter(e => !e.id.startsWith('_rule_'))

  for (const node of nodes.value) {
    const cfg = node.data?.config
    if (node.data?.stepType !== 'receive' || !cfg?.rules?.length) continue

    const addRuleEdge = (idx: number | undefined, label: string, suffix: string, color: string) => {
      if (idx === undefined || idx === null) return
      const targetId = nodeIdxToId(idx)
      if (!targetId || targetId === node.id) return
      edges.value.push({
        id: `_rule_${node.id}_${suffix}`,
        source: node.id,
        target: targetId,
        label,
        animated: false,
        style: { stroke: color, strokeWidth: 1.5, strokeDasharray: '5 3' },
        labelStyle: { fontSize: '11px', fontWeight: '600' },
        labelBgStyle: { fill: '#fff', fillOpacity: 0.9 },
      })
    }

    for (let ri = 0; ri < cfg.rules.length; ri++) {
      const rule = cfg.rules[ri]
      const varName = rule.variable || '?'
      const val = rule.value || '?'
      addRuleEdge(rule.targetStepIdx, `${varName} ${rule.operator === 'equals' ? '=' : '∋'} ${val}`, `r${ri}`, '#e6a23c')
    }

    if (cfg.defaultStepIdx !== undefined && cfg.defaultStepIdx !== null) {
      addRuleEdge(cfg.defaultStepIdx, 'default', 'def', '#909399')
    }
  }
}

watch(nodes, () => {
  syncRuleEdges()
  markDirty()
}, { deep: true })

watch(edges, () => markDirty(), { deep: true })

watch(stepInterval, () => markDirty())

const getStepTagType = (type: string) => {
  switch (type) {
    case 'send': return 'success'
    case 'receive': return 'warning'
    case 'delay': return 'info'
    default: return 'info'
  }
}

// ===== DnD =====
let nodeIdCounter = 0
function nextId() {
  return `step_${++nodeIdCounter}`
}

function onDragStart(event: DragEvent, type: string) {
  if (!event.dataTransfer) return
  event.dataTransfer.setData('application/vueflow', type)
  event.dataTransfer.effectAllowed = 'move'
}

function onDragOver(event: DragEvent) {
  event.preventDefault()
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
  isDragOver.value = true
}

function onDragLeave() {
  isDragOver.value = false
}

function onDrop(event: DragEvent) {
  isDragOver.value = false
  const type = event.dataTransfer?.getData('application/vueflow')
  if (!type) return

  const bounds = vueFlowRef.value?.$el?.getBoundingClientRect()
  if (!bounds) return

  const position = project({
    x: event.clientX - bounds.left,
    y: event.clientY - bounds.top,
  })

  const config = makeDefaultConfig(type)
  const name = makeDefaultName(type)
  const node: Node = {
    id: nextId(),
    type,
    position,
    data: {
      stepType: type,
      name,
      config,
      label: name,
    },
  }

  addNodes(node)
}

function makeDefaultName(type: string): string {
  const existing = nodes.value.filter(n => n.data?.stepType === type).length
  const seq = existing + 1
  const prefix = type.charAt(0).toUpperCase() + type.slice(1)
  return `${prefix} ${seq}`
}

function makeDefaultConfig(type: string): FlowStepConfig {
  switch (type) {
    case 'send': return { sml: '' }
    case 'receive': return { matchSxFy: '', timeout: 30, rules: [], defaultStepIdx: undefined, nodeVariables: [], flowVariables: [] }
    case 'delay': return { milliseconds: 1000 }
    default: return {}
  }
}

// ===== Node Events =====
function onNodeClick({ node }: { node: GraphNode }) {
  if (node.data?.stepType === 'send') {
    if (node.data?.config?.smlId) {
      smlSource.value = 'saved'
      selectedSmlId.value = node.data.config.smlId
    } else {
      smlSource.value = 'saved'
      selectedSmlId.value = null
    }
  }
}

function onPaneClick() {
}

function onNodeDragStop() {
  // Positions auto-updated via v-model
}

function onConnect(params: VFConnection) {
  addEdges([{
    id: `e-${params.source}-${params.target}`,
    source: params.source,
    target: params.target,
    animated: true,
    style: { stroke: '#409eff', strokeWidth: 2 },
  }])
}

function addRule() {
  if (!selectedNode.value) return
  const rules = selectedNode.value.data.config.rules || []
  rules.push({ operator: 'equals', variable: '', value: '', targetStepIdx: undefined as unknown as number })
  selectedNode.value.data.config.rules = rules
}

function removeRule(idx: number) {
  if (!selectedNode.value) return
  selectedNode.value.data.config.rules?.splice(idx, 1)
}

function addNodeVariable() {
  if (!selectedNode.value) return
  const vars = selectedNode.value.data.config.nodeVariables || []
  vars.push({ name: '', indexPath: '' })
  selectedNode.value.data.config.nodeVariables = vars
}

function removeNodeVariable(idx: number) {
  if (!selectedNode.value) return
  selectedNode.value.data.config.nodeVariables?.splice(idx, 1)
}

function addFlowVariable() {
  if (!selectedNode.value) return
  const vars = selectedNode.value.data.config.flowVariables || []
  vars.push({ name: '', indexPath: '' })
  selectedNode.value.data.config.flowVariables = vars
}

function removeFlowVariable(idx: number) {
  if (!selectedNode.value) return
  selectedNode.value.data.config.flowVariables?.splice(idx, 1)
}

function deleteSelectedNode() {
  if (!selectedNode.value) return
  const nodeId = selectedNode.value.id
  // Remove edges connected to this node
  edges.value = edges.value.filter(e => e.source !== nodeId && e.target !== nodeId)
  removeNodes([nodeId])
}

// ===== SML Selector =====
function onSmlSourceChange() {
  if (smlSource.value === 'saved') loadSmlTree()
}

async function loadSmlTree() {
  try {
    const resp = await smlApi.getTree()
    smlTreeData.value = resp.data?.data || resp.data || []
  } catch { smlTreeData.value = [] }
}

async function onSmlSelected(id: number) {
  if (!id || !selectedNode.value) return
  try {
    const resp = await smlApi.getNode(id)
    const node = resp.data?.data || resp.data
    if (node?.content) {
      const target = nodes.value.find(n => n.id === selectedNode.value!.id)
      if (target && target.data) {
        target.data.config = {
          ...target.data.config,
          sml: node.content,
          smlId: id,
          smlName: node.name,
        }
        target.data.name = node.name
        target.data.label = node.name
      }
    }
  } catch (e) {
    console.error('Failed to load SML:', e)
    ElMessage.error('Failed to load SML content')
  }
}

// ===== Data =====
async function loadFlow(id: number) {
  try {
    const resp = await flowApi.getByID(id)
    const flow = resp.data?.data || resp.data
    if (!flow) { ElMessage.error('Flow not found'); return }

    flowId.value = flow.id
    flowName.value = flow.name
    flowDescription.value = flow.description || ''
    stepInterval.value = flow.stepInterval || 0
    isPublished.value = !!flow.published
    isDirty.value = false

    // Convert steps to nodes
    const steps = flow.steps || []
    nodeIdCounter = 0
    const newNodes: Node[] = []
    const newEdges: Edge[] = []

    // Restore persisted layout, or fall back to defaults
    let savedLayout: { edges?: any[]; positions?: Record<string, { x: number; y: number }> } = {}
    if (flow.edges) {
      try {
        const parsed = typeof flow.edges === 'string' ? JSON.parse(flow.edges) : flow.edges
        if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
          savedLayout = parsed
        } else if (Array.isArray(parsed)) {
          // Legacy format: just an edges array
          savedLayout = { edges: parsed }
        }
      } catch { /* fall through */ }
    }

    steps.forEach((step: any, idx: number) => {
      let config: Record<string, any> = {}
      try {
        const raw = typeof step.config === 'string' ? JSON.parse(step.config) : step.config
        config = typeof raw === 'string' ? JSON.parse(raw) : raw
      } catch { config = {} }
      const nodeId = `step_${idx + 1}`
      const pos = savedLayout.positions?.[nodeId] || { x: 300, y: idx * 120 + 50 }
      const node: Node = {
        id: nodeId,
        type: step.type,
        position: { x: pos.x, y: pos.y },
        data: {
          stepType: step.type,
          name: step.name,
          config,
          label: step.name,
        },
      }
      newNodes.push(node)
    })

    // Restore persisted edges
    if (savedLayout.edges?.length) {
      savedLayout.edges.forEach((e: any) => {
        newEdges.push({
          id: e.id,
          source: e.source,
          target: e.target,
          animated: true,
          style: { stroke: '#409eff', strokeWidth: 2 },
        })
      })
    }
    // Fallback: auto-connect sequential steps for flows saved without edges
    if (newEdges.length === 0 && newNodes.length > 1) {
      for (let idx = 1; idx < newNodes.length; idx++) {
        newEdges.push({
          id: `e-${newNodes[idx - 1].id}-${newNodes[idx].id}`,
          source: newNodes[idx - 1].id,
          target: newNodes[idx].id,
          animated: true,
          style: { stroke: '#409eff', strokeWidth: 2 },
        })
      }
    }

    nodeIdCounter = steps.length
    isLoadingFlow.value = true
    nodes.value = newNodes
    edges.value = newEdges
    isLoadingFlow.value = false
  } catch (e) {
    ElMessage.error('Failed to load flow')
  }
}

async function loadEngines() {
  try {
    const resp = await engineApi.getEngines({ page: 1, pageSize: 100 })
    engines.value = resp.data?.data || []
  } catch { /* ignore */ }
}

async function handleRun() {
  if (!flowId.value) {
    ElMessage.warning('Save the flow first')
    return
  }
  if (!runEngineId.value) {
    ElMessage.warning('Select an engine')
    return
  }
  try {
    await flowApi.run(flowId.value, { engineId: runEngineId.value })
    ElMessage.success('Flow started')
  } catch (e: unknown) {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Run failed'
    ElMessage.error(msg)
  }
}

async function handleSave() {
  if (!flowName.value.trim()) {
    ElMessage.warning('Please set flow name in the list page first')
    return
  }
  if (nodes.value.length === 0) {
    ElMessage.warning('Add at least one step')
    return
  }

  const names = nodes.value.map(n => (n.data?.name || '').trim()).filter(Boolean)
  const dupes = names.filter((n, i) => names.indexOf(n) !== i)
  if (dupes.length > 0) {
    ElMessage.warning(`Duplicate step names: ${[...new Set(dupes)].join(', ')}`)
    return
  }

  const unnamedSend = nodes.value.find(n => n.data?.stepType === 'send' && !n.data?.name?.trim())
  if (unnamedSend) {
    ElMessage.warning('Every Send step must have a name')
    return
  }

  saving.value = true
  try {
    // If previously published and modified, unpublish before save
    if (flowId.value && isPublished.value && isDirty.value) {
      try { await flowApi.unpublish(flowId.value) } catch { /* continue */ }
      isPublished.value = false
    }

    // Sort nodes by Y position to determine order
    const sorted = [...nodes.value].sort((a, b) => a.position.y - b.position.y)
    const steps = sorted.map(n => {
      const d = n.data as { stepType: string; name: string; config: Record<string, unknown> }
      return {
        type: d.stepType,
        name: d.name || d.stepType,
        config: JSON.stringify(d.config || {}),
      }
    })

    const payload = {
      name: flowName.value,
      description: flowDescription.value,
      stepInterval: stepInterval.value,
      edges: JSON.stringify({
        edges: edges.value.map(e => ({
          id: e.id,
          source: e.source,
          target: e.target,
        })),
        positions: Object.fromEntries(nodes.value.map(n => [
          n.id, { x: n.position.x, y: n.position.y },
        ])),
      }),
      steps,
    }

    if (flowId.value) {
      await flowApi.update(flowId.value, payload)
      ElMessage.success('Saved')
    } else {
      const resp = await flowApi.create(payload)
      const newId = resp.data?.data?.id
      if (newId) flowId.value = newId
      ElMessage.success('Created')
    }
    isDirty.value = false
  } catch (e: unknown) {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Save failed'
    ElMessage.error(msg)
  } finally {
    saving.value = false
  }
}

function goBack() {
  router.push('/flow')
}

function markDirty() {
  if (flowId.value && !isLoadingFlow.value) {
    isDirty.value = true
  }
}

async function handlePublish() {
  if (!flowId.value) return
  publishing.value = true
  try {
    await flowApi.publish(flowId.value)
    isPublished.value = true
    ElMessage.success('Published')
  } catch (e: unknown) {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error || 'Publish failed'
    ElMessage.error(msg)
  } finally {
    publishing.value = false
  }
}

// ===== Keyboard Shortcuts =====
function onKeyDown(e: KeyboardEvent) {
  if (e.key === 'Delete' || e.key === 'Backspace') {
    // Don't delete if user is typing in an input/textarea
    const tag = (e.target as HTMLElement)?.tagName
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return
    deleteSelectedNode()
  }
}

// ===== Lifecycle =====
onMounted(async () => {
  loadEngines()
  const id = route.params.id as string
  if (id && id !== 'new') {
    await loadFlow(Number(id))
  } else {
    // New flow: start with empty canvas
    flowName.value = 'New Flow'
    nodes.value = []
  }
  // Preload SML tree
  loadSmlTree()
  // Register keyboard handler
  document.addEventListener('keydown', onKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('keydown', onKeyDown)
})
</script>

<style scoped>
.flow-editor {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 85px);
  background: #f0f2f5;
}

/* ===== Top Bar ===== */
.editor-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 48px;
  padding: 0 16px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  flex-shrink: 0;
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.flow-name {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}

.topbar-center {
  display: flex;
  align-items: center;
}

.topbar-form :deep(.el-form-item) {
  margin-bottom: 0;
}

.interval-unit {
  margin-left: 4px;
  color: #909399;
  font-size: 13px;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* ===== Three Panels ===== */
.editor-body {
  display: flex;
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

/* Left Panel */
.panel-left {
  width: 220px;
  background: #fff;
  border-right: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.panel-title {
  padding: 12px 16px;
  font-size: 13px;
  font-weight: 600;
  color: #606266;
  border-bottom: 1px solid #ebeef5;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.component-list {
  padding: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.component-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid #e4e7ed;
  cursor: grab;
  transition: all 0.2s;
  background: #fff;
}

.component-item:hover {
  border-color: #c0c4cc;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  transform: translateY(-1px);
}

.component-item:active {
  cursor: grabbing;
  transform: translateY(0);
}

.comp-icon {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  flex-shrink: 0;
}

.comp-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.comp-name {
  font-size: 13px;
  font-weight: 600;
  color: #303133;
}

.comp-desc {
  font-size: 11px;
  color: #909399;
}

/* Center Panel */
.panel-center {
  flex: 1;
  position: relative;
  background: #fafbfc;
}

.panel-center.drag-over {
  background: #f0f7ff;
}

.panel-center :deep(.vue-flow) {
  width: 100%;
  height: 100%;
}

.empty-canvas {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  color: #c0c4cc;
  pointer-events: none;
}

.empty-canvas p {
  margin-top: 12px;
  font-size: 14px;
}

/* Right Panel */
.panel-right {
  width: 280px;
  background: #fff;
  border-left: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.props-content {
  padding: 12px 16px;
  overflow-y: auto;
  flex: 1;
}

.props-content :deep(.el-form-item) {
  margin-bottom: 12px;
}

.props-content :deep(.el-form-item__label) {
  font-size: 12px;
  color: #909399;
}

.props-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #c0c4cc;
}

.props-empty p {
  margin-top: 8px;
  font-size: 13px;
}

.rule-item {
  padding: 8px;
  margin-bottom: 8px;
  background: #f5f7fa;
  border-radius: 6px;
  border: 1px solid #e4e7ed;
}

.rule-row {
  display: flex;
  gap: 6px;
  align-items: center;
  margin-bottom: 6px;
}

.rule-target {
  margin-bottom: 0 !important;
}

.rule-target :deep(.el-form-item__label) {
  font-size: 11px;
  padding-right: 4px;
}

.rule-item.compact {
  padding: 6px 8px;
  margin-bottom: 4px;
}

.add-btn {
  margin-bottom: 10px;
}

.var-ref {
  font-size: 11px;
  color: #67c23a;
  font-family: 'Courier New', monospace;
  margin-top: 2px;
  padding-left: 2px;
}

.receive-tabs {
  margin-top: 4px;
}

.receive-tabs :deep(.el-tabs__header) {
  margin: 0 0 8px;
}

.receive-tabs :deep(.el-tabs__nav-wrap::after) {
  height: 1px;
}

.receive-tabs :deep(.el-tabs__item) {
  font-size: 12px;
  height: 28px;
  line-height: 28px;
  padding: 0 14px;
}

.receive-tabs :deep(.el-tabs__content) {
  padding: 0;
}
</style>
