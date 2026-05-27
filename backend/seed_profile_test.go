package main

import (
	"database/sql"
	"path/filepath"
	"testing"

	_ "github.com/mutecomm/go-sqlcipher/v4"
)

func TestSeedCommunityVendorData(t *testing.T) {
	db := openSeedTestDB(t)
	defer db.Close()
	createSeedTestSchema(t, db)

	if err := seedCommunityVendorData(db); err != nil {
		t.Fatal(err)
	}

	var vendorCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM vendors").Scan(&vendorCount); err != nil {
		t.Fatal(err)
	}
	if vendorCount != 1 {
		t.Fatalf("vendor count = %d, want 1", vendorCount)
	}

	var vendorName string
	if err := db.QueryRow("SELECT name FROM vendors WHERE id = 2").Scan(&vendorName); err != nil {
		t.Fatal(err)
	}
	if vendorName != "TestVendor" {
		t.Fatalf("vendor name = %q, want TestVendor", vendorName)
	}

	rows, err := db.Query("SELECT name FROM equipment_models ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	var models []string
	for rows.Next() {
		var model string
		if err := rows.Scan(&model); err != nil {
			t.Fatal(err)
		}
		models = append(models, model)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	want := []string{"TEST-A", "TestModel"}
	if len(models) != len(want) {
		t.Fatalf("models = %v, want %v", models, want)
	}
	for i := range want {
		if models[i] != want[i] {
			t.Fatalf("models = %v, want %v", models, want)
		}
	}
}

func openSeedTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "seed.db")
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000&_pragma_key=test-seed-key")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return db
}

func createSeedTestSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			role_id INTEGER NOT NULL DEFAULT 1,
			status TEXT NOT NULL DEFAULT 'enabled'
		)`,
		`INSERT INTO users (id, username, password, role_id, status) VALUES (1, 'admin', '', 1, 'enabled')`,
		`CREATE TABLE vendors (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			english_name TEXT DEFAULT '',
			full_name TEXT DEFAULT '',
			country TEXT DEFAULT '',
			website TEXT DEFAULT '',
			description TEXT DEFAULT '',
			user_id INTEGER NOT NULL DEFAULT 1,
			create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE equipment_models (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			vendor_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			category TEXT NOT NULL,
			description TEXT DEFAULT '',
			user_id INTEGER NOT NULL,
			create_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			update_time TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (vendor_id) REFERENCES vendors(id)
		)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
}
