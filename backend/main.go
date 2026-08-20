package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/arloliu/go-secs/secs2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/mutecomm/go-sqlcipher/v4"
	"github.com/xuri/excelize/v2"

	"hh_eap_simualator/broadcast"
	"hh_eap_simualator/config"
	"hh_eap_simualator/handlers"
	"hh_eap_simualator/middleware"
	"hh_eap_simualator/secs"
	"hh_eap_simualator/service"
	"hh_eap_simualator/utils"
)

var appVersion = "dev"

func init() {
	for _, path := range []string{"VERSION", "../VERSION"} {
		if data, err := os.ReadFile(path); err == nil {
			appVersion = strings.TrimSpace(string(data))
			break
		}
	}
}

func main() {
	secs2.UseHexLiteral()
	alignWorkingDirectoryWithExecutable()
	config.LoadEnvFiles()

	logDir := computeLogDir()
	if logDir != "" {
		secs.LogBaseDir = logDir
		if err := os.MkdirAll(logDir, 0o755); err != nil {
			log.Printf("Warning: failed to create log directory %s: %v", logDir, err)
		}

		defaultLogDir := filepath.Join(logDir, "default")
		if err := os.MkdirAll(defaultLogDir, 0o755); err != nil {
			log.Printf("Warning: failed to create default log directory %s: %v", defaultLogDir, err)
		} else {
			appLogPath := filepath.Join(defaultLogDir, "app.log")
			appLogFile, err := os.OpenFile(appLogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				log.Printf("Warning: failed to open app log file %s: %v", appLogPath, err)
			} else {
				log.SetOutput(appLogFile)
				gin.DefaultWriter = appLogFile
				gin.DefaultErrorWriter = appLogFile
			}
		}
	}

	cfg := config.Load()
	if !isMigrateUpCommand(os.Args) {
		if err := utils.ConfigureJWTSecret(cfg.Auth.JWTSecret); err != nil {
			log.Fatalf("Invalid authentication configuration: %v", err)
		}
	}

	dbExists, err := databaseFileExists(cfg.Database.DSN)
	if err != nil {
		log.Fatalf("Failed to check database file: %v", err)
	}
	if !dbExists {
		if err := ensureDatabaseDir(cfg.Database.DSN); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}
	}

	db, err := config.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if isMigrateUpCommand(os.Args) {
		if err := migrateUp(db); err != nil {
			log.Fatalf("Failed to apply migrations: %v", err)
		}
		log.Printf("Migrations applied successfully")
		return
	}

	if !dbExists {
		if err := initializeNewDatabase(db, cfg.Auth, cfg.SeedProfile); err != nil {
			_ = db.Close()
			if cleanupErr := removeDatabaseFiles(cfg.Database.DSN); cleanupErr != nil {
				log.Printf("Warning: failed to remove incomplete database files: %v", cleanupErr)
			}
			log.Fatalf("Failed to initialize database: %v", err)
		}
	}
	if err := configureBootstrapAdmin(db, cfg.Auth); err != nil {
		log.Fatalf("Failed to configure initial administrator: %v", err)
	}
	if err := upgradeLegacyPasswords(db, cfg.Auth); err != nil {
		log.Fatalf("Failed to secure stored passwords: %v", err)
	}
	if err := seedFlowFunctions(db); err != nil {
		log.Fatalf("Failed to seed flow functions: %v", err)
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
		ExposeHeaders:    []string{"Content-Length", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * 60 * 60,
	}))

	userService := service.NewUserService(db, cfg.Auth)
	userHandler := handlers.NewUserHandler(userService)

	engineService := service.NewEngineService(db)
	engineHandler := handlers.NewEngineHandler(engineService)
	logHandler := handlers.NewLogHandler(engineService)

	smlService := service.NewSMLService(db)
	smlHandler := handlers.NewSMLHandler(smlService)

	roleService := service.NewRoleService(db)
	roleHandler := handlers.NewRoleHandler(roleService)

	autoReplyService := service.NewAutoReplyService(db)
	autoReplyHandler := handlers.NewAutoReplyHandler(autoReplyService)

	flowService := service.NewFlowService(db)
	flowHandler := handlers.NewFlowHandler(flowService)

	flowTemplateService := service.NewFlowTemplateService(db)
	flowTemplateHandler := handlers.NewFlowTemplateHandler(flowTemplateService)

	flowFunctionService := service.NewFlowFunctionService(db)
	flowFunctionHandler := handlers.NewFlowFunctionHandler(flowFunctionService)

	checklistService := service.NewChecklistService(db)
	smlGenerator := service.NewSMLGenerator(db)
	checklistFlowGenerator := service.NewChecklistFlowGenerator(db, flowService, smlGenerator)
	checklistHandler := handlers.NewChecklistHandler(checklistService, smlGenerator, checklistFlowGenerator)

	vendorService := service.NewVendorService(db)
	vendorHandler := handlers.NewVendorHandler(vendorService)

	databaseService := service.NewDatabaseService(db)
	databaseHandler := handlers.NewDatabaseHandler(databaseService)

	secsMgr := secs.GetManager()
	secsMgr.SetAutoReplyService(autoReplyService)
	secsMgr.SetFlowFunctionProvider(flowFunctionService)
	secsMgr.SetDB(db)
	service.SetSecsRunner(secsMgr)

	// Initialize WebSocket handler and start hub
	wsHandler := handlers.NewWebSocketHandler()
	broadcast.StartHub()
	api := r.Group("/api")
	{
		api.GET("/version", func(c *gin.Context) {
			utils.SuccessResponse(c, http.StatusOK, gin.H{"version": appVersion})
		})
		api.GET("/setup/status", userHandler.SetupStatus)
		api.POST("/setup/admin-password", userHandler.SetupAdminPassword)
		api.POST("/register", userHandler.Register)
		api.POST("/login", userHandler.Login)

		// Apply auth middleware to all routes except login
		apiAuthorized := api.Group("")
		apiAuthorized.Use(middleware.AuthMiddleware())
		{
			apiAuthorized.GET("/roles", roleHandler.GetAll)
			apiAuthorized.GET("/roles/:roleId/users", roleHandler.GetUsersByRoleID)
			apiAuthorized.GET("/users", roleHandler.GetAllUsers)
			apiAuthorized.POST("/users/change-password", userHandler.ChangePassword)

			adminRoutes := apiAuthorized.Group("")
			adminRoutes.Use(middleware.AdminMiddleware())
			{
				adminRoutes.POST("/users", roleHandler.CreateUser)
				adminRoutes.DELETE("/users/:id", roleHandler.DeleteUser)
				adminRoutes.PUT("/users/:id/status", roleHandler.UpdateUserStatus)
				adminRoutes.PUT("/users/:id/password", roleHandler.ResetPassword)
				adminRoutes.GET("/db/tables", databaseHandler.ListTables)
				adminRoutes.GET("/db/tables/:name", databaseHandler.GetTableDetail)
				adminRoutes.POST("/db/query", databaseHandler.Query)
				adminRoutes.POST("/db/execute", databaseHandler.Execute)
			}

			apiAuthorized.GET("/engine", engineHandler.GetAll)
			apiAuthorized.GET("/engine/:id", engineHandler.GetByID)
			apiAuthorized.POST("/engine", engineHandler.Create)
			apiAuthorized.PUT("/engine/:id", engineHandler.Update)
			apiAuthorized.DELETE("/engine/:id", engineHandler.Delete)
			apiAuthorized.POST("/engine/:id/start", engineHandler.Start)
			apiAuthorized.POST("/engine/:id/stop", engineHandler.Stop)
			apiAuthorized.POST("/engine/:id/send", engineHandler.SendSML)
			apiAuthorized.GET("/engine/:id/vars", engineHandler.GetVars)
			apiAuthorized.GET("/engine/:id/logs/dates", logHandler.GetLogDates)
			apiAuthorized.GET("/engine/:id/logs/info", logHandler.GetLogInfo)
			apiAuthorized.GET("/engine/:id/logs/download", logHandler.DownloadLogs)

			apiAuthorized.GET("/sml/tree", smlHandler.GetTree)
			apiAuthorized.POST("/sml", smlHandler.Create)
			apiAuthorized.GET("/sml/:id", smlHandler.GetByID)
			apiAuthorized.PUT("/sml/:id", smlHandler.Update)
			apiAuthorized.DELETE("/sml/:id", smlHandler.Delete)
			apiAuthorized.GET("/sml/:id/children", smlHandler.CountChildren)
			apiAuthorized.GET("/sml/download/:id", smlHandler.DownloadFolder)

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

			apiAuthorized.GET("/flow-template", flowTemplateHandler.GetAll)
			apiAuthorized.GET("/flow-template/:id", flowTemplateHandler.GetByID)
			apiAuthorized.POST("/flow-template", flowTemplateHandler.Create)
			apiAuthorized.PUT("/flow-template/:id", flowTemplateHandler.Update)
			apiAuthorized.DELETE("/flow-template/:id", flowTemplateHandler.Delete)

			apiAuthorized.GET("/flow-function", flowFunctionHandler.List)
			apiAuthorized.GET("/flow-function/:id", flowFunctionHandler.GetByID)
			apiAuthorized.POST("/flow-function", flowFunctionHandler.Create)
			apiAuthorized.PUT("/flow-function/:id", flowFunctionHandler.Update)
			apiAuthorized.DELETE("/flow-function/:id", flowFunctionHandler.Delete)
			apiAuthorized.POST("/flow-function/test", flowFunctionHandler.Test)

			apiAuthorized.GET("/checklist", checklistHandler.GetAll)
			apiAuthorized.GET("/checklist-options", checklistHandler.GetAllNames)
			apiAuthorized.GET("/checklist/:id", checklistHandler.GetByID)
			apiAuthorized.POST("/checklist", checklistHandler.Create)
			apiAuthorized.PUT("/checklist/:id", checklistHandler.Update)
			apiAuthorized.DELETE("/checklist/:id", checklistHandler.Delete)
			apiAuthorized.POST("/checklist/:id/import", checklistHandler.Import)
			apiAuthorized.GET("/checklist/:id/export", checklistHandler.Export)
			apiAuthorized.GET("/checklist/:id/engines", checklistHandler.GetEngines)
			apiAuthorized.PUT("/checklist/:id/engines", checklistHandler.SetEngines)
			apiAuthorized.GET("/checklist/:id/vids", checklistHandler.GetVIDs)
			apiAuthorized.POST("/checklist/:id/vids", checklistHandler.CreateVID)
			apiAuthorized.POST("/checklist/:id/vids/batch", checklistHandler.BatchCreateVIDs)
			apiAuthorized.PUT("/checklist/:id/vids/:vidId", checklistHandler.UpdateVID)
			apiAuthorized.DELETE("/checklist/:id/vids/:vidId", checklistHandler.DeleteVID)
			apiAuthorized.GET("/checklist/:id/rptids", checklistHandler.GetRPTIDs)
			apiAuthorized.POST("/checklist/:id/rptids", checklistHandler.CreateRPTID)
			apiAuthorized.PUT("/checklist/:id/rptids/:rptidId", checklistHandler.UpdateRPTID)
			apiAuthorized.DELETE("/checklist/:id/rptids/:rptidId", checklistHandler.DeleteRPTID)
			apiAuthorized.GET("/checklist/:id/ceids", checklistHandler.GetCEIDs)
			apiAuthorized.POST("/checklist/:id/ceids", checklistHandler.CreateCEID)
			apiAuthorized.PUT("/checklist/:id/ceids/:ceidId", checklistHandler.UpdateCEID)
			apiAuthorized.DELETE("/checklist/:id/ceids/:ceidId", checklistHandler.DeleteCEID)
			apiAuthorized.GET("/checklist/:id/value-maps", checklistHandler.GetValueMaps)
			apiAuthorized.POST("/checklist/:id/value-maps", checklistHandler.CreateValueMap)
			apiAuthorized.PUT("/checklist/:id/value-maps/:vmId", checklistHandler.UpdateValueMap)
			apiAuthorized.DELETE("/checklist/:id/value-maps/:vmId", checklistHandler.DeleteValueMap)
			apiAuthorized.POST("/checklist/:id/generate-sml", checklistHandler.GenerateSML)
			apiAuthorized.POST("/checklist/:id/generate-flow", checklistHandler.GenerateFlow)

			apiAuthorized.GET("/vendors", vendorHandler.GetAll)
			apiAuthorized.GET("/vendor-options", vendorHandler.GetAllSimple)
			apiAuthorized.GET("/vendors/:id", vendorHandler.GetByID)
			apiAuthorized.POST("/vendors", vendorHandler.Create)
			apiAuthorized.POST("/vendors/merge-preview", vendorHandler.PreviewMerge)
			apiAuthorized.POST("/vendors/merge", vendorHandler.Merge)
			apiAuthorized.PUT("/vendors/:id", vendorHandler.Update)
			apiAuthorized.DELETE("/vendors/:id", vendorHandler.Delete)
			apiAuthorized.GET("/vendors/:id/models", vendorHandler.GetModels)
			apiAuthorized.GET("/equipment-models", vendorHandler.GetAllModels)
			apiAuthorized.GET("/model-options", vendorHandler.GetAllModelsSimple)
			apiAuthorized.GET("/equipment-models/:id", vendorHandler.GetModelByID)
			apiAuthorized.POST("/equipment-models", vendorHandler.CreateModel)
			apiAuthorized.PUT("/equipment-models/:id", vendorHandler.UpdateModel)
			apiAuthorized.DELETE("/equipment-models/:id", vendorHandler.DeleteModel)
			apiAuthorized.GET("/equipment-model-categories", vendorHandler.GetCategories)
		}

		// WebSocket routes (no auth required for WebSocket)
		api.GET("/ws/engine/:id", wsHandler.HandleEngineWS)
	}

	r.Use(middleware.Logger())
	r.Use(middleware.ErrorHandler())

	frontendDistDir := os.Getenv("FRONTEND_DIST_DIR")
	if frontendDistDir == "" {
		frontendDistDir = "./frontend/dist"
	}
	frontendIndexPath := filepath.Join(frontendDistDir, "index.html")
	checklistTemplatePath := filepath.Join(frontendDistDir, "checklist_template.xlsm")
	r.Static("/assets", filepath.Join(frontendDistDir, "assets"))
	r.Static("/help", filepath.Join(frontendDistDir, "help"))
	for _, fileName := range []string{"favicon.ico", "favicon-32x32.png", "apple-touch-icon.png", "icon.svg"} {
		filePath := filepath.Join(frontendDistDir, fileName)
		if _, err := os.Stat(filePath); err == nil {
			r.StaticFile("/"+fileName, filePath)
		}
	}
	serveChecklistTemplate := func(c *gin.Context) {
		if _, err := os.Stat(checklistTemplatePath); err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.File(checklistTemplatePath)
	}
	r.GET("/checklist_template.xlsm", serveChecklistTemplate)
	r.HEAD("/checklist_template.xlsm", serveChecklistTemplate)
	r.StaticFile("/", frontendIndexPath)
	r.NoRoute(func(c *gin.Context) {
		// If it's an API route, return 404 JSON
		if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
			c.JSON(http.StatusNotFound, gin.H{"error": "API endpoint not found"})
			return
		}
		// For frontend routes, serve index.html
		c.File(frontendIndexPath)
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

func alignWorkingDirectoryWithExecutable() {
	if os.Getenv("DEV_MODE") != "" {
		return
	}

	exePath, err := os.Executable()
	if err != nil {
		return
	}
	exeDir := filepath.Dir(exePath)
	cleanExeDir := filepath.Clean(exeDir)
	cleanTempDir := filepath.Clean(os.TempDir())
	if strings.Contains(cleanExeDir, "go-build") || strings.HasPrefix(cleanExeDir, cleanTempDir+string(os.PathSeparator)) {
		return
	}
	if err := os.Chdir(exeDir); err != nil {
		log.Printf("Warning: failed to change working directory to executable directory %s: %v", exeDir, err)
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

func initializeNewDatabase(db *sql.DB, authCfg config.AuthConfig, seedProfile string) error {
	if err := migrateUp(db); err != nil {
		return err
	}

	if err := seedBaseData(db, authCfg); err != nil {
		return err
	}
	if err := seedDemoData(db, seedProfile); err != nil {
		return err
	}
	return nil
}

func findMigrationsDir() (string, error) {
	candidates := []string{
		"./migrations",
		"../backend/migrations",
		"./backend/migrations",
	}
	for _, p := range candidates {
		info, err := os.Stat(p)
		if err == nil && info.IsDir() {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

func isMigrateUpCommand(args []string) bool {
	return len(args) >= 3 && args[1] == "migrate" && args[2] == "up"
}

func migrateUp(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT NOT NULL PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return err
	}

	dir, err := findMigrationsDir()
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	migrationPattern := regexp.MustCompile(`^\d{4}_.*\.sql$`)
	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if migrationPattern.MatchString(name) {
			files = append(files, name)
		}
	}

	sort.Strings(files)

	for _, file := range files {
		applied, err := migrationApplied(db, file)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		sqlPath := filepath.Join(dir, file)
		content, err := os.ReadFile(sqlPath)
		if err != nil {
			return err
		}

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(string(content)); err != nil {
			if strings.Contains(err.Error(), "duplicate column name") {
				log.Printf("Migration %s skipped: column already exists", file)
			} else {
				tx.Rollback()
				return fmt.Errorf("apply migration %s: %w", file, err)
			}
		}
		if _, err := tx.Exec("INSERT INTO schema_migrations (version, applied_at) VALUES (?, CURRENT_TIMESTAMP)", file); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %s: %w", file, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}

		log.Printf("Applied migration: %s", file)
	}

	return nil
}

func migrationApplied(db *sql.DB, version string) (bool, error) {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func seedBaseData(db *sql.DB, authCfg config.AuthConfig) error {
	for _, role := range [][]interface{}{
		{1, "admin", "Administrator role with full access"},
		{2, "user", "User role"},
	} {
		if _, err := db.Exec("INSERT OR IGNORE INTO roles (id, name, description) VALUES (?, ?, ?)", role[0], role[1], role[2]); err != nil {
			return err
		}
	}
	for _, user := range [][]interface{}{
		{1, "bootstrap_admin", "", 1, "disabled"},
		{2, "PXJ158", "", 2, "disabled"},
	} {
		if _, err := db.Exec("INSERT OR IGNORE INTO users (id, username, password, role_id, status) VALUES (?, ?, ?, ?, ?)", user[0], user[1], user[2], user[3], user[4]); err != nil {
			return err
		}
	}
	return configureBootstrapAdmin(db, authCfg)
}

func configureBootstrapAdmin(db *sql.DB, authCfg config.AuthConfig) error {
	var pending int
	if err := db.QueryRow("SELECT COUNT(*) FROM users WHERE id = 1 AND username = 'bootstrap_admin'").Scan(&pending); err != nil {
		return err
	}
	if pending == 0 {
		return nil
	}
	if strings.TrimSpace(authCfg.InitialAdminPassword) == "" {
		log.Printf("Initial administrator is pending setup. Open the web UI to set the admin password.")
		return nil
	}
	if err := validateInitialAdminPassword(authCfg.InitialAdminPassword); err != nil {
		return err
	}
	adminHash, err := utils.HashPassword(authCfg.InitialAdminPassword)
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		"UPDATE users SET username = ?, password = ?, status = 'enabled' WHERE id = 1",
		authCfg.InitialAdminUsername, adminHash,
	); err != nil {
		return err
	}
	// Historical demo data owns records through this user ID. Keep the
	// reference intact, but do not ship a usable second built-in account.
	if _, err := tx.Exec("UPDATE users SET password = ?, status = 'disabled' WHERE id = 2", adminHash); err != nil {
		return err
	}
	return tx.Commit()
}

func validateInitialAdminPassword(password string) error {
	if len(strings.TrimSpace(password)) <= 6 {
		return errors.New("initial admin password must be longer than 6 characters after trimming")
	}
	return nil
}

func upgradeLegacyPasswords(db *sql.DB, authCfg config.AuthConfig) error {
	type storedPassword struct {
		id       int
		username string
		password string
	}

	rows, err := db.Query("SELECT id, username, password FROM users")
	if err != nil {
		return err
	}
	var users []storedPassword
	for rows.Next() {
		var user storedPassword
		if err := rows.Scan(&user.id, &user.username, &user.password); err != nil {
			rows.Close()
			return err
		}
		users = append(users, user)
	}
	if err := rows.Close(); err != nil {
		return err
	}

	upgraded := 0
	for _, user := range users {
		if user.id == 1 && user.username == "bootstrap_admin" && user.password == "" {
			continue
		}
		if utils.IsHashedPassword(user.password) {
			continue
		}

		password := user.password
		status := ""
		if user.id == 1 && user.username == "admin" {
			if strings.TrimSpace(authCfg.InitialAdminPassword) != "" {
				if err := validateInitialAdminPassword(authCfg.InitialAdminPassword); err != nil {
					return fmt.Errorf("existing default admin credential must be replaced: %w", err)
				}
				password = authCfg.InitialAdminPassword
			}
		}
		if user.username == "PXJ158" {
			status = "disabled"
		}

		hash, err := utils.HashPassword(password)
		if err != nil {
			return err
		}
		if status == "" {
			_, err = db.Exec("UPDATE users SET password = ? WHERE id = ?", hash, user.id)
		} else {
			_, err = db.Exec("UPDATE users SET password = ?, status = ? WHERE id = ?", hash, status, user.id)
		}
		if err != nil {
			return err
		}
		upgraded++
	}
	if upgraded > 0 {
		log.Printf("Secured %d legacy plaintext user password(s)", upgraded)
	}
	return nil
}

func seedDemoData(db *sql.DB, seedProfile string) error {
	// Seed test engines: one passive (listener) + one active (connector) for local testing
	var testEngineCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM engine WHERE engine_name = 'Test-Active'").Scan(&testEngineCount); err != nil {
		return err
	}
	if testEngineCount == 0 {
		if _, err := db.Exec("INSERT INTO engine (mode, engine_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time) VALUES ('passive', 'Test-Passive', '0.0.0.0', 5000, 45, 10, 60, 20, 10, 0, 'Test passive engine (listener)', 1, CURRENT_TIMESTAMP)"); err != nil {
			return err
		}
		if _, err := db.Exec("INSERT INTO engine (mode, engine_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time) VALUES ('active', 'Test-Active', '127.0.0.1', 5000, 45, 10, 60, 20, 10, 0, 'Test active engine (connector) - connects to Test-Passive', 1, CURRENT_TIMESTAMP)"); err != nil {
			return err
		}
	}

	// Seed SML demo files from backend/sml/
	var smlDemoCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM sml_nodes WHERE name = 'SML demo' AND parent_id IS NULL").Scan(&smlDemoCount); err != nil {
		return err
	}
	if smlDemoCount == 0 {
		log.Printf("Seeding SML demo files from backend/sml/")
		seedSMLDemoFiles(db)
		var totalSML int
		if err := db.QueryRow("SELECT COUNT(*) FROM sml_nodes").Scan(&totalSML); err != nil {
			return err
		}
		log.Printf("SML seed complete: %d total nodes in sml_nodes", totalSML)
	}

	if err := seedCommunityVendorData(db); err != nil {
		return err
	}

	if seedProfile == "commercial" {
		if err := seedVendorsAndModelsFromExcel(db); err != nil {
			log.Printf("Vendor/model seed skipped: %v", err)
		}
	} else {
		log.Printf("Vendor/model seed profile %q: commercial vendor import disabled", seedProfile)
	}
	return nil
}

func seedCommunityVendorData(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`
INSERT OR IGNORE INTO vendors
	(id, name, english_name, full_name, country, website, description, user_id, create_time, update_time)
VALUES
	(2, 'TestVendor', '', '', 'Test', '', 'Community demo vendor', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
`); err != nil {
		return err
	}
	if _, err := tx.Exec(`
INSERT OR IGNORE INTO equipment_models
	(id, vendor_id, name, category, description, user_id, create_time, update_time)
VALUES
	(2, 2, 'TEST-A', 'Test', 'Community demo model', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
	(3, 2, 'TestModel', 'Test', 'Community demo model', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
`); err != nil {
		return err
	}

	return tx.Commit()
}

func seedFlowFunctions(db *sql.DB) error {
	_, err := db.Exec(`
INSERT INTO flow_function (
	name,
	description,
	params,
	script,
	script_js,
	scope,
	flow_id,
	user_id,
	create_time,
	update_time
)
SELECT
	'CreateUniqueID',
	'Create a unique ID by concatenating a prefix with current timestamp formatted as YYYYMMDDHHmmss.',
	'["prefix"]',
	'function main(params) {
  const prefix: string = params.prefix || "";
  const timestamp: string = GoUtils.formatDate(Date.now(), "YYYYMMDDHHmmss");
  return prefix + timestamp;
}',
	'function main(params) {
  const prefix = params.prefix || "";
  const timestamp = GoUtils.formatDate(Date.now(), "YYYYMMDDHHmmss");
  return prefix + timestamp;
}',
	'global',
	NULL,
	1,
	CURRENT_TIMESTAMP,
	CURRENT_TIMESTAMP
WHERE NOT EXISTS (
	SELECT 1 FROM flow_function WHERE name = 'CreateUniqueID' AND scope = 'global'
)`)
	return err
}

func databaseFileExists(dsn string) (bool, error) {
	if dsn == ":memory:" {
		return false, nil
	}
	info, err := os.Stat(dsn)
	if err == nil {
		return !info.IsDir(), nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func ensureDatabaseDir(dsn string) error {
	if dsn == ":memory:" {
		return nil
	}
	dir := filepath.Dir(dsn)
	if dir == "." || dir == "" {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}

func removeDatabaseFiles(dsn string) error {
	if dsn == ":memory:" {
		return nil
	}
	var errs []error
	for _, path := range []string{dsn, dsn + "-wal", dsn + "-shm"} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func seedVendorsAndModelsFromExcel(db *sql.DB) error {
	filePath, err := findEqpListPath()
	if err != nil {
		return err
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}

	header := rows[0]
	vendorIdx := findColumnIndex(header, "供应商名称", "供应商", "厂商", "Vendor")
	modelIdx := findColumnIndex(header, "设备型号", "型号", "Model")
	categoryIdx := findColumnIndex(header, "功能字段", "设备模组", "设备名称标准", "功能", "分类")

	if vendorIdx < 0 || modelIdx < 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	insertedVendors := 0
	insertedModels := 0

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		vendorName := strings.TrimSpace(getCell(row, vendorIdx))
		modelName := strings.TrimSpace(getCell(row, modelIdx))
		if vendorName == "" || modelName == "" {
			continue
		}

		var vendorID int64
		err = tx.QueryRow("SELECT id FROM vendors WHERE name = ?", vendorName).Scan(&vendorID)
		if err == sql.ErrNoRows {
			result, execErr := tx.Exec(
				"INSERT INTO vendors (name, english_name, full_name, country, website, description, user_id, create_time, update_time) VALUES (?, '', '', '', '', '', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)",
				vendorName,
			)
			if execErr != nil {
				return execErr
			}
			vendorID, err = result.LastInsertId()
			if err != nil {
				return err
			}
			insertedVendors++
		} else if err != nil {
			return err
		}

		category := inferCategory(getCell(row, categoryIdx), row)
		result, execErr := tx.Exec(
			`INSERT OR IGNORE INTO equipment_models
			(vendor_id, name, category, description, user_id, create_time, update_time)
			VALUES (?, ?, ?, '', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`,
			vendorID, modelName, category,
		)
		if execErr != nil {
			return execErr
		}
		affected, _ := result.RowsAffected()
		if affected > 0 {
			insertedModels++
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("Vendor/model seed complete from %s: +%d vendors, +%d models", filePath, insertedVendors, insertedModels)
	return nil
}

func findEqpListPath() (string, error) {
	candidates := []string{
		"../resource/eqplist.xlsx",
		"./resource/eqplist.xlsx",
		"../../resource/eqplist.xlsx",
	}

	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

func findColumnIndex(header []string, names ...string) int {
	for idx, h := range header {
		normalized := strings.TrimSpace(h)
		if normalized == "" {
			continue
		}
		for _, n := range names {
			if strings.EqualFold(normalized, n) || strings.Contains(normalized, n) {
				return idx
			}
		}
	}
	return -1
}

func getCell(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func inferCategory(primary string, row []string) string {
	candidates := []string{
		strings.TrimSpace(primary),
		strings.TrimSpace(strings.Join(row, " ")),
	}
	for _, source := range candidates {
		if source == "" {
			continue
		}
		category := mapCategoryByKeyword(source)
		if category != "其他" {
			return category
		}
	}
	return "其他"
}

func mapCategoryByKeyword(text string) string {
	lower := strings.ToLower(text)

	switch {
	case strings.Contains(lower, "量测"), strings.Contains(lower, "测量"), strings.Contains(lower, "inspect"), strings.Contains(lower, "metrology"):
		return "量测"
	case strings.Contains(lower, "检测"), strings.Contains(lower, "测试"), strings.Contains(lower, "test"):
		return "检测"
	case strings.Contains(lower, "光刻"), strings.Contains(lower, "litho"), strings.Contains(lower, "stepper"):
		return "光刻"
	case strings.Contains(lower, "刻蚀"), strings.Contains(lower, "etch"):
		return "刻蚀"
	case strings.Contains(lower, "薄膜"), strings.Contains(lower, "沉积"), strings.Contains(lower, "pvd"), strings.Contains(lower, "cvd"), strings.Contains(lower, "ald"), strings.Contains(lower, "sputter"):
		return "薄膜"
	case strings.Contains(lower, "离子注入"), strings.Contains(lower, "implant"):
		return "离子注入"
	case strings.Contains(lower, "cmp"), strings.Contains(lower, "抛光"):
		return "CMP"
	case strings.Contains(lower, "清洗"), strings.Contains(lower, "clean"):
		return "清洗"
	default:
		return "其他"
	}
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

func computeLogDir() string {
	if dir := os.Getenv("LOG_DIR"); dir != "" {
		return dir
	}

	exePath, err := os.Executable()
	if err != nil {
		return "logs"
	}

	exeDir := filepath.Dir(exePath)
	if strings.Contains(exeDir, "go-build") {
		return "logs"
	}

	return filepath.Join(exeDir, "logs")
}
