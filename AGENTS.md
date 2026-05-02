# EAP Simulator - Agent Development Guide

**Generated:** 2026-05-01 | **Commit:** 18e618a | **Branch:** main

## PROJECT OVERVIEW

Semiconductor EAP (Equipment Automation Programming) simulation system. Go (Gin) + Vue 3 + SQLite. Real-time SECS/GEM protocol emulation, SML state machines, communication flow automation, and equipment checklist management.

The system simulates HSMS (High-Speed SECS Message Services) connections between host (EAP) and equipment. It supports active (client) and passive (server) engine modes, auto-reply rules, visual automation flows with JavaScript function steps, and equipment configuration checklists (VID/RPTID/CEID/ValueMap).

## TECHNOLOGY STACK

### Backend
- **Go** 1.24.1
- **Gin** v1.9.1 (HTTP web framework)
- **SQLite3** via `mattn/go-sqlite3` v1.14.17 (CGO enabled)
- **JWT** `golang-jwt/jwt/v5` v5.3.0
- **WebSocket** `gorilla/websocket` v1.5.3
- **SECS/GEM** `arloliu/go-secs` v1.12.5
- **JavaScript VM** `dop251/goja` (flow function execution)
- **Excel** `xuri/excelize/v2` v2.10.1 (checklist import / vendor seed)
- **CORS** `gin-contrib/cors` v1.4.0

### Frontend
- **Vue** 3.3.4 + **TypeScript** 5.9.3
- **Vite** 4.4.5 (build tool)
- **Vue Router** 4.2.4 with hash history (`createWebHashHistory`)
- **Element Plus** 2.13.1 (UI component library)
- **Element Plus Icons** `@element-plus/icons-vue` 2.3.2 (registered globally)
- **Axios** 1.4.0 (HTTP client)
- **Monaco Editor** 0.55.1 (SML / log editing)
- **Vue Flow** 1.48.2 (visual flow editor)

### Infrastructure
- **Database:** SQLite3 with WAL mode (`?_journal_mode=WAL&_busy_timeout=5000`)
- **No ORM:** Raw `database/sql` queries only
- **No containerization:** No Docker, docker-compose, or CI/CD pipelines
- **No frontend test runner:** No Vitest, Jest, Cypress, or Playwright

## PROJECT STRUCTURE

```
eap_simulator/
├── backend/               # Go API server
│   ├── main.go            # Entry: router, manual DI, migrations, seed data
│   ├── go.mod / go.sum    # Go module definitions
│   ├── handlers/          # Thin Gin handlers (bind → service → respond)
│   ├── service/           # Business logic, validation, transaction orchestration
│   ├── repository/        # Raw SQL via database/sql; BaseRepository wraps *sql.DB
│   ├── models/            # All domain structs, DTOs, request/response types
│   ├── middleware/        # JWT auth, CORS, request logger, error recovery
│   ├── utils/             # JWT helpers, standardized response helpers
│   ├── secs/              # SECS/GEM protocol engine manager, connections, annotator
│   ├── broadcast/         # WebSocket hub for real-time engine logs & status
│   ├── sml/               # SML demo files (seeded to DB on first run)
│   ├── config/            # Env-based config loader
│   ├── migrations/        # SQL migration files (custom runner)
│   └── database/          # SQLite DB file directory (runtime-created)
├── frontend/              # Vue 3 + TS + Vite
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts     # Path alias @ → src/, proxy /api → localhost:8080
│   ├── tsconfig.json
│   └── src/
│       ├── main.ts        # App bootstrap, global Element Plus, router, icons
│       ├── App.vue
│       ├── components/    # Page-level .vue files
│       ├── composables/   # useEngines, useWebSocket, useMonacoEditor
│       ├── api/           # Domain API modules (sml, flow, engine, vendor, etc.)
│       ├── utils/         # Shared axios instance + auth interceptor + SML language
│       └── types/         # All TypeScript interfaces (single file: index.ts)
├── out/                   # Build output (created by build.sh)
│   ├── eap-simulator      # Compiled Go binary
│   └── frontend/dist/     # Static frontend assets served by Go
├── resource/              # Excel seed data (eqplist.xlsx)
├── build.sh               # Full build script (frontend + backend → out/)
├── run.sh                 # Multi-mode launcher (prod / dev / migrate)
└── logs/                  # Runtime log files
```

## ARCHITECTURE & PATTERNS

### Layering
Handler → Service → Repository. Handlers are thin. Services hold business logic and orchestrate repositories. Repositories hold raw SQL. **No ORM.**

### Dependency Injection
Manual constructor-based pattern in `main.go`. No Wire / fx.
```go
userService := service.NewUserService(db)
userHandler := handlers.NewUserHandler(userService)
```
Services typically create their own repositories internally.

The SECS manager is a **singleton** (`secs.GetManager()`). Its service dependencies are injected via setters after construction:
```go
secsMgr.SetAutoReplyService(autoReplyService)
secsMgr.SetFlowFunctionProvider(flowFunctionService)
secsMgr.SetDB(db)
service.SetSecsRunner(secsMgr)
```

### Singletons & Runtime State
- **SECS Manager:** `secs.GetManager()` holds all active `EngineConnection`s in a map protected by `sync.RWMutex`.
- **Broadcast Hub:** `broadcast.GetHub()` manages WebSocket client registration and message routing.
- **Engine Status:** Ephemeral runtime state (`stopped`, `starting`, `running`, `connected`, `error`). Never persisted to DB. Overlayed onto DB results in handlers.

### Import Order (Go)
1. stdlib
2. third-party
3. local (`eap-simulator/...`)

Separate groups with blank lines.

### Response Format (Go)
Standardized via `utils/response.go`:
- Success: `{"message": "Success", "data": {...}}`
- Error: `{"error": "description"}`
- Paginated: `{"message": "Success", "data": {"data": [...], "total": N, "page": N, "pageSize": N, "totalPages": N}}`

**Never use `c.JSON()` directly.** Always use `utils.SuccessResponse` / `utils.ErrorResponse`.

## DATABASE & MIGRATIONS

### SQLite Configuration
- Default path: `./database/eap.db` (override with `DB_PATH` env var)
- WAL mode enabled
- Foreign keys enforced (`PRAGMA foreign_keys = ON`)

### Migration System
Custom in-house runner (no `golang-migrate`).
- **Location:** `backend/migrations/`
- **Naming:** `^\d{4}_.*\.sql$` (e.g., `0001_init.sql`)
- **Tracking table:** `schema_migrations` (version TEXT, applied_at TEXT)
- **Execution:** Wrapped in SQL transactions; failures rollback
- **Trigger:** Auto-runs on first DB creation; manual via `./run.sh migrate` or `go run main.go migrate up`

**Active migration files:**
| File | Description |
|------|-------------|
| `0001_init.sql` | Full initial schema (roles, users, engine, sml_nodes, auto_reply, flow, flow_step, flow_function, checklists, checklist_engines, checklist_vids, checklist_rptids, checklist_ceids, checklist_value_maps, vendors, equipment_models) |
| `0002_add_vendor_name_fields.sql` | Adds `english_name`, `full_name` to `vendors` |
| `0003_remove_category_check.sql` | Recreates `equipment_models` without CHECK constraint (SQLite workaround) |
| `0004_add_sml_template.sql` | Adds `template` column to `sml_nodes` |
| `0005_add_checklist_data_format.sql` | Adds SECS data type columns (`data_id_type`, `vid_type`, etc.) |
| `0006_add_sml_node_type.sql` | Adds `node_type` column to `sml_nodes` |

**Legacy files ignored by runner:** `001_init_schema.sql`, `002_seed_data.sql`, `initdb.sql`

### Schema Highlights
- `CHECK(mode IN ('active', 'passive'))` on engine
- `CHECK(port > 0 AND port <= 65535)` and timer range checks (0–9999)
- Booleans as `INTEGER NOT NULL DEFAULT 0`
- `create_time` / `update_time` as `TEXT DEFAULT CURRENT_TIMESTAMP`
- `ON DELETE CASCADE` / `SET NULL` foreign keys

## AUTHENTICATION & SECURITY

### JWT
- **Library:** `github.com/golang-jwt/jwt/v5`
- **Secret:** Hardcoded in `utils/jwt.go`: `[]byte("eap-simulator-secret-key-change-in-production")`
- **Claims:** `UserID`, `RoleID`, `Username`, plus standard `RegisteredClaims`
- **Expiry:** 24 hours
- **Signing:** HS256

### Middleware (`middleware/auth.go`)
- Checks `Authorization: Bearer <token>` header
- Sets Gin context values: `userID`, `roleID`
- All `/api/*` routes require auth **except** `/api/login` and `/api/ws/*`

### Roles (seeded)
| ID | Role | Access |
|----|------|--------|
| 1 | admin | Full access |
| 2 | operator | Full access (role-scoped queries in some repos) |
| 3 | viewer | Read-only |

### Default Accounts
- `admin` / `123456`
- `operator1` / `123456`
- `operator2` / `123456`
- `viewer1` / `123456`

### Security Considerations
- **Passwords stored in plaintext** in the `users` table.
- **JWT secret is hardcoded** and not configurable via environment variable.
- The middleware does **not** enforce RBAC beyond authentication; handlers/services read `roleID` from context if needed.
- **CORS in dev:** Backend allows `localhost:3000` and `127.0.0.1:3000`.

## API CONVENTIONS

### RESTful Routes
All routes are under `/api`.

| Domain | Routes |
|--------|--------|
| **Auth** | `POST /api/login` |
| **Roles/Users** | `GET /api/roles`, `GET /api/roles/:roleId/users`, `GET /api/users` |
| **Engines** | `GET /api/engine`, `GET /api/engine/:id`, `POST /api/engine`, `PUT /api/engine/:id`, `DELETE /api/engine/:id`, `POST /api/engine/:id/start`, `POST /api/engine/:id/stop`, `POST /api/engine/:id/send` |
| **SML** | `GET /api/sml/tree`, `POST /api/sml`, `GET /api/sml/:id`, `PUT /api/sml/:id`, `DELETE /api/sml/:id`, `GET /api/sml/:id/children` |
| **Auto-Reply** | `GET /api/auto-reply`, `GET /api/auto-reply/:id`, `POST /api/auto-reply`, `PUT /api/auto-reply/:id`, `DELETE /api/auto-reply/:id`, `GET /api/auto-reply/sml-content/:smlId` |
| **Flow** | `GET /api/flow`, `GET /api/flow/:id`, `POST /api/flow`, `PUT /api/flow/:id`, `DELETE /api/flow/:id`, `POST /api/flow/:id/run`, `POST /api/flow/:id/stop`, `GET /api/flow/:id/status`, `POST /api/flow/:id/publish`, `POST /api/flow/:id/unpublish` |
| **Flow Functions** | `GET /api/flow-function`, `GET /api/flow-function/:id`, `POST /api/flow-function`, `PUT /api/flow-function/:id`, `DELETE /api/flow-function/:id` |
| **Checklists** | `GET /api/checklist`, `POST /api/checklist`, `GET /api/checklist/:id`, `PUT /api/checklist/:id`, `DELETE /api/checklist/:id`, `POST /api/checklist/:id/import`, `GET/PUT /api/checklist/:id/engines`, `GET/POST/PUT/DELETE /api/checklist/:id/vids`, `GET/POST/PUT/DELETE /api/checklist/:id/rptids`, `GET/POST/PUT/DELETE /api/checklist/:id/ceids`, `GET/POST/PUT/DELETE /api/checklist/:id/value-maps`, `POST /api/checklist/:id/generate-sml` |
| **Vendors/Models** | `GET/POST/PUT/DELETE /api/vendors`, `GET/POST/PUT/DELETE /api/vendors/:id/models`, `POST /api/vendors/merge-preview`, `POST /api/vendors/merge` |
| **WebSocket** | `GET /api/ws/engine/:id` |

Static assets are served from `out/frontend/dist/` in production.

### Handler Pattern
```go
func (h *SomeHandler) SomeAction(c *gin.Context) {
    var req models.SomeRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
        return
    }
    result, err := h.someService.DoSomething(&req)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
        return
    }
    utils.SuccessResponse(c, result)
}
```

### SQL Safety
**Never interpolate strings into SQL.** Always use parameterized queries (`?`).

## FRONTEND CONVENTIONS

### Component Structure
```vue
<template>
  <!-- Element Plus components -->
</template>

<script setup lang="ts">
// 1. vue imports
// 2. element-plus
// 3. icons
// 4. api modules
// 5. types
</script>

<style scoped>
/* Scoped only; :deep() for Element Plus overrides */
</style>
```

### State Management
- **No Vuex / Pinia.** Use `ref<T>()` for primitives/arrays and `reactive()` for forms/pagination.
- **Shared composables** in `src/composables/` for cross-component state:
  - `useEngines.ts` — Engine list, start/stop, 2-second status polling
  - `useWebSocket.ts` — Per-engine WebSocket connections, log formatting
  - `useMonacoEditor.ts` — Monaco lifecycle, batched RAF updates, line-limit pruning

### API Clients
**Two patterns exist. Prefer the shared instance for new modules.**

#### Preferred (`src/utils/api.ts`)
Used by: `sml.ts`, `flow.ts`, `vendor.ts`, `checklist.ts`, `autoReply.ts`, `flow-function.ts`
```ts
import api from '../utils/api'
export const vendorApi = {
  getAll: (params?: Record<string, any>) => api.get('/vendors', { params }),
}
```
- Base URL: `http://localhost:8080/api`
- Attaches `Authorization: Bearer <token>` from `localStorage`
- 401 interceptor: clears user and redirects to `/`
- Returns raw `AxiosResponse` (caller accesses `.data`)

#### Legacy (`src/api/engine.ts`)
- Has its **own axios instance**
- Response interceptor **unwraps `.data` automatically**
- Methods return the payload directly, not `AxiosResponse`

### Types
All TypeScript interfaces live in a single file: `src/types/index.ts` (mirrors backend JSON tags in camelCase).

### UI
- **Element Plus** imported globally in `main.ts`
- **Icons** registered globally (no local import needed)
- **Monaco Editor** loaded on-demand via `@monaco-editor/loader`
- **Vue Flow** used in `FlowEditorPage.vue`

## BUILD, RUN & TEST COMMANDS

```bash
# Full build (frontend + backend → out/)
./build.sh

# Run production mode (single binary serves API + static files on :8080)
./run.sh

# Dev mode (backend :8080 + frontend dev server :3000 with HMR)
./run.sh dev

# Apply database migrations only
./run.sh migrate

# Backend only
cd backend
go mod tidy && go build -o ../out/eap-simulator .
go run main.go
PORT=:9090 go run main.go
DB_PATH=./database/eap.db go run main.go

# Frontend only
cd frontend
npm install && npm run dev      # Dev server at :3000
npm run build                   # vue-tsc check + vite build
npm run type-check              # vue-tsc --noEmit
npm run preview                 # Preview production build

# Tests
cd backend && go test ./...
cd backend && go test -run TestName ./...
```

## TESTING STRATEGY

**Test coverage is extremely minimal.**

### Backend
Only **one** test file exists:
- `backend/secs/checklist_annotator_test.go` (3 tests)
  - `TestAnnotateS6F11Body`
  - `TestAnnotateS6F11BodyNil`
  - `TestItemToInt`

No handler tests, service tests, repository tests, integration tests, or auth tests. The project relies on manual/runtime testing via the frontend and seeded demo engines (`Test-Passive` / `Test-Active`).

### Frontend
**No frontend tests exist.** No test runner is configured (no Vitest, Jest, Cypress, or Playwright). The `package.json` only defines `dev`, `build`, `preview`, and `type-check`.

### Quality Gates
- **Frontend:** `npm run build` runs `vue-tsc && vite build`, so TypeScript errors block builds.
- **Backend:** `go test ./...` is available but barely used.
- **No linting tools:** No golangci-lint, ESLint, or Prettier configurations.

## DEPLOYMENT

**No containerization.** Production deployment is a single Go binary (`out/eap-simulator`) that serves both the REST API and the embedded static frontend assets (`out/frontend/dist/`).

1. Run `./build.sh` on the build machine
2. Copy `out/` to the target server
3. Run `cd out && DB_PATH=../backend/database/eap.db ./eap-simulator`

No CI/CD pipelines, Dockerfiles, or orchestration configs exist.

## BUSINESS DOMAINS

| Domain | What it does |
|--------|--------------|
| **Users/Roles** | Basic multi-user login with 3 fixed roles. Plaintext passwords. |
| **Engines** | SECS/GEM HSMS connection configs. Runtime lifecycle (start/stop). Supports active (client) and passive (server/listener) modes. |
| **SML** | Hierarchical storage of SECS Message Language scripts. Tree of folders and SML files. Used for auto-reply templates and manual send. |
| **Auto-Reply** | Match incoming messages by `SxFy` + variable path conditions. Reply with templated SML (variable substitution via `{VarName}`). |
| **Flows** | Visual automation: sequences of `send`, `receive`, `delay`, `function` steps with branching edges. Published flows are validated (reachable steps, non-empty send SML). |
| **Flow Functions** | JavaScript functions executed via `dop251/goja` for computed variables inside flow steps. |
| **Checklists** | Equipment configuration definitions: VID, RPTID, CEID, ValueMaps. Importable from Excel (`DynamicReportDefine` sheet). Drives SML generation (S2F37, S2F33, S2F35). |
| **Vendors/Models** | Master data for semiconductor equipment vendors and models. Categories inferred from keywords. Supports merge/preview. |

## COMMON ISSUES & GOTCHAS

- **404 on frontend:** Run `./build.sh`, check `out/frontend/dist/assets/`
- **DB not found:** Default `./database/eap.db`, override with `DB_PATH`
- **CORS in dev:** Backend allows `localhost:3000` + `127.0.0.1:3000`
- **Default login:** `admin/123456`
- **API client inconsistency:** `src/api/engine.ts` has its own axios instance; `src/api/sml.ts` uses `src/utils/api.ts`. Prefer `src/utils/api.ts` for new modules.
- **Status not in DB:** Engine status is runtime-only from SECS manager, not stored. Filtered in-memory.
- **Inline migrations:** Schema managed by `./run.sh migrate` + auto-migrate on first run. Version tracked in `schema_migrations` table.
- **Engine send API:** `POST /api/engine/:id/send` expects `{"sml": "..."}` body.
- **Flow execution:** Flow steps reference SML nodes by ID for send steps; function steps execute JS via goja with access to flow variables.
- **WebSocket messages:** The hub broadcasts `log`, `status`, and `flow_status` events. Frontend `useWebSocket.ts` handles formatting and per-engine connection tracking.

## SUB-AGENT GUIDES

- `/backend/AGENTS.md` — Go backend: handlers, services, repos, DB, migrations
- `/backend/secs/AGENTS.md` — SECS/GEM protocol engine: manager, annotator, tracing
- `/frontend/src/AGENTS.md` — Vue 3 frontend: components, composables, API clients
