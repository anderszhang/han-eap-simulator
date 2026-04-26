# Frontend — Vue 3 + TypeScript + Vite

## OVERVIEW
Vue 3 Composition API (`<script setup lang="ts">`), Element Plus UI framework, Vue Router (hash mode), Monaco Editor. No state library — shared state via composables.

## STRUCTURE
```
frontend/src/
├── main.ts                    # App bootstrap: Vue Router (hash), Element Plus, icon registration
├── App.vue                    # Root component
├── components/                # Page-level .vue components (14 pages + 2 sub-dirs)
│   ├── communication/         # Communication page sub-components (4 files)
│   │   ├── CommLogs.vue       # Real-time communication log viewer
│   │   ├── EngineList.vue     # Engine selector + status
│   │   ├── SmlEditor.vue      # Monaco-based SML editor
│   │   └── SmlTree.vue        # SML tree browser
│   └── flow-editor/           # Flow editor sub-components (2 files)
│       ├── FlowNode.vue       # Vue Flow node component
│       └── ReceiveProperties.vue  # Receive step configuration
├── composables/               # Reusable state + logic (3 files)
│   ├── useEngines.ts          # Engine CRUD, start/stop, status polling
│   ├── useWebSocket.ts        # WebSocket connections, message formatting
│   └── useMonacoEditor.ts     # Monaco editor lifecycle
├── api/                       # API client modules (7 files)
│   ├── engine.ts              # ⚠️ Own axios instance (not shared)
│   ├── sml.ts                 # Uses shared api.ts
│   ├── autoReply.ts           # Uses shared api.ts
│   ├── checklist.ts           # Uses shared api.ts
│   ├── flow.ts                # Uses shared api.ts
│   ├── flow-function.ts       # Uses shared api.ts
│   └── vendor.ts              # Uses shared api.ts
├── utils/api.ts               # Shared axios: baseURL, auth interceptor, 401 redirect
└── types/index.ts             # ALL TypeScript interfaces (494 lines, single file)
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Add new page | components/ + api/ + types/ + main.ts routes | 3-step: component → API client → route |
| API client | api/ | Prefer `src/utils/api.ts` for shared auth. See convention below |
| Composable | composables/ | `use*` naming, returns reactive refs + methods |
| Type definition | types/index.ts | Mirror backend JSON tags (camelCase) |
| Navigation | main.ts (routes array) | Hash-based routing via `createWebHashHistory` |
| Element Plus config | main.ts | Global: `app.use(ElementPlus)`. Icons: all registered globally |

## CONVENTIONS

### Component Structure (REQUIRED order)
```vue
<template>
  <!-- Element Plus components + custom markup -->
</template>

<script setup lang="ts">
// 1. vue imports
import { ref, reactive, onMounted, computed } from 'vue'

// 2. element-plus
import { ElMessage, ElMessageBox } from 'element-plus'

// 3. icons (if used)
import { Search, Refresh } from '@element-plus/icons-vue'

// 4. api modules
import { engineApi } from '@/api/engine'

// 5. types
import type { Engine, EngineRequest } from '@/types'

// reactive state, methods, lifecycle hooks...
</script>

<style scoped>
/* Scoped styles. Use :deep() for Element Plus overrides */
</style>
```

### State Management
- `ref<T>()` for primitives, arrays, objects
- `reactive()` for forms or pagination objects
- No Vuex/Pinia — shared state via composables (`src/composables/`)
- Loading states: `ref(false)` toggled in try/finally

### API Client Convention (CRITICAL)
- **PREFERRED**: Import from `@/utils/api` (shared axios: auth interceptor, 401 redirect)
- **LEGACY**: `src/api/engine.ts` has its OWN axios instance — DO NOT replicate. Use shared for new modules.
- API modules export named object: `export const xyzApi = { method1(), method2() }`
- Response unwrapping: shared api returns raw axios response (access `.data`); engine.ts unwraps to `.data` directly

```typescript
// PREFERRED: new API modules
import api from '@/utils/api'
export const vendorApi = {
  getAll: (params: any) => api.get('/vendors', { params }),
  create: (data: any) => api.post('/vendors', data),
}

// LEGACY: engine.ts (own axios, different response shape)
```

### Type Conventions
- Mirror Go struct JSON tags (camelCase): `engineName`, `userId`, `createTime`
- Union types for enums: `mode: 'active' | 'passive'`, `status: 'stopped' | 'starting' | 'running' | 'error'`
- Request types: `XxxRequest` with validation-relevant fields only
- Response types: `Xxx` with all display fields
- API wrappers: `ApiResponse<T>`, `PaginatedResponse<T>`

### Page Component Pattern
```typescript
// 1. Search form: reactive({ keyword, ... })
// 2. Table data: ref<Item[]>([])
// 3. Pagination: reactive({ page: 1, pageSize: 10, total: 0 })
// 4. Dialog state: ref(false), dialogMode: ref<'create'|'edit'>('create')
// 5. Form ref: ref<FormInstance>() for validation
// 6. onMounted → loadData()
// 7. Methods: loadData, handleSearch, handleCreate, handleEdit, handleDelete, handleSubmit
```

### Form Validation
```typescript
const formRef = ref<FormInstance>()
const rules: FormRules = {
  engineName: [{ required: true, message: 'Required', trigger: 'blur' }],
  port: [{ required: true, message: 'Required', trigger: 'blur' },
         { type: 'number', min: 1, max: 65535, message: '1-65535', trigger: 'blur' }]
}
// Submit: formRef.value?.validate((valid) => { if (valid) { ... } })
```

### WebSocket (useWebSocket composable)
```typescript
const { connectEngine, disconnectEngine, isEngineConnected } = useWebSocket({
  onMessage: (engineId, formattedMessage) => { /* append to log */ },
  onStatus: (engineId, status) => { /* update engine status */ }
})
// connectEngine({ id, engineName, ip, port })
```

### Routing
- Hash mode: `createWebHashHistory()`
- Route pattern: `/:resource` for list, `/:resource/:id/edit` for detail/edit
- Layout route wraps authenticated pages (checks `localStorage.getItem('token')`)

## ANTI-PATTERNS
- **New axios instances** — use `src/utils/api.ts` (shared auth, 401 handling)
- **Style without scoped** — always `<style scoped>`
- **Element Plus native element outside template** — no document.querySelector for Element Plus
- **Inline types** — define in `src/types/index.ts`
- **Direct localStorage for state** — use composables, token only in localStorage

## NOTES
- **Two API client flavors**: `engine.ts` (legacy, own axios) vs others (shared api.ts). Response shapes differ.
- Monaco Editor loaded on-demand via `@monaco-editor/loader`, managed by `useMonacoEditor.ts`
- Vue Flow (`@vue-flow/core`) used in FlowEditorPage; custom nodes in `flow-editor/` sub-dir
- No frontend tests exist
- Vite dev server proxies `/api` → `http://localhost:8080`
- All Element Plus icons registered globally in `main.ts` — use any icon without import (optional type import)
