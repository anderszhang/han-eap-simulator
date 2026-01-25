package middleware

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/api/login" || path == "/" || path == "/favicon.ico" || path == "/assets/" {
			c.Next()
			return
		}

		if len(path) >= 8 && path[:8] == "/assets/" {
			c.Next()
			return
		}

		username, password, hasAuth := c.Request.BasicAuth()
		if !hasAuth {
			c.Header("WWW-Authenticate", `Basic realm="Restricted"`)
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		var userID, roleID int
		err := db.QueryRow(
			"SELECT id, role_id FROM users WHERE username = ? AND password = ?",
			username, password,
		).Scan(&userID, &roleID)

		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		c.Set("userID", userID)
		c.Set("roleID", roleID)
		c.Next()
	}
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		method := c.Request.Method
		clientIP := c.ClientIP()
		statusCode := c.Writer.Status()

		c.Next()

		latency := time.Since(start)
		log.Printf("[%s] %s %s | %d | %v | %s | %s | %s",
			start.Format("2006-01-02 15:04:05"),
			method,
			path,
			raw,
			statusCode,
			latency.Milliseconds(),
			clientIP,
			method,
			path,
		)
	}
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		for len(c.Errors) > 0 {
			err := c.Errors.Last()
			log.Printf("Error: %v", err)
		}
	}
}
