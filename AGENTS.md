# EAP Simulator - Agent Development Guide

## Build & Run Commands

### Full Build (production)
```bash
./build.sh                          # Builds frontend + backend, outputs to out/
```

### Run
```bash
./run.sh                            # Production mode (from out/)
./run.sh dev                        # Dev mode: backend on :8080, frontend on :3000
```

### Backend (Go 1.24, Gin framework)
```bash
cd backend
go mod tidy                         # Install deps
go build -o ../out/eap-simulator .  # Build binary
go run main.go                      # Run (auto-opens browser)
PORT=:9090 go run main.go           # Custom port
DB_PATH=./database/eap.db go run main.go  # Custom DB path
```

### Frontend (Vue 3 + TypeScript + Vite)
```bash
cd frontend
npm install
npm run dev                         # Dev server at http://localhost:3000
npm run build                       # vue-tsc type-check + vite build
npm run type-check                  # vue-tsc --noEmit only
```

### Testing
```bash
cd backend && go test ./...                           # All Go tests
cd backend && go test -run TestFunctionName ./pkg/    # Single test
```
No frontend tests currently exist.

## Architecture Overview

**Layering**: Handler → Service → Repository. Handlers are thin (parse request, call service, format response). Services hold business logic. Repositories hold raw SQL. No ORM.

**Dependency injection**: Constructor-based. `New*Service(db)`, `New*Handler(service)`, `New*Repository(db)`.

```
backend/
├── main.go              # Entry point: config, DB, router, migrations, seed data
├── config/config.go     # Config struct + env var loading + DB connection
├── handlers/            # Gin HTTP handlers (thin, delegates to service)
├── service/             # Business logic (validation, orchestrates repo calls)
├── repository/          # Raw SQL via database/sql (BaseRepository wraps *sql.DB)
├── models/models.go     # All Go structs (domain models + DTOs)
├── middleware/auth.go    # JWT auth + request logger + error handler
├── utils/               # JWT, response helpers (SuccessResponse/ErrorResponse), ParseInt
├── secs/                # SECS/GEM protocol engine manager
├── broadcast/           # WebSocket hub for real-time updates
└── sml/                 # SML (State Machine Language) logic

frontend/src/
├── main.ts              # App bootstrap, Vue Router, Element Plus registration
├── components/          # Page-level .vue components
├── composables/         # Reusable composition functions (useEngines, useWebSocket, useMonacoEditor)
├── api/                 # API client modules (engine.ts, sml.ts)
├── utils/api.ts         # Shared axios instance with auth interceptor
└── types/index.ts       # All TypeScript interfaces
```

## Go Backend Conventions

### Imports
Group into 3 blocks separated by blank lines:
1. Standard library (`database/sql`, `net/http`, `errors`, ...)
2. Third-party (`github.com/gin-gonic/gin`, ...)
3. Local (`eap-simulator/models`, `eap-simulator/service`, ...)

### Handler Pattern
```go
func (h *EngineHandler) Create(c *gin.Context) {
    var req models.EngineRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }
    id, err := h.engineService.Create(&req, userID.(int))
    utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}
```

### JSON Response Format
- **Success**: `{"message": "Success", "data": {...}}`  via `utils.SuccessResponse(c, statusCode, data)`
- **Error**: `{"error": "description"}`  via `utils.ErrorResponse(c, statusCode, message)`
- **Paginated**: `{"message": "Success", "data": {"data": [...], "total": N, "page": N, "pageSize": N, "totalPages": N}}`

### Auth Context
Auth middleware sets `userID` and `roleID` in gin context via `c.Set()`. Retrieve with:
```go
roleID, exists := c.Get("roleID")
userID := roleID.(int)
```

### Database
- Raw `database/sql` with parameterized queries (no ORM), SQLite3 driver
- Migrations run inline in `main.go` via `CREATE TABLE IF NOT EXISTS`
- Schema uses snake_case columns, models use camelCase JSON tags
- `BaseRepository` wraps `*sql.DB` with `Query/QueryRow/Exec` methods

### Request Validation
- Gin's `ShouldBindJSON` / `ShouldBindQuery` with struct tags: `binding:"required"`, `binding:"min=0,max=9999"`, `binding:"oneof=folder sml"`
- Business validation in service layer (e.g., IP required for active mode)

### Error Handling
- Always return via `utils.ErrorResponse(c, statusCode, message)`
- Service layer returns `errors.New("message")` for business errors
- `sql.ErrNoRows` mapped to user-friendly messages in service layer

### Configuration: `config.Load()` reads env vars with defaults: `PORT` (=:8080), `DB_PATH` (=./database/eap.db). `config.NewDB()` opens SQLite with connection pooling.

## Vue Frontend Conventions

### Component Structure (template → script → style, in order)
```vue
<template>...</template>
<script setup lang="ts">
// Imports: vue → element-plus → icons → api → types
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { engineApi } from '../api/engine'
import type { Engine } from '../types'
</script>
<style scoped>...</style>
```

### State: `ref<T>()` for primitives/arrays, `reactive()` for forms/pagination. No Vuex/Pinia — shared state via composables in `src/composables/`.

### API Clients
- Shared axios instance in `src/utils/api.ts` (auth interceptor, 401 redirect)
- Domain-specific modules in `src/api/` (engine.ts, sml.ts)
- Token stored in `localStorage.getItem('token')`

### Types
- All interfaces in `src/types/index.ts`, mirror backend model JSON tags (camelCase)
- Use union types for enums: `mode: 'active' | 'passive'`
- `ApiResponse<T>` and `PaginatedResponse<T>` wrappers

### UI Framework
- Element Plus for all UI components (tables, forms, dialogs, messages)
- `@element-plus/icons-vue` for icons (registered globally in main.ts)
- Scoped styles, `:deep()` for Element Plus overrides

### Form Validation: `el-form` with `:rules`, custom validators via `(rule, value, callback) => {...}`, call `formRef.value.validate()` before submit.

### Path Aliases: `@` → `src/` (vite.config.ts). Vite dev proxy: `/api` → `http://localhost:8080`

## Key Patterns

### Adding a New Resource (Full Stack)
1. **Backend model** in `models/models.go` — struct with JSON + binding tags
2. **Repository** in `repository/` — raw SQL CRUD extending BaseRepository
3. **Service** in `service/` — validation + business logic
4. **Handler** in `handlers/` — parse request, call service, format response
5. **Routes** in `main.go` — register under `apiAuthorized` group
6. **Frontend types** in `src/types/index.ts` — mirror Go struct JSON tags
7. **API client** in `src/api/` — typed functions calling endpoints
8. **Vue component** in `src/components/` — page with Element Plus UI

### Pagination
Backend: `page`, `pageSize` query params → `{data: [...], total, page, pageSize, totalPages}`
Frontend: `el-pagination` with `v-model:current-page` and `v-model:page-size`

### WebSocket
Backend: `broadcast` package hub pattern. Frontend: `composables/useWebSocket.ts` with connect/disconnect/message callbacks.

## Common Issues
- **404 on frontend assets**: Run `./build.sh` first, check `out/frontend/dist/assets/`
- **DB not found**: Default path `./database/eap.db`, set `DB_PATH` env var if needed
- **CORS errors in dev**: Backend allows `localhost:3000` and `127.0.0.1:3000`
- **Default credentials**: admin/123456 (seeded in `main.go` runMigrations)
- **Two API client files**: `src/api/engine.ts` has own axios instance; `src/api/sml.ts` uses `src/utils/api.ts` — prefer `src/utils/api.ts` for new modules
