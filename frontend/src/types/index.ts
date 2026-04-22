// User related types
export interface User {
  id: number
  username: string
  password?: string
  roleId: number
  roleName: string
}

export interface LoginForm {
  username: string
  password: string
}

export interface LoginResponse {
  message: string
  user: User
}

// Engine related types
export interface Engine {
  id: number
  mode: 'active' | 'passive'
  engineName: string
  ip: string
  port: number
  t3: number
  t5: number
  t6: number
  t7: number
  t8: number
  deviceId: number
  description: string
  userId: number
  username: string
  createTime: string
  status: 'stopped' | 'starting' | 'running' | 'error'
}

export interface EngineRequest {
  id?: number
  mode: 'active' | 'passive'
  engineName: string
  ip: string
  port: number
  t3: number
  t5: number
  t6: number
  t7: number
  t8: number
  deviceId: number
  description: string
}

export interface EngineQuery {
  page?: number
  pageSize?: number
  mode?: string
  engineName?: string
  ip?: string
  deviceId?: number | null
}

export interface EngineListResponse {
  data: Engine[]
  total: number
  page: number
  pageSize: number
  totalPages: number
}

// Role related types
export interface Role {
  id: number
  name: string
  description: string
  createTime: string
}

export interface RoleUser {
  id: number
  userId: number
  roleId: number
}

// SML related types
export interface SMLNode {
  id: number
  type: 'folder' | 'sml'
  name: string
  parentId?: number
  content?: string
  userId: number
  username: string
  createTime: string
  updateTime: string
  children?: SMLNode[]
}

export interface SMLNodeRequest {
  type: 'folder' | 'sml'
  name: string
  parentId?: number
  content?: string
}

// AutoReply related types
export interface AutoReply {
  id: number
  sxFy: string
  match: string
  engineId: number | null
  engineName: string
  variables: string
  smlId: number | null
  smlName: string
  reply: string
  userId: number
  username: string
  createTime: string
  updateTime: string
}

export interface AutoReplyRequest {
  sxFy: string
  match?: string
  engineId?: number | null
  variables?: string
  smlId?: number | null
  reply?: string
}

export interface AutoReplyQuery {
  page?: number
  pageSize?: number
  sxFy?: string
  engineId?: number | null
  username?: string
}

export interface AutoReplyListResponse {
  data: AutoReply[]
  total: number
  page: number
  pageSize: number
  totalPages: number
}

// API response types
export interface ApiResponse<T = any> {
  message: string
  data: T
}

export interface PaginatedResponse<T = any> {
  message: string
  data: {
    data: T[]
    total: number
    page: number
    pageSize: number
    totalPages: number
  }
}

// Form validation rules
export interface FormRule {
  required?: boolean
  message?: string
  trigger?: string | string[]
  min?: number
  max?: number
}

export interface FormRules {
  [key: string]: FormRule[]
}

// Pagination
export interface Pagination {
  page: number
  pageSize: number
  total: number
}

export interface Flow {
  id: number
  name: string
  description: string
  stepInterval: number
  commMode: 'active' | 'passive'
  published: boolean
  userId: number
  username: string
  createTime: string
  updateTime: string
  steps?: FlowStep[]
}

export interface FlowStep {
  id?: number
  flowId?: number
  order?: number
  type: 'send' | 'receive' | 'delay' | 'function'
  name: string
  config: string
}

export interface FlowMatchRule {
  operator: 'contains' | 'equals'
  variable: string
  value: string
  targetStepIdx: number
}

export interface FlowVariable {
  name: string
  indexPath: string
}

export interface FlowStepConfig {
  sml?: string
  smlId?: number | null
  smlName?: string
  matchSxFy?: string
  timeout?: number
  milliseconds?: number
  rules?: FlowMatchRule[]
  defaultStepIdx?: number
  flowVariables?: FlowVariable[]
  nodeVariables?: FlowVariable[]
  script?: string
  computedVariables?: ComputedVariable[]
}

export interface ComputedVariable {
  name: string
  functionId: number
  params?: Record<string, string>
}

export interface VariableDef {
  name: string
  function: string
  params: string[]
}

export interface FlowRequest {
  name: string
  description: string
  stepInterval: number
  commMode: 'active' | 'passive'
  steps: { type: string; name: string; config: string }[]
}

export interface FlowRunRequest {
  engineId: number
}

export interface FlowRunStatus {
  flowId: number
  engineId: number
  status: 'idle' | 'running' | 'completed' | 'error' | 'stopped'
  currentIdx: number
  stepName: string
  message?: string
}

export interface FlowQuery {
  page?: number
  pageSize?: number
  name?: string
  published?: boolean
}

export interface FlowFunction {
  id: number
  name: string
  description: string
  params: string
  script: string
  scope: 'global' | 'flow'
  flowId: number | null
  userId: number
  username: string
  createTime: string
  updateTime: string
}

export interface FlowFunctionRequest {
  name: string
  description: string
  params: string
  script: string
  scope: 'global' | 'flow'
  flowId?: number | null
}