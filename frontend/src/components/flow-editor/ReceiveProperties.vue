<template>
  <el-form-item label="Name">
    <el-input v-model="stepName" placeholder="Step name" />
  </el-form-item>
  <el-form-item label="Match SxFy">
    <el-input v-model="config.matchSxFy" placeholder="e.g. S6F12" />
  </el-form-item>
  <el-form-item label="Timeout(s)">
    <el-input-number v-model="config.timeout" :min="1" :max="600" controls-position="right" style="width: 100%" />
  </el-form-item>

    <el-tabs v-model="varTab" class="receive-tabs" lazy>
      <el-tab-pane label="Node Var" name="node">
        <div v-for="(v, idx) in config.nodeVariables" :key="'nv'+idx" class="rule-item compact">
          <div class="rule-row">
            <el-input v-model="v.name" placeholder="Name" size="small" style="width: 80px" />
            <el-input v-model="v.indexPath" placeholder="0,0" size="small" style="flex: 1" />
            <el-button type="primary" :icon="MapLocation" circle size="small" title="Pick from SML" @click="openSmlPicker('nodeVariables', idx as number)" />
            <el-button type="danger" :icon="Delete" circle size="small" @click="config.nodeVariables.splice(idx, 1)" />
          </div>
        </div>
        <el-button type="primary" link size="small" @click="addVar('nodeVariables')" class="add-btn">
          <el-icon><Plus /></el-icon> Add
        </el-button>
      </el-tab-pane>
      <el-tab-pane label="Flow Var" name="flow">
        <div v-for="(v, idx) in config.flowVariables" :key="'fv'+idx" class="rule-item compact">
          <div class="rule-row">
            <el-input v-model="v.name" placeholder="Name" size="small" style="width: 80px" />
            <el-input v-model="v.indexPath" placeholder="0,0" size="small" style="flex: 1" />
            <el-button type="primary" :icon="MapLocation" circle size="small" title="Pick from SML" @click="openSmlPicker('flowVariables', idx as number)" />
            <el-button type="danger" :icon="Delete" circle size="small" @click="config.flowVariables.splice(idx, 1)" />
          </div>
        </div>
        <el-button type="primary" link size="small" @click="addVar('flowVariables')" class="add-btn">
          <el-icon><Plus /></el-icon> Add
        </el-button>
      </el-tab-pane>
      <el-tab-pane label="Computed" name="computed">
        <div v-for="(cv, idx) in config.computedVariables" :key="'cv'+idx" class="rule-item compact">
          <div class="rule-row">
            <el-input v-model="cv.name" placeholder="Var Name" size="small" style="width: 100px" />
            <el-select v-model="cv.functionId" placeholder="Function" size="small" style="flex: 1" @change="onComputedFnChange(cv)">
              <el-option v-for="fn in flowFunctions" :key="fn.id" :label="fn.name" :value="fn.id">
                <span>{{ fn.name }}</span>
                <el-tag size="small" :type="fn.scope === 'global' ? '' : 'warning'" style="margin-left: 8px">{{ fn.scope === 'global' ? 'G' : 'F' }}</el-tag>
              </el-option>
            </el-select>
            <el-button type="danger" :icon="Delete" circle size="small" @click="config.computedVariables.splice(idx, 1)" />
          </div>
          <template v-if="getFnParams(cv.functionId).length > 0">
            <div v-for="p of getFnParams(cv.functionId)" :key="p" class="rule-row" style="margin-top: 2px">
              <span class="cv-param-label">{{ p }}:</span>
              <el-input
                :model-value="(cv.params || {})[p] || ''"
                @update:model-value="(v: string) => setCvParam(cv, p, v)"
                :placeholder="p"
                size="small"
                style="flex: 1"
              />
            </div>
          </template>
        </div>
        <el-button type="primary" link size="small" @click="addComputedVariable" class="add-btn">
          <el-icon><Plus /></el-icon> Add
        </el-button>
      </el-tab-pane>
    </el-tabs>

    <el-divider content-position="left">Match Rules</el-divider>
    <div v-for="(rule, idx) in config.rules" :key="idx" class="rule-item">
      <div class="rule-row">
        <el-select v-model="rule.variable" style="flex: 1" size="small" clearable placeholder="Variable">
          <el-option-group label="Node">
            <el-option v-for="nv in config.nodeVariables" :key="'n'+nv.name" :label="nv.name || '?'" :value="nv.name" />
          </el-option-group>
          <el-option-group label="Flow">
            <el-option v-for="fv in config.flowVariables" :key="'f'+fv.name" :label="fv.name || '?'" :value="fv.name" />
          </el-option-group>
        </el-select>
        <el-button type="danger" :icon="Delete" circle size="small" @click="config.rules.splice(idx, 1)" />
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
          <el-option v-for="(n, ni) in targetOptions" :key="n.id" :label="`${ni}: ${n.data?.name || n.data?.stepType || 'Step'}`" :value="ni" />
        </el-select>
      </el-form-item>
    </div>
    <el-button type="primary" link size="small" @click="addRule" class="add-btn">
      <el-icon><Plus /></el-icon> Add Rule
    </el-button>

    <el-dialog v-model="smlPickerVisible" title="Pick Index Path" width="900px" append-to-body>
      <div class="sml-picker-toolbar">
        <el-radio-group v-model="nodeTypeFilter" size="small">
          <el-radio-button value="">All</el-radio-button>
          <el-radio-button value="EQP">EQP</el-radio-button>
          <el-radio-button value="HOST">HOST</el-radio-button>
        </el-radio-group>
        <el-tree-select
          v-model="selectedSmlId"
          :data="filteredSmlTree"
          node-key="id"
          :default-expanded-keys="defaultExpandedKeys"
          :props="{ label: 'name', children: 'children', disabled: 'disabled' }"
          placeholder="Select SML file..."
          style="flex: 1; margin-left: 8px"
          clearable
          @change="onSmlSelected"
        />
      </div>
      <div v-if="selectedSmlName" style="margin-bottom: 8px">
        <el-tag size="small" type="info"><el-icon style="margin-right:4px;vertical-align:middle"><Document /></el-icon>{{ selectedSmlName }}</el-tag>
      </div>

      <div class="sml-picker-split">
        <div class="sml-picker-left">
          <div ref="monacoContainerRef" class="monaco-container"></div>
        </div>
        <div class="sml-picker-right">
          <el-tree
            v-if="smlTreeData.length"
            ref="smlTreeRef"
            :data="smlTreeData"
            :props="{ label: 'label', children: 'children' }"
            node-key="key"
            highlight-current
            @node-click="onSmlTreeNodeClick"
            style="height: 100%; overflow: auto;"
          />
          <el-empty v-else description="Select or paste SML, then click Parse" style="padding-top: 60px" />
        </div>
      </div>

      <div style="margin-top: 10px; text-align: center">
        <el-button type="primary" size="small" @click="parseSml">
          <el-icon style="margin-right:4px"><RefreshRight /></el-icon> Parse SML
        </el-button>
      </div>

      <template #footer>
        <div class="sml-picker-footer">
          <span v-if="selectedTreeNode" class="sml-picker-preview">Path: <strong>{{ selectedTreeNode.indexPath }}</strong> ({{ selectedTreeNode.type }})</span>
          <span v-else class="sml-picker-preview">Click a tree node to select path</span>
          <div>
            <el-button size="small" @click="smlPickerVisible = false">Cancel</el-button>
            <el-button type="primary" size="small" :disabled="!selectedTreeNode" @click="confirmSmlPicker">Confirm</el-button>
          </div>
        </div>
      </template>
    </el-dialog>

    <el-form-item label="Default →">
      <el-select v-model="config.defaultStepIdx" style="width: 100%" size="small" clearable placeholder="Next step">
        <el-option v-for="(n, ni) in sortedNodes" :key="n.id" :label="`${ni}: ${n.data?.name || n.data?.stepType || 'Step'}`" :value="ni" />
      </el-select>
    </el-form-item>
</template>

<script setup lang="ts">
import { ref, computed, inject, watch, nextTick } from 'vue'
import { Delete, Plus, MapLocation, Document, RefreshRight } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import * as monaco from 'monaco-editor'
import { parseSMLToTree, type SMLTreeNode } from '../../utils/smlParser'
import { registerSMLLanguage } from '../../utils/smlLanguage'
import { smlApi } from '../../api/sml'
import type { FlowFunction } from '../../types'
import type { Node } from '@vue-flow/core'

const onRuleConfigChange = inject<() => void>('onRuleConfigChange', () => {})

const props = defineProps<{
  nodeData: {
    stepType: string
    name: string
    config: Record<string, any>
    label: string
  }
  nodeId: string
  flowFunctions: FlowFunction[]
  nodes: Node[]
  smlList?: any[]
}>()

const varTab = ref('node')
const smlPickerVisible = ref(false)
const smlPickerInput = ref('')
const smlTreeData = ref<SMLTreeNode[]>([])
const smlPickerTarget = ref<{ key: 'nodeVariables' | 'flowVariables'; idx: number } | null>(null)
const selectedTreeNode = ref<SMLTreeNode | null>(null)
const monacoContainerRef = ref<HTMLElement>()
const smlTreeRef = ref<any>(null)
let monacoEditor: monaco.editor.IStandaloneCodeEditor | null = null

const nodeTypeFilter = ref('')
const selectedSmlId = ref<number | null>(null)
const selectedSmlName = ref('')

const config = computed(() => props.nodeData.config)
const stepName = computed({
  get: () => props.nodeData.name || '',
  set: (val) => {
    props.nodeData.name = val
    props.nodeData.label = val
  },
})
const sortedNodes = computed(() => [...props.nodes].sort((a, b) => a.position.y - b.position.y))
const targetOptions = computed(() => sortedNodes.value.filter(n => n.id !== props.nodeId))

const filteredSmlTree = computed(() => {
  if (!props.smlList?.length) return []
  if (!nodeTypeFilter.value) return props.smlList
  return props.smlList.filter((n: any) => n.nodeType === nodeTypeFilter.value)
})

const defaultExpandedKeys = computed(() => {
  return filteredSmlTree.value.map((n: any) => n.id).filter(Boolean)
})

const currentVarIndexPath = computed(() => {
  if (!smlPickerTarget.value) return ''
  const { key, idx } = smlPickerTarget.value
  return config.value[key]?.[idx]?.indexPath || ''
})

async function highlightExistingNode() {
  if (!smlTreeRef.value || !smlTreeData.value.length) return
  const targetPath = currentVarIndexPath.value
  if (!targetPath) return
  await nextTick()
  const findNode = (nodes: SMLTreeNode[]): SMLTreeNode | null => {
    for (const n of nodes) {
      if (n.indexPath === targetPath) return n
      if (n.children) {
        const found = findNode(n.children)
        if (found) return found
      }
    }
    return null
  }
  const node = findNode(smlTreeData.value)
  if (node) {
    smlTreeRef.value.setCurrentKey(node.key)
    selectedTreeNode.value = node
  }
}

function addVar(key: 'nodeVariables' | 'flowVariables') {
  const arr = config.value[key] || []
  arr.push({ name: '', indexPath: '' })
  config.value[key] = arr
  onRuleConfigChange()
}

function openSmlPicker(key: 'nodeVariables' | 'flowVariables', idx: number) {
  smlPickerTarget.value = { key, idx }
  selectedTreeNode.value = null
  // Restore saved SML selection from config if component was recreated
  if (!selectedSmlId.value && config.value.smlId) {
    selectedSmlId.value = config.value.smlId
  }
  smlPickerVisible.value = true
}

async function loadSmlContent(id: number) {
  try {
    const resp = await smlApi.getNode(id)
    const node = resp.data?.data || resp.data
    if (node?.content) {
      selectedSmlName.value = node.name || ''
      smlPickerInput.value = node.content
      config.value.smlName = node.name || ''
      if (monacoEditor) monacoEditor.setValue(node.content)
      smlTreeData.value = parseSMLToTree(node.content)
    }
  } catch {
    ElMessage.error('Failed to load SML content')
  }
}

async function onSmlSelected(id: number) {
  if (!id) {
    smlPickerInput.value = ''
    selectedSmlName.value = ''
    config.value.smlId = null
    if (monacoEditor) monacoEditor.setValue('')
    smlTreeData.value = []
    return
  }
  await loadSmlContent(id)
  config.value.smlId = id
}

function parseSml() {
  try {
    const content = monacoEditor?.getValue() || smlPickerInput.value
    smlTreeData.value = parseSMLToTree(content)
    if (smlTreeData.value.length === 0) {
      ElMessage.warning('No valid SML structure found')
    }
  } catch {
    ElMessage.error('Failed to parse SML')
    smlTreeData.value = []
  }
}

function onSmlTreeNodeClick(data: SMLTreeNode) {
  selectedTreeNode.value = data
}

function confirmSmlPicker() {
  if (!selectedTreeNode.value || !smlPickerTarget.value) return
  const { key, idx } = smlPickerTarget.value
  const arr = config.value[key] || []
  if (arr[idx]) {
    arr[idx].indexPath = selectedTreeNode.value.indexPath
    config.value[key] = [...arr]
    onRuleConfigChange()
  }
  smlPickerVisible.value = false
}

function addComputedVariable() {
  const vars = config.value.computedVariables || []
  vars.push({ name: '', functionId: 0 })
  config.value.computedVariables = vars
  onRuleConfigChange()
}

function addRule() {
  const rules = config.value.rules || []
  rules.push({ operator: 'equals', variable: '', value: '', targetStepIdx: undefined })
  config.value.rules = rules
  onRuleConfigChange()
}

function getFnParams(fnId: number): string[] {
  const fn = props.flowFunctions.find(f => f.id === fnId)
  if (!fn) return []
  try {
    const parsed = JSON.parse(fn.params || '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch { return [] }
}

function onComputedFnChange(cv: Record<string, any>) {
  const params = getFnParams(cv.functionId)
  const newParams: Record<string, string> = {}
  for (const p of params) {
    newParams[p] = (cv.params || {})[p] || ''
  }
  cv.params = newParams
}

function setCvParam(cv: Record<string, any>, paramName: string, value: string) {
  if (!cv.params) cv.params = {}
  cv.params[paramName] = value
}

watch(smlPickerVisible, async (visible) => {
  if (!visible) {
    if (monacoEditor) {
      monacoEditor.dispose()
      monacoEditor = null
    }
    return
  }
  await nextTick()
  await nextTick()
  if (!monacoContainerRef.value) return
  registerSMLLanguage()
  monacoEditor = monaco.editor.create(monacoContainerRef.value, {
    value: smlPickerInput.value,
    theme: 'sml-light',
    language: 'sml',
    automaticLayout: true,
    fontSize: 13,
    minimap: { enabled: false },
    scrollBeyondLastLine: false,
    wordWrap: 'on',
    lineNumbers: 'on',
    tabSize: 2,
  })
  if (selectedSmlId.value) {
    await loadSmlContent(selectedSmlId.value)
  } else if (config.value.smlId) {
    selectedSmlId.value = config.value.smlId
    await loadSmlContent(config.value.smlId)
  }
})

watch(smlTreeData, () => {
  if (smlPickerVisible.value) {
    highlightExistingNode()
  }
})

// Watch rules/target changes that happen via v-model in template
watch(() => config.value.rules, () => onRuleConfigChange(), { deep: true })
watch(() => config.value.defaultStepIdx, () => onRuleConfigChange())
</script>

<style scoped>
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

.cv-param-label {
  font-size: 11px;
  color: #909399;
  min-width: 50px;
  text-align: right;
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

.sml-picker-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.sml-picker-preview {
  font-size: 12px;
  color: #606266;
}

.sml-picker-toolbar {
  display: flex;
  align-items: center;
  margin-bottom: 8px;
  flex-wrap: wrap;
  gap: 8px;
}

.sml-picker-split {
  display: flex;
  gap: 12px;
  height: 400px;
}

.sml-picker-left {
  flex: 1;
  min-width: 0;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  overflow: hidden;
}

.sml-picker-right {
  flex: 1;
  min-width: 0;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 8px;
  overflow: auto;
}

.monaco-container {
  width: 100%;
  height: 100%;
}
</style>
