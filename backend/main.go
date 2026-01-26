package main

import (
	"database/sql"
	"log"
	"os/exec"
	"runtime"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"

	"eap-simulator/config"
	"eap-simulator/handlers"
	"eap-simulator/middleware"
	"eap-simulator/service"
)

func main() {
	cfg := config.Load()

	db, err := config.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := runMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORS.AllowOrigins,
		AllowMethods:     cfg.CORS.AllowMethods,
		AllowHeaders:     cfg.CORS.AllowHeaders,
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * 60 * 60,
	}))

	r.Use(middleware.AuthMiddleware())

	userService := service.NewUserService(db)
	userHandler := handlers.NewUserHandler(userService)

	engineService := service.NewEngineService(db)
	engineHandler := handlers.NewEngineHandler(engineService)

	smlService := service.NewSMLService(db)
	smlHandler := handlers.NewSMLHandler(smlService)

	roleService := service.NewRoleService(db)
	roleHandler := handlers.NewRoleHandler(roleService)

	api := r.Group("/api")
	{
		api.POST("/login", userHandler.Login)

		api.GET("/roles", roleHandler.GetAll)
		api.GET("/roles/:roleId/users", roleHandler.GetUsersByRoleID)
		api.GET("/users", roleHandler.GetAllUsers)

		api.GET("/engine", engineHandler.GetAll)
		api.GET("/engine/:id", engineHandler.GetByID)
		api.POST("/engine", engineHandler.Create)
		api.PUT("/engine/:id", engineHandler.Update)
		api.DELETE("/engine/:id", engineHandler.Delete)
		api.POST("/engine/:id/start", engineHandler.Start)
		api.POST("/engine/:id/stop", engineHandler.Stop)

		api.GET("/sml/tree", smlHandler.GetTree)
		api.POST("/sml", smlHandler.Create)
		api.GET("/sml/:id", smlHandler.GetByID)
		api.PUT("/sml/:id", smlHandler.Update)
		api.DELETE("/sml/:id", smlHandler.Delete)
		api.GET("/sml/:id/children", smlHandler.CountChildren)
	}

	r.Use(middleware.Logger())
	r.Use(middleware.ErrorHandler())

	r.Static("/assets", "/home/anders/playground/eap_simulator/out/frontend/dist/assets")
	r.StaticFile("/", "/home/anders/playground/eap_simulator/out/frontend/dist/index.html")
	r.NoRoute(func(c *gin.Context) {
		c.File("./frontend/dist/index.html")
	})

	addr := cfg.Server.Port
	log.Printf("Server starting on %s", addr)

	openBrowser("http://localhost" + addr)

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
			"name" TEXT NOT NULL CHECK(length(name) <= 30),
			"parent_id" INTEGER,
			"content" TEXT,
			"user_id" INTEGER NOT NULL DEFAULT 1,
			"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			"update_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (parent_id) REFERENCES sml_nodes (id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users (id)
		);`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return err
		}
	}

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

	return nil
}
