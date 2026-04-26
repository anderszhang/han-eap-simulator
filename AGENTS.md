# EAP Simulator - Agent Development Guide

**Generated:** 2026-04-26 | **Commit:** 18e618a | **Branch:** main

## OVERVIEW
Semiconductor EAP (Equipment Automation Programming) simulation system. Go (Gin) + Vue 3 + SQLite. Real-time SECS/GEM protocol emulation, SML state machines, communication flow automation.

## STRUCTURE
```
eap_simulator/
├── backend/               # Go API server (Gin, SQLite)
│   ├── main.go            # Entry: router, DI, migrations, seed data
│   ├── handlers/          # Thin Gin handlers (parse → service → respond)
│   ├── service/           # Business logic, validation
│   ├── repository/        # Raw SQL via database/sql
│   ├── models/            # All domain structs + DTOs
│   ├── middleware/         # JWT auth + request logger + error handler
│   ├── utils/             # JWT, response helpers
│   ├── secs/              # SECS/GEM protocol engine manager
│   ├── broadcast/         # WebSocket hub for real-time logs
│   ├── sml/               # SML demo files (seeded to DB)
│   ├── config/            # Env-based config
│   └── migrations/        # SQL migration files
├── frontend/              # Vue 3 + TS + Vite
│   └── src/
│       ├── main.ts        # App bootstrap + router + Element Plus
│       ├── components/    # Page-level .vue files
│       ├── composables/   # useEngines, useWebSocket, useMonacoEditor
│       ├── api/           # Domain API client modules
│       ├── utils/         # Shared axios instance + auth interceptor
│       └── types/         # All TS interfaces
├── build.sh               # Full build (frontend + backend → out/)
├── run.sh                  # Run modes: prod, dev, migrate
└── resource/              # Excel seed data
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Add API endpoint | backend/handlers/ + service/ + repository/ + main.go routes | See `/backend/AGENTS.md` |
| Add frontend page | frontend/src/components/ + api/ + types/ | See `/frontend/src/AGENTS.md` |
| SECS/GEM protocol work | backend/secs/ | See `/backend/secs/AGENTS.md` |
| DB schema change | backend/migrations/ + models/ + repository/ | Migration files: `NNNN_name.sql` |
| Auth/JWT changes | backend/middleware/auth.go + utils/jwt.go | |
| WebSocket real-time | backend/broadcast/hub.go + frontend/composables/useWebSocket.ts | |
| Config/env changes | backend/config/config.go | Env: PORT, DB_PATH, DEV_MODE |

## ARCHITECTURE

**Layering:** Handler → Service → Repository. Handlers are thin. Services hold business logic. Repositories hold raw SQL. No ORM.

**Dependency injection:** Constructor-based pattern. `New*Service(db)`, `New*Handler(service)`, `New*Repository(db)`.

**JSON response format:**
- Success: `{"message": "Success", "data": {...}}`
- Error: `{"error": "description"}`
- Paginated: `{"message": "Success", "data": {"data": [...], "total": N, "page": N, "pageSize": N, "totalPages": N}}`

**Auth context:** JWT middleware sets `userID` and `roleID` in Gin context. Auth on all `/api/*` except login and `/api/ws/*`.

**Route pattern:** RESTful. CRUD: `GET/POST/PUT/DELETE /api/resource`. Actions: `POST /api/resource/:id/action`.

## COMMANDS

```bash
# Build (full)
./build.sh

# Run
./run.sh                        # Production (port :8080)
./run.sh dev                    # Dev: backend :8080 + frontend :3000
./run.sh migrate                # Apply migrations only

# Backend only
cd backend
go mod tidy && go build -o ../out/eap-simulator .
go run main.go
PORT=:9090 go run main.go
DB_PATH=./database/eap.db go run main.go

# Frontend only
cd frontend
npm install && npm run dev      # Dev at :3000
npm run build                   # vue-tsc check + vite build
npm run type-check              # vue-tsc only

# Tests
cd backend && go test ./...
cd backend && go test -run TestName ./...
```

## KEY CROSS-CUTTING CONVENTIONS

### Go (detailed in backend/AGENTS.md)
- Import groups: stdlib → third-party → local (`eap-simulator/...`), separated by blank lines
- Handler pattern: `ShouldBindJSON` → call service → `SuccessResponse`/`ErrorResponse`
- DB: Raw `database/sql`, SQLite3, `CREATE TABLE IF NOT EXISTS` migrations
- Error handling: Service returns `errors.New("msg")`, handler maps `sql.ErrNoRows` to friendly messages

### Vue (detailed in frontend/src/AGENTS.md)
- Component structure: `<template>` → `<script setup lang="ts">` → `<style scoped>`
- Import order: vue → element-plus → icons → api → types
- State: `ref<T>()`/`reactive()`, no Vuex/Pinia
- UI: Element Plus for all components, `@element-plus/icons-vue` for icons
- Path alias: `@` → `src/` (vite.config.ts)

## COMMON ISSUES
- **404 on frontend**: Run `./build.sh`, check `out/frontend/dist/assets/`
- **DB not found**: Default `./database/eap.db`, override with `DB_PATH`
- **CORS in dev**: Backend allows `localhost:3000` + `127.0.0.1:3000`
- **Default login**: `admin/123456` (also: operator1, operator2, viewer1 — all `123456`)
- **API client inconsistency**: `src/api/engine.ts` has own axios instance; `src/api/sml.ts` uses `src/utils/api.ts`. Prefer `src/utils/api.ts` for new modules.
- **Status not in DB**: Engine status is runtime-only from SECS manager, not stored. Filtered in-memory.
- **Inline migrations**: Schema managed by `./run.sh migrate` (reads `migrations/` dir) + auto-migrate on first run. Schema version tracked in `schema_migrations` table.

## SUB-AGENTS

- `/backend/AGENTS.md` — Go backend: handlers, services, repos, DB, migrations
- `/backend/secs/AGENTS.md` — SECS/GEM protocol engine: manager, annotator, tracing
- `/frontend/src/AGENTS.md` — Vue 3 frontend: components, composables, API clients
