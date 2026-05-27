package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mutecomm/go-sqlcipher/v4"
)

const (
	defaultConfigFile  = "config.env"
	defaultDatabaseKey = "hh-eap-simulator-default-db-key-change-before-production"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	Auth        AuthConfig
	CORS        CORSConfig
	SeedProfile string
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	DSN          string
	DBKey        string
	MaxOpenConns int
	MaxIdleConns int
}

type AuthConfig struct {
	JWTSecret            string
	InitialAdminUsername string
	InitialAdminPassword string
}

type CORSConfig struct {
	AllowOrigins []string
	AllowMethods []string
	AllowHeaders []string
}

func Load() *Config {
	LoadEnvFiles()

	return &Config{
		Server: ServerConfig{
			Port:         normalizePort(getEnv("PORT", ":8080")),
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
		},
		Database: DatabaseConfig{
			DSN:          getEnv("DB_PATH", "./database/eap.db"),
			DBKey:        getEnv("DB_KEY", defaultDatabaseKey),
			MaxOpenConns: getEnvInt("MAX_OPEN_CONNS", 25),
			MaxIdleConns: getEnvInt("MAX_IDLE_CONNS", 10),
		},
		Auth: AuthConfig{
			JWTSecret:            os.Getenv("JWT_SECRET"),
			InitialAdminUsername: getEnv("INITIAL_ADMIN_USERNAME", "admin"),
			InitialAdminPassword: os.Getenv("INITIAL_ADMIN_PASSWORD"),
		},
		CORS: CORSConfig{
			AllowOrigins: getEnvList("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://127.0.0.1:3000"}),
			AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		},
		SeedProfile: normalizeSeedProfile(getEnv("SEED_PROFILE", "community")),
	}
}

func normalizeSeedProfile(profile string) string {
	switch strings.ToLower(strings.TrimSpace(profile)) {
	case "commercial", "private", "internal":
		return "commercial"
	default:
		return "community"
	}
}

func LoadEnvFiles() {
	for _, path := range configFileCandidates() {
		loadEnvFile(path)
	}
}

func NewDB(cfg *DatabaseConfig) (*sql.DB, error) {
	dsn := cfg.DSN + "?_journal_mode=WAL&_busy_timeout=5000"
	if cfg.DBKey != "" {
		dsn += "&_pragma_key=" + cfg.DBKey
	}
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	log.Printf("Database connected to: %s", cfg.DSN)
	return db, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}

	var value int
	if _, err := fmt.Sscanf(valueStr, "%d", &value); err != nil {
		return defaultValue
	}
	return value
}

func getEnvList(key string, defaultValue []string) []string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}
	var values []string
	for _, item := range strings.Split(value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	if len(values) == 0 {
		return defaultValue
	}
	return values
}

func configFileCandidates() []string {
	var candidates []string
	if path := strings.TrimSpace(os.Getenv("CONFIG_FILE")); path != "" {
		candidates = append(candidates, path)
	}
	candidates = append(candidates, defaultConfigFile)

	if exePath, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exePath), defaultConfigFile))
	}

	seen := map[string]bool{}
	var unique []string
	for _, candidate := range candidates {
		if candidate == "" || seen[candidate] {
			continue
		}
		seen[candidate] = true
		unique = append(unique, candidate)
	}
	return unique
}

func loadEnvFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := parseEnvLine(line)
		if !ok {
			continue
		}
		if os.Getenv(key) != "" {
			continue
		}
		_ = os.Setenv(key, value)
	}
}

func parseEnvLine(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = strings.TrimPrefix(line, "export ")
	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", "", false
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return "", "", false
	}
	value = strings.TrimSpace(stripInlineComment(value))
	value = strings.Trim(value, `"'`)
	return key, value, true
}

func stripInlineComment(value string) string {
	inSingle := false
	inDouble := false
	for i, r := range value {
		switch r {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble && (i == 0 || value[i-1] == ' ' || value[i-1] == '\t') {
				return value[:i]
			}
		}
	}
	return value
}

func normalizePort(port string) string {
	port = strings.TrimSpace(port)
	if port == "" {
		return ":8080"
	}
	if strings.HasPrefix(port, ":") {
		return port
	}
	return ":" + port
}
