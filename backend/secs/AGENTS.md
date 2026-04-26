# SECS/GEM Protocol Engine

## OVERVIEW
SECS/GEM (SEMI E4/E5/E30/E37) protocol engine simulating equipment-host communication. Uses `go-secs` library for HSMS transport and SECS-II message encoding. Manages engine lifecycle, auto-reply, flow execution, and real-time message tracing.

## STRUCTURE
```
backend/secs/
├── manager.go                   # Core engine manager (1220 lines): engine lifecycle, HSMS, message routing
├── checklist_annotator.go       # SECS-II message annotation with VID/CEID metadata
├── checklist_annotator_test.go  # Unit tests for annotator
├── logger.go                    # Structured logging for SECS message events
└── trace_logger.go              # Raw byte-level trace logging
```

## WHERE TO LOOK

| Task | Location | Notes |
|------|----------|-------|
| Engine start/stop | manager.go | `RunEngine()` / `Stop()` |
| Auto-reply rules | manager.go | Matches incoming messages against auto-reply config |
| Flow execution | manager.go | Runs flow steps (send/receive/delay/function) |
| Message annotation | checklist_annotator.go | Enriches raw SECS-II messages with checklist metadata |
| WS broadcast | manager.go → broadcast hub | Sends real-time log/status messages |
| go-secs library | github.com/arloliu/go-secs | HSMS transport + SECS-II encoding |

## KEY PATTERNS

### Engine Lifecycle
```
[DB Engine] → secs.GetManager().RunEngine(id, ip, port, mode)
  → HSMS connection (active=connect, passive=listen)
  → Status: starting → running (or error)
  → secs.GetManager().Stop(id) → stopped
Status is RUNTIME ONLY, never persisted. Retrieved via GetAllDetailedStatus().
```

### Message Flow
```
Incoming SECS-II message
  → checklist_annotator (enrich SxFy with VID/CEID names)
  → auto-reply matching (sxFy + variables → SML/script)
  → flow step matching (if flow running)
  → WebSocket broadcast (type: "log", direction: "receive")
  → SML auto-reply or flow response sent
```

### Auto-Reply Matching
- Match on SxFy (e.g. "S1F13") + optional variables
- Variables extracted from incoming message via SECS-II path expressions
- Reply can be: pre-built SML, dynamic script, or hardcoded response

### Flow Execution
- Flow: sequence of steps (send/receive/delay/function)
- Managed per-engine, one flow at a time
- Steps executed sequentially with configurable interval
- Function steps use flow function scripts (JavaScript runtime via goja)

## CONVENTIONS

### SecsManager (Singleton)
- `secs.GetManager()` returns the singleton instance
- Set up in `main.go`: `secsMgr := secs.GetManager()`
- Dependencies injected via setters: `SetAutoReplyService()`, `SetFlowFunctionProvider()`, `SetDB()`

### Checklist Annotator
- Enriches SxFy identifiers with human-readable VID/CEID names from checklist
- Used by auto-reply matching and log display
- Separate from manager — annotation logic isolated

### Logging
- `logger.go`: structured JSON log entries for each SECS message exchange
- `trace_logger.go`: raw hex dump of SECS-II payload bytes for debugging
- All logs routed through broadcast hub for real-time WebSocket display

### go-secs Library
- Module: `github.com/arloliu/go-secs` v1.12.5
- `secs2.UseHexLiteral()` called in `main()` before any SECS operations
- SECS-II message types used throughout: HSMS control messages, data messages

## NOTES
- `manager.go` is the largest file in the project (1220 lines) — high complexity, careful modifications
- Engine connection failures surfaced via WebSocket status updates, not HTTP errors
- T3/T5/T6/T7/T8 timeouts are SECS/GEM standard timers defined per engine
- Device ID 0 is the "host" device in SECS/GEM — server-side (passive mode) uses this
- HSMS defaults: active mode connects as equipment host, passive mode listens as equipment
