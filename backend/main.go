package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"

	"eap-simulator/broadcast"
	"eap-simulator/config"
	"eap-simulator/handlers"
	"eap-simulator/middleware"
	"eap-simulator/secs"
	"eap-simulator/service"

	"github.com/arloliu/go-secs/secs2"
)

func main() {
	secs2.UseHexLiteral()

	cfg := config.Load()

	db, err := config.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	isDev := os.Getenv("DEV_MODE") != ""
	if isDev {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORS.AllowOrigins,
		AllowMethods:     cfg.CORS.AllowMethods,
		AllowHeaders:     cfg.CORS.AllowHeaders,
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * 60 * 60,
	}))

	userService := service.NewUserService(db)
	userHandler := handlers.NewUserHandler(userService)

	engineService := service.NewEngineService(db)
	engineHandler := handlers.NewEngineHandler(engineService)

	smlService := service.NewSMLService(db)
	smlHandler := handlers.NewSMLHandler(smlService)

	roleService := service.NewRoleService(db)
	roleHandler := handlers.NewRoleHandler(roleService)

	autoReplyService := service.NewAutoReplyService(db)
	autoReplyHandler := handlers.NewAutoReplyHandler(autoReplyService)

	flowService := service.NewFlowService(db)
	flowHandler := handlers.NewFlowHandler(flowService)

	flowFunctionService := service.NewFlowFunctionService(db)
	flowFunctionHandler := handlers.NewFlowFunctionHandler(flowFunctionService)

	secsMgr := secs.GetManager()
	secsMgr.SetAutoReplyService(autoReplyService)
	secsMgr.SetFlowFunctionProvider(flowFunctionService)
	service.SetSecsRunner(secsMgr)

	// Initialize WebSocket handler and start hub
	wsHandler := handlers.NewWebSocketHandler()
	broadcast.StartHub()
	api := r.Group("/api")
	{
		api.POST("/login", userHandler.Login)

		// Apply auth middleware to all routes except login
		apiAuthorized := api.Group("")
		apiAuthorized.Use(middleware.AuthMiddleware())
		{
			apiAuthorized.GET("/roles", roleHandler.GetAll)
			apiAuthorized.GET("/roles/:roleId/users", roleHandler.GetUsersByRoleID)
			apiAuthorized.GET("/users", roleHandler.GetAllUsers)

			apiAuthorized.GET("/engine", engineHandler.GetAll)
			apiAuthorized.GET("/engine/:id", engineHandler.GetByID)
			apiAuthorized.POST("/engine", engineHandler.Create)
			apiAuthorized.PUT("/engine/:id", engineHandler.Update)
			apiAuthorized.DELETE("/engine/:id", engineHandler.Delete)
			apiAuthorized.POST("/engine/:id/start", engineHandler.Start)
			apiAuthorized.POST("/engine/:id/stop", engineHandler.Stop)
			apiAuthorized.POST("/engine/:id/send", engineHandler.SendSML)

			apiAuthorized.GET("/sml/tree", smlHandler.GetTree)
			apiAuthorized.POST("/sml", smlHandler.Create)
			apiAuthorized.GET("/sml/:id", smlHandler.GetByID)
			apiAuthorized.PUT("/sml/:id", smlHandler.Update)
			apiAuthorized.DELETE("/sml/:id", smlHandler.Delete)
			apiAuthorized.GET("/sml/:id/children", smlHandler.CountChildren)

			apiAuthorized.GET("/auto-reply", autoReplyHandler.GetAll)
			apiAuthorized.GET("/auto-reply/:id", autoReplyHandler.GetByID)
			apiAuthorized.POST("/auto-reply", autoReplyHandler.Create)
			apiAuthorized.PUT("/auto-reply/:id", autoReplyHandler.Update)
			apiAuthorized.DELETE("/auto-reply/:id", autoReplyHandler.Delete)
			apiAuthorized.GET("/auto-reply/sml-content/:smlId", autoReplyHandler.GetSmlContent)

			apiAuthorized.GET("/flow", flowHandler.GetAll)
			apiAuthorized.GET("/flow/:id", flowHandler.GetByID)
			apiAuthorized.POST("/flow", flowHandler.Create)
			apiAuthorized.PUT("/flow/:id", flowHandler.Update)
			apiAuthorized.DELETE("/flow/:id", flowHandler.Delete)
			apiAuthorized.POST("/flow/:id/run", flowHandler.Run)
			apiAuthorized.POST("/flow/:id/stop", flowHandler.Stop)
			apiAuthorized.GET("/flow/:id/status", flowHandler.GetStatus)
			apiAuthorized.POST("/flow/:id/publish", flowHandler.Publish)
			apiAuthorized.POST("/flow/:id/unpublish", flowHandler.Unpublish)

			apiAuthorized.GET("/flow-function", flowFunctionHandler.List)
			apiAuthorized.GET("/flow-function/:id", flowFunctionHandler.GetByID)
			apiAuthorized.POST("/flow-function", flowFunctionHandler.Create)
			apiAuthorized.PUT("/flow-function/:id", flowFunctionHandler.Update)
			apiAuthorized.DELETE("/flow-function/:id", flowFunctionHandler.Delete)
		}

		// WebSocket routes (no auth required for WebSocket)
		api.GET("/ws/engine/:id", wsHandler.HandleEngineWS)
	}

	r.Use(middleware.Logger())
	r.Use(middleware.ErrorHandler())

	r.Static("/assets", "/home/anders/playground/eap_simulator/out/frontend/dist/assets")
	r.StaticFile("/", "/home/anders/playground/eap_simulator/out/frontend/dist/index.html")
	r.NoRoute(func(c *gin.Context) {
		// If it's an API route, return 404 JSON
		if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
			c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
			return
		}
		// For frontend routes, serve index.html
		c.File("./frontend/dist/index.html")
	})

	addr := cfg.Server.Port
	log.Printf("Server starting on %s", addr)

	browserURL := "http://localhost" + addr
	if isDev {
		browserURL = "http://localhost:3000"
	}
	openBrowser(browserURL)

	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func openBrowser(url string) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start"}
	case "darwin":
		cmd = "open"
	default:
		cmd = "xdg-open"
	}
	args = append(args, url)

	exec.Command(cmd, args...).Start()
}

func runMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS roles (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"name" TEXT UNIQUE NOT NULL,
			"description" TEXT,
			"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS users (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"username" TEXT UNIQUE NOT NULL,
			"password" TEXT NOT NULL,
			"role_id" INTEGER NOT NULL DEFAULT 1,
			FOREIGN KEY (role_id) REFERENCES roles (id)
		);`,
		`CREATE TABLE IF NOT EXISTS engine (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"mode" TEXT NOT NULL CHECK(mode IN ('active', 'passive')),
			"engine_name" TEXT NOT NULL,
			"ip" TEXT,
			"port" INTEGER NOT NULL CHECK(port > 0 AND port <= 65535),
			"t3" INTEGER NOT NULL DEFAULT 45 CHECK(t3 >= 0 AND t3 <= 9999),
			"t5" INTEGER NOT NULL DEFAULT 10 CHECK(t5 >= 0 AND t5 <= 9999),
			"t6" INTEGER NOT NULL DEFAULT 60 CHECK(t6 >= 0 AND t6 <= 9999),
			"t7" INTEGER NOT NULL DEFAULT 20 CHECK(t7 >= 0 AND t7 <= 9999),
			"t8" INTEGER NOT NULL DEFAULT 10 CHECK(t8 >= 0 AND t8 <= 9999),
			"device_id" INTEGER NOT NULL DEFAULT 0 CHECK(device_id >= 0 AND device_id <= 9999),
			"description" TEXT,
			"user_id" INTEGER NOT NULL DEFAULT 1,
			"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users (id)
		);`,
		`CREATE TABLE IF NOT EXISTS sml_nodes (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"type" TEXT NOT NULL CHECK(type IN ('folder', 'sml')),
			"name" TEXT NOT NULL CHECK(length(name) <= 100),
			"parent_id" INTEGER,
			"content" TEXT,
			"user_id" INTEGER NOT NULL DEFAULT 1,
			"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			"update_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (parent_id) REFERENCES sml_nodes (id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users (id)
		);`,
		`CREATE TABLE IF NOT EXISTS auto_reply (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"sx_fy" TEXT NOT NULL,
			"match" TEXT DEFAULT '',
			"engine_id" INTEGER,
			"variables" TEXT DEFAULT '',
			"sml_id" INTEGER,
			"reply" TEXT DEFAULT '',
			"user_id" INTEGER NOT NULL DEFAULT 1,
			"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			"update_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (engine_id) REFERENCES engine (id) ON DELETE SET NULL,
			FOREIGN KEY (sml_id) REFERENCES sml_nodes (id) ON DELETE SET NULL,
			FOREIGN KEY (user_id) REFERENCES users (id)
		);`,
		`CREATE TABLE IF NOT EXISTS flow (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"name" TEXT NOT NULL,
			"description" TEXT DEFAULT '',
			"step_interval" INTEGER DEFAULT 500,
			"published" INTEGER NOT NULL DEFAULT 0,
			"user_id" INTEGER NOT NULL DEFAULT 1,
			"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			"update_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users (id)
		);`,
		`CREATE TABLE IF NOT EXISTS flow_step (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"flow_id" INTEGER NOT NULL,
			"step_order" INTEGER NOT NULL,
			"type" TEXT NOT NULL CHECK(type IN ('send', 'receive', 'delay', 'function')),
			"name" TEXT DEFAULT '',
			"config" TEXT DEFAULT '{}',
			FOREIGN KEY (flow_id) REFERENCES flow (id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS flow_function (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"name" TEXT NOT NULL,
			"description" TEXT DEFAULT '',
			"params" TEXT DEFAULT '[]',
			"script" TEXT DEFAULT '',
			"scope" TEXT NOT NULL CHECK(scope IN ('global', 'flow')),
			"flow_id" INTEGER,
			"user_id" INTEGER NOT NULL DEFAULT 1,
			"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			"update_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (flow_id) REFERENCES flow (id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users (id)
		);`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return err
		}
	}

	// Add step_interval column if not exists (for existing databases)
	db.Exec(`ALTER TABLE flow ADD COLUMN step_interval INTEGER DEFAULT 500`)
	db.Exec(`ALTER TABLE flow ADD COLUMN published INTEGER NOT NULL DEFAULT 0`)
	db.Exec(`ALTER TABLE flow ADD COLUMN edges TEXT DEFAULT ''`)
	db.Exec(`ALTER TABLE flow ADD COLUMN comm_mode TEXT NOT NULL DEFAULT 'active'`)

	db.Exec(`CREATE TABLE IF NOT EXISTS flow_step_new (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"flow_id" INTEGER NOT NULL,
		"step_order" INTEGER NOT NULL,
		"type" TEXT NOT NULL CHECK(type IN ('send', 'receive', 'delay', 'function')),
		"name" TEXT DEFAULT '',
		"config" TEXT DEFAULT '{}',
		FOREIGN KEY (flow_id) REFERENCES flow (id) ON DELETE CASCADE
	)`)
	db.Exec(`INSERT OR IGNORE INTO flow_step_new SELECT id, flow_id, step_order, type, name, config FROM flow_step`)
	db.Exec(`DROP TABLE IF EXISTS flow_step`)
	db.Exec(`ALTER TABLE flow_step_new RENAME TO flow_step`)

	db.Exec(`ALTER TABLE flow_function ADD COLUMN description TEXT DEFAULT ''`)
	db.Exec(`ALTER TABLE flow_function ADD COLUMN params TEXT DEFAULT '[]'`)

	seedData := [][]interface{}{
		{1, "admin", "Administrator role with full access"},
		{2, "operator", "Operator role for engine management"},
		{3, "viewer", "Viewer role with read-only access"},
		{"admin", "123456", 1},
		{"operator1", "123456", 2},
		{"operator2", "123456", 2},
		{"viewer1", "123456", 3},
	}

	for _, seed := range seedData {
		if len(seed) == 3 {
			switch seed[0].(type) {
			case int:
				db.Exec("INSERT OR IGNORE INTO roles (id, name, description) VALUES (?, ?, ?)", seed[0], seed[1], seed[2])
			case string:
				db.Exec("INSERT OR IGNORE INTO users (username, password, role_id) VALUES (?, ?, ?)", seed[0], seed[1], seed[2])
			}
		}
	}

	// Seed test engines: one passive (listener) + one active (connector) for local testing
	var testEngineCount int
	db.QueryRow("SELECT COUNT(*) FROM engine WHERE engine_name = 'Test-Active'").Scan(&testEngineCount)
	if testEngineCount == 0 {
		db.Exec("INSERT INTO engine (mode, engine_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time) VALUES ('passive', 'Test-Passive', '0.0.0.0', 5000, 45, 10, 60, 20, 10, 0, 'Test passive engine (listener)', 1, CURRENT_TIMESTAMP)")
		db.Exec("INSERT INTO engine (mode, engine_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time) VALUES ('active', 'Test-Active', '127.0.0.1', 5000, 45, 10, 60, 20, 10, 0, 'Test active engine (connector) - connects to Test-Passive', 1, CURRENT_TIMESTAMP)")
	}

	// Seed SML demo files from backend/sml/
	var smlDemoCount int
	db.QueryRow("SELECT COUNT(*) FROM sml_nodes WHERE name = 'SML demo' AND parent_id IS NULL").Scan(&smlDemoCount)
	if smlDemoCount == 0 {
		log.Printf("Seeding SML demo files from backend/sml/")
		seedSMLDemoFiles(db)
		var totalSML int
		db.QueryRow("SELECT COUNT(*) FROM sml_nodes").Scan(&totalSML)
		log.Printf("SML seed complete: %d total nodes in sml_nodes", totalSML)
	}

	return nil
}

func seedSMLDemoFiles(db *sql.DB) {
	smlDir := filepath.Join(".", "sml")
	if _, err := os.Stat(smlDir); os.IsNotExist(err) {
		return
	}

	now := time.Now().Format("2006-01-02 15:04:05")

	var rootID int64
	err := db.QueryRow(
		"INSERT INTO sml_nodes (type, name, parent_id, content, user_id, create_time, update_time) VALUES ('folder', 'SML demo', NULL, '', 1, ?, ?) RETURNING id",
		now, now,
	).Scan(&rootID)
	if err != nil {
		log.Printf("Failed to create SML demo root folder: %v", err)
		return
	}

	entries, err := os.ReadDir(smlDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			folderName := regexp.MustCompile(`^\d+\.`).ReplaceAllString(entry.Name(), "")
			if folderName == "" {
				folderName = entry.Name()
			}
			seedSMLSubFolder(db, rootID, folderName, filepath.Join(smlDir, entry.Name()), now)
		} else if strings.HasSuffix(entry.Name(), ".sml") {
			seedSMLFile(db, rootID, strings.TrimSuffix(entry.Name(), ".sml"), filepath.Join(smlDir, entry.Name()), now)
		}
	}
}

func seedSMLSubFolder(db *sql.DB, parentID int64, folderName, dirPath, now string) {
	var folderID int64
	err := db.QueryRow(
		"INSERT INTO sml_nodes (type, name, parent_id, content, user_id, create_time, update_time) VALUES ('folder', ?, ?, '', 1, ?, ?) RETURNING id",
		folderName, parentID, now, now,
	).Scan(&folderID)
	if err != nil {
		log.Printf("Failed to create SML folder %s: %v", folderName, err)
		return
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		seedSMLFile(db, folderID, name, filepath.Join(dirPath, entry.Name()), now)
	}
}

func seedSMLFile(db *sql.DB, parentID int64, name, filePath, now string) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return
	}

	_, err = db.Exec(
		"INSERT INTO sml_nodes (type, name, parent_id, content, user_id, create_time, update_time) VALUES ('sml', ?, ?, ?, 1, ?, ?)",
		name, parentID, string(content), now, now,
	)
	if err != nil {
		log.Printf("Failed to insert SML file %s: %v", name, err)
	}
}
