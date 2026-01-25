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
	RoleID   int    `json:"roleId"`
	RoleName string `json:"roleName"`
}

type Equipment struct {
	ID          int    `json:"id"`
	Mode        string `json:"mode"`
	EqpName     string `json:"eqpName"`
	IP          string `json:"ip"`
	Port        int    `json:"port"`
	T3          int    `json:"t3"`
	T5          int    `json:"t5"`
	T6          int    `json:"t6"`
	T7          int    `json:"t7"`
	T8          int    `json:"t8"`
	DeviceID    int    `json:"deviceId"`
	Description string `json:"description"`
	UserID      int    `json:"userId"`
	Username    string `json:"username"`
	CreateTime  string `json:"createTime"`
}

type EquipmentRequest struct {
	Mode        string `json:"mode" binding:"required"`
	EqpName     string `json:"eqpName" binding:"required"`
	IP          string `json:"ip"`
	Port        int    `json:"port" binding:"required,min=1,max=65535"`
	T3          int    `json:"t3" binding:"min=0,max=9999"`
	T5          int    `json:"t5" binding:"min=0,max=9999"`
	T6          int    `json:"t6" binding:"min=0,max=9999"`
	T7          int    `json:"t7" binding:"min=0,max=9999"`
	T8          int    `json:"t8" binding:"min=0,max=9999"`
	DeviceID    int    `json:"deviceId" binding:"min=0,max=9999"`
	Description string `json:"description"`
}

type EquipmentQuery struct {
	Page     int    `form:"page"`
	PageSize int    `form:"pageSize"`
	Mode     string `form:"mode"`
	EqpName  string `form:"eqpName"`
	IP       string `form:"ip"`
	DeviceID *int   `form:"deviceId"`
}

type EquipmentListResponse struct {
	Data       []Equipment `json:"data"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"pageSize"`
	TotalPages int         `json:"totalPages"`
}

type Role struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreateTime  string `json:"createTime"`
}

type RoleUser struct {
	ID     int `json:"id"`
	UserID int `json:"userId"`
	RoleID int `json:"roleId"`
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./eap.db")
	if err != nil {
		log.Fatal(err)
	}

	// Create users table
	createUsersTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"username" TEXT UNIQUE NOT NULL,
		"password" TEXT NOT NULL,
		"role_id" INTEGER NOT NULL DEFAULT 1,
		FOREIGN KEY (role_id) REFERENCES roles (id)
	);`

	_, err = db.Exec(createUsersTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	// Create roles table
	createRolesTableSQL := `
	CREATE TABLE IF NOT EXISTS roles (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"name" TEXT UNIQUE NOT NULL,
		"description" TEXT,
		"create_time" TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createRolesTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	createEquipmentTableSQL := `
	CREATE TABLE IF NOT EXISTS equipment (
		"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		"mode" TEXT NOT NULL CHECK(mode IN ('active', 'passive')),
		"eqp_name" TEXT NOT NULL,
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
	);`

	_, err = db.Exec(createEquipmentTableSQL)
	if err != nil {
		log.Fatal(err)
	}

	// Insert default roles
	insertRolesSQL := `INSERT OR IGNORE INTO roles (id, name, description) VALUES (?, ?, ?)`
	_, err = db.Exec(insertRolesSQL, 1, "admin", "Administrator role with full access")
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(insertRolesSQL, 2, "operator", "Operator role for equipment management")
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(insertRolesSQL, 3, "viewer", "Viewer role with read-only access")
	if err != nil {
		log.Fatal(err)
	}

	// Insert default admin user
	hashedPassword := "123456" // In production, this should be hashed
	insertUserSQL := `INSERT OR IGNORE INTO users (username, password, role_id) VALUES (?, ?, ?)`
	_, err = db.Exec(insertUserSQL, "admin", hashedPassword, 1)
	if err != nil {
		log.Fatal(err)
	}

	// Insert sample users for testing roles
	sampleUsers := [][]interface{}{
		{"operator1", "123456", 2},
		{"operator2", "123456", 2},
		{"viewer1", "123456", 3},
	}
	for _, user := range sampleUsers {
		_, err = db.Exec(insertUserSQL, user...)
		if err != nil {
			log.Printf("Error inserting sample user: %v", err)
		}
	}

	insertEquipmentSQL := `
	INSERT OR IGNORE INTO equipment (id, mode, eqp_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time) 
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	sampleData := [][]interface{}{
		{1, "active", "EQP001", "192.168.1.100", 5000, 45, 10, 60, 20, 10, 0, "Main production equipment", 2, "2024-01-15 10:30:00"},
		{2, "passive", "EQP002", "192.168.1.101", 5001, 45, 10, 60, 20, 10, 1, "Secondary production equipment", 2, "2024-01-15 14:20:00"},
		{3, "active", "EQP003", "192.168.1.102", 5002, 45, 10, 60, 20, 10, 2, "Testing equipment", 3, "2024-01-16 09:15:00"},
		{4, "active", "EQP004", "192.168.1.103", 5003, 45, 10, 60, 20, 10, 3, "Additional equipment", 3, "2024-01-17 11:45:00"},
	}

	for _, data := range sampleData {
		_, err = db.Exec(insertEquipmentSQL, data...)
		if err != nil {
			log.Printf("Error inserting sample equipment data: %v", err)
		}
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
	query := `
		SELECT u.id, u.username, u.password, u.role_id, r.name as role_name 
		FROM users u 
		LEFT JOIN roles r ON u.role_id = r.id 
		WHERE u.username = ? AND u.password = ?`
	err := db.QueryRow(query, loginReq.Username, loginReq.Password).Scan(&user.ID, &user.Username, &user.Password, &user.RoleID, &user.RoleName)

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
			"roleId":   user.RoleID,
			"roleName": user.RoleName,
		},
	})
}

func getEquipments(c *gin.Context) {
	var query EquipmentQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user role from context (should be set by auth middleware)
	roleID, exists := c.Get("roleID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Set defaults
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	offset := (query.Page - 1) * query.PageSize

	// Build WHERE clause with role-based access control
	whereClause := "WHERE e.user_id IN (SELECT id FROM users WHERE role_id = ?)"
	args := []interface{}{roleID}
	argCount := 1

	if query.Mode != "" {
		argCount++
		whereClause += fmt.Sprintf(" AND e.mode = $%d", argCount)
		args = append(args, query.Mode)
	}

	if query.EqpName != "" {
		argCount++
		whereClause += fmt.Sprintf(" AND e.eqp_name LIKE $%d", argCount)
		args = append(args, "%"+query.EqpName+"%")
	}

	if query.IP != "" {
		argCount++
		whereClause += fmt.Sprintf(" AND e.ip LIKE $%d", argCount)
		args = append(args, "%"+query.IP+"%")
	}

	if query.DeviceID != nil {
		argCount++
		whereClause += fmt.Sprintf(" AND e.device_id = $%d", argCount)
		args = append(args, *query.DeviceID)
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM equipment e %s", whereClause)
	var total int
	err := db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	// Get data with user information
	dataQuery := fmt.Sprintf(`
		SELECT e.id, e.mode, e.eqp_name, e.ip, e.port, e.t3, e.t5, e.t6, e.t7, e.t8, e.device_id, e.description, e.user_id, u.username, e.create_time 
		FROM equipment e 
		LEFT JOIN users u ON e.user_id = u.id 
		%s 
		ORDER BY e.create_time DESC 
		LIMIT $%d OFFSET $%d`,
		whereClause, argCount+1, argCount+2)

	args = append(args, query.PageSize, offset)

	rows, err := db.Query(dataQuery, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var equipments []Equipment
	for rows.Next() {
		var e Equipment
		err := rows.Scan(&e.ID, &e.Mode, &e.EqpName, &e.IP, &e.Port, &e.T3, &e.T5, &e.T6, &e.T7, &e.T8, &e.DeviceID, &e.Description, &e.UserID, &e.Username, &e.CreateTime)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		equipments = append(equipments, e)
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize

	response := EquipmentListResponse{
		Data:       equipments,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    response,
	})
}

func getEquipment(c *gin.Context) {
	id := c.Param("id")

	// Get user role from context for access control
	roleID, exists := c.Get("roleID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	var e Equipment
	query := `
		SELECT e.id, e.mode, e.eqp_name, e.ip, e.port, e.t3, e.t5, e.t6, e.t7, e.t8, e.device_id, e.description, e.user_id, u.username, e.create_time 
		FROM equipment e 
		LEFT JOIN users u ON e.user_id = u.id 
		WHERE e.id = ? AND e.user_id IN (SELECT id FROM users WHERE role_id = ?)`

	err := db.QueryRow(query, id, roleID).Scan(&e.ID, &e.Mode, &e.EqpName, &e.IP, &e.Port, &e.T3, &e.T5, &e.T6, &e.T7, &e.T8, &e.DeviceID, &e.Description, &e.UserID, &e.Username, &e.CreateTime)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Equipment not found or access denied"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    e,
	})
}

func createEquipment(c *gin.Context) {
	var req EquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from context
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Validate IP for active mode
	if req.Mode == "active" && req.IP == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IP address is required for active mode"})
		return
	}

	createTime := time.Now().Format("2006-01-02 15:04:05")

	query := `
		INSERT INTO equipment (mode, eqp_name, ip, port, t3, t5, t6, t7, t8, device_id, description, user_id, create_time) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := db.Exec(query, req.Mode, req.EqpName, req.IP, req.Port, req.T3, req.T5, req.T6, req.T7, req.T8, req.DeviceID, req.Description, userID, createTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	id, _ := result.LastInsertId()

	c.JSON(http.StatusCreated, gin.H{
		"message": "Equipment created successfully",
		"data": gin.H{
			"id": id,
		},
	})
}

func updateEquipment(c *gin.Context) {
	id := c.Param("id")

	var req EquipmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user role for access control
	roleID, exists := c.Get("roleID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	// Validate IP for active mode
	if req.Mode == "active" && req.IP == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IP address is required for active mode"})
		return
	}

	query := `UPDATE equipment SET mode = ?, eqp_name = ?, ip = ?, port = ?, t3 = ?, t5 = ?, t6 = ?, t7 = ?, t8 = ?, device_id = ?, description = ? WHERE id = ? AND user_id IN (SELECT id FROM users WHERE role_id = ?)`

	result, err := db.Exec(query, req.Mode, req.EqpName, req.IP, req.Port, req.T3, req.T5, req.T6, req.T7, req.T8, req.DeviceID, req.Description, id, roleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Equipment not found or access denied"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Equipment updated successfully",
	})
}

func deleteEquipment(c *gin.Context) {
	id := c.Param("id")

	// Get user role for access control
	roleID, exists := c.Get("roleID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
		return
	}

	query := "DELETE FROM equipment WHERE id = ? AND user_id IN (SELECT id FROM users WHERE role_id = ?)"
	result, err := db.Exec(query, id, roleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Equipment not found or access denied"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Equipment deleted successfully",
	})
}

func getRoles(c *gin.Context) {
	query := `SELECT id, name, description, create_time FROM roles ORDER BY id`
	rows, err := db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var r Role
		err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.CreateTime)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		roles = append(roles, r)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    roles,
	})
}

func getUsers(c *gin.Context) {
	query := `SELECT u.id, u.username, u.role_id, r.name as role_name FROM users u LEFT JOIN roles r ON u.role_id = r.id ORDER BY u.id`
	rows, err := db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Username, &u.RoleID, &u.RoleName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    users,
	})
}

func getRoleUsers(c *gin.Context) {
	roleID := c.Param("roleId")

	query := `SELECT u.id, u.username, u.role_id, r.name as role_name FROM users u LEFT JOIN roles r ON u.role_id = r.id WHERE u.role_id = ? ORDER BY u.id`
	rows, err := db.Query(query, roleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Username, &u.RoleID, &u.RoleName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}
		users = append(users, u)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    users,
	})
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// For simplicity, we'll use a basic auth approach
		// In production, you should use JWT tokens
		username, password, hasAuth := c.Request.BasicAuth()

		if !hasAuth {
			// Allow login endpoint without auth
			if c.Request.URL.Path == "/api/login" {
				c.Next()
				return
			}
			c.Header("WWW-Authenticate", "Basic realm=Restricted")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization required"})
			c.Abort()
			return
		}

		// Validate user credentials
		var user User
		query := `SELECT u.id, u.username, u.password, u.role_id, r.name as role_name FROM users u LEFT JOIN roles r ON u.role_id = r.id WHERE u.username = ? AND u.password = ?`
		err := db.QueryRow(query, username, password).Scan(&user.ID, &user.Username, &user.Password, &user.RoleID, &user.RoleName)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("userID", user.ID)
		c.Set("username", user.Username)
		c.Set("roleID", user.RoleID)
		c.Set("roleName", user.RoleName)

		c.Next()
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
	api.Use(authMiddleware())
	{
		api.POST("/login", loginHandler)

		// Role and User management routes
		api.GET("/roles", getRoles)
		api.GET("/users", getUsers)
		api.GET("/roles/:roleId/users", getRoleUsers)

		// Equipment routes
		api.GET("/equipments", getEquipments)
		api.GET("/equipments/:id", getEquipment)
		api.POST("/equipments", createEquipment)
		api.PUT("/equipments/:id", updateEquipment)
		api.DELETE("/equipments/:id", deleteEquipment)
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
