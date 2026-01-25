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

// Equipment related types
export interface Equipment {
  id: number
  mode: 'active' | 'passive'
  eqpName: string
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
}

export interface EquipmentRequest {
  id?: number
  mode: 'active' | 'passive'
  eqpName: string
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

export interface EquipmentQuery {
  page?: number
  pageSize?: number
  mode?: string
  eqpName?: string
  ip?: string
  deviceId?: number | null
}

export interface EquipmentListResponse {
  data: Equipment[]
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