# Backend — Go API Server

## OVERVIEW
Go 1.24, Gin framework, SQLite. Layered architecture: Handler → Service → Repository. No ORM. Constructor-based DI.

## STRUCTURE
```
backend/
├── main.go                    # Entry: config load, DB init, DI, routes, migrations, seed data
├── config/config.go           # Config struct, env vars, DB connection (SQLite WAL mode)
├── handlers/                  # Thin Gin handlers (10 files) — parse request, call service, format response
├── service/                   # Business logic + validation (9 files)
├── repository/                # Raw SQL CRUD (10 files, incl. BaseRepository)
├── models/models.go           # ALL domain structs + DTOs + Request types (439 lines, single file)
├── middleware/auth.go         # JWT auth + request logger + error handler middleware
├── utils/                     # JWT (HS256), response helpers (SuccessResponse/ErrorResponse), ParseInt
├── secs/                      # SECS/GEM protocol engine manager (see secs/AGENTS.md)
├── broadcast/                 # WebSocket hub (hub pattern, real-time log broadcast)
├── migrations/                # SQL migration files (Numeric prefix, e.g. 0001_init.sql)
├── sml/                       # SML demo files (seeded to DB, not compiled Go)
└── database/                  # SQLite database files (runtime)
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Add new API resource | handlers/ + service/ + repository/ + models/ + main.go routes | Follow existing pattern exactly |
| Auth/JWT | middleware/auth.go + utils/jwt.go | Claims: UserID, RoleID, Username |
| DB migration | migrations/ + models/ + repository/ | Files: `NNNN_name.sql`; tracked in `schema_migrations` |
| Config | config/config.go | Env: PORT, DB_PATH, DEV_MODE, MAX_OPEN_CONNS, MAX_IDLE_CONNS |
| Seed data | main.go (seedBaseData, seedDemoData, seedVendorsAndModelsFromExcel) | Excel from resource/eqplist.xlsx |
| WebSocket real-time | broadcast/hub.go + handlers/websocket_handler.go | |

## CONVENTIONS

### Import Ordering
Three groups separated by blank lines:
1. stdlib (`database/sql`, `net/http`, `errors`, `log`, ...)
2. third-party (`github.com/gin-gonic/gin`, `github.com/gorilla/websocket`, ...)
3. local (`hh_eap_simualator/models`, `hh_eap_simualator/service`, ...)

### Handler Pattern (REQUIRED)
```go
func (h *ResourceHandler) Create(c *gin.Context) {
    var req models.ResourceRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
        return
    }
    // roleID, _ := c.Get("roleID") — if role-based access needed
    id, err := h.service.Create(&req, userID)
    if err != nil {
        utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
        return
    }
    utils.SuccessResponse(c, http.StatusCreated, gin.H{"id": id})
}
```

### JSON Response (use utils helpers ONLY)
- `utils.SuccessResponse(c, statusCode, data)` → `{"message": "Success", "data": {...}}`
- `utils.ErrorResponse(c, statusCode, message)` → `{"error": "message"}`
- Paginated: embed `{data: [], total, page, pageSize, totalPages}` in data field
- Available shortcuts: `utils.BadRequest`, `utils.Unauthorized`, `utils.NotFound`, `utils.InternalError`

### Auth Context
Middleware sets via `c.Set()`:
```go
userID, _ := c.Get("userID")   // int
roleID, _ := c.Get("roleID")   // int
// roleID=1 (admin), roleID=2 (operator), roleID=3 (viewer)
```

### Database (Raw SQL)
- `BaseRepository` embeds `*sql.DB` → use `r.Query()`, `r.QueryRow()`, `r.Exec()`
- Parametrized queries: `db.Query("SELECT ... WHERE id = ?", id)` — NEVER string interpolation
- Snake_case DB columns, camelCase JSON tags in models
- `*int` for nullable fields (e.g. `ChecklistID *int`)
- SQLite3 specific: `?_journal_mode=WAL&_busy_timeout=5000` in DSN
- `sql.ErrNoRows` → service maps to `errors.New("friendly message")`

### Validation
- Structural: Gin binding tags (`binding:"required"`, `binding:"min=0,max=9999"`, `binding:"oneof=folder sml"`)
- Business: Service layer (`errors.New("IP address is required for active mode")`)

### Migrations
- Run via `./run.sh migrate` or auto on first DB creation
- Files in `migrations/`: numeric prefix + descriptive name (`0001_init.sql`)
- Tracked in `schema_migrations` table (version TEXT PK)
- `CREATE TABLE IF NOT EXISTS` inside migration SQL files

### Service Layer
- Constructor: `NewResourceService(db *sql.DB) *ResourceService`
- Creates repository internally: `repository.NewResourceRepository(db)`
- Business logic only: validation, authorization checks, cross-repo logic
- Returns `errors.New()` for business errors; handler maps `sql.ErrNoRows`

### Repository Layer
- Embeds `BaseRepository`: `type ResourceRepository struct { *BaseRepository }`
- Constructor: `NewResourceRepository(db *sql.DB) *ResourceRepository`
- Dynamic WHERE clause construction (append conditions + args), never concat
- All query methods accept `userID` for access control WHERE clause

### Route Registration (main.go)
```go
apiAuthorized.GET("/resource", handler.GetAll)
apiAuthorized.POST("/resource", handler.Create)
apiAuthorized.PUT("/resource/:id", handler.Update)
apiAuthorized.DELETE("/resource/:id", handler.Delete)
apiAuthorized.POST("/resource/:id/action", handler.Action)  // non-CRUD actions
```

### Engine Runtime
- Engine status is RUNTIME ONLY (not in DB). Retrieved from `secs.GetManager().GetAllDetailedStatus()`.
- Status filtering: query DB for all → overlay runtime status → filter in memory.
- Start/Stop → call `secsMgr.RunEngine(id, ip, port, mode)` / `secsMgr.Stop(id)`.

## ANTI-PATTERNS
- **Direct `c.JSON()`** — always use `utils.SuccessResponse` or `utils.ErrorResponse`
- **String interpolation in SQL** — always parametrized `$1, $2` or `?, ?`
- **`*sql.DB` passed directly to handlers** — only services get `*sql.DB`
- **ORM/framework** — no GORM, no sqlx. Raw `database/sql` ONLY.
- **Status in DB** — engine status is runtime, never persisted to engine table
- **Inline migration addition** — new migrations go in `migrations/` directory with sequential numeric prefix

## NOTES
- SQLite WAL journal mode enabled via DSN query params
- `DB_PATH` defaults to `./database/eap.db` (relative to execution dir)
- `main.go` has legacy inline SML seeding from `sml/` directory — seed data NOT developer-facing
- Backend binary is `hh_eap_simualator`, NOT `main` - build outputs to `../out/hh_eap_simualator`
- Test demo engines seeded: Test-Passive (passive, :5000) and Test-Active (active, connects to :5000)
