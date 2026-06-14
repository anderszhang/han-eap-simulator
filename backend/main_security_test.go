package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"hh_eap_simualator/config"
	"hh_eap_simualator/utils"
)

func openUsersTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY,
		username TEXT NOT NULL,
		password TEXT NOT NULL,
		status TEXT NOT NULL
	)`); err != nil {
		db.Close()
		t.Fatalf("CREATE TABLE users error = %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestConfigureBootstrapAdmin(t *testing.T) {
	db := openUsersTestDB(t)
	if _, err := db.Exec("INSERT INTO users VALUES (1, 'bootstrap_admin', '', 'disabled'), (2, 'PXJ158', '', 'disabled')"); err != nil {
		t.Fatalf("INSERT users error = %v", err)
	}

	if err := configureBootstrapAdmin(db, config.AuthConfig{}); err != nil {
		t.Fatalf("configureBootstrapAdmin() error = %v", err)
	}

	var username, password, status string
	if err := db.QueryRow("SELECT username, password, status FROM users WHERE id = 1").Scan(&username, &password, &status); err != nil {
		t.Fatalf("SELECT admin error = %v", err)
	}
	if username != "bootstrap_admin" || password != "" || status != "disabled" {
		t.Fatalf("configured admin = username %q status %q password %q", username, status, password)
	}
}

func TestInitializeNewDatabaseLeavesAdminSetupPending(t *testing.T) {
	assertInitializeNewDatabaseLeavesAdminSetupPending(t, "commercial", "")
}

func TestInitializeNewCommunityDatabaseLeavesAdminSetupPending(t *testing.T) {
	migrationsDir, err := filepath.Abs("migrations-community")
	if err != nil {
		t.Fatalf("filepath.Abs() error = %v", err)
	}
	assertInitializeNewDatabaseLeavesAdminSetupPending(t, "community", migrationsDir)
}

func assertInitializeNewDatabaseLeavesAdminSetupPending(t *testing.T, seedProfile, migrationsDir string) {
	t.Helper()
	if migrationsDir != "" {
		tmpDir := t.TempDir()
		if err := os.Symlink(migrationsDir, filepath.Join(tmpDir, "migrations")); err != nil {
			t.Fatalf("symlink migrations error = %v", err)
		}
		wd, err := os.Getwd()
		if err != nil {
			t.Fatalf("os.Getwd() error = %v", err)
		}
		if err := os.Chdir(tmpDir); err != nil {
			t.Fatalf("os.Chdir() error = %v", err)
		}
		t.Cleanup(func() {
			if err := os.Chdir(wd); err != nil {
				t.Fatalf("restore working directory error = %v", err)
			}
		})
	}

	dbPath := filepath.Join(t.TempDir(), "eap.db")
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000&_pragma_key=test-db-key")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := initializeNewDatabase(db, config.AuthConfig{}, seedProfile); err != nil {
		t.Fatalf("initializeNewDatabase() error = %v", err)
	}

	var username, password, status string
	if err := db.QueryRow("SELECT username, password, status FROM users WHERE id = 1").Scan(&username, &password, &status); err != nil {
		t.Fatalf("SELECT admin error = %v", err)
	}
	if username != "bootstrap_admin" || password != "" || status != "disabled" {
		t.Fatalf("initialized admin = username %q status %q password %q", username, status, password)
	}
}

func TestUpgradeLegacyDefaultPasswords(t *testing.T) {
	db := openUsersTestDB(t)
	if _, err := db.Exec("INSERT INTO users VALUES (1, 'admin', 'legacy-admin-password', 'enabled'), (2, 'PXJ158', 'legacy-demo-password', 'enabled')"); err != nil {
		t.Fatalf("INSERT users error = %v", err)
	}

	err := upgradeLegacyPasswords(db, config.AuthConfig{InitialAdminPassword: "replacement-password"})
	if err != nil {
		t.Fatalf("upgradeLegacyPasswords() error = %v", err)
	}

	var adminHash, demoHash, demoStatus string
	if err := db.QueryRow("SELECT password FROM users WHERE id = 1").Scan(&adminHash); err != nil {
		t.Fatalf("SELECT admin error = %v", err)
	}
	if err := db.QueryRow("SELECT password, status FROM users WHERE id = 2").Scan(&demoHash, &demoStatus); err != nil {
		t.Fatalf("SELECT demo user error = %v", err)
	}
	if !utils.VerifyPassword(adminHash, "replacement-password") {
		t.Fatal("default admin password was not replaced and hashed")
	}
	if !utils.VerifyPassword(demoHash, "legacy-demo-password") || demoStatus != "disabled" {
		t.Fatalf("demo user was not disabled after hash upgrade, status = %q", demoStatus)
	}
}
