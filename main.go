package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"runtime"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./eap.db")
	if err != nil {
		log.Fatal(err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"username" TEXT UNIQUE NOT NULL,
		"password" TEXT NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	// Insert default admin user
	hashedPassword := "123456" // In production, this should be hashed
	insertSQL := `INSERT OR IGNORE INTO users (username, password) VALUES (?, ?)`
	_, err = db.Exec(insertSQL, "admin", hashedPassword)
	if err != nil {
		log.Fatal(err)
	}
}

func loginHandler(c *gin.Context) {
	var loginReq struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var user User
	query := "SELECT id, username, password FROM users WHERE username = ? AND password = ?"
	err := db.QueryRow(query, loginReq.Username, loginReq.Password).Scan(&user.ID, &user.Username, &user.Password)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
		},
	})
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
	default: // "linux", "freebsd", "openbsd", "netbsd"
		cmd = "xdg-open"
	}
	args = append(args, url)

	exec.Command(cmd, args...).Start()
}

func main() {
	initDB()
	defer db.Close()

	// Enable Gin mode
	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	// Configure CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Serve static files (Vue frontend) - This must be before other routes
	r.Static("/assets", "./frontend/dist/assets")

	// API routes
	api := r.Group("/api")
	{
		api.POST("/login", loginHandler)
	}

	// Serve the main HTML file for root path
	r.GET("/", func(c *gin.Context) {
		c.File("./frontend/dist/index.html")
	})

	// Handle all other routes to serve index.html for SPA
	r.NoRoute(func(c *gin.Context) {
		c.File("./frontend/dist/index.html")
	})

	// Start server
	port := ":8080"

	// Open browser after a short delay
	go func() {
		time.Sleep(2 * time.Second)
		openBrowser("http://localhost:8080")
	}()

	fmt.Printf("EAP Simulator server starting on http://localhost:8080\n")
	if err := r.Run(port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
